package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
	_ "modernc.org/sqlite"
)

var (
	usingSQLite           atomic.Bool
	sqliteWriteMu         sync.Mutex
	searchBackfillRunning atomic.Bool
)

func isSQLite() bool {
	return usingSQLite.Load()
}

// normalizeVI converts Vietnamese/Chinese text to lowercase ASCII-folded searchable form:
// "Kiếm Lai" -> "kiem lai", "Đấu Phá Thương Khung" -> "dau pha thuong khung", "剑来" -> "剑来".
func normalizeVI(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = strings.NewReplacer("đ", "d", "Đ", "d").Replace(s)
	decomposed := norm.NFD.String(s)
	var b strings.Builder
	b.Grow(len(decomposed))
	prevSpace := false
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if unicode.IsSpace(r) {
			if !prevSpace && b.Len() > 0 {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteRune(unicode.ToLower(r))
		prevSpace = false
	}
	return strings.TrimSpace(b.String())
}

// buildFTS5Query converts user input like "kiem lai", "Quỉ Bí Chi Chủ", or "劍來"
// into an FTS5 MATCH expression with Traditional->Simplified folding and
// Vietnamese y<->i syllable equivalence, ONLY adding prefix '*' to tokens >= 3 runes
// (never to 1-2 char syllables like "de", "ba", "ta", which are complete words in Vietnamese
// and would otherwise match 350,000+ unrelated prefix words like "bắt", "bảo", "bách"!).
func buildFTS5Query(raw string) string {
	tokens := cleanSearchTokens(raw)
	if len(tokens) == 0 {
		return ""
	}
	parts := make([]string, 0, len(tokens))
	for i, tok := range tokens {
		// Only allow prefix '*' on the final token when >= 3 runes (live typing), never on short <=2-char syllables!
		allowPrefix := i == len(tokens)-1 && len([]rune(tok)) >= 3
		if allowPrefix {
			parts = append(parts, formatFTSTokenWithYI(tok))
		} else {
			parts = append(parts, formatFTSTokenExactWithYI(tok))
		}
	}
	return strings.Join(parts, " AND ")
}

func buildFTS5ExactQuery(raw string) string {
	tokens := cleanSearchTokens(raw)
	if len(tokens) == 0 {
		return ""
	}
	parts := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		parts = append(parts, formatFTSTokenExactWithYI(tok))
	}
	return strings.Join(parts, " AND ")
}

// openSQLiteDB opens a WAL + FTS5 SQLite database optimized for high-concurrency reads
// and batched writes on constrained RAM (e.g. EC2 t4g.small 2GB).
func openSQLiteDB(dbPath string) (*sql.DB, error) {
	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir sqlite dir: %w", err)
		}
		if os.Getenv("SQLITE_TMPDIR") == "" {
			_ = os.Setenv("SQLITE_TMPDIR", dir)
		}
		if os.Getenv("TMPDIR") == "" {
			_ = os.Setenv("TMPDIR", dir)
		}
	}
	sep := "?"
	if strings.Contains(dbPath, "?") {
		sep = "&"
	}
	isMem := dbPath == ":memory:" || strings.Contains(dbPath, "mode=memory")
	cacheKB := "-65536"        // 64 MB B-Tree page cache on production disk DB
	mmapBytes := "1073741824" // 1 GB shared OS page-cache mmap (zero extra private RSS; keeps FTS5 index mapped without pread overhead)
	if isMem {
		cacheKB = "-8192"
		mmapBytes = "0"
	}
	dsn := dbPath + sep + strings.Join([]string{
		"_pragma=journal_mode(WAL)",
		"_pragma=synchronous(NORMAL)",
		"_pragma=busy_timeout(15000)",
		"_pragma=wal_autocheckpoint(4000)",
		"_pragma=cache_size(" + cacheKB + ")",
		"_pragma=temp_store(MEMORY)",
		"_pragma=mmap_size(" + mmapBytes + ")",
		"_pragma=foreign_keys(ON)",
	}, "&")

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if isMem {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(16)
		db.SetMaxIdleConns(8)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if err := ensureSQLiteSchema(context.Background(), db); err != nil {
		db.Close()
		return nil, err
	}
	usingSQLite.Store(true)
	return db, nil
}

