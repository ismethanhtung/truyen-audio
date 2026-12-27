package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

type crawlKey struct{}
type shardCursor struct {
	Page            int
	Done            map[int]bool
	First, Previous string
	Empty           int
}
type crawlProgress struct {
	MapsDone   map[string]bool
	Indexed    bool
	AfterID    int64
	Revisiting bool
	LastRetry  int
	Pending    map[int]shardCursor
	Cursor     string

	Concurrency        int
	Job                string
	Shard, Page, Pages int
	Written            int64
	Done               map[int]bool
	First, Previous    string
	Empty              int
	Limited            bool
	Failure            string
}

func loadProgress(ctx context.Context, db *sql.DB, job string) (*crawlProgress, error) {
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
	}
	p := &crawlProgress{Job: job, Page: 1, Done: map[int]bool{}}
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS crawl_progress(job VARCHAR(128) PRIMARY KEY, payload TEXT NOT NULL)")
	if err != nil {
		return nil, err
	}
	if _, err = db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS crawl_seen(job VARCHAR(128), external_id VARCHAR(64), accepted INTEGER NOT NULL, PRIMARY KEY(job,external_id))"); err != nil {
		return nil, err
	}
	var raw string
	err = db.QueryRowContext(ctx, "SELECT payload FROM crawl_progress WHERE job=?", job).Scan(&raw)
	if err == sql.ErrNoRows {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal([]byte(raw), p)
	p.Failure = ""
	return p, err
}

func (p *crawlProgress) save(ctx context.Context, db *sql.DB) error {
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	q := "INSERT INTO crawl_progress(job,payload) VALUES(?,?) ON CONFLICT(job) DO UPDATE SET payload=excluded.payload"
	if !isSQLite() {
		q = "INSERT INTO crawl_progress(job,payload) VALUES(?,?) ON DUPLICATE KEY UPDATE payload=VALUES(payload)"
	}
	_, err = db.ExecContext(ctx, q, p.Job, string(raw))
	return err
}

func resumeCrawls(db *sql.DB) {
	rows, err := db.Query("SELECT job_key FROM sync_jobs WHERE state='running' AND job_key LIKE 'crawl:%'")
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var key string
		if rows.Scan(&key) == nil {
			ids = append(ids, key[len("crawl:"):])
		}
	}
	rows.Close()
	for _, id := range ids {
		_, _ = startProviderCrawl(db, id)
	}
}

func runRecoverable(ctx context.Context, db *sql.DB, id, key string) {
	for attempt := 0; ctx.Err() == nil; attempt++ {
		p, err := loadProgress(ctx, db, key)
		prevPages := 0
		if err == nil {
			prevPages = p.Pages
			runFullProviderCrawl(context.WithValue(ctx, crawlKey{}, p), db, id, key)
			if ctx.Err() != nil {
				return
			}
			if p.Failure == "" {
				return
			}
			err = fmt.Errorf("%s", p.Failure)
		}
		var delay time.Duration
		if p != nil && p.Pages > prevPages {
			// Made real progress (e.g. finished a postponed shard and moving to the next pending shard)
			attempt = 0
			delay = 3 * time.Second
		} else {
			delay = time.Second << min(8, attempt+4)
		}
		if isSQLite() {
			sqliteWriteMu.Lock()
		}
		_, _ = db.ExecContext(ctx, "UPDATE sync_jobs SET note=?,updated_at=? WHERE job_key=? AND state='running'", cut(fmt.Sprintf("%v · thử lại %s UTC", err, time.Now().UTC().Add(delay).Format("15:04:05")), 290), now(), key)
		if isSQLite() {
			sqliteWriteMu.Unlock()
		}
		if wait(ctx, delay) != nil {
			return
		}
	}
}

// Record only public IDs and the result of the safety gates. A page may
// advance only after every accepted external ID is present in novel_sources.
func auditWave(ctx context.Context, db *sql.DB, p *crawlProgress, entries, safe []catalogEntry) error {
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
	}
	if len(entries) == 0 {
		return nil
	}
	provider := entries[0].Provider
	ids := map[string]bool{}
	for _, e := range entries {
		if e.Provider != provider || e.SourceID == "" || e.OriginalTitle == "" {
			return fmt.Errorf("metadata thiếu ID hoặc tên")
		}
		ids[catalogExternalID(e)] = false
	}
	for _, e := range safe {
		ids[catalogExternalID(e)] = true
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var keys []string
	for id := range ids {
		keys = append(keys, id)
	}
	for len(keys) > 0 {
		n := min(200, len(keys))
		var values []string
		var args []any
		for _, id := range keys[:n] {
			values = append(values, "(?,?,?)")
			args = append(args, p.Job, id, ids[id])
		}
		q := "INSERT INTO crawl_seen(job,external_id,accepted) VALUES " + strings.Join(values, ",")
		if isSQLite() {
			q += " ON CONFLICT(job,external_id) DO UPDATE SET accepted=max(accepted,excluded.accepted)"
		} else {
			q += " ON DUPLICATE KEY UPDATE accepted=GREATEST(accepted,VALUES(accepted))"
		}
		if _, err = tx.ExecContext(ctx, q, args...); err != nil {
			return err
		}
		args = []any{provider}
		for _, id := range keys[:n] {
			if ids[id] {
				args = append(args, id)
			}
		}
		if len(args) > 1 {
			var count int
			query := "SELECT COUNT(*) FROM novel_sources WHERE provider=? AND external_id IN (" + strings.Repeat("?,", len(args)-2) + "?)"
			if err = tx.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
				return err
			}
			if count != len(args)-1 {
				return fmt.Errorf("thiếu %d ID sau ghi DB", len(args)-1-count)
			}
		}
		keys = keys[n:]
	}
	return tx.Commit()
}

// When one category stays unavailable, keep its exact gap while the other
// categories progress. Retry deferred categories in their original order.
func (p *crawlProgress) postpone(shard int) {
	if p.Pending == nil {
		p.Pending = map[int]shardCursor{}
	}
	p.Pending[shard] = shardCursor{p.Page, p.Done, p.First, p.Previous, p.Empty}
	p.Shard = shard + 1
	p.Page, p.Done, p.First, p.Previous, p.Empty = 1, map[int]bool{}, "", "", 0
}

func (p *crawlProgress) revisit() {
	if len(p.Pending) == 0 {
		return
	}
	idx := math.MaxInt
	first := math.MaxInt
	for i := range p.Pending {
		first = min(first, i)
		if i > p.LastRetry {
			idx = min(idx, i)
		}
	}
	if idx == math.MaxInt {
		idx = first
	}
	p.LastRetry = idx
	cur := p.Pending[idx]
	delete(p.Pending, idx)
	p.Revisiting = true
	p.Shard = idx
	p.Page, p.Done, p.First, p.Previous, p.Empty = cur.Page, cur.Done, cur.First, cur.Previous, cur.Empty
	p.Failure = fmt.Sprintf("Còn %d chuyên mục chờ tải lại · trang %d", len(p.Pending)+1, p.Page)
}
