package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"syscall"
	"time"
)

type job struct {
	ID       int64        `json:"id"`
	State    string       `json:"state"`
	Stage    string       `json:"stage"`
	Title    string       `json:"title"`
	Label    string       `json:"label"`
	Pending  []sourceLink `json:"pending"`
	Imported int          `json:"imported"`
	Skipped  int          `json:"skipped"`
	Failed   int          `json:"failed"`
	Review   int          `json:"review"`
	Chapters int          `json:"chapters"`
	Bytes    int64        `json:"bytes"`
	Limit    int          `json:"limit"`
}

var jobs struct {
	sync.Mutex
	current *job
	busy    bool
}

func space() int64 {
	var stat syscall.Statfs_t
	if syscall.Statfs(".", &stat) != nil {
		return 0
	}
	return int64(stat.Bavail) * int64(stat.Bsize)
}
func (j *job) save(db *sql.DB) error {
	data, e := json.Marshal(j)
	if e != nil {
		return e
	}
	_, e = db.Exec("INSERT INTO import_runs(run_id,snapshot) VALUES(?,?) ON DUPLICATE KEY UPDATE snapshot=VALUES(snapshot)", j.ID, string(data))
	return e
}
func command(ctx context.Context, db *sql.DB, action string, in input) (object, error) {
	jobs.Lock()
	defer jobs.Unlock()
	if jobs.current == nil {
		j := &job{State: "idle", Stage: "Sẵn sàng"}
		var data []byte
		e := db.QueryRowContext(ctx, "SELECT snapshot FROM import_runs ORDER BY run_id DESC LIMIT 1").Scan(&data)
		if e == nil {
			if e = json.Unmarshal(data, j); e != nil {
				return nil, e
			}
			if j.State == "running" {
				j.State = "paused"
				j.Stage = "Máy chủ đã khởi động lại. Nhấn Tiếp tục."
			}
		} else if e != sql.ErrNoRows {
			return nil, e
		}
		jobs.current = j
	}
	j := jobs.current
	if action != "status" {
		if jobs.busy && action != "stop" && !(action == "start" && in.Priority && j.State == "running" && len(j.Pending) > 0) {
			return nil, validation("Đang xử lý. Vui lòng chờ.")
		}
		next := *j
		switch action {
		case "stop":
			next.State = "paused"
			next.Stage = "Đã dừng sau mục hiện tại"
		case "resume":
			if next.State != "paused" {
				return nil, validation("Lô chưa tạm dừng.")
			}
			next.State = "running"
		case "start", "retry":
			if j.State == "running" && !in.Priority {
				return nil, validation("Đã có lô đang chạy.")
			}
			if action == "retry" {
				items, e := rows(ctx, db, "SELECT url FROM import_items WHERE run_id=? AND outcome='failed' ORDER BY updated LIMIT 200", j.ID)
				if e != nil {
					return nil, e
				}
				in.Links = ""
				for _, item := range items {
					in.Links += str(item["url"]) + "\n"
				}
			} else if !in.Rights {
				return nil, validation("Cần xác nhận quyền sử dụng.")
			}
			links := strings.Fields(in.Links)
			if len(links) == 0 || len(links) > 200 {
				return nil, validation("Chọn từ 1 đến 200 truyện.")
			}
			if j.State != "running" {
				next = job{ID: max(now(), j.ID+1), State: "running", Label: "Liên kết TXT80", Stage: "Đang chuẩn bị"}
			}
			seen := map[string]bool{}
			for _, p := range next.Pending {
				seen[p.Key] = true
			}
			fresh := []sourceLink{}
			for _, raw := range links {
				b, ok := link(raw)
				if !ok {
					return nil, validation("Liên kết TXT80 không hợp lệ.")
				}
				if !seen[b.Key] {
					fresh = append(fresh, b)
					seen[b.Key] = true
				}
			}
			pos := 0
			if jobs.busy {
				pos = 1
			}
			next.Pending = append(append(append([]sourceLink{}, next.Pending[:pos]...), fresh...), next.Pending[pos:]...)
			next.Limit += len(fresh)
		default:
			return nil, validation("Lệnh không hợp lệ.")
		}
		if e := next.save(db); e != nil {
			return nil, e
		}
		*j = next
		if j.State == "running" && !jobs.busy {
			jobs.busy = true
			go runJobs(db, j)
		}
	}
	data, _ := json.Marshal(j)
	var out object
	json.Unmarshal(data, &out)
	delete(out, "pending")
	query := "SELECT * FROM import_items WHERE run_id=?"
	args := []any{j.ID}
	if in.Filter != "" && in.Filter != "all" {
		query += " AND outcome=?"
		args = append(args, in.Filter)
	}
	items, e := rows(ctx, db, query+" ORDER BY updated DESC LIMIT 100", args...)
	if e != nil {
		return nil, e
	}
	var total int
	if e = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM stories").Scan(&total); e != nil {
		return nil, e
	}
	out["total"] = total
	out["items"] = items
	out["free"] = space()
	out["busy"] = jobs.busy
	out["sections"] = sections
	return out, nil
}

