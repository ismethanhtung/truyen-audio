package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"golang.org/x/text/unicode/norm"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
func Sync(ctx context.Context, db *sql.DB, mode string) error {
	lock := map[string]string{"catalog": "metadata", "legacy": "legacy", "synopsis": "synopses", "covers": "covers"}[mode]
	if lock == "" {
		return errors.New("unknown sync mode")
	}
	conn, e := db.Conn(ctx)
	if e != nil {
		return e
	}
	defer conn.Close()
	var held int
	key := "thongtha:studio:txt80:" + lock
	if e = conn.QueryRowContext(ctx, "SELECT GET_LOCK(?,0)", key).Scan(&held); e != nil || held != 1 {
		return errors.New("sync already running or unavailable")
	}
	defer conn.ExecContext(context.Background(), "SELECT RELEASE_LOCK(?)", key)
	if mode == "synopsis" {
		return syncDescriptions(ctx, db)
	}
	if mode == "covers" {
		return syncCovers(ctx, db)
	}
	genres := []string{"xuanhuan", "wuxia", "wangyou", "kehuan", "dushi", "yanqing", "junshi", "danmei", "wenxue", "qita"}
	if mode == "catalog" {
		genres = []string{"all"}
	}
	for _, genre := range genres {
		if e := syncSection(ctx, db, genre); e != nil {
			return e
		}
	}
	return nil
}
func syncSection(ctx context.Context, db *sql.DB, genre string) (err error) {
	legacy := genre != "all"
	jobKey := "catalog"
	if legacy {
		jobKey = "legacy:" + genre
		_, err = db.ExecContext(ctx, "INSERT IGNORE INTO sync_jobs(job_key) VALUES(?)", jobKey)
	} else {
		_, err = db.ExecContext(ctx, "INSERT IGNORE INTO sync_jobs(job_key,next_page) VALUES('catalog',1)")
	}
	if err != nil {
		return err
	}
	var page sql.NullInt64
	var last int
	var state string
	err = db.QueryRowContext(ctx, "SELECT next_page,source_pages,state FROM sync_jobs WHERE job_key=?", jobKey).Scan(&page, &last, &state)
	if err != nil || state == "finished" {
		return err
	}
	mark := func(state, note string) error {
		_, e := db.Exec("UPDATE sync_jobs SET state=?,note=?,updated_at=? WHERE job_key=?", state, note, now(), jobKey)
		return e
	}
	if err = mark("running", ""); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			mark("paused", "Đã dừng, giữ nguyên trang kế tiếp.")
		}
	}()
	current := int(page.Int64)
	if legacy && !page.Valid {
		first, e := browse(ctx, nil, genre, 1)
		if e != nil {
			return e
		}
		last = first["pages"].(int)
		if last < 1 {
			return errors.New("missing page count")
		}
		current = last
	}
	for current > 0 && (last == 0 || current <= last) {
		if err = wait(ctx, 5500*time.Millisecond); err != nil {
			return err
		}
		data, e := browse(ctx, nil, genre, current)
		if e != nil {
			return e
		}
		if !legacy && data["pages"].(int) > 0 {
			last = data["pages"].(int)
		}
		if last == 0 {
			return errors.New("missing page count")
		}
		tx, e := db.BeginTx(ctx, nil)
		if e != nil {
			return e
		}
		added := int64(0)
		for _, b := range data["items"].([]object) {
			query := "INSERT IGNORE INTO source_catalog(source_id,source_number,section,title,original_title,author,original_author,status,source_status,cover_url,source_url,source_date,file_size,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)"
			if !legacy {
				query += " ON DUPLICATE KEY UPDATE status=VALUES(status),source_status=VALUES(source_status),file_size=VALUES(file_size),cover_url=VALUES(cover_url),updated_at=VALUES(updated_at)"
			}
			res, e := tx.ExecContext(ctx, query, b["key"], number(str(b["key"])[3:]), b["section"], b["title"], b["originalTitle"], b["author"], b["originalAuthor"], b["status"], b["originalStatus"], b["cover"], b["url"], b["date"], b["fileSize"], now())
			if e != nil {
				tx.Rollback()
				return e
			}
			n, _ := res.RowsAffected()
			added += n
		}
		if legacy {
			current--
			_, err = tx.ExecContext(ctx, "UPDATE sync_jobs SET source_pages=?,next_page=?,inserted=inserted+?,updated_at=? WHERE job_key=?", last, current, added, now(), jobKey)
		} else {
			current++
			_, err = tx.ExecContext(ctx, "UPDATE sync_jobs SET next_page=?,source_pages=?,source_total=?,updated_at=? WHERE job_key='catalog'", current, last, data["total"], now())
		}
		if err != nil {
			tx.Rollback()
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return mark("finished", "")
}
func syncDescriptions(ctx context.Context, db *sql.DB) (err error) {
	_, err = db.ExecContext(ctx, "INSERT IGNORE INTO sync_jobs(job_key,state,updated_at) VALUES('synopsis','ready',0)")
	if err != nil {
		return err
	}
	mark := func(state, note string) error {
		_, e := db.Exec("UPDATE sync_jobs SET state=?,note=?,updated_at=? WHERE job_key='synopsis'", state, note, now())
		return e
	}
	defer func() {
		if err != nil {
			mark("paused", "Đã dừng, giữ tiến độ hiện tại.")
		}
	}()
	if err = mark("running", ""); err != nil {
		return err
	}
	normalize := func(v string) string { return strings.ToLower(strings.Join(strings.Fields(norm.NFKC.String(v)), "")) }
	for {
		var ready string
		if err = db.QueryRowContext(ctx, "SELECT state FROM sync_jobs WHERE job_key='catalog'").Scan(&ready); err != nil {
			return err
		}
		if ready == "paused" {
			return errors.New("catalog paused")
		}
		if ready != "finished" {
			if err = wait(ctx, 20*time.Second); err != nil {
				return err
			}
			continue
		}
		pending, e := rows(ctx, db, `SELECT source_id,source_url,original_title,original_author FROM source_catalog WHERE synopsis_state='pending' AND source_provider='txt80' ORDER BY source_number DESC,source_id DESC LIMIT 60`)
		if e != nil {
			return e
		}
		if len(pending) == 0 {
			var n int
			if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sync_jobs WHERE job_key LIKE 'legacy:%' AND state IN ('ready','running')").Scan(&n); err != nil {
				return err
			}
			if n == 0 {
				return mark("finished", "Đã kiểm tra tất cả truyện trong danh mục.")
			}
			if err = wait(ctx, time.Minute); err != nil {
				return err
			}
			continue
		}
		for _, row := range pending {
			if err = wait(ctx, 3500*time.Millisecond); err != nil {
				return err
			}
			b, ok := link(str(row["source_url"]))
			if !ok || b.Key != row["source_id"] {
				return errors.New("source mismatch")
			}
			doc, e := document(ctx, b.URL, sourceHost+"/all/", true)
			desc, state := "", "missing"
			if e == upstreamError(404) || e == upstreamError(410) {
				state = "gone"
			} else if e != nil {
				return e
			} else {
				title, fields, raw := details(doc)
				if title == "" || fields["小说作者"] == "" || doc.Find(".softsayxq").Length() == 0 || normalize(title) != normalize(str(row["original_title"])) && normalize(fields["小说作者"]) != normalize(str(row["original_author"])) {
					return errors.New("metadata mismatch")
				}
				desc = convert(cut(raw, 1200))
				if desc != "" {
					state = "saved"
				}
			}
			if _, err = db.ExecContext(ctx, "UPDATE source_catalog SET description=?,synopsis_state=?,synopsis_checked_at=? WHERE source_id=?", desc, state, now(), b.Key); err != nil {
				return err
			}
		}
	}
}

