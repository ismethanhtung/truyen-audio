package httpapi

import (
	"bytes"
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type input struct {
	ID, Page, Limit                                                                               int
	Password, Description, Query, Section, Status, Links, Filter                                  string
	Rights, Priority, WithoutContent                                                              bool
	Title, Author, Text, Encoding, Filename, OriginalTitle, OriginalAuthor, Genre, Language, Tags string
	Source, Cover                                                                                 []byte
}

var sessions = map[string]time.Time{}
var sessionLock sync.Mutex
var uploads = make(chan struct{}, 1)
var adminCover = regexp.MustCompile(`^/thanhtung/cover/(\d+)$`)

func (s Server) admin(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	action := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/thanhtung"), "/")
	var key string
	if c, e := r.Cookie("story_admin"); e == nil {
		key = c.Value
	}
	sessionLock.Lock()
	for k, t := range sessions {
		if time.Now().After(t) {
			delete(sessions, k)
		}
	}
	_, logged := sessions[key]
	sessionLock.Unlock()
	ctx := r.Context()
	db := s.DB
	if r.Method == "GET" || r.Method == "HEAD" {
		if action == "" {
			file := "login"
			if logged {
				file = "studio"
			}
			http.ServeFile(w, r, ".generated/"+file+".html")
			return
		}
		if logged && action == "session" {
			w.WriteHeader(200)
			return
		}
		if m := adminCover.FindStringSubmatch(r.URL.Path); logged && m != nil {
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
	if origin := r.Header.Get("Origin"); (origin != "" && origin != "https://"+r.Host && origin != "http://"+r.Host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		w.WriteHeader(403)
		return
	}
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		w.WriteHeader(415)
		return
	}
	if action != "login" && !logged {
		http.Error(w, "Phiên đăng nhập đã hết.", 401)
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
	case "login":
		if !allowed(r, "admin", 10, 10*time.Minute) {
			http.Error(w, "Thử lại sau 10 phút.", 429)
			return
		}
		password := os.Getenv("ADMIN_PASSWORD")
		if password == "" || subtle.ConstantTimeCompare([]byte(digest([]byte(password))), []byte(digest([]byte(in.Password)))) != 1 {
			http.Error(w, "Sai mật khẩu.", 401)
			return
		}
		key = secret(32)
		sessionLock.Lock()
		sessions[key] = time.Now().Add(8 * time.Hour)
		sessionLock.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "story_admin", Value: key, Path: "/thanhtung", HttpOnly: true, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: 28800})
		fmt.Fprint(w, "OK")
		return
	case "logout":
		sessionLock.Lock()
		delete(sessions, key)
		sessionLock.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "story_admin", Path: "/thanhtung", MaxAge: -1, HttpOnly: true})
		fmt.Fprint(w, "OK")
		return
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
		res, e := db.ExecContext(ctx, "UPDATE book_metadata SET description=?,updated_at=? WHERE story=?", clean(in.Description, 15000), now(), in.ID)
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
		} else if title != "Mở đầu" {
			return validation("Chương thiếu nội dung: " + title)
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
	hash := asset(in.Source)
	var img any
	if len(in.Cover) > 0 {
		img = asset(in.Cover)
	}
	t := now()
	exec("INSERT INTO imports(story,filename,encoding,source_hash,imported_at,total) VALUES(?,?,?,?,?,?)", id, clean(in.Filename, 512), in.Encoding, hash, t, len(list))
	exec("INSERT INTO story_imports(story,cover_hash) VALUES(?,?)", id, img)
	exec("INSERT INTO book_metadata VALUES(?,?,?,?,?,?,?,?,?,?)", id, clean(in.OriginalTitle, 300), clean(in.OriginalAuthor, 200), clean(in.Genre, 100), clean(in.Description, 15000), clean(in.Language, 24), clean(in.Status, 40), clean(in.Tags, 500), t, t)
	for i, p := range list {
		if e != nil {
			break
		}
		var num any
		if m := heading.FindStringSubmatch(p.title); m != nil {
			num = m[1] + m[2]
		}
		var b bytes.Buffer
		encoder := json.NewEncoder(&b)
		encoder.SetEscapeHTML(false)
		encoder.Encode([]string{p.title, p.body})
		exec("INSERT INTO pages(id,story,seq,title,body,kind,quality,source_hash,source_number,chars) VALUES(?,?,?,?,?,'Toàn văn','ok',?,?,?)", fmt.Sprintf("s%dc%d", id, i+1), id, i+1, p.title, p.body, digest(bytes.TrimSpace(b.Bytes())), num, utf8.RuneCountInString(p.body))
	}
	if origin != nil {
		exec(originSQL, origin.args(id, hash, len(in.Source))...)
	}
	if e != nil {
		return 0, e
	}
	return id, tx.Commit()
}
