package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type input struct {
	ID, Page, Limit                                                                               int
	Description, Query, Section, Status, Links, Filter                                            string
	Rights, Priority, WithoutContent                                                              bool
	Title, Author, Text, Encoding, Filename, OriginalTitle, OriginalAuthor, Genre, Language, Tags string
	Source, Cover                                                                                 []byte
}

var uploads = make(chan struct{}, 1)
var adminCover = regexp.MustCompile(`^/thanhtung/cover/(\d+)$`)

func (s Server) admin(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	action := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/thanhtung"), "/")
	ctx := r.Context()
	db := s.DB
	if r.Method == "GET" || r.Method == "HEAD" {
		if action == "" {
			s.serveSPA(w, r)
			return
		}
		if m := adminCover.FindStringSubmatch(r.URL.Path); m != nil {
			if cover(ctx, db, w, m[1]) != nil {
				http.NotFound(w, r)
			}
			return
		}
		http.NotFound(w, r)
		return
	}
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		w.WriteHeader(415)
		return
	}
	size := int64(64000)
	if action == "save" || action == "preview" {
		select {
		case uploads <- struct{}{}:
			defer func() { <-uploads }()
		default:
			http.Error(w, "Đang xử lý bản thảo khác.", 429)
			return
		}
		size = 148 << 20
	}
	var in input
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, size)).Decode(&in) != nil {
		http.Error(w, "Dữ liệu không hợp lệ.", 400)
		return
	}
	var result any
	var err error
	switch action {
	case "catalog2/list":
		result, err = stored(ctx, db, in)
	case "books":
		list, e := rows(ctx, db, booksSelect+" GROUP BY s.id ORDER BY s.id DESC")
		for _, b := range list {
			b["chapters"] = b["total"]
		}
		result, err = list, e
	case "description":
		if strings.TrimSpace(in.Description) == "" || utf8.RuneCountInString(in.Description) > 15000 || in.ID <= 0 {
			http.Error(w, "Mô tả cần có 1–15.000 ký tự.", 400)
			return
		}
		res, e := db.ExecContext(ctx, "UPDATE stories SET description=?,updated_at=? WHERE id=?", clean(in.Description, 15000), now(), in.ID)
		if e != nil {
			respond(w, nil, e)
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "Đã lưu mô tả.")
		return
	case "delete":
		if in.ID <= 0 {
			http.Error(w, "ID truyện không hợp lệ.", 400)
			return
		}
		if e := deleteBook(ctx, db, in.ID); e != nil {
			respond(w, nil, e)
			return
		}
		result = object{"deleted": in.ID}
	case "users":
		var uTerms []string
		var uArgs []any
		if q := clean(in.Query, 150); q != "" {
			uTerms = append(uTerms, "u.email LIKE ? ESCAPE '!'")
			uArgs = append(uArgs, like(q))
		}
		result, err = rows(ctx, db, `SELECT u.id, u.email, (u.google IS NOT NULL AND u.google != '') AS has_google,
			(SELECT COUNT(*) FROM shelf s WHERE s.user_id=u.id AND s.saved=1) AS saved_books,
			(SELECT COUNT(*) FROM reading_history h WHERE h.user_id=u.id) AS read_chapters,
			(SELECT MAX(h.updated) FROM reading_history h WHERE h.user_id=u.id) AS last_active
			FROM users u`+where(uTerms)+` ORDER BY u.id DESC LIMIT 200`, uArgs...)
	case "users/delete":
		if in.ID <= 0 {
			http.Error(w, "ID người dùng không hợp lệ.", 400)
			return
		}
		if e := deleteUser(ctx, db, in.ID); e != nil {
			respond(w, nil, e)
			return
		}
		result = object{"deleted": in.ID}
	case "overview":
		row, e := first(ctx, db, `SELECT
			(SELECT COUNT(*) FROM stories) AS stories,
			(SELECT COUNT(*) FROM chapters) AS chapters,
			(SELECT COUNT(*) FROM source_catalog) AS catalog,
			(SELECT COUNT(*) FROM source_catalog WHERE synopsis_state='saved') AS synopses,
			(SELECT COUNT(*) FROM users) AS users,
			(SELECT COUNT(*) FROM assets) AS assets,
			(SELECT COALESCE(SUM(size),0) FROM assets) AS assets_bytes`)
		if e == nil {
			row["free_bytes"] = space()
		}
		result, err = row, e
	case "title":
		name := regexp.MustCompile(`(?i)\.txt$`).ReplaceAllString(clean(in.Filename, 512), "")
		if m := regexp.MustCompile("《([^》]+)》").FindStringSubmatch(name); m != nil {
			name = m[1]
		}
		result = object{"title": capitalize(convert(name))}
	case "preview", "save":
		s.manual(w, r, &in, action == "save")
		return
	case "import/catalog":
		result, err = browse(ctx, db, in.Section, in.Page)
	case "import/start", "import/retry", "import/status", "import/stop", "import/resume":
		result, err = command(ctx, db, strings.TrimPrefix(action, "import/"), in)
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		var bad validation
		if errors.As(err, &bad) {
			http.Error(w, string(bad), 400)
			return
		}
	}
	respond(w, result, err)
}