func ensureSQLiteSchema(ctx context.Context, db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS novels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			original_title TEXT NOT NULL UNIQUE,
			original_author TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL,
			author TEXT NOT NULL DEFAULT '',
			title_norm TEXT NOT NULL DEFAULT '',
			hanviet_norm TEXT NOT NULL DEFAULT '',
			author_norm TEXT NOT NULL DEFAULT '',
			search_extra TEXT NOT NULL DEFAULT '',
			genre TEXT NOT NULL DEFAULT 'Khác',
			status TEXT NOT NULL DEFAULT 'Đang ra',
			original_description TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			cover_source TEXT NOT NULL DEFAULT '',
			best_chapter_count INTEGER NOT NULL DEFAULT 0,
			word_count INTEGER NOT NULL DEFAULT 0,
			source_views INTEGER NOT NULL DEFAULT 0,
			source_likes INTEGER NOT NULL DEFAULT 0,
			source_popularity INTEGER NOT NULL DEFAULT 0,
			rating REAL NOT NULL DEFAULT 0.0,
			hot_score INTEGER NOT NULL DEFAULT 0,
			quality_score INTEGER NOT NULL DEFAULT 0,
			trend_score INTEGER NOT NULL DEFAULT 0,
			classic_score INTEGER NOT NULL DEFAULT 0,
			rank_boost INTEGER NOT NULL DEFAULT 0,
			rank_badges TEXT NOT NULL DEFAULT '',
			last_chapter_at INTEGER NOT NULL DEFAULT 0,
			chapter_velocity INTEGER NOT NULL DEFAULT 0,
			source_count INTEGER NOT NULL DEFAULT 0,
			read_count INTEGER NOT NULL DEFAULT 0,
			audio_count INTEGER NOT NULL DEFAULT 0,
			legacy_story_id INTEGER NULL UNIQUE,
			created_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_hot ON novels(hot_score DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_genre_hot ON novels(genre, hot_score DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_status_hot ON novels(status, hot_score DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_views ON novels(source_views DESC, hot_score DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_chapters ON novels(best_chapter_count DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_updated ON novels(updated_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_novel_title_norm ON novels(title_norm)`,

		`CREATE TABLE IF NOT EXISTS novel_sources (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			novel_id INTEGER NOT NULL,
			provider TEXT NOT NULL,
			external_id TEXT NOT NULL,
			source_url TEXT NOT NULL,
			cover_url TEXT NOT NULL DEFAULT '',
			chapter_count INTEGER NOT NULL DEFAULT 0,
			latest_chapter_title TEXT NOT NULL DEFAULT '',
			health TEXT NOT NULL DEFAULT 'active',
			health_note TEXT NOT NULL DEFAULT '',
			legacy_story_id INTEGER NULL,
			toc_fetched_at INTEGER NOT NULL DEFAULT 0,
			last_checked_at INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0,
			UNIQUE(provider, external_id),
			FOREIGN KEY (novel_id) REFERENCES novels(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ns_novel_order ON novel_sources(novel_id, health, chapter_count DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_ns_provider ON novel_sources(provider, updated_at DESC)`,

		`CREATE TABLE IF NOT EXISTS source_chapters (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source_id INTEGER NOT NULL,
			seq INTEGER NOT NULL,
			external_chapter_id TEXT NOT NULL,
			original_title TEXT NOT NULL,
			r2_cached INTEGER NOT NULL DEFAULT 0,
			chars INTEGER NOT NULL DEFAULT 0,
			UNIQUE(source_id, seq),
			FOREIGN KEY (source_id) REFERENCES novel_sources(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sc_ext ON source_chapters(source_id, external_chapter_id)`,

		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			hash TEXT,
			google TEXT UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			expires INTEGER NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS shelf (
			user_id INTEGER NOT NULL,
			story_id INTEGER NOT NULL,
			saved INTEGER NOT NULL DEFAULT 0,
			chapter_id TEXT,
			seconds REAL NOT NULL DEFAULT 0,
			paragraph INTEGER NOT NULL DEFAULT 0,
			updated INTEGER,
			PRIMARY KEY (user_id, story_id)
		)`,
		`CREATE TABLE IF NOT EXISTS reading_history (
			user_id INTEGER NOT NULL,
			chapter_id TEXT NOT NULL,
			updated INTEGER NOT NULL,
			paragraph INTEGER NOT NULL DEFAULT 0,
			seconds REAL NOT NULL DEFAULT 0,
			PRIMARY KEY (user_id, chapter_id)
		)`,
		`CREATE TABLE IF NOT EXISTS dict_overrides (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			story_id INTEGER NOT NULL DEFAULT 0,
			chinese TEXT NOT NULL,
			vietnamese TEXT NOT NULL,
			note TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			updated_at INTEGER NOT NULL DEFAULT 0,
			UNIQUE(story_id, chinese)
		)`,
		`CREATE TABLE IF NOT EXISTS rights_blacklist (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			novel_id INTEGER NULL,
			original_title TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL DEFAULT '',
			rights_holder TEXT NOT NULL DEFAULT '',
			reason TEXT NOT NULL DEFAULT 'copyright_claim',
			official_url TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'quarantined',
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS takedown_requests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			novel_id INTEGER NULL,
			target_url TEXT NOT NULL DEFAULT '',
			claimant_name TEXT NOT NULL DEFAULT '',
			claimant_email TEXT NOT NULL DEFAULT '',
			organization TEXT NOT NULL DEFAULT '',
			proof_note TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'quarantined',
			created_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS compliance_metrics (
			metric_key TEXT PRIMARY KEY,
			metric_value INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS safety_keywords (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			category TEXT NOT NULL,
			keyword TEXT NOT NULL,
			created_at INTEGER NOT NULL DEFAULT 0,
			UNIQUE(category, keyword)
		)`,
		`CREATE TABLE IF NOT EXISTS blocked_catalog_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider TEXT NOT NULL DEFAULT '',
			original_title TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			author TEXT NOT NULL DEFAULT '',
			reason TEXT NOT NULL,
			matched_rule TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL DEFAULT 0,
			UNIQUE(original_title, reason)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_bcl_reason_time ON blocked_catalog_log(reason, created_at DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_bcl_time ON blocked_catalog_log(created_at DESC, id DESC)`,
		`CREATE TABLE IF NOT EXISTS sync_jobs (
			job_key TEXT PRIMARY KEY,
			state TEXT NOT NULL DEFAULT 'idle',
			next_page INTEGER NOT NULL DEFAULT 0,
			source_pages INTEGER NOT NULL DEFAULT 0,
			inserted INTEGER NOT NULL DEFAULT 0,
			note TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS external_ranks (
			platform TEXT NOT NULL,
			board TEXT NOT NULL,
			rank_pos INTEGER NOT NULL,
			original_title TEXT NOT NULL,
			original_author TEXT NOT NULL DEFAULT '',
			novel_id INTEGER NULL,
			updated_at INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (platform, board, rank_pos)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ext_rank_novel ON external_ranks(novel_id)`,
		// Lightweight empty stub tables for legacy query compatibility (Zero-Storage)
		`CREATE TABLE IF NOT EXISTS stories (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT, author TEXT, original_title TEXT, original_author TEXT, genre TEXT, description TEXT, language TEXT, status TEXT, tags TEXT, cover BLOB, cover_hash TEXT, read_count INTEGER NOT NULL DEFAULT 0, listens INTEGER NOT NULL DEFAULT 0, created_at INTEGER, updated_at INTEGER)`,
		`CREATE TABLE IF NOT EXISTS chapters (id TEXT PRIMARY KEY, story_id INTEGER NOT NULL, seq INTEGER NOT NULL, title TEXT, body TEXT, source TEXT, kind TEXT, published INTEGER NOT NULL DEFAULT 1, quality TEXT NOT NULL DEFAULT 'ok', source_hash TEXT, source_number TEXT, chars INTEGER, active_audio INTEGER)`,
		`CREATE TABLE IF NOT EXISTS source_catalog (source_id TEXT PRIMARY KEY, source_provider TEXT NOT NULL DEFAULT '', source_number INTEGER NOT NULL DEFAULT 0, section TEXT NOT NULL DEFAULT '', title TEXT NOT NULL DEFAULT '', original_title TEXT NOT NULL DEFAULT '', author TEXT NOT NULL DEFAULT '', original_author TEXT NOT NULL DEFAULT '', status TEXT NOT NULL DEFAULT '', source_status TEXT NOT NULL DEFAULT '', cover_url TEXT NOT NULL DEFAULT '', cover_state TEXT NOT NULL DEFAULT '', synopsis_state TEXT NOT NULL DEFAULT '', story_id INTEGER NULL, file_size TEXT NOT NULL DEFAULT '', source_url TEXT NOT NULL DEFAULT '', updated_at INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE IF NOT EXISTS assets (hash TEXT PRIMARY KEY, size INTEGER NOT NULL, packed BLOB)`,
		`CREATE TABLE IF NOT EXISTS import_runs (run_id INTEGER PRIMARY KEY, snapshot TEXT)`,
		`CREATE TABLE IF NOT EXISTS import_items (run_id INTEGER NOT NULL, source_id TEXT NOT NULL, url TEXT, title TEXT, story_id INTEGER, outcome TEXT, chapters INTEGER, received INTEGER, note TEXT, updated INTEGER, PRIMARY KEY (run_id, source_id))`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("sqlite schema: %w (sql: %.80s)", err, s)
		}
	}
	// Idempotent column migrations for existing SQLite databases
	for _, colDDL := range []struct {
		col string
		ddl string
	}{
		{"source_popularity", "ALTER TABLE novels ADD COLUMN source_popularity INTEGER NOT NULL DEFAULT 0"},
		{"hanviet_norm", "ALTER TABLE novels ADD COLUMN hanviet_norm TEXT NOT NULL DEFAULT ''"},
		{"search_extra", "ALTER TABLE novels ADD COLUMN search_extra TEXT NOT NULL DEFAULT ''"},
		{"quality_score", "ALTER TABLE novels ADD COLUMN quality_score INTEGER NOT NULL DEFAULT 0"},
		{"trend_score", "ALTER TABLE novels ADD COLUMN trend_score INTEGER NOT NULL DEFAULT 0"},
		{"classic_score", "ALTER TABLE novels ADD COLUMN classic_score INTEGER NOT NULL DEFAULT 0"},
		{"rank_boost", "ALTER TABLE novels ADD COLUMN rank_boost INTEGER NOT NULL DEFAULT 0"},
		{"rank_badges", "ALTER TABLE novels ADD COLUMN rank_badges TEXT NOT NULL DEFAULT ''"},
		{"last_chapter_at", "ALTER TABLE novels ADD COLUMN last_chapter_at INTEGER NOT NULL DEFAULT 0"},
		{"chapter_velocity", "ALTER TABLE novels ADD COLUMN chapter_velocity INTEGER NOT NULL DEFAULT 0"},
	} {
		var hasCol int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('novels') WHERE name=?", colDDL.col).Scan(&hasCol); err == nil && hasCol == 0 {
			_, _ = db.ExecContext(ctx, colDDL.ddl)
		}
	}
	var smallTotal int64
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels").Scan(&smallTotal)
	if smallTotal <= 5000 {
		for _, ddl := range sqliteScoreIndexes {
			_, _ = db.ExecContext(ctx, ddl)
		}
	}
	ensureSQLiteSearchIndexUpgrade(ctx, db)
	return nil
}

var sqliteRecreateFTS6ColStmts = []string{
	`DROP TRIGGER IF EXISTS novels_ai`,
	`DROP TRIGGER IF EXISTS novels_ad`,
	`DROP TRIGGER IF EXISTS novels_au`,
	`DROP TABLE IF EXISTS novels_fts`,
	`CREATE VIRTUAL TABLE novels_fts USING fts5(
		title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author,
		content='novels', content_rowid='id',
		tokenize='unicode61 remove_diacritics 2'
	)`,
	`CREATE TRIGGER novels_ai AFTER INSERT ON novels BEGIN
		INSERT INTO novels_fts(rowid, title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author)
		VALUES (new.id, new.title_norm, new.hanviet_norm, new.author_norm, new.search_extra, new.original_title, new.original_author);
	END`,
	`CREATE TRIGGER novels_ad AFTER DELETE ON novels BEGIN
		INSERT INTO novels_fts(novels_fts, rowid, title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author)
		VALUES ('delete', old.id, old.title_norm, old.hanviet_norm, old.author_norm, old.search_extra, old.original_title, old.original_author);
	END`,
	`CREATE TRIGGER novels_au AFTER UPDATE OF title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author ON novels BEGIN
		INSERT INTO novels_fts(novels_fts, rowid, title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author)
		VALUES ('delete', old.id, old.title_norm, old.hanviet_norm, old.author_norm, old.search_extra, old.original_title, old.original_author);
		INSERT INTO novels_fts(rowid, title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author)
		VALUES (new.id, new.title_norm, new.hanviet_norm, new.author_norm, new.search_extra, new.original_title, new.original_author);
	END`,
}

func ensureSQLiteSearchIndexUpgrade(ctx context.Context, db *sql.DB) {
	var ftsSQL string
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(sql,'') FROM sqlite_master WHERE type='table' AND name='novels_fts'").Scan(&ftsSQL)
	has6Cols := strings.Contains(ftsSQL, "hanviet_norm") && strings.Contains(ftsSQL, "search_extra")

	// Brand-new DB without novels_fts yet: create 6-col FTS5 + triggers immediately (<1ms)
	if ftsSQL == "" {
		for _, s := range sqliteRecreateFTS6ColStmts {
			_, _ = db.ExecContext(ctx, s)
		}
		return
	}

	var missingRow int
	_ = db.QueryRowContext(ctx, "SELECT 1 FROM novels WHERE original_title != '' AND hanviet_norm = '' LIMIT 1").Scan(&missingRow)

	if has6Cols && missingRow == 0 {
		// Ensure triggers exist on already-upgraded DBs
		for _, s := range sqliteRecreateFTS6ColStmts[5:] {
			_, _ = db.ExecContext(ctx, strings.Replace(s, "CREATE TRIGGER ", "CREATE TRIGGER IF NOT EXISTS ", 1))
		}
		return
	}

	var totalNovels int64
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels").Scan(&totalNovels)
	if totalNovels <= 5000 {
		backfillNovelSearchIndexRun(ctx, db, false)
		return
	}
	if searchBackfillRunning.CompareAndSwap(false, true) {
		go func() {
			defer searchBackfillRunning.Store(false)
			backfillNovelSearchIndexRun(context.Background(), db, true)
		}()
	}
}

func backfillNovelSearchIndexRun(ctx context.Context, db *sql.DB, throttle bool) {
	start := time.Now()
	type rowIn struct {
		id         int64
		origTitle  string
		origAuthor string
		title      string
		author     string
	}
	type rowOut struct {
		id    int64
		hv    string
		extra string
	}

	var ftsSQL string
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(sql,'') FROM sqlite_master WHERE type='table' AND name='novels_fts'").Scan(&ftsSQL)
	already6Cols := strings.Contains(ftsSQL, "hanviet_norm")

	// Always drop novels_au during bulk backfill so updating hanviet_norm/search_extra
	// has zero per-row FTS trigger overhead and never conflicts with legacy 4-col FTS5!
	sqliteWriteMu.Lock()
	_, _ = db.ExecContext(ctx, "DROP TRIGGER IF EXISTS novels_au")
	sqliteWriteMu.Unlock()

	var lastID int64
	var updatedTotal int64
	const batchSize = 4000
	for {
		rows, err := db.QueryContext(ctx, `
			SELECT id, original_title, original_author, title, author
			FROM novels
			WHERE id > ? AND original_title != '' AND hanviet_norm = ''
			ORDER BY id ASC
			LIMIT ?`, lastID, batchSize)
		if err != nil {
			log.Printf("warn: search-index scan failed at id>%d: %v", lastID, err)
			break
		}
		batch := make([]rowIn, 0, batchSize)
		for rows.Next() {
			var r rowIn
			if rows.Scan(&r.id, &r.origTitle, &r.origAuthor, &r.title, &r.author) == nil {
				batch = append(batch, r)
				lastID = r.id
			}
		}
		rows.Close()
		if len(batch) == 0 {
			break
		}

		// Compute Hán-Việt + multi-meaning VietPhrase tokens in pure Go RAM outside write lock!
		computed := make([]rowOut, len(batch))
		for i, r := range batch {
			hv, extra := buildNovelSearchFields(r.origTitle, r.origAuthor, r.title, r.author)
			computed[i] = rowOut{id: r.id, hv: hv, extra: extra}
		}

		sqliteWriteMu.Lock()
		tx, txErr := db.BeginTx(ctx, nil)
		if txErr == nil {
			stmt, sErr := tx.PrepareContext(ctx, "UPDATE novels SET hanviet_norm=?, search_extra=? WHERE id=?")
			if sErr == nil {
				for _, c := range computed {
					if _, e := stmt.ExecContext(ctx, c.hv, c.extra, c.id); e != nil {
						log.Printf("warn: search-index update id=%d: %v", c.id, e)
						break
					}
				}
				stmt.Close()
			}
			_ = tx.Commit()
		}
		sqliteWriteMu.Unlock()

		updatedTotal += int64(len(computed))
		if throttle && updatedTotal%100000 == 0 {
			log.Printf("search-index: backfilled %d novels (%s)...", updatedTotal, time.Since(start).Round(time.Millisecond))
		}
		if throttle {
			time.Sleep(15 * time.Millisecond)
		}
	}

	// Atomically swap FTS5 to 6-column schema + rebuild inverted index
	sqliteWriteMu.Lock()
	recreateOK := true
	for _, s := range sqliteRecreateFTS6ColStmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			log.Printf("warn: search-index DDL (%s): %v", cut(s, 60), err)
			recreateOK = false
			break
		}
	}
	if recreateOK {
		if _, err := db.ExecContext(ctx, `INSERT INTO novels_fts(novels_fts) VALUES('rebuild')`); err != nil {
			log.Printf("warn: search-index FTS5 rebuild: %v", err)
		} else if updatedTotal > 0 || !already6Cols {
			log.Printf("search-index: ready (backfilled %d novels + rebuilt 6-col FTS5 in %s)", updatedTotal, time.Since(start).Round(time.Millisecond))
		}
	}
	sqliteWriteMu.Unlock()
	invalidateCatalogCaches()
}

// sqliteBatchUpsertEntries performs a single-writer, single-transaction bulk upsert into SQLite (WAL + FTS5).
// Because all writes are serialized through sqliteWriteMu and batched in 1 transaction,
// concurrent WAL readers experience 0ms blocking and zero SQLITE_BUSY errors!
func sqliteBatchUpsertEntries(ctx context.Context, db *sql.DB, safe []catalogEntry) (int64, int64, error) {
	if len(safe) == 0 {
		return 0, 0, nil
	}
	sqliteWriteMu.Lock()
	defer sqliteWriteMu.Unlock()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	stmtNovel, err := tx.PrepareContext(ctx, `
		INSERT INTO novels(
			original_title, original_author, title, author, title_norm, hanviet_norm, author_norm, search_extra,
			genre, status, original_description, description, cover_url,
			best_chapter_count, word_count, source_views, source_likes, source_popularity, rating,
			hot_score, quality_score, trend_score, classic_score,
			source_count, read_count, audio_count, created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,'','',?,?,?,?,?,?,?,?,?,?,?,0,0,0,?,?)
		ON CONFLICT(original_title) DO UPDATE SET
			author = CASE WHEN novels.author='' OR novels.author='Đang cập nhật' THEN excluded.author ELSE novels.author END,
			author_norm = CASE WHEN novels.author='' OR novels.author='Đang cập nhật' THEN excluded.author_norm ELSE novels.author_norm END,
			hanviet_norm = CASE WHEN novels.hanviet_norm='' THEN excluded.hanviet_norm ELSE novels.hanviet_norm END,
			search_extra = CASE WHEN LENGTH(excluded.search_extra) > LENGTH(novels.search_extra) THEN excluded.search_extra ELSE novels.search_extra END,
			original_author = CASE WHEN novels.original_author='' THEN excluded.original_author ELSE novels.original_author END,
			status = CASE WHEN excluded.status='Hoàn thành' THEN 'Hoàn thành' ELSE novels.status END,
			cover_url = CASE WHEN novels.cover_url='' AND excluded.cover_url!='' THEN excluded.cover_url ELSE novels.cover_url END,
			last_chapter_at = CASE WHEN excluded.best_chapter_count > novels.best_chapter_count AND novels.best_chapter_count > 0 THEN excluded.updated_at ELSE novels.last_chapter_at END,
			chapter_velocity = CASE WHEN excluded.best_chapter_count > novels.best_chapter_count AND novels.best_chapter_count > 0 THEN MIN(novels.chapter_velocity + MIN(excluded.best_chapter_count - novels.best_chapter_count, 20), 200) ELSE novels.chapter_velocity END,
			best_chapter_count = MAX(novels.best_chapter_count, excluded.best_chapter_count),
			word_count = MAX(novels.word_count, excluded.word_count),
			source_views = MAX(novels.source_views, excluded.source_views),
			source_likes = MAX(novels.source_likes, excluded.source_likes),
			source_popularity = MAX(novels.source_popularity, excluded.source_popularity),
			rating = MAX(novels.rating, excluded.rating),
			hot_score = MAX(novels.hot_score, excluded.hot_score),
			quality_score = MAX(novels.quality_score, excluded.quality_score),
			trend_score = MAX(novels.trend_score, excluded.trend_score),
			classic_score = MAX(novels.classic_score, excluded.classic_score),
			updated_at = excluded.updated_at
		RETURNING id`)
	if err != nil {
		return 0, 0, err
	}
	defer stmtNovel.Close()

	stmtSource, err := tx.PrepareContext(ctx, `
		INSERT INTO novel_sources(
			novel_id, provider, external_id, source_url, chapter_count,
			cover_url, latest_chapter_title, health, health_note,
			last_checked_at, updated_at
		) VALUES (?,?,?,?,?,?,?,'active','',?,?)
		ON CONFLICT(provider, external_id) DO UPDATE SET
			source_url = CASE WHEN excluded.source_url!='' THEN excluded.source_url ELSE novel_sources.source_url END,
			cover_url = CASE WHEN excluded.cover_url!='' THEN excluded.cover_url ELSE novel_sources.cover_url END,
			chapter_count = MAX(novel_sources.chapter_count, excluded.chapter_count),
			latest_chapter_title = CASE WHEN excluded.latest_chapter_title!='' THEN excluded.latest_chapter_title ELSE novel_sources.latest_chapter_title END,
			updated_at = excluded.updated_at`)
	if err != nil {
		return 0, 0, err
	}
	defer stmtSource.Close()

	stmtJunshiBlock, err := tx.PrepareContext(ctx, `
		INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, status, created_at)
		SELECT ?, ?, ?, 'Bộ lọc Thể loại (Quân sự / Lịch sử)', 'auto_category_junshi', 'blocked', ?
		WHERE NOT EXISTS (SELECT 1 FROM rights_blacklist WHERE novel_id=? AND status IN ('blocked','quarantined'))`)
	if err != nil {
		return 0, 0, err
	}
	defer stmtJunshiBlock.Close()

	stmtAgg, err := tx.PrepareContext(ctx, `
		UPDATE novels
		SET source_count = (SELECT COUNT(*) FROM novel_sources WHERE novel_id = novels.id),
		    best_chapter_count = COALESCE(
		        NULLIF((SELECT MAX(chapter_count) FROM novel_sources WHERE novel_id = novels.id AND toc_fetched_at > 0), 0),
		        (SELECT MAX(chapter_count) FROM novel_sources WHERE novel_id = novels.id),
		        0
		    )
		WHERE id = ?`)
	if err != nil {
		return 0, 0, err
	}
	defer stmtAgg.Close()

	// Deduplicate by normalized original_title
	sort.Slice(safe, func(i, j int) bool {
		return safe[i].OriginalTitle < safe[j].OriginalTitle
	})
	ts := now()
	idByTitle := make(map[string]int64, len(safe))
	touchedIDs := make(map[int64]struct{}, len(safe))
	type junshiAdd struct {
		nid   int64
		orig  string
		title string
	}
	var junshiAdds []junshiAdd
	var updatedSources int64

	for _, e := range safe {
		nt := normalizeOrigTitle(e.OriginalTitle)
		if nt == "" {
			continue
		}
		coverURL := cut(strings.TrimSpace(e.CoverURL), 500)
		nid, ok := idByTitle[nt]
		if !ok {
			genreLabel := sections[e.Section]
			if genreLabel == "" {
				genreLabel = "Khác"
			}
			qs, trs, cls := computeNovelScores(novelScoreInput{
				OriginalTitle:     nt,
				Title:             e.Title,
				Author:            e.Author,
				Status:            e.Status,
				CoverURL:          coverURL,
				ChapterCount:      e.ChapterCount,
				SourceCount:       1,
				DistinctProviders: 1,
				WeightedProviders: providerAuthorityWeight(e.Provider),
				SourceViews:       e.SourceViews,
				SourceLikes:       e.SourceLikes,
				SourcePopularity:  e.SourcePopularity,
				Rating:            e.Rating,
				NowUnix:           ts,
			})
			hvNorm, searchExtra := buildNovelSearchFields(nt, e.OriginalAuthor, e.Title, e.Author)
			if err := stmtNovel.QueryRowContext(ctx,
				nt,
				cut(strings.TrimSpace(e.OriginalAuthor), 155),
				cut(e.Title, 295),
				cut(e.Author, 195),
				cut(normalizeVI(e.Title), 295),
				hvNorm,
				cut(normalizeVI(e.Author), 195),
				searchExtra,
				cut(genreLabel, 60),
				cut(e.Status, 30),
				coverURL,
				e.ChapterCount,
				e.WordCount,
				e.SourceViews,
				e.SourceLikes,
				e.SourcePopularity,
				e.Rating,
				qs, qs, trs, cls,
				ts, ts,
			).Scan(&nid); err != nil {
				return 0, updatedSources, err
			}
			idByTitle[nt] = nid
		}
		if isJunshiSection(e.Section) {
			_, _ = stmtJunshiBlock.ExecContext(ctx, nid, cut(nt, 250), cut(e.Title, 250), ts, nid)
			junshiAdds = append(junshiAdds, junshiAdd{nid: nid, orig: cut(nt, 250), title: cut(e.Title, 250)})
		}
		extID := catalogExternalID(e)
		res, err := stmtSource.ExecContext(ctx,
			nid,
			cut(e.Provider, 24),
			cut(extID, 64),
			cut(e.SourceURL, 500),
			e.ChapterCount,
			coverURL,
			cut(strings.TrimSpace(e.LatestChapter), 250),
			ts, ts,
		)
		if err != nil {
			return 0, updatedSources, err
		}
		if aff, _ := res.RowsAffected(); aff > 0 {
			updatedSources += aff
		}
		touchedIDs[nid] = struct{}{}
	}

	stmtScoreUpd, err := tx.PrepareContext(ctx, `
		UPDATE novels
		SET quality_score=?, trend_score=?, classic_score=?, hot_score=?
		WHERE id=?`)
	if err != nil {
		return 0, updatedSources, err
	}
	defer stmtScoreUpd.Close()

	type metaSyncRow struct {
		id         int64
		genre      string
		status     string
		chapters   int
		srcCount   int
		qs, ts, cs int64
		origLen    int
		titleNorm  string
	}
	metaSyncs := make([]metaSyncRow, 0, len(touchedIDs))

	for nid := range touchedIDs {
		_, _ = stmtAgg.ExecContext(ctx, nid)
		var origT, title, author, genreVal, status, cov, tNorm string
		var bestCh, srcCnt, readCnt, vel, rBoost int
		var views, likes, pop, lastChAt int64
		var rating float64
		if tx.QueryRowContext(ctx, `
			SELECT original_title, title, author, COALESCE(genre,'Khác'), status, COALESCE(cover_url,''),
			       best_chapter_count, source_count, source_views, source_likes, source_popularity,
			       rating, read_count, last_chapter_at, chapter_velocity, rank_boost, SUBSTR(title_norm, 1, 2)
			FROM novels WHERE id=?`, nid).Scan(
			&origT, &title, &author, &genreVal, &status, &cov,
			&bestCh, &srcCnt, &views, &likes, &pop,
			&rating, &readCnt, &lastChAt, &vel, &rBoost, &tNorm,
		) == nil {
			distSeen := map[string]struct{}{}
			wProv := 0.0
			if pRows, pErr := tx.QueryContext(ctx, "SELECT DISTINCT provider FROM novel_sources WHERE novel_id=?", nid); pErr == nil {
				for pRows.Next() {
					var p string
					if pRows.Scan(&p) == nil {
						distSeen[p] = struct{}{}
						wProv += providerAuthorityWeight(p)
					}
				}
				pRows.Close()
			}
			qs, trs, cls := computeNovelScores(novelScoreInput{
				OriginalTitle:     origT,
				Title:             title,
				Author:            author,
				Status:            status,
				CoverURL:          cov,
				ChapterCount:      bestCh,
				SourceCount:       srcCnt,
				DistinctProviders: len(distSeen),
				WeightedProviders: wProv,
				SourceViews:       views,
				SourceLikes:       likes,
				SourcePopularity:  pop,
				Rating:            rating,
				ReadCount:         readCnt,
				LastChapterAt:     lastChAt,
				ChapterVelocity:   vel,
				QualityRankBoost:  rBoost,
				TrendRankBoost:    rBoost,
				ClassicRankBoost:  rBoost,
				NowUnix:           ts,
			})
			_, _ = stmtScoreUpd.ExecContext(ctx, qs, trs, cls, qs, nid)
			metaSyncs = append(metaSyncs, metaSyncRow{
				id: nid, genre: genreVal, status: status, chapters: bestCh, srcCount: srcCnt,
				qs: qs, ts: trs, cs: cls, origLen: len([]rune(origT)), titleNorm: tNorm,
			})
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, updatedSources, err
	}
	for _, ms := range metaSyncs {
		globalSearchMeta.upsertRow(db, ms.id, ms.genre, ms.status, ms.chapters, ms.srcCount, ms.qs, ms.ts, ms.cs, ms.origLen, 0, ms.titleNorm)
	}
	// Update rightsMemCache incrementally in O(1) — NEVER wipe 73k+ rows or flush ftsCache on routine crawler batches!
	for _, ja := range junshiAdds {
		addRightsCacheEntry(db, ja.nid, ja.orig, ja.title, "Bộ lọc Thể loại (Quân sự / Lịch sử)", "")
	}
	return int64(len(safe)), updatedSources, nil
}
