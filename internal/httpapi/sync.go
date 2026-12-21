package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"golang.org/x/text/unicode/norm"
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
	lock := map[string]string{"catalog": "metadata", "legacy": "legacy", "synopsis": "synopses"}[mode]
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
	table, where := "studio_source_sync", "id=1"
	if legacy {
		table = "studio_legacy_catalog_sync"
		where = "section='" + genre + "'"
		_, err = db.ExecContext(ctx, "INSERT IGNORE INTO studio_legacy_catalog_sync(section) VALUES(?)", genre)
	} else {
		_, err = db.ExecContext(ctx, "INSERT IGNORE INTO studio_source_sync(id) VALUES(1)")
	}
	if err != nil {
		return err
	}
	var page sql.NullInt64
	var last int
	var state string
	err = db.QueryRowContext(ctx, "SELECT next_page,source_pages,state FROM "+table+" WHERE "+where).Scan(&page, &last, &state)
	if err != nil || state == "finished" {
		return err
	}
	mark := func(state, note string) error {
		_, e := db.Exec("UPDATE "+table+" SET state=?,note=?,updated_at=? WHERE "+where, state, note, now())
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
			query := "INSERT IGNORE INTO studio_source_catalog(source_id,source_number,section,title,original_title,author,original_author,status,source_status,cover_url,source_url,source_date,file_size,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)"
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
			_, err = tx.ExecContext(ctx, "UPDATE studio_legacy_catalog_sync SET source_pages=?,next_page=?,inserted=inserted+?,updated_at=? WHERE section=?", last, current, added, now(), genre)
		} else {
			current++
			_, err = tx.ExecContext(ctx, "UPDATE studio_source_sync SET next_page=?,source_pages=?,source_total=?,updated_at=? WHERE id=1", current, last, data["total"], now())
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
	_, err = db.ExecContext(ctx, "INSERT IGNORE INTO studio_synopsis_sync(id,state,updated_at) VALUES(1,'ready',0)")
	if err != nil {
		return err
	}
	mark := func(state, note string) error {
		_, e := db.Exec("UPDATE studio_synopsis_sync SET state=?,note=?,updated_at=? WHERE id=1", state, note, now())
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
		if err = db.QueryRowContext(ctx, "SELECT state FROM studio_source_sync WHERE id=1").Scan(&ready); err != nil {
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
		pending, e := rows(ctx, db, `SELECT c.source_id,c.source_url,c.original_title,c.original_author FROM studio_source_catalog c LEFT JOIN studio_source_synopses d USING(source_id) WHERE d.source_id IS NULL ORDER BY c.source_number DESC,c.source_id DESC LIMIT 60`)
		if e != nil {
			return e
		}
		if len(pending) == 0 {
			var n int
			if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM studio_legacy_catalog_sync WHERE section<>'priority' AND state IN ('ready','running')").Scan(&n); err != nil {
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
			if _, err = db.ExecContext(ctx, "INSERT INTO studio_source_synopses(source_id,description,state,checked_at) VALUES(?,?,?,?)", b.Key, desc, state, now()); err != nil {
				return err
			}
		}
	}
}