type validation string

func (v validation) Error() string { return string(v) }
func capitalize(s string) string   { return cases.Title(language.Vietnamese, cases.NoLower).String(s) }

var heading = regexp.MustCompile(`(?i)^(?:(?:chương|chapter)\s+(\d+|[ivxlcdm]+)(?:$|[\s.:–—-])|第([零〇一二三四五六七八九十百千万两\d]+)[章节回])`)
var symbols = regexp.MustCompile(`[^\pL\pN]`)
var placeholder = regexp.MustCompile(`编辑正在处理中|^[-_—*\s]+$`)

type part struct{ title, body string }

func split(text string) ([]part, error) {
	title := "Mở đầu"
	var lines []string
	var parts []part
	flush := func() error {
		body := strings.TrimSpace(strings.Join(lines, "\n"))
		lines = nil
		if body != "" {
			parts = append(parts, part{title, body})
		}
		return nil
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if utf8.RuneCountInString(trimmed) < 240 && heading.MatchString(trimmed) {
			if title != "Mở đầu" && strings.TrimSpace(strings.Join(lines, "")) == "" {
				normalized := func(s string) string { return symbols.ReplaceAllString(heading.ReplaceAllString(s, ""), "") }
				a, b := normalized(title), normalized(trimmed)
				if title == trimmed || strings.TrimSpace(heading.FindString(title)) == trimmed || a != "" && (a == b || utf8.RuneCountInString(a) >= 8 && strings.HasPrefix(b, a)) {
					continue
				}
			}
			if e := flush(); e != nil {
				return nil, e
			}
			title = trimmed
		} else {
			lines = append(lines, line)
		}
	}
	if e := flush(); e != nil {
		return nil, e
	}
	if len(parts) == 0 {
		return nil, validation("Thiếu nội dung truyện.")
	}
	if len(parts) == 1 && parts[0].title == "Mở đầu" {
		parts[0].title = "Toàn văn"
	}
	return parts, nil
}
func imageOK(b []byte) bool {
	return len(b) <= 3<<20 && (bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) || bytes.HasPrefix(b, []byte("\xff\xd8\xff")))
}
func (s Server) manual(w http.ResponseWriter, r *http.Request, in *input, save bool) {
	if len(in.Source) == 0 {
		in.Source = []byte(in.Text)
		in.Encoding = "utf-8"
	}
	in.Text = ""
	if len(in.Source) > 56<<20 || clean(in.Title, 200) == "" || clean(in.Author, 160) == "" || len(in.Cover) > 0 && !imageOK(in.Cover) {
		http.Error(w, "Kiểm tra tên, tác giả, tệp TXT và ảnh bìa.", 400)
		return
	}
	text, enc, err := decode(in.Source, in.Encoding)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	in.Encoding = enc
	list, e := split(text)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	issues := []int{}
	titles := []string{}
	for i, p := range list {
		if placeholder.MatchString(p.body) {
			issues = append(issues, i+1)
		}
		if i < 5 {
			titles = append(titles, p.title)
		}
	}
	if !save {
		jsonResponse(w, 200, object{"count": len(list), "first": titles, "last": list[len(list)-1].title, "issues": issues})
		return
	}
	if len(issues) > 0 {
		http.Error(w, "Thiếu nội dung.", 400)
		return
	}
	id, e := insertBook(r.Context(), s.DB, in, list, nil)
	if e != nil {
		var sqlErr *mysql.MySQLError
		if errors.As(e, &sqlErr) && sqlErr.Number == 1062 {
			http.Error(w, "Truyện đã tồn tại.", 400)
			return
		}
		http.Error(w, "Không lưu được truyện.", 500)
		return
	}
	w.WriteHeader(201)
	fmt.Fprintf(w, "Đã lưu %s · %d chương · #%d", in.Title, len(list), id)
}
func insertBook(ctx context.Context, db *sql.DB, in *input, list []part, origin *sourceInfo) (int64, error) {
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	exec := func(q string, args ...any) {
		if e == nil {
			_, e = tx.ExecContext(ctx, q, args...)
		}
	}
	res, e := tx.ExecContext(ctx, "INSERT INTO stories(title,author) VALUES(?,?)", clean(in.Title, 200), clean(in.Author, 160))
	if e != nil {
		return 0, e
	}
	id, e := res.LastInsertId()
	asset := func(data []byte) string {
		hash := digest(data)
		exec("INSERT INTO assets(hash,size,packed) VALUES(?,?,?) ON DUPLICATE KEY UPDATE size=VALUES(size)", hash, len(data), data)
		return hash
	}
	hash := digest(in.Source)
	var img any
	if len(in.Cover) > 0 {
		img = asset(in.Cover)
	}
	t := now()
	exec("UPDATE stories SET original_title=?,original_author=?,genre=?,description=?,language=?,status=?,tags=?,cover_hash=?,created_at=?,updated_at=? WHERE id=?", clean(in.OriginalTitle, 300), clean(in.OriginalAuthor, 200), clean(in.Genre, 100), clean(in.Description, 15000), clean(in.Language, 24), clean(in.Status, 40), clean(in.Tags, 500), img, t, t, id)
	// If Cloudflare R2 is configured, upload compressed chapter bodies to R2 concurrently
	// and store NULL in MySQL chapters.body to keep the database lightweight.
	if r2 != nil && e == nil && len(list) > 0 {
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8)
		errCh := make(chan error, len(list))
		for i, p := range list {
			wg.Add(1)
			sem <- struct{}{}
			go func(seq int, body string) {
				defer wg.Done()
				defer func() { <-sem }()
				if err := r2.PutChapter(ctx, id, seq, body); err != nil {
					errCh <- err
				}
			}(i+1, p.body)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			if err != nil {
				e = err
				break
			}
		}
	}
	const batchSize = 400
	for start := 0; start < len(list) && e == nil; start += batchSize {
		end := min(len(list), start+batchSize)
		placeholders := make([]string, 0, end-start)
		args := make([]any, 0, (end-start)*8)
		for i := start; i < end; i++ {
			p := list[i]
			var num any
			if m := heading.FindStringSubmatch(p.title); m != nil {
				num = m[1] + m[2]
			}
			var b bytes.Buffer
			encoder := json.NewEncoder(&b)
			encoder.SetEscapeHTML(false)
			encoder.Encode([]string{p.title, p.body})
			var dbBody any = p.body
			if r2 != nil {
				dbBody = nil
			}
			placeholders = append(placeholders, "(?,?,?,?,?,'Toàn văn','ok',?,?,?)")
			args = append(args, fmt.Sprintf("s%dc%d", id, i+1), id, i+1, p.title, dbBody, digest(bytes.TrimSpace(b.Bytes())), num, utf8.RuneCountInString(p.body))
		}
		exec("INSERT INTO chapters(id,story_id,seq,title,body,kind,quality,source_hash,source_number,chars) VALUES"+strings.Join(placeholders, ","), args...)
	}
	if origin != nil {
		exec(originSQL, origin.args(id, hash, len(in.Source))...)
	}
	if e != nil {
		return 0, e
	}
	return id, tx.Commit()
}