type shuqiItem struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Cover  string `json:"cover"`
}

type shuqiResp struct {
	Status  int         `json:"status"`
	Aladdin *shuqiItem  `json:"aladdin"`
	Data    []shuqiItem `json:"data"`
}

func lookupShuqiCover(ctx context.Context, client *http.Client, title, author string) (string, error) {
	u := "https://read.xiaoshuo1-sm.com/novel/i.php?do=is_serchpay&page=1&size=5&filterMigu=1&p=3&shuqi_h5=&q=" + url.QueryEscape(title)
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; ThongTha/2.0)")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", nil
	}
	var payload shuqiResp
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", nil
	}
	normalize := func(v string) string {
		return strings.ToLower(strings.Join(strings.Fields(norm.NFKC.String(v)), ""))
	}
	wantTitle, wantAuthor := normalize(title), normalize(author)
	candidates := make([]shuqiItem, 0, len(payload.Data)+1)
	if payload.Aladdin != nil {
		candidates = append(candidates, *payload.Aladdin)
	}
	candidates = append(candidates, payload.Data...)
	for _, c := range candidates {
		if normalize(c.Title) == wantTitle && normalize(c.Author) == wantAuthor {
			if clean := safeURL(c.Cover, "cover"); clean != "" && strings.Contains(clean, "img-tailor.11222.cn") {
				return clean, nil
			}
		}
	}
	return "", nil
}

