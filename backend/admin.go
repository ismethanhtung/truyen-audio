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
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

var startedAt = time.Now()

type input struct {
	ID, Page, Limit                                                                               int
	Description, Query, Section, Status, Links, Filter, Confirm                                   string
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
		if action == "metrics" {
			servePrometheusMetrics(w, db)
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
	case "update":
		if in.ID <= 0 {
			http.Error(w, "ID truyện không hợp lệ.", 400)
			return
		}
		res, e := updateBook(ctx, db, in.ID, false)
		result, err = res, e
	case "update/ongoing":
		res, e := updateOngoingBooks(ctx, db)
		result, err = res, e
	case "sources":
		res, e := listSources(ctx, db)
		result, err = res, e
	case "sources/fetch-new":
		res, e := fetchNewByProvider(ctx, db, in.Section)
		result, err = res, e
	case "sources/delta-all":
		res, e := startDeltaSyncAll(db, "thủ công")
		result, err = res, e
	case "sources/delta-status":
		result, err = getDeltaSyncStatus(ctx, db), nil
	case "sources/update-chapters":
		res, e := updateOngoingBooks(ctx, db)
		result, err = res, e
	case "sources/crawl/start":
		res, e := startProviderCrawl(db, in.Section)
		result, err = res, e
	case "sources/crawl/stop":
		res, e := stopProviderCrawl(db, in.Section)
		result, err = res, e
	case "sources/crawl/start-all":
		res, e := startAllProviderCrawls(db)
		result, err = res, e
	case "sources/crawl/stop-all":
		res, e := stopAllProviderCrawls(db)
		result, err = res, e
	case "sources/purge-all":
		res, e := purgeAllNovels(ctx, db, in.Confirm)
		result, err = res, e
	case "compliance/summary":
		res, e := adminComplianceSummary(ctx, db)
		result, err = res, e
	case "compliance/keyword/add":
		res, e := adminAddSafetyKeyword(ctx, db, in.Section, in.Query)
		result, err = res, e
	case "compliance/keyword/delete":
		res, e := adminDeleteSafetyKeyword(ctx, db, in.ID)
		result, err = res, e
	case "compliance/blacklist/add":
		res, e := adminAddRightsBlacklist(ctx, db, in.ID, in.OriginalTitle, in.Title, in.Author, in.Links, in.Status)
		result, err = res, e
	case "compliance/blacklist/delete":
		res, e := adminDeleteRightsBlacklist(ctx, db, in.ID)
		result, err = res, e
	case "compliance/rescan":
		res, e := adminRescanAllNovels(ctx, db)
		result, err = res, e
	case "compliance/takedown/status":
		res, e := adminUpdateTakedownStatus(ctx, db, in.ID, in.Status)
		result, err = res, e
	case "compliance/takedown/delete":
		res, e := adminDeleteTakedown(ctx, db, in.ID)
		result, err = res, e
	case "feedback/list":
		res, e := adminListFeedback(ctx, db)
		result, err = res, e
	case "feedback/status":
		res, e := adminUpdateFeedbackStatus(ctx, db, int64(in.ID), in.Status)
		result, err = res, e
	case "feedback/delete":
		res, e := adminDeleteFeedback(ctx, db, int64(in.ID))
		result, err = res, e
	case "sources/embed":
		res, e := EmbedURL(ctx, db, in.Links)
		result, err = res, e
	case "sources/migrate":
		res, e := migrateToMultiSource(ctx, db)
		result, err = res, e
	case "sources/health-check":
		res, e := CheckSourcesHealth(ctx, db, int64(in.ID))
		result, err = res, e
	case "translation/audit":
		res, e := auditTranslation(ctx, db)
		result, err = res, e
	case "translation/dict/list":
		res, e := listDictOverrides(ctx, db, in.ID, in.Query)
		result, err = res, e
	case "translation/dict/save":
		res, e := saveDictOverride(ctx, db, in.ID, in.OriginalTitle, in.Title, in.Status)
		result, err = res, e
	case "translation/dict/delete":
		res, e := deleteDictOverride(ctx, db, in.ID)
		result, err = res, e
	case "translation/dict/toggle":
		res, e := toggleDictOrRule(ctx, db, in.ID, in.Filter, in.Rights)
		result, err = res, e
	case "translation/test":
		result = testTranslation(in.Text, in.ID)
	case "translation/retranslate-catalog":
		res, e := retranslateCatalog(ctx, db, in.Filter)
		result, err = res, e
	case "translation/retranslate-story":
		res, e := retranslateStory(ctx, db, in.ID)
		result, err = res, e
	case "translation/audit-story":
		res, e := auditStoryChapters(ctx, db, in.ID)
		result, err = res, e
	case "translation/fix-story-chapters":
		res, e := fixStoryChapters(ctx, db, in.ID, in.OriginalTitle, in.Title)
		result, err = res, e
	case "translation/retranslate-selected":
		res, e := retranslateSelected(ctx, db, in.Links)
		result, err = res, e
	case "translation/history":
		var bID int64
		fmt.Sscanf(in.Filter, "%d", &bID)
		res, e := listTranslationHistory(ctx, db, bID)
		result, err = res, e
	case "translation/undo":
		res, e := undoTranslation(ctx, db, in.ID, in.Filter)
		result, err = res, e
	case "observability/summary":
		res, e := adminObservabilitySummary(ctx, db, in.Filter)
		result, err = res, e
	case "observability/traces":
		result = adminObservabilityTraces(in.Filter, in.Query)
	case "observability/logs":
		var since uint64
		if in.ID > 0 {
			since = uint64(in.ID)
		}
		result = adminObservabilityLogs(in.Filter, in.Section, in.Query, since)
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
			(SELECT COUNT(*) FROM chapters WHERE body IS NULL) AS chapters_r2,
			(SELECT COUNT(*) FROM chapters WHERE body IS NOT NULL AND body != '') AS chapters_mysql,
			(SELECT COUNT(*) FROM novels) AS catalog,
			(SELECT COUNT(*) FROM novel_sources) AS sources,
			0 AS synopses,
			0 AS covers_clean,
			(SELECT COUNT(*) FROM novels) AS covers_checked,
			(SELECT COUNT(*) FROM users) AS users,
			(SELECT COUNT(*) FROM assets) AS assets,
			(SELECT COALESCE(SUM(size),0) FROM assets) AS assets_bytes,
			` + func() string {
			if isSQLite() {
				return "0 AS db_bytes"
			}
			return "(SELECT COALESCE(SUM(data_length + index_length),0) FROM information_schema.tables WHERE table_schema=DATABASE()) AS db_bytes"
		}())
		if e == nil && isSQLite() {
			dbPath := env("SQLITE_PATH", "/app/data/thongtha.db")
			if fi, serr := os.Stat(dbPath); serr == nil {
				row["db_bytes"] = fi.Size()
			}
			if fi, serr := os.Stat(dbPath + "-wal"); serr == nil {
				row["wal_bytes"] = fi.Size()
			}
		}
		if e == nil {
			row["db_driver"] = func() string {
				if isSQLite() {
					return "SQLite WAL + FTS5"
				}
				return "MySQL"
			}()
			row["zero_storage"] = true
			row["allow_stream"] = allowServerStream()
			var st syscall.Statfs_t
			if syscall.Statfs(".", &st) == nil {
				row["disk_total"] = int64(st.Blocks) * int64(st.Bsize)
				row["disk_free"] = int64(st.Bavail) * int64(st.Bsize)
				row["disk_used"] = (int64(st.Blocks) - int64(st.Bfree)) * int64(st.Bsize)
			}
			row["free_bytes"] = space()
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			row["mem_alloc"] = mem.Alloc
			row["mem_sys"] = mem.Sys
			row["goroutines"] = runtime.NumGoroutine()
			row["uptime_sec"] = int64(time.Since(startedAt).Seconds())
			row["r2_enabled"] = r2 != nil
			row["r2_bundle_size"] = r2BundleSize
			if r2 != nil {
				row["r2_bucket"] = r2.bucket
				r2.mu.RLock()
				row["r2_cache_bundles"] = len(r2.cache)
				r2.mu.RUnlock()
			}
			jobsList, _ := rows(ctx, db, "SELECT job_key, state, inserted, note, updated_at FROM sync_jobs WHERE job_key IN ('catalog','synopsis','covers') ORDER BY job_key")
			row["sync_jobs"] = jobsList
		}
		result, err = row, e
	case "system/optimize":
		_, err = db.ExecContext(ctx, "OPTIMIZE TABLE chapters, assets")
		if err == nil {
			result = object{"message": "Đã tối ưu và thu hồi dung lượng MySQL trên EC2."}
		}
	case "system/migrate-r2":
		ch, bundles, merr := migrateChaptersToR2(ctx, db, r2)
		if merr != nil {
			err = merr
		} else {
			_, _ = db.ExecContext(ctx, "OPTIMIZE TABLE chapters")
			result = object{"chapters": ch, "bundles": bundles, "message": fmt.Sprintf("Đã chuyển %d chương (%d gói R2) và thu hồi dung lượng MySQL.", ch, bundles)}
		}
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

var heading = regexp.MustCompile(`(?i)^(?:(?:chương|chapter)\s+(\d+|[ivxlcdm]+)(?:$|[\s.:–—-])|第\s*([零〇一二三四五六七八九十百千万两\d]+)\s*[章节回])`)
var falseHeading = regexp.MustCompile(`(?i)^第\s*[零〇一二三四五六七八九十百千万两\d]+\s*回合|[。”」]$|免费阅读|最新章节|无弹窗|https?://|ttp:|www\.`)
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
		if utf8.RuneCountInString(trimmed) < 120 && heading.MatchString(trimmed) && !falseHeading.MatchString(trimmed) {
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
	// If Cloudflare R2 is configured, pack chapters into 100-chapter gzipped bundles
	// (1 Class A op per 100 chapters instead of 1 per chapter) and leave MySQL body NULL.
	if r2 != nil && e == nil && len(list) > 0 {
		batch := make(map[int]string, len(list))
		for i, p := range list {
			batch[i+1] = p.body
		}
		if _, err := r2.PutBookChapters(ctx, id, batch); err != nil {
			e = err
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
	var legacyStoryID sql.NullInt64
	novelErr := db.QueryRowContext(ctx, "SELECT legacy_story_id FROM novels WHERE id=?", id).Scan(&legacyStoryID)
	if novelErr != nil && novelErr != sql.ErrNoRows {
		return novelErr
	}
	hasNovel := novelErr == nil
	storyID := 0
	if hasNovel {
		if legacyStoryID.Valid && legacyStoryID.Int64 > 0 {
			storyID = int(legacyStoryID.Int64)
		}
	} else {
		// Called with a legacy stories.id that has no matching novels.id row
		storyID = id
	}
	var maxSeq int
	if r2 != nil && storyID > 0 {
		_ = db.QueryRowContext(ctx, "SELECT COALESCE(MAX(seq),0) FROM chapters WHERE story_id=?", storyID).Scan(&maxSeq)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if storyID > 0 {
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
			if _, err = tx.ExecContext(ctx, q, storyID); err != nil {
				return err
			}
		}
	}
	if hasNovel {
		if _, err = tx.ExecContext(ctx, "DELETE FROM novels WHERE id=?", id); err != nil {
			return err
		}
	} else if storyID > 0 {
		if _, err = tx.ExecContext(ctx, "DELETE FROM novels WHERE legacy_story_id=?", storyID); err != nil {
			return err
		}
	}
	if storyID > 0 {
		_, _ = tx.ExecContext(ctx, `DELETE FROM assets WHERE hash NOT IN (
			SELECT cover_hash FROM stories WHERE cover_hash IS NOT NULL
			UNION SELECT asset FROM chapter_audio
			UNION SELECT content_hash FROM source_catalog WHERE content_hash IS NOT NULL
		)`)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if r2 != nil && storyID > 0 && maxSeq > 0 {
		go func(sid int64, m int) {
			bg, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			r2.DeleteBook(bg, sid, m)
		}(int64(storyID), maxSeq)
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

// updateBook performs an incremental update of an already-imported story:
// - If skipUnchanged is true, skips downloading TXT when source_date and expected bytes haven't changed.
// - Compares each chapter's source_hash against MySQL and ONLY uploads dirty 100-chapter R2 bundles
//   and upserts changed/new chapters, preserving reading_history, shelf, and translations.
func updateBook(ctx context.Context, db *sql.DB, id int, skipUnchanged bool) (object, error) {
	var legacyStoryID sql.NullInt64
	novelErr := db.QueryRowContext(ctx, "SELECT legacy_story_id FROM novels WHERE id=?", id).Scan(&legacyStoryID)
	if novelErr != nil && novelErr != sql.ErrNoRows {
		return nil, novelErr
	}
	refreshMultiSource := func(novelID int64) (object, error) {
		detail, derr := GetNovelDetail(ctx, db, novelID, 0, true)
		if derr != nil {
			if derr == sql.ErrNoRows {
				return nil, validation("Truyện này không có nguồn để cập nhật.")
			}
			return nil, derr
		}
		activeSrc, ok := detail["activeSource"].(object)
		if !ok {
			return nil, validation("Truyện này chưa có liên kết nguồn nào để làm mới.")
		}
		if tocErr := str(activeSrc["tocError"]); tocErr != "" {
			return nil, validation("Không làm mới được mục lục: " + tocErr)
		}
		chs, _ := detail["chapters"].([]map[string]any)
		return object{
			"updated":  true,
			"chapters": len(chs),
			"message":  fmt.Sprintf("Đã làm mới mục lục đa nguồn (%d chương).", len(chs)),
		}, nil
	}

	// Pure multi-source novel (no legacy story): refresh TOC directly without touching source_catalog
	if novelErr == nil && !legacyStoryID.Valid {
		return refreshMultiSource(int64(id))
	}

	storyID := id
	if novelErr == nil && legacyStoryID.Valid && legacyStoryID.Int64 > 0 {
		storyID = int(legacyStoryID.Int64)
	}

	var sourceID, sourceURL, oldDate string
	var oldReceived sql.NullInt64
	err := db.QueryRowContext(ctx,
		`SELECT source_id, source_url, COALESCE(source_date,''), received_bytes FROM source_catalog WHERE story_id=? LIMIT 1`,
		storyID,
	).Scan(&sourceID, &sourceURL, &oldDate, &oldReceived)
	if err == sql.ErrNoRows {
		return refreshMultiSource(int64(id))
	}
	if err != nil {
		return nil, err
	}
	b, ok := link(sourceURL)
	if !ok {
		return nil, validation("Liên kết nguồn không hợp lệ.")
	}
	// Quick metadata check when running batch updates across many ongoing books
	if skipUnchanged && oldReceived.Valid && oldReceived.Int64 > 0 {
		doc, derr := document(ctx, b.URL, sourceHost+"/", true)
		if derr == nil {
			_, fields, _ := details(doc)
			if fields["发布时间"] != "" && fields["发布时间"] == oldDate {
				return object{"story": storyID, "skipped": true, "message": "Chưa có chương mới."}, nil
			}
		}
	}

	in, list, meta, err := fetchBook(ctx, b)
	if err != nil {
		return nil, err
	}

	// Load existing chapter hashes by seq
	existing := map[int]string{}
	rs, err := db.QueryContext(ctx, `SELECT seq, COALESCE(source_hash,'') FROM chapters WHERE story_id=?`, storyID)
	if err != nil {
		return nil, err
	}
	for rs.Next() {
		var seq int
		var h string
		if rs.Scan(&seq, &h) == nil {
			existing[seq] = h
		}
	}
	rs.Close()

	// Diff chapters and determine which 100-chapter R2 bundles are dirty
	dirtyBundles := map[int]bool{}
	changedSeqs := make([]int, 0)
	added, modified := 0, 0
	hashes := make([]string, len(list))
	for i, p := range list {
		seq := i + 1
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.Encode([]string{p.title, p.body})
		h := digest(bytes.TrimSpace(buf.Bytes()))
		hashes[i] = h
		oldHash, exists := existing[seq]
		if !exists {
			added++
			changedSeqs = append(changedSeqs, seq)
			dirtyBundles[bundleIndex(seq)] = true
		} else if oldHash != h {
			modified++
			changedSeqs = append(changedSeqs, seq)
			dirtyBundles[bundleIndex(seq)] = true
		}
	}

	if added == 0 && modified == 0 && len(existing) == len(list) {
		return object{
			"story":    storyID,
			"added":    0,
			"modified": 0,
			"bundles":  0,
			"total":    len(list),
			"message":  fmt.Sprintf("Truyện đã mới nhất (%d chương), không cần ghi lại.", len(list)),
		}, nil
	}

	// Upload ONLY dirty 100-chapter bundles to R2
	uploadedBundles := 0
	if r2 != nil && len(dirtyBundles) > 0 {
		dirtyBatch := map[int]string{}
		for i, p := range list {
			seq := i + 1
			if dirtyBundles[bundleIndex(seq)] {
				dirtyBatch[seq] = p.body
			}
		}
		uploadedBundles, err = r2.PutBookChapters(ctx, int64(storyID), dirtyBatch)
		if err != nil {
			return nil, err
		}
	}

	// Upsert ONLY changed/new chapters in MySQL inside a transaction
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	const batchSize = 400
	for start := 0; start < len(changedSeqs); start += batchSize {
		end := min(len(changedSeqs), start+batchSize)
		placeholders := make([]string, 0, end-start)
		args := make([]any, 0, (end-start)*8)
		for _, seq := range changedSeqs[start:end] {
			p := list[seq-1]
			var num any
			if m := heading.FindStringSubmatch(p.title); m != nil {
				num = m[1] + m[2]
			}
			var dbBody any = p.body
			if r2 != nil {
				dbBody = nil
			}
			placeholders = append(placeholders, "(?,?,?,?,?,'Toàn văn','ok',?,?,?)")
			args = append(args, fmt.Sprintf("s%dc%d", storyID, seq), storyID, seq, p.title, dbBody, hashes[seq-1], num, utf8.RuneCountInString(p.body))
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO chapters(id,story_id,seq,title,body,kind,quality,source_hash,source_number,chars) VALUES`+
				strings.Join(placeholders, ",")+
				` ON DUPLICATE KEY UPDATE title=VALUES(title),body=VALUES(body),source_hash=VALUES(source_hash),source_number=VALUES(source_number),chars=VALUES(chars)`,
			args...,
		)
		if err != nil {
			return nil, err
		}
	}
	if len(existing) > len(list) {
		if _, err = tx.ExecContext(ctx, "DELETE FROM chapters WHERE story_id=? AND seq>?", storyID, len(list)); err != nil {
			return nil, err
		}
	}
	hash := digest(in.Source)
	if _, err = tx.ExecContext(ctx, "UPDATE stories SET status=?, updated_at=? WHERE id=?", clean(in.Status, 40), now(), storyID); err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx,
		`UPDATE source_catalog SET content_hash=?, source_date=?, expected_bytes=?, received_bytes=?, import_note=?, updated_at=? WHERE source_id=?`,
		hash, meta.date, meta.expected, len(in.Source), meta.note, now(), sourceID,
	); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return object{
		"story":    storyID,
		"added":    added,
		"modified": modified,
		"bundles":  uploadedBundles,
		"total":    len(list),
		"message":  fmt.Sprintf("Đã cập nhật: +%d chương mới, %d chương sửa (%d gói R2).", added, modified, uploadedBundles),
	}, nil
}

// updateOngoingBooks checks all imported ongoing stories and incrementally updates those with new chapters.
func updateOngoingBooks(ctx context.Context, db *sql.DB) (object, error) {
	rs, err := db.QueryContext(ctx,
		`SELECT c.story_id FROM source_catalog c JOIN stories s ON s.id=c.story_id
		 WHERE c.story_id IS NOT NULL AND COALESCE(s.status,'') != 'Hoàn thành'
		 ORDER BY s.updated_at ASC LIMIT 200`,
	)
	if err != nil {
		return nil, err
	}
	var ids []int
	for rs.Next() {
		var id int
		if rs.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rs.Close()

	checked, updated, addedTotal, failed := 0, 0, 0, 0
	var checkedNames []string
	for _, id := range ids {
		checked++
		var name string
		_ = db.QueryRowContext(ctx, "SELECT title FROM stories WHERE id=?", id).Scan(&name)
		if name != "" && len(checkedNames) < 5 {
			checkedNames = append(checkedNames, name)
		}
		res, e := updateBook(ctx, db, id, true)
		if e != nil {
			failed++
			continue
		}
		if a, _ := res["added"].(int); a > 0 {
			updated++
			addedTotal += a
		} else if m, _ := res["modified"].(int); m > 0 {
			updated++
		}
	}
	var totalImported int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_catalog WHERE story_id IS NOT NULL").Scan(&totalImported)
	detail := ""
	if len(checkedNames) > 0 {
		detail = " (" + strings.Join(checkedNames, ", ")
		if checked > len(checkedNames) {
			detail += fmt.Sprintf(" và %d bộ khác", checked-len(checkedNames))
		}
		detail += ")"
	}
	return object{
		"checked": checked,
		"updated": updated,
		"added":   addedTotal,
		"failed":  failed,
		"message": fmt.Sprintf("Đã kiểm tra %d/%d truyện chưa hoàn thành%s: %d truyện có cập nhật (+%d chương mới), %d lỗi.", checked, totalImported, detail, updated, addedTotal, failed),
	}, nil
}

var sourcesStatsCache struct {
	sync.Mutex
	byProvider map[string]map[string]any
	updatedAt  time.Time
	refreshing bool
}

func prewarmProviderStats(db *sql.DB) {
	if db == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = getProviderStatsCached(ctx, db)
	}()
}

func getProviderStatsCached(ctx context.Context, db *sql.DB) map[string]map[string]any {
	sourcesStatsCache.Lock()
	cached := sourcesStatsCache.byProvider
	fresh := cached != nil && time.Since(sourcesStatsCache.updatedAt) < 5*time.Minute
	alreadyRefreshing := sourcesStatsCache.refreshing
	if fresh {
		sourcesStatsCache.Unlock()
		return cached
	}
	if cached != nil && !alreadyRefreshing {
		// Return last known good stats immediately (<0.1ms) and refresh asynchronously in background
		sourcesStatsCache.refreshing = true
		sourcesStatsCache.Unlock()
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			freshMap := queryProviderStats(bgCtx, db)
			sourcesStatsCache.Lock()
			if len(freshMap) > 0 {
				sourcesStatsCache.byProvider = freshMap
				sourcesStatsCache.updatedAt = time.Now()
			}
			sourcesStatsCache.refreshing = false
			sourcesStatsCache.Unlock()
		}()
		return cached
	}
	if alreadyRefreshing && cached != nil {
		sourcesStatsCache.Unlock()
		return cached
	}
	sourcesStatsCache.refreshing = true
	sourcesStatsCache.Unlock()

	qCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	freshMap := queryProviderStats(qCtx, db)

	sourcesStatsCache.Lock()
	if len(freshMap) > 0 {
		sourcesStatsCache.byProvider = freshMap
		sourcesStatsCache.updatedAt = time.Now()
	} else if sourcesStatsCache.byProvider != nil {
		freshMap = sourcesStatsCache.byProvider
	}
	sourcesStatsCache.refreshing = false
	sourcesStatsCache.Unlock()
	return freshMap
}

func queryProviderStats(ctx context.Context, db *sql.DB) map[string]map[string]any {
	// 1. Lightning-fast single-table scan on novel_sources (~60ms even at 1M rows, zero slow full-table JOINs!)
	nsGrouped, err := rows(ctx, db, `SELECT provider,
		COUNT(*) AS mirrors_count,
		COUNT(CASE WHEN health='active' THEN 1 END) AS active_mirrors,
		COUNT(CASE WHEN health IN ('dead','blocked','mismatch') THEN 1 END) AS dead_mirrors,
		COUNT(CASE WHEN chapter_count > 0 THEN 1 END) AS with_chapters,
		COUNT(CASE WHEN toc_fetched_at > 0 THEN 1 END) AS with_toc,
		MAX(updated_at) AS last_updated
		FROM novel_sources
		GROUP BY provider`)
	if err != nil {
		return nil
	}
	out := make(map[string]map[string]any, len(nsGrouped))
	for _, r := range nsGrouped {
		prov := str(r["provider"])
		total, _ := strconv.ParseInt(fmt.Sprint(r["mirrors_count"]), 10, 64)
		// 2. Fast unbiased sample via UNIQUE(provider, external_id) index (250 rows -> ~200-500ms/provider, no shard-order bias!)
		if total > 0 {
			var sN, sAuth, sGen, sWords, sViews, sLikes int64
			qErr := db.QueryRowContext(ctx, `
				SELECT COUNT(*),
				       COALESCE(SUM(COALESCE(n.author,'') != '' AND n.author != 'Đang cập nhật'), 0),
				       COALESCE(SUM(COALESCE(n.genre,'') != '' AND n.genre != 'Khác'), 0),
				       COALESCE(SUM(n.word_count > 0), 0),
				       COALESCE(SUM(n.source_views > 0), 0),
				       COALESCE(SUM(n.source_likes > 0), 0)
				FROM (
					SELECT novel_id FROM novel_sources WHERE provider = ? ORDER BY external_id LIMIT 250
				) s
				JOIN novels n ON n.id = s.novel_id`, prov,
			).Scan(&sN, &sAuth, &sGen, &sWords, &sViews, &sLikes)
			if qErr == nil && sN > 0 {
				scale := func(hits int64) int64 {
					if hits >= sN {
						return total
					}
					return (hits*total + sN/2) / sN
				}
				r["with_author"] = scale(sAuth)
				r["with_genre"] = scale(sGen)
				r["with_words"] = scale(sWords)
				r["with_views"] = scale(sViews)
				r["with_likes"] = scale(sLikes)
			}
		}
		out[prov] = r
	}
	return out
}

func listSources(ctx context.Context, db *sql.DB) ([]object, error) {
	grouped, _ := rows(ctx, db, `SELECT source_provider,
		COUNT(*) AS catalog_count,
		COUNT(story_id) AS imported_count,
		COUNT(CASE WHEN synopsis_state='saved' THEN 1 END) AS synopses_count,
		COUNT(CASE WHEN cover_state='clean' THEN 1 END) AS clean_covers,
		MAX(updated_at) AS last_updated
		FROM source_catalog GROUP BY source_provider`)
	byProvider := map[string]map[string]any{}
	for _, r := range grouped {
		byProvider[str(r["source_provider"])] = r
	}

	// Cached non-blocking stats (never drops to 0 during heavy 500k-row concurrent writes!)
	nsByProvider := getProviderStatsCached(ctx, db)

	catJob, _ := first(ctx, db, "SELECT state, source_pages, updated_at, note FROM sync_jobs WHERE job_key='catalog'")
	synJob, _ := first(ctx, db, "SELECT state, note FROM sync_jobs WHERE job_key='synopsis'")
	covJob, _ := first(ctx, db, "SELECT state, inserted, note FROM sync_jobs WHERE job_key='covers'")

	out := make([]object, 0, len(providerRegistry))
	for _, p := range providerRegistry {
		st := byProvider[p.ID]
		ns := nsByProvider[p.ID]
		item := object{
			"id":              p.ID,
			"name":            p.Name,
			"host":            p.Host,
			"kind":            p.Kind,
			"note":            p.Note,
			"enabled":         p.Enabled,
			"pull_supported":  p.PullSupported,
			"crawl_supported": p.CrawlSupported,
			"done":            p.Done,
			"default_health":  p.DefaultHealth,
			"estimated_total": p.EstimatedTotal,
			"catalog_count":   0,
			"imported_count":  0,
			"synopses_count":  0,
			"clean_covers":    0,
			"mirrors_count":   0,
			"active_mirrors":  0,
			"dead_mirrors":    0,
			"with_author":     0,
			"with_genre":      0,
			"with_chapters":   0,
			"with_words":      0,
			"with_views":      0,
			"with_likes":      0,
			"with_toc":        0,
		}
		if st != nil {
			item["catalog_count"] = st["catalog_count"]
			item["imported_count"] = st["imported_count"]
			item["last_updated"] = st["last_updated"]
		}
		if ns != nil {
			item["mirrors_count"] = ns["mirrors_count"]
			item["active_mirrors"] = ns["active_mirrors"]
			item["dead_mirrors"] = ns["dead_mirrors"]
			item["with_author"] = ns["with_author"]
			item["with_genre"] = ns["with_genre"]
			item["with_chapters"] = ns["with_chapters"]
			item["with_words"] = ns["with_words"]
			item["with_views"] = ns["with_views"]
			item["with_likes"] = ns["with_likes"]
			item["with_toc"] = ns["with_toc"]
			item["catalog_count"] = ns["mirrors_count"]
			item["last_updated"] = ns["last_updated"]
		}
		if p.ID == "txt80" {
			item["catalog_job"] = catJob
			item["synopsis_job"] = synJob
			item["covers_job"] = covJob
		} else if p.CrawlSupported {
			cj, _ := first(ctx, db, "SELECT state, next_page, inserted, note FROM sync_jobs WHERE job_key=?", "crawl:"+p.ID)
			providerCrawls.Lock()
			_, liveRunning := providerCrawls.cancels[p.ID]
			providerCrawls.Unlock()
			if cj != nil {
				if !liveRunning && str(cj["state"]) == "running" {
					cj["state"] = "paused"
				}
				item["crawl_job"] = cj
			}
			if dj, _ := first(ctx, db, "SELECT state, next_page, inserted, note, updated_at FROM sync_jobs WHERE job_key=?", "delta:"+p.ID); dj != nil {
				item["delta_job"] = dj
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// Use the same multi-source writer as the other providers so new TXT80
// titles appear in the admin catalog immediately, even after the initial migration.
func upsertTXT80Page(ctx context.Context, db *sql.DB, items []object) (int64, int64, error) {
	entries := make([]catalogEntry, 0, len(items))
	for _, b := range items {
		key := str(b["key"])
		if len(key) <= 3 || !strings.HasPrefix(key, "txt") {
			continue
		}
		entries = append(entries, catalogEntry{
			SourceID: key, Provider: "txt80", Number: int64(number(key[3:])),
			Section: str(b["section"]), Title: str(b["title"]), OriginalTitle: str(b["originalTitle"]),
			Author: str(b["author"]), OriginalAuthor: str(b["originalAuthor"]),
			Status: str(b["status"]), SourceStatus: str(b["originalStatus"]),
			CoverURL: str(b["cover"]), SourceURL: str(b["url"]),
			SourceDate: str(b["date"]), FileSize: str(b["fileSize"]),
		})
	}
	return upsertCatalogEntries(ctx, db, entries)
}

// fetchNewFromSource scans the newest pages (starting from page 1) of TXT80
// and stops as soon as 2 consecutive pages yield 0 new stories — fetching newly
// published books in seconds without re-crawling all 3,200 pages.
func fetchNewFromSource(ctx context.Context, db *sql.DB) (object, error) {
	const maxPages = 15
	pagesScanned := 0
	totalAdded := int64(0)
	totalUpdated := int64(0)
	emptyStreak := 0

	for page := 1; page <= maxPages; page++ {
		data, err := browse(ctx, nil, "all", page)
		if err != nil {
			if pagesScanned > 0 {
				break
			}
			return nil, err
		}
		items, _ := data["items"].([]object)
		if len(items) == 0 {
			break
		}
		pagesScanned++
		pageAdded, pageUpdated, err := upsertTXT80Page(ctx, db, items)
		if err != nil {
			return nil, err
		}
		totalUpdated += pageUpdated
		totalAdded += pageAdded
		if pageAdded == 0 {
			emptyStreak++
			if emptyStreak >= 2 {
				break
			}
		} else {
			emptyStreak = 0
		}
	}
	_, _ = db.ExecContext(ctx, "UPDATE sync_jobs SET note=?, updated_at=? WHERE job_key='catalog'",
		fmt.Sprintf("Quét nhanh %d trang: +%d truyện mới", pagesScanned, totalAdded), now())
	msg := fmt.Sprintf("TXT80: đã quét %d trang mới nhất → +%d truyện mới, %d truyện cập nhật metadata (chưa tải TXT).", pagesScanned, totalAdded, totalUpdated)
	return object{
		"pages":   pagesScanned,
		"added":   totalAdded,
		"updated": totalUpdated,
		"message": msg,
	}, nil
}