type outcome struct {
	status, note, title string
	story               int64
	size, chapters      int
}

func processSource(db *sql.DB, b sourceLink) (outcome, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	var stored int64
	if e := db.QueryRowContext(ctx, "SELECT COALESCE(SUM(received_bytes),0) FROM source_catalog").Scan(&stored); e != nil {
		return outcome{}, e
	}
	if space() < (3<<30)+32*stored {
		return outcome{}, errors.New("Không đủ dung lượng dự phòng")
	}
	o := outcome{status: "skipped", title: b.Key}
	e := db.QueryRowContext(ctx, "SELECT s.id,s.title FROM source_catalog c JOIN stories s ON s.id=c.story_id WHERE c.source_id=?", b.Key).Scan(&o.story, &o.title)
	if e == nil {
		o.note = "Đã có mã nguồn này"
		return o, nil
	}
	if e != sql.ErrNoRows {
		return o, e
	}
	in, list, meta, e := fetchBook(ctx, b)
	if e != nil {
		if e == upstreamError(403) || e == upstreamError(429) || e == upstreamError(503) {
			return o, e
		}
		return outcome{status: "failed", title: b.Key, note: cut(e.Error(), 300)}, nil
	}
	o.title = in.Title
	hash := digest(in.Source)
	e = db.QueryRowContext(ctx, "SELECT story_id FROM source_catalog WHERE content_hash=? AND story_id IS NOT NULL UNION SELECT id FROM stories WHERE title=? AND author=? LIMIT 1", hash, in.Title, in.Author).Scan(&o.story)
	if e == nil {
		o.note = "Trùng nội dung hoặc tên và tác giả"
		_, e = db.ExecContext(ctx, originSQL, meta.args(o.story, hash, len(in.Source))...)
		return o, e
	}
	if e != sql.ErrNoRows {
		return o, e
	}
	o.story, e = insertBook(ctx, db, &in, list, meta)
	o.size = len(in.Source)
	o.chapters = len(list)
	o.note = meta.note
	o.status = "saved"
	if o.note != "" {
		o.status = "review"
	}
	return o, e
}
func runJobs(db *sql.DB, j *job) {
	const workers = 3
	var wg sync.WaitGroup
	inFlight := map[string]bool{}

	nextItem := func() (sourceLink, bool) {
		jobs.Lock()
		defer jobs.Unlock()
		if j.State != "running" {
			return sourceLink{}, false
		}
		for _, item := range j.Pending {
			if !inFlight[item.Key] {
				inFlight[item.Key] = true
				j.Title = item.Key
				j.Stage = "Đang nhập (" + item.Key + ")"
				return item, true
			}
		}
		return sourceLink{}, false
	}

	removePending := func(key string) {
		for i, item := range j.Pending {
			if item.Key == key {
				j.Pending = append(j.Pending[:i], j.Pending[i+1:]...)
				return
			}
		}
	}

	worker := func() {
		defer wg.Done()
		for {
			b, ok := nextItem()
			if !ok {
				return
			}
			o, e := processSource(db, b)
			jobs.Lock()
			delete(inFlight, b.Key)
			if e == nil {
				_, e = db.Exec("REPLACE INTO import_items(run_id,source_id,url,title,story_id,outcome,chapters,received,note,updated) VALUES(?,?,?,?,?,?,?,?,?,?)", j.ID, b.Key, b.URL, o.title, o.story, o.status, o.chapters, o.size, o.note, now())
			}
			if e != nil {
				msg := cut(e.Error(), 240)
				_, _ = db.Exec("REPLACE INTO import_items(run_id,source_id,url,title,story_id,outcome,chapters,received,note,updated) VALUES(?,?,?,?,?,?,?,?,?,?)", j.ID, b.Key, b.URL, o.title, o.story, "failed", 0, 0, msg, now())
				j.State = "paused"
				j.Stage = "Lỗi (" + b.Key + "): " + msg
				j.save(db)
				jobs.Unlock()
				return
			}
			switch o.status {
			case "failed":
				j.Failed++
			case "skipped":
				j.Skipped++
			default:
				j.Imported++
				j.Bytes += int64(o.size)
				j.Chapters += o.chapters
				if o.status == "review" {
					j.Review++
				}
			}
			removePending(b.Key)
			if j.save(db) != nil {
				j.State = "paused"
				j.Stage = "Lỗi lưu tiến độ"
				jobs.Unlock()
				return
			}
			jobs.Unlock()
		}
	}

	wg.Add(workers)
	for range workers {
		go worker()
	}
	wg.Wait()

	jobs.Lock()
	if j.State == "running" && len(j.Pending) == 0 {
		j.State = "finished"
		j.Title = ""
		j.Stage = "Đã kết thúc lô"
		j.save(db)
	}
	jobs.busy = false
	jobs.Unlock()
}