func syncCovers(ctx context.Context, db *sql.DB) (err error) {
	_, err = db.ExecContext(ctx, "INSERT IGNORE INTO sync_jobs(job_key,state,updated_at) VALUES('covers','ready',0)")
	if err != nil {
		return err
	}
	mark := func(state, note string) error {
		_, e := db.Exec("UPDATE sync_jobs SET state=?,note=?,updated_at=? WHERE job_key='covers'", state, note, now())
		return e
	}
	defer func() {
		if err != nil {
			mark("paused", "Đã dừng, giữ tiến độ ảnh sạch.")
		}
	}()
	if err = mark("running", "Đang đối chiếu ảnh bìa sạch từ Shuqi..."); err != nil {
		return err
	}
	client := &http.Client{Transport: sourceTransport, Timeout: 15 * time.Second}
	for {
		pending, e := rows(ctx, db, `SELECT source_id, original_title, original_author FROM source_catalog WHERE cover_state='legacy' ORDER BY source_number DESC, source_id DESC LIMIT 60`)
		if e != nil {
			return e
		}
		if len(pending) == 0 {
			return mark("finished", "Đã đối chiếu ảnh bìa sạch cho toàn bộ danh mục.")
		}
		for _, row := range pending {
			if err = wait(ctx, 350*time.Millisecond); err != nil {
				return err
			}
			id := str(row["source_id"])
			title := strings.TrimSpace(str(row["original_title"]))
			author := strings.TrimSpace(str(row["original_author"]))
			cleanCover := ""
			if title != "" && author != "" {
				cleanCover, _ = lookupShuqiCover(ctx, client, title, author)
			}
			if cleanCover != "" {
				ts := now()
				if _, err = db.ExecContext(ctx, "UPDATE source_catalog SET cover_url=?, cover_state='clean', updated_at=? WHERE source_id=?", cleanCover, ts, id); err != nil {
					return err
				}
				// Propagate clean Shuqi covers into novels when novel has no cover or a low-rank TXT cover
				if normTitle := normalizeOrigTitle(title); normTitle != "" {
					_, _ = db.ExecContext(ctx,
						"UPDATE novels SET cover_url=?, cover_source='shuqi', updated_at=? WHERE original_title=? AND (cover_url='' OR cover_source IN ('','txt80','txt520'))",
						cleanCover, ts, normTitle)
				}
				_, _ = db.ExecContext(ctx, "UPDATE sync_jobs SET inserted=inserted+1, updated_at=? WHERE job_key='covers'", ts)
			} else {
				if _, err = db.ExecContext(ctx, "UPDATE source_catalog SET cover_state='checked' WHERE source_id=?", id); err != nil {
					return err
				}
			}
		}
	}
}