func deleteBook(ctx context.Context, db *sql.DB, id int) error {
	var seqs []int
	if r2 != nil {
		if rs, err := db.QueryContext(ctx, "SELECT seq FROM chapters WHERE story_id=?", id); err == nil {
			for rs.Next() {
				var s int
				if rs.Scan(&s) == nil {
					seqs = append(seqs, s)
				}
			}
			rs.Close()
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		"UPDATE source_catalog SET story_id=NULL, content_hash=NULL, expected_bytes=NULL, received_bytes=NULL, import_note=NULL WHERE story_id=?",
		"DELETE FROM reading_history WHERE chapter_id IN (SELECT id FROM chapters WHERE story_id=?)",
		"DELETE FROM shelf WHERE story_id=?",
		"DELETE FROM translations WHERE chapter_id IN (SELECT id FROM chapters WHERE story_id=?)",
		"DELETE FROM chapter_audio WHERE chapter_id IN (SELECT id FROM chapters WHERE story_id=?)",
		"DELETE FROM chapters WHERE story_id=?",
		"DELETE FROM stories WHERE id=?",
	}
	for _, q := range stmts {
		if _, err = tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	_, _ = tx.ExecContext(ctx, `DELETE FROM assets WHERE hash NOT IN (
		SELECT cover_hash FROM stories WHERE cover_hash IS NOT NULL
		UNION SELECT asset FROM chapter_audio
		UNION SELECT content_hash FROM source_catalog WHERE content_hash IS NOT NULL
	)`)
	if err := tx.Commit(); err != nil {
		return err
	}
	if r2 != nil && len(seqs) > 0 {
		go func(storyID int64, list []int) {
			bg, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			for _, s := range list {
				_ = r2.DeleteChapter(bg, storyID, s)
			}
		}(int64(id), seqs)
	}
	return nil
}

func deleteUser(ctx context.Context, db *sql.DB, id int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		"DELETE FROM sessions WHERE user_id=?",
		"DELETE FROM shelf WHERE user_id=?",
		"DELETE FROM reading_history WHERE user_id=?",
		"DELETE FROM users WHERE id=?",
	} {
		if _, err = tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
