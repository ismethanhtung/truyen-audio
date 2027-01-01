package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const lazyTOCTTL = 2 * time.Hour

// ensureMultiSourceSchema creates the 3 normalized multi-source tables if missing.
func ensureMultiSourceSchema(ctx context.Context, db *sql.DB) error {
	if isSQLite() {
		return nil
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS novels (
			id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
			original_title VARCHAR(255) NOT NULL,
			original_author VARCHAR(160) NOT NULL DEFAULT '',
			title VARCHAR(300) NOT NULL,
			author VARCHAR(200) NOT NULL DEFAULT '',
			genre VARCHAR(64) NOT NULL DEFAULT 'Khác',
			status VARCHAR(32) NOT NULL DEFAULT 'Đang ra',
			original_description TEXT,
			description TEXT,
			cover_url VARCHAR(1024) NOT NULL DEFAULT '',
			cover_source VARCHAR(24) NOT NULL DEFAULT '',
			best_chapter_count INT NOT NULL DEFAULT 0,
			word_count BIGINT NOT NULL DEFAULT 0,
			source_views BIGINT NOT NULL DEFAULT 0,
			source_likes BIGINT NOT NULL DEFAULT 0,
			rating DECIMAL(3,1) NOT NULL DEFAULT 0.0,
			hot_score BIGINT NOT NULL DEFAULT 0,
			source_count SMALLINT NOT NULL DEFAULT 0,
			read_count INT NOT NULL DEFAULT 0,
			audio_count INT NOT NULL DEFAULT 0,
			legacy_story_id INT NULL,
			created_at BIGINT NOT NULL,
			updated_at BIGINT NOT NULL,
			UNIQUE KEY uq_novel_orig_title (original_title(190)),
			UNIQUE KEY uq_novel_legacy_story (legacy_story_id),
			KEY idx_novel_title (title(100)),
			KEY idx_novel_author (author(100)),
			KEY idx_novel_orig_author (original_author(80)),
			KEY idx_novel_hot (hot_score DESC, id DESC),
			KEY idx_novel_genre_hot (genre, hot_score DESC, id DESC),
			KEY idx_novel_views (source_views DESC, hot_score DESC, id DESC),
			KEY idx_novel_updated (updated_at DESC, id DESC),
			KEY idx_novel_chapters (best_chapter_count DESC, id DESC)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS novel_sources (
			id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
			novel_id BIGINT UNSIGNED NOT NULL,
			provider VARCHAR(24) NOT NULL,
			external_id VARCHAR(64) NOT NULL,
			source_url VARCHAR(512) NOT NULL,
			cover_url VARCHAR(1024) NOT NULL DEFAULT '',
			chapter_count INT NOT NULL DEFAULT 0,
			latest_chapter_title VARCHAR(255) NOT NULL DEFAULT '',
			health ENUM('active','vip_only','blocked','dead','mismatch') NOT NULL DEFAULT 'active',
			health_note VARCHAR(255) NOT NULL DEFAULT '',
			legacy_story_id INT NULL,
			toc_fetched_at BIGINT NOT NULL DEFAULT 0,
			last_checked_at BIGINT NOT NULL DEFAULT 0,
			updated_at BIGINT NOT NULL,
			UNIQUE KEY uq_provider_ext (provider, external_id),
			KEY idx_ns_novel_order (novel_id, health, chapter_count DESC),
			KEY idx_ns_provider (provider, updated_at DESC),
			FOREIGN KEY (novel_id) REFERENCES novels(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS source_chapters (
			id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
			source_id BIGINT UNSIGNED NOT NULL,
			seq INT NOT NULL,
			external_chapter_id VARCHAR(128) NOT NULL,
			original_title VARCHAR(255) NOT NULL,
			r2_cached TINYINT NOT NULL DEFAULT 0,
			chars INT NOT NULL DEFAULT 0,
			UNIQUE KEY uq_sc_source_seq (source_id, seq),
			KEY idx_sc_ext (source_id, external_chapter_id),
			FOREIGN KEY (source_id) REFERENCES novel_sources(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	// Safe auto-migration: widen source_catalog.source_id (VARCHAR(64)) and source_url (VARCHAR(512))
	// so longer provider IDs/URLs (e.g. quanben slugs, czbooks IDs) never fail batch upserts.
	var colLen int
	if err := db.QueryRowContext(ctx, `
		SELECT COALESCE(CHARACTER_MAXIMUM_LENGTH, 0)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'source_catalog' AND COLUMN_NAME = 'source_id'`,
	).Scan(&colLen); err == nil && colLen > 0 && colLen < 64 {
		if _, aerr := db.ExecContext(ctx, "ALTER TABLE source_catalog MODIFY COLUMN source_id VARCHAR(64) NOT NULL"); aerr != nil {
			log.Printf("warn: alter source_catalog.source_id: %v", aerr)
		}
	}
	colLen = 0
	if err := db.QueryRowContext(ctx, `
		SELECT COALESCE(CHARACTER_MAXIMUM_LENGTH, 0)
		FROM information_schema.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'source_catalog' AND COLUMN_NAME = 'source_url'`,
	).Scan(&colLen); err == nil && colLen > 0 && colLen < 512 {
		if _, aerr := db.ExecContext(ctx, "ALTER TABLE source_catalog MODIFY COLUMN source_url VARCHAR(512) NOT NULL"); aerr != nil {
			log.Printf("warn: alter source_catalog.source_url: %v", aerr)
		}
	}
	// Safe auto-migration: add factual popularity/statistics columns to novels for hot ranking
	novelExtraCols := []struct {
		name string
		ddl  string
	}{
		{"word_count", "ALTER TABLE novels ADD COLUMN word_count BIGINT NOT NULL DEFAULT 0 AFTER best_chapter_count"},
		{"source_views", "ALTER TABLE novels ADD COLUMN source_views BIGINT NOT NULL DEFAULT 0 AFTER word_count"},
		{"source_likes", "ALTER TABLE novels ADD COLUMN source_likes BIGINT NOT NULL DEFAULT 0 AFTER source_views"},
		{"source_popularity", "ALTER TABLE novels ADD COLUMN source_popularity BIGINT NOT NULL DEFAULT 0 AFTER source_likes"},
		{"rating", "ALTER TABLE novels ADD COLUMN rating DECIMAL(3,1) NOT NULL DEFAULT 0.0 AFTER source_popularity"},
		{"hot_score", "ALTER TABLE novels ADD COLUMN hot_score BIGINT NOT NULL DEFAULT 0 AFTER rating"},
	}
	for _, c := range novelExtraCols {
		var exists int
		if err := db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM information_schema.COLUMNS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'novels' AND COLUMN_NAME = ?`, c.name,
		).Scan(&exists); err == nil && exists == 0 {
			if _, aerr := db.ExecContext(ctx, c.ddl); aerr != nil {
				log.Printf("warn: add novels.%s: %v", c.name, aerr)
			}
		}
	}
	var hotIdx int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.STATISTICS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'novels' AND INDEX_NAME = 'idx_novel_hot'`,
	).Scan(&hotIdx); err == nil && hotIdx == 0 {
		_, _ = db.ExecContext(ctx, "ALTER TABLE novels ADD KEY idx_novel_hot (hot_score DESC, id DESC)")
	}
	// Build heavy secondary & FULLTEXT ngram indexes asynchronously in background so container healthcheck passes in <1s
	ensurePerfIndexesOnce.Do(func() {
		go ensurePerformanceIndexesAsync(db)
	})
	return nil
}

var (
	ensurePerfIndexesOnce sync.Once
	ftSearchReadyMu       sync.RWMutex
	ftSearchReady         bool
)

func isFTSearchReady() bool {
	ftSearchReadyMu.RLock()
	defer ftSearchReadyMu.RUnlock()
	return ftSearchReady
}

func ensurePerformanceIndexesAsync(db *sql.DB) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	// 1. Prune redundant/heavy indexes to save MySQL 480MB RAM & speed up bulk INSERTs
	for _, dropName := range []string{"idx_novel_genre_reads", "idx_novel_status_updated", "ft_novel_search"} {
		var exists int
		if err := db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'novels' AND INDEX_NAME = ?`, dropName,
		).Scan(&exists); err == nil && exists > 0 {
			log.Printf("perf: dropping redundant index novels.%s...", dropName)
			_, _ = db.ExecContext(ctx, "ALTER TABLE novels DROP INDEX "+dropName)
		}
	}
	// 2. Ensure lean B-Tree indexes for sub-10ms reads
	perfIndexes := []struct {
		name string
		ddl  string
	}{
		{"idx_novel_updated", "ALTER TABLE novels ADD KEY idx_novel_updated (updated_at DESC, id DESC)"},
		{"idx_novel_genre_hot", "ALTER TABLE novels ADD KEY idx_novel_genre_hot (genre, hot_score DESC, id DESC)"},
		{"idx_novel_views", "ALTER TABLE novels ADD KEY idx_novel_views (source_views DESC, hot_score DESC, id DESC)"},
		{"idx_novel_orig_author", "ALTER TABLE novels ADD KEY idx_novel_orig_author (original_author(80))"},
	}
	for _, idx := range perfIndexes {
		var exists int
		if err := db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'novels' AND INDEX_NAME = ?`, idx.name,
		).Scan(&exists); err == nil && exists == 0 {
			log.Printf("perf: building index novels.%s in background...", idx.name)
			if _, aerr := db.ExecContext(ctx, idx.ddl); aerr != nil {
				log.Printf("warn: build index novels.%s: %v", idx.name, aerr)
				continue
			}
			log.Printf("perf: index novels.%s ready", idx.name)
		}
	}
}

// Fast short-lived RAM caches for 500k+ novel catalog browsing (<1ms responses!), scoped by *sql.DB
var (
	featuredCacheMu   sync.RWMutex
	featuredCacheDB   *sql.DB
	featuredCacheRows []map[string]any
	featuredCacheAt         time.Time
	featuredCacheRefreshing bool
	statsCacheRefreshing    bool

	genresCacheMu   sync.RWMutex
	genresCacheDB   *sql.DB
	genresCacheList []string
	genresCacheAt   time.Time

	countCacheMu  sync.RWMutex
	countCacheDB  *sql.DB
	countCacheMap = map[string]struct {
		n  int
		at time.Time
	}{}

	adminCountsMu sync.RWMutex
	adminCountsDB *sql.DB
	adminCounts   object
	adminCountsAt time.Time
)

func invalidateCatalogCaches() {
	featuredCacheMu.Lock()
	featuredCacheRows = nil
	featuredCacheAt = time.Time{}
	featuredCacheMu.Unlock()

	statsCacheMu.Lock()
	statsCacheObj = nil
	statsCacheAt = time.Time{}
	statsCacheMu.Unlock()

	countCacheMu.Lock()
	countCacheMap = map[string]struct {
		n  int
		at time.Time
	}{}
	countCacheMu.Unlock()

	adminCountsMu.Lock()
	adminCounts = nil
	adminCountsAt = time.Time{}
	adminCountsMu.Unlock()

	invalidateFTSSearchCache()
	invalidateHomeCache()
}

// markCatalogCachesStale is used by routine background jobs (DeltaSync / RankSeeder) so live
// RAM caches keep serving in <0.5ms while refreshing atomically in the background.
func markCatalogCachesStale(db *sql.DB) {
	featuredCacheMu.Lock()
	if len(featuredCacheRows) > 0 {
		featuredCacheAt = time.Unix(1, 0)
	}
	featuredCacheMu.Unlock()

	statsCacheMu.Lock()
	if statsCacheObj != nil {
		statsCacheAt = time.Unix(1, 0)
	}
	statsCacheMu.Unlock()

	markHomeCacheStale()
	if db != nil {
		prewarmPublicCatalogCaches(db)
	}
}

var genresCacheRefreshing bool

func buildGenresFromStatsOrDB(ctx context.Context, db *sql.DB) []string {
	genreSet := map[string]struct{}{}
	for code, label := range sections {
		if code != "all" && code != "junshi" && code != "danmei" && code != "guanchang" {
			genreSet[label] = struct{}{}
		}
	}
	// Fast path: reuse already-cached statsCacheObj["genres"] in 0.001ms (ZERO 1.28M-row scan!)
	usedStats := false
	statsCacheMu.RLock()
	if statsCacheDB == db && statsCacheObj != nil {
		if gm, ok := statsCacheObj["genres"].(map[string]int64); ok && len(gm) > 0 {
			for g := range gm {
				if g != "" && !isSectionBlocked("", g) && g != "Quân sự, lịch sử" && !strings.Contains(strings.ToLower(g), "đam mỹ") {
					genreSet[g] = struct{}{}
				}
			}
			usedStats = true
		}
	}
	statsCacheMu.RUnlock()

	if !usedStats && db != nil {
		if grs, gerr := db.QueryContext(ctx, "SELECT DISTINCT genre FROM novels WHERE genre != ''"); gerr == nil {
			for grs.Next() {
				var g string
				if grs.Scan(&g) == nil && g != "" && !isSectionBlocked("", g) && g != "Quân sự, lịch sử" && !strings.Contains(strings.ToLower(g), "đam mỹ") {
					genreSet[g] = struct{}{}
				}
			}
			grs.Close()
		}
	}
	genres := make([]string, 0, len(genreSet))
	for g := range genreSet {
		genres = append(genres, g)
	}
	sort.Strings(genres)

	genresCacheMu.Lock()
	genresCacheDB = db
	genresCacheList = genres
	genresCacheAt = time.Now()
	genresCacheMu.Unlock()
	return genres
}

// getCachedGenres returns public novel genres in <0.01ms using 30-min SWR + statsCache reuse
// so user searches NEVER stall on a 1.28M-row `SELECT DISTINCT genre` scan!
func getCachedGenres(ctx context.Context, db *sql.DB) []string {
	genresCacheMu.RLock()
	if genresCacheDB == db && len(genresCacheList) > 0 {
		out := append([]string(nil), genresCacheList...)
		stale := time.Since(genresCacheAt) >= 30*time.Minute
		alreadyRefreshing := genresCacheRefreshing
		genresCacheMu.RUnlock()
		if stale && !alreadyRefreshing {
			genresCacheMu.Lock()
			if !genresCacheRefreshing {
				genresCacheRefreshing = true
				go func() {
					defer func() {
						genresCacheMu.Lock()
						genresCacheRefreshing = false
						genresCacheMu.Unlock()
					}()
					bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					_ = buildGenresFromStatsOrDB(bgCtx, db)
				}()
			}
			genresCacheMu.Unlock()
		}
		return out
	}
	genresCacheMu.RUnlock()
	return buildGenresFromStatsOrDB(ctx, db)
}

func prefixLike(s string) string {
	esc := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
	return esc + "%"
}

func normalizeOrigTitle(s string) string {
	s = TradToSimp(strings.TrimSpace(s))
	s = strings.Trim(s, "《》【】[]「」")
	return cut(strings.TrimSpace(s), 190)
}

func pullableProvidersSQL() string {
	var parts []string
	for _, p := range providerRegistry {
		if p.Enabled && p.PullSupported {
			parts = append(parts, "'"+p.ID+"'")
		}
	}
	if len(parts) == 0 {
		return "'ptwxz'"
	}
	return strings.Join(parts, ",")
}

func activePullableExistsSQL() string {
	return "EXISTS(SELECT 1 FROM novel_sources ns WHERE ns.novel_id=n.id AND ns.health='active' AND ns.provider IN (" + pullableProvidersSQL() + "))"
}

// Use the same external IDs for imported stories and catalog entries as SyncCatalogEntryToNovels.
const catalogExternalIDSQL = `CASE
	WHEN sc.source_provider='txt520' AND LEFT(sc.source_id, 5)='t520_' THEN SUBSTRING(sc.source_id, 6)
	WHEN sc.source_provider='ptwxz' AND LEFT(sc.source_id, 4)='ptw_' THEN SUBSTRING(sc.source_id, 5)
	WHEN LEFT(sc.source_id, CHAR_LENGTH(sc.source_provider) + 1) = CONCAT(sc.source_provider, '_')
		THEN SUBSTRING(sc.source_id, CHAR_LENGTH(sc.source_provider) + 2)
	ELSE sc.source_id
END`

// migrateToMultiSource idempotently migrates existing stories + source_catalog into
// the clean normalized novels + novel_sources tables and seeds Kiếm Lai's full multi-source mirrors.
func migrateToMultiSource(ctx context.Context, db *sql.DB) (object, error) {
	if err := ensureMultiSourceSchema(ctx, db); err != nil {
		return nil, err
	}
	// A partial import would make novels nonempty and prevent a retry on restart.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin multi-source migration: %w", err)
	}
	defer tx.Rollback()
	ts := now()

	// 1. Migrate imported stories preserving exact IDs (so /truyen/47 stays Kiếm Lai!)
	_, err = tx.ExecContext(ctx, `
		INSERT IGNORE INTO novels (
			id, original_title, original_author, title, author, genre, status,
			original_description, description, cover_url, cover_source,
			best_chapter_count, source_count, read_count, audio_count, legacy_story_id,
			created_at, updated_at
		)
		SELECT
			s.id,
			LEFT(TRIM(COALESCE(NULLIF(TRIM(s.original_title),''), s.title)), 190),
			LEFT(TRIM(COALESCE(s.original_author,'')), 155),
			LEFT(s.title, 295),
			LEFT(s.author, 195),
			COALESCE(NULLIF(s.genre,''), 'Huyền huyễn'),
			COALESCE(NULLIF(s.status,''), 'Hoàn thành'),
			COALESCE((SELECT sc.original_description FROM source_catalog sc WHERE sc.story_id=s.id AND sc.original_description IS NOT NULL AND sc.original_description!='' LIMIT 1), ''),
			COALESCE(NULLIF(s.description,''), (SELECT sc.description FROM source_catalog sc WHERE sc.story_id=s.id AND sc.description!='' LIMIT 1), ''),
			COALESCE((SELECT sc.cover_url FROM source_catalog sc WHERE sc.story_id=s.id AND sc.cover_url!='' ORDER BY (sc.cover_state='clean') DESC LIMIT 1), ''),
			COALESCE((SELECT sc.source_provider FROM source_catalog sc WHERE sc.story_id=s.id LIMIT 1), 'local'),
			(SELECT COUNT(*) FROM chapters c WHERE c.story_id=s.id AND c.published=1),
			1,
			COALESCE(s.read_count, 0),
			(SELECT COUNT(*) FROM chapters c WHERE c.story_id=s.id AND c.published=1 AND c.active_audio IS NOT NULL),
			s.id,
			COALESCE(s.created_at, ?),
			COALESCE(s.updated_at, ?)
		FROM stories s`, ts, ts)
	if err != nil {
		return nil, fmt.Errorf("migrate stories -> novels: %w", err)
	}

	// 2. Link legacy imported stories as active novel_sources (preserving legacy_story_id for R2 bundles)
	_, err = tx.ExecContext(ctx, `
		INSERT IGNORE INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, health, health_note, legacy_story_id, updated_at
		)
		SELECT
			n.id,
			COALESCE(NULLIF(sc.source_provider,''), 'txt80'),
			`+catalogExternalIDSQL+`,
			sc.source_url,
			COALESCE(sc.cover_url, ''),
			(SELECT COUNT(*) FROM chapters c WHERE c.story_id=sc.story_id AND c.published=1),
			'active',
			'Bản đã nhập & lưu nén trên Cloudflare R2',
			sc.story_id,
			?
		FROM source_catalog sc
		JOIN novels n ON n.legacy_story_id = sc.story_id
		WHERE sc.story_id IS NOT NULL`, ts)
	if err != nil {
		return nil, fmt.Errorf("migrate linked sources: %w", err)
	}

	// 2b. For stories without a source_catalog row (e.g., native Vietnamese short stories), add a 'local' source
	_, err = tx.ExecContext(ctx, `
		INSERT IGNORE INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, health, health_note, legacy_story_id, updated_at
		)
		SELECT
			n.id, 'local', CONCAT('local_', n.legacy_story_id), '', '',
			n.best_chapter_count, 'active', 'Bản gốc trên Thong Thả', n.legacy_story_id, ?
		FROM novels n
		LEFT JOIN novel_sources ns ON ns.novel_id = n.id
		WHERE n.legacy_story_id IS NOT NULL AND ns.id IS NULL`, ts)
	if err != nil {
		return nil, fmt.Errorf("migrate local sources: %w", err)
	}

	// 3. Bulk-migrate unique original_titles from source_catalog into novels
	_, err = tx.ExecContext(ctx, `
		INSERT IGNORE INTO novels (
			original_title, original_author, title, author, genre, status,
			original_description, description, cover_url, cover_source,
			best_chapter_count, source_count, read_count, audio_count,
			created_at, updated_at
		)
		SELECT
			LEFT(TRIM(sc.original_title), 190),
			LEFT(TRIM(sc.original_author), 155),
			LEFT(sc.title, 295),
			LEFT(sc.author, 195),
			CASE sc.section
				WHEN 'xuanhuan' THEN 'Huyền huyễn'
				WHEN 'wuxia' THEN 'Võ hiệp, tiên hiệp'
				WHEN 'dushi' THEN 'Đô thị'
				WHEN 'junshi' THEN 'Quân sự, lịch sử'
				WHEN 'kehuan' THEN 'Khoa học viễn tưởng'
				WHEN 'wangyou' THEN 'Võng du'
				WHEN 'yanqing' THEN 'Ngôn tình'
				WHEN 'tongren' THEN 'Đồng nhân'
				WHEN 'danmei' THEN 'Đam mỹ, đồng nhân'
				WHEN 'wenxue' THEN 'Văn học'
				ELSE 'Khác'
			END,
			LEFT(COALESCE(NULLIF(sc.status,''), 'Hoàn thành'), 30),
			COALESCE(sc.original_description, ''),
			COALESCE(sc.description, ''),
			COALESCE(sc.cover_url, ''),
			sc.source_provider,
			0, 0, 0, 0,
			sc.updated_at, sc.updated_at
		FROM source_catalog sc
		WHERE sc.story_id IS NULL AND TRIM(sc.original_title) != ''`)
	if err != nil {
		return nil, fmt.Errorf("migrate catalog -> novels: %w", err)
	}

	// 4. Bulk-attach all source_catalog rows as novel_sources grouped by original_title!
	_, err = tx.ExecContext(ctx, `
		INSERT IGNORE INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, health, health_note, legacy_story_id, updated_at
		)
		SELECT
			n.id,
			sc.source_provider,
			`+catalogExternalIDSQL+`,
			sc.source_url,
			COALESCE(sc.cover_url, ''),
			0,
			'active',
			'',
			sc.story_id,
			sc.updated_at
		FROM source_catalog sc
		JOIN novels n ON n.original_title = LEFT(TRIM(sc.original_title), 190)
		WHERE TRIM(sc.original_title) != ''`)
	if err != nil {
		return nil, fmt.Errorf("migrate catalog -> novel_sources: %w", err)
	}

	// 5. Update aggregate source_count & best_chapter_count
	_, err = tx.ExecContext(ctx, `
		UPDATE novels n
		JOIN (
			SELECT novel_id, COUNT(*) AS cnt, MAX(chapter_count) AS max_ch
			FROM novel_sources GROUP BY novel_id
		) agg ON agg.novel_id = n.id
		SET n.source_count = agg.cnt,
		    n.best_chapter_count = GREATEST(n.best_chapter_count, agg.max_ch)`)
	if err != nil {
		return nil, fmt.Errorf("update novel aggregates: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit multi-source migration: %w", err)
	}

	// 6. Seed flagship multi-source Kiếm Lai (剑来)
	klID, seedErr := SeedKiemLai(ctx, db)
	if seedErr != nil {
		log.Printf("SeedKiemLai warning: %v", seedErr)
	}

	var novelCount, sourceCount int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels").Scan(&novelCount); err != nil {
		return nil, fmt.Errorf("count migrated novels: %w", err)
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novel_sources").Scan(&sourceCount); err != nil {
		return nil, fmt.Errorf("count migrated sources: %w", err)
	}
	return object{
		"novels":      novelCount,
		"sources":     sourceCount,
		"kiemLaiId":   klID,
		"message":     fmt.Sprintf("Đã chuẩn hóa %d đầu truyện & %d nguồn mirror (Kiếm Lai ID=%d).", novelCount, sourceCount, klID),
	}, nil
}

// SeedKiemLai ensures flagship novel 剑来 (Kiếm Lai) has all verified live open sources
// plus preserved archived/dead/blocked/VIP mirrors with honest health badges.
func SeedKiemLai(ctx context.Context, db *sql.DB) (int64, error) {
	ts := now()
	var novelID int64
	err := db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title='剑来' LIMIT 1").Scan(&novelID)
	if err == sql.ErrNoRows {
		// Check if story 47 exists or insert fresh
		res, ierr := db.ExecContext(ctx, `
			INSERT INTO novels (
				original_title, original_author, title, author, genre, status,
				original_description, description, cover_url, cover_source,
				best_chapter_count, source_count, read_count, audio_count,
				created_at, updated_at
			) VALUES (
				'剑来', '烽火戏诸侯', 'Kiếm Lai', 'Phong Hỏa Hí Chư Hầu', 'Võ hiệp, tiên hiệp', 'Đang ra',
				'大千世界，无奇不有。我陈平安，唯有一剑，可搬山，倒海，降妖，镇魔，敕神，摘星，断江，摧城，开天！',
				'Thế giới rộng lớn, không gì không có. Ta Trần Bình An, duy có một kiếm, có thể dời núi, lấp biển, hàng yêu, trấn ma, sắc thần, hái sao, chặt sông, phá thành, khai thiên!',
				'https://static.zongheng.com/upload/cover/dc/c7/dcc7cef70c18957708e45218ed6df2df1793358650934.jpeg',
				'zongheng', 1298, 20, 0, 0, ?, ?
			)`, ts, ts)
		if ierr != nil {
			return 0, ierr
		}
		novelID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, err
	} else {
		// Upgrade Kiếm Lai's canonical metadata & HD official cover
		_, _ = db.ExecContext(ctx, `
			UPDATE novels SET
				title='Kiếm Lai',
				original_author='烽火戏诸侯',
				author='Phong Hỏa Hí Chư Hầu',
				genre='Võ hiệp, tiên hiệp',
				status='Đang ra',
				cover_url='https://static.zongheng.com/upload/cover/dc/c7/dcc7cef70c18957708e45218ed6df2df1793358650934.jpeg',
				cover_source='zongheng',
				original_description=IF(COALESCE(original_description,'')='','大千世界，无奇不有。我陈平安，唯有一剑，可搬山，倒海，降妖，镇魔，敕神，摘星，断江，摧城，开天！',original_description),
				updated_at=?
			WHERE id=?`, ts, novelID)
	}

	var legacyID sql.NullInt64
	_ = db.QueryRowContext(ctx, "SELECT legacy_story_id FROM novels WHERE id=?", novelID).Scan(&legacyID)

	type seedMirror struct {
		provider   string
		extID      string
		url        string
		cover      string
		chapters   int
		health     string
		note       string
		useLegacy  bool
	}
	mirrors := []seedMirror{
		// Live open & readable Pull-on-Read sources
		{"ptwxz", "8717", "https://www.ptwxz.com/bookinfo/8/8717.html", "https://www.piaotia.com/files/article/image/8/8717/8717s.jpg", 1298, "active", "Nguồn đọc trực tiếp Pull-on-Read (GB18030, đầy đủ dấu câu !?…)", false},
		{"qimao", "143170", "https://www.qimao.com/shuku/143170/", "https://cdn.qimao.com/bookimg/zww/upload/readerCover/306/916049_360x480.jpg", 1279, "active", "Nền tảng chính chủ miễn phí Qimao, văn bản Unicode chuẩn & bìa HD", false},
		{"zongheng", "672340", "https://book.zongheng.com/book/672340.html", "https://static.zongheng.com/upload/cover/dc/c7/dcc7cef70c18957708e45218ed6df2df1793358650934.jpeg", 1317, "vip_only", "Nhà xuất bản chính chủ (miễn phí chương đầu, các chương sau khóa VIP)", false},
		{"txt80", "txt9205", "https://www.txt80.cc/xuanhuan/2018/09/txt9205.html", "", 1093, "active", "Bản TXT đã lưu nén sẵn trên Cloudflare R2", true},
		// Preserved archived / blocked / dead / mismatched mirrors (kept with honest badges per user request)
		{"qidian", "1012261200", "https://www.qidian.com/book/1012261200/", "https://bookcover.yuewen.com/qdbimg/349573/1012261200/180", 1396, "blocked", "Khởi Điểm bật WAF chặn bot / khóa chương VIP", false},
		{"idejian", "13256174", "https://www.idejian.com/book/13256174", "", 1279, "blocked", "Chưởng Duyệt chặn bot HTTP 202", false},
		{"69shu", "51837", "https://www.69shuba.com/book/51837.htm", "", 1276, "blocked", "Đang bật Cloudflare JS Challenge", false},
		{"uukanshu", "61647", "https://www.uukanshu.com/b/61647/", "", 1172, "dead", "Tên miền uukanshu.com đã ngừng hoạt động (DNS chết)", false},
		{"69shuorg", "67001", "https://www.69shu.org/book_67001/", "", 1156, "mismatch", "ID truyện cũ đã đổi sang bộ khác", false},
		{"fanqie", "6555680503620439044", "https://fanqienovel.com/page/6555680503620439044", "", 1135, "blocked", "Cà Chua mã hóa font chống cào", false},
		{"youyoukanshu", "37171", "https://www.youyoukanshu.com/book/37171/", "", 1133, "dead", "Trang nguồn không phản hồi", false},
		{"38kanshu", "2820", "https://www.mijiashe.com/2820/", "", 1106, "dead", "Tên miền mijiashe.com đã ngừng hoạt động", false},
		{"uuxs", "14718", "https://www.uuxs.tw/ls/14_14718/", "", 1092, "dead", "Hết thời gian kết nối (Timeout)", false},
		{"yushubo", "34523", "https://www.yushubo.com/book_34523.html", "", 1025, "dead", "Lỗi chứng chỉ SSL trên máy chủ nguồn", false},
		{"biqubu", "202", "https://www.biqubu.com/book_202/", "", 1023, "dead", "Lỗi chứng chỉ SSL / ngừng hoạt động", false},
		{"xbiquge", "13810", "https://www.xbiquge.cc/book/13810/", "", 943, "mismatch", "ID truyện cũ đã gán sang bộ khác", false},
		{"dibaqu123", "42948", "https://www.dibaqu123.com/42/42948/", "", 903, "blocked", "Nguồn trả HTTP 403 Forbidden", false},
		{"xinshuhaige", "39035", "https://www.xinshuhaige.com/39035/", "", 900, "dead", "Trang nguồn trả nội dung rỗng", false},
		{"shubao45", "16002", "https://www.shubao45.com/16002/", "", 863, "mismatch", "ID truyện cũ đã gán sang bộ khác", false},
		{"yikanxiaoshuo", "4", "https://www.yikanxiaoshuo.com/0_4/", "", 852, "dead", "Máy chủ nguồn lỗi HTTP 502 Bad Gateway", false},
	}

	for _, m := range mirrors {
		var leg any
		if m.useLegacy && legacyID.Valid {
			leg = legacyID.Int64
		}
		_, _ = db.ExecContext(ctx, `
			INSERT INTO novel_sources (
				novel_id, provider, external_id, source_url, cover_url,
				chapter_count, health, health_note, legacy_story_id, last_checked_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE
				novel_id=VALUES(novel_id),
				source_url=VALUES(source_url),
				cover_url=IF(VALUES(cover_url)!='', VALUES(cover_url), cover_url),
				chapter_count=GREATEST(chapter_count, VALUES(chapter_count)),
				health=VALUES(health),
				health_note=VALUES(health_note),
				legacy_story_id=COALESCE(legacy_story_id, VALUES(legacy_story_id)),
				last_checked_at=VALUES(last_checked_at),
				updated_at=VALUES(updated_at)`,
			novelID, m.provider, m.extID, m.url, m.cover,
			m.chapters, m.health, m.note, leg, ts, ts)
	}

	_, _ = db.ExecContext(ctx, `
		UPDATE novels SET
			source_count=(SELECT COUNT(*) FROM novel_sources WHERE novel_id=?),
			best_chapter_count=(SELECT COALESCE(MAX(chapter_count),0) FROM novel_sources WHERE novel_id=? AND health IN ('active','vip_only'))
		WHERE id=?`, novelID, novelID, novelID)

	return novelID, nil
}

// UpsertNovelAndSource groups by normalized original_title, picks the cleanest HD cover,
// and attaches/updates the mirror inside novel_sources.
func UpsertNovelAndSource(ctx context.Context, db *sql.DB, meta *SourceMeta) (int64, int64, error) {
	origTitle := normalizeOrigTitle(meta.OriginalTitle)
	if origTitle == "" {
		return 0, 0, validation("Thiếu tên gốc truyện.")
	}
	ts := now()
	titleVI := capitalize(convert(origTitle))
	if titleVI == "" {
		titleVI = origTitle
	}
	authorVI := convertAuthor(meta.OriginalAuthor, 0)
	if authorVI == "" {
		authorVI = "Đang cập nhật"
	}
	genre := meta.Genre
	if genre == "" {
		genre = "Huyền huyễn"
	}
	status := meta.Status
	if status == "" {
		status = "Đang ra"
	}
	descVI := ""
	if strings.TrimSpace(meta.Description) != "" {
		descVI = convert(cut(strings.TrimSpace(meta.Description), 3000))
	}
	health := meta.Health
	if health == "" {
		health = "active"
	}

	var novelID int64
	var curCoverSource, curCoverURL string
	err := db.QueryRowContext(ctx,
		"SELECT id, cover_source, cover_url FROM novels WHERE original_title=? LIMIT 1",
		origTitle,
	).Scan(&novelID, &curCoverSource, &curCoverURL)
	if err == sql.ErrNoRows {
		res, ierr := db.ExecContext(ctx, `
			INSERT INTO novels (
				original_title, original_author, title, author, genre, status,
				original_description, description, cover_url, cover_source,
				best_chapter_count, source_count, read_count, audio_count,
				created_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,0,0,?,?)`,
			origTitle, cut(meta.OriginalAuthor, 155), cut(titleVI, 295), cut(authorVI, 195),
			cut(genre, 60), cut(status, 30),
			cut(meta.Description, 4000), cut(descVI, 4000),
			cut(meta.CoverURL, 1000), meta.Provider,
			meta.ChapterCount, 1, ts, ts)
		if ierr != nil {
			// Handle race on UNIQUE uq_novel_orig_title
			if err2 := db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title=? LIMIT 1", origTitle).Scan(&novelID); err2 != nil {
				return 0, 0, ierr
			}
		} else {
			novelID, _ = res.LastInsertId()
		}
	} else if err != nil {
		return 0, 0, err
	} else {
		// Upgrade HD cover if new provider has higher CoverRank (e.g. zongheng > qimao > tadu > ptwxz > txt80)
		if meta.CoverURL != "" && (curCoverURL == "" || coverRank(meta.Provider) > coverRank(curCoverSource)) {
			_, _ = db.ExecContext(ctx, "UPDATE novels SET cover_url=?, cover_source=?, updated_at=? WHERE id=?",
				cut(meta.CoverURL, 1000), meta.Provider, ts, novelID)
		}
		if meta.Description != "" {
			_, _ = db.ExecContext(ctx,
				"UPDATE novels SET original_description=IF(COALESCE(original_description,'')='',?,original_description), description=IF(COALESCE(description,'')='',?,description), updated_at=? WHERE id=?",
				cut(meta.Description, 4000), cut(descVI, 4000), ts, novelID)
		}
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, latest_chapter_title, health, health_note,
			last_checked_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			novel_id=VALUES(novel_id),
			source_url=VALUES(source_url),
			cover_url=IF(VALUES(cover_url)!='', VALUES(cover_url), cover_url),
			chapter_count=GREATEST(chapter_count, VALUES(chapter_count)),
			latest_chapter_title=IF(VALUES(latest_chapter_title)!='', VALUES(latest_chapter_title), latest_chapter_title),
			health=VALUES(health),
			health_note=VALUES(health_note),
			last_checked_at=VALUES(last_checked_at),
			updated_at=VALUES(updated_at)`,
		novelID, meta.Provider, meta.ExternalID, cut(meta.SourceURL, 500), cut(meta.CoverURL, 1000),
		meta.ChapterCount, cut(meta.LatestChapter, 250), health, cut(meta.HealthNote, 250), ts, ts)
	if err != nil {
		return novelID, 0, err
	}

	var sourceID int64
	_ = db.QueryRowContext(ctx, "SELECT id FROM novel_sources WHERE provider=? AND external_id=?", meta.Provider, meta.ExternalID).Scan(&sourceID)

	_, _ = db.ExecContext(ctx, `
		UPDATE novels SET
			source_count=(SELECT COUNT(*) FROM novel_sources WHERE novel_id=?),
			best_chapter_count=GREATEST(best_chapter_count, (SELECT COALESCE(MAX(chapter_count),0) FROM novel_sources WHERE novel_id=? AND health IN ('active','vip_only'))),
			updated_at=?
		WHERE id=?`, novelID, novelID, ts, novelID)

	return novelID, sourceID, nil
}

// EmbedURL implements crowdsourced URL embedding (POST /api/embed).
// Paste any supported Chinese novel URL -> extracts metadata, groups by original_title, returns novelId + sourceId.
func EmbedURL(ctx context.Context, db *sql.DB, rawURL string) (object, error) {
	parsed, ok := ParseNovelURL(rawURL)
	if !ok {
		return nil, validation("Liên kết chưa được hỗ trợ. Hỗ trợ link từ PTWXZ, Qimao, Tadu, Zongheng, TXT80, TXT520, ZXCS, SangTacViet và >25 trang truyện Trung.")
	}

	// Fast path: already in novel_sources?
	var existingNovelID, existingSourceID int64
	var existingTitle, existingHealth, existingNote string
	var existingChapters int
	err := db.QueryRowContext(ctx, `
		SELECT ns.novel_id, ns.id, n.title, ns.health, ns.health_note, ns.chapter_count
		FROM novel_sources ns JOIN novels n ON n.id = ns.novel_id
		WHERE ns.provider=? AND ns.external_id=? LIMIT 1`,
		parsed.Provider, parsed.ExternalID,
	).Scan(&existingNovelID, &existingSourceID, &existingTitle, &existingHealth, &existingNote, &existingChapters)
	if err == nil {
		return object{
			"novelId":  existingNovelID,
			"sourceId": existingSourceID,
			"provider": parsed.Provider,
			"title":    existingTitle,
			"chapters": existingChapters,
			"health":   existingHealth,
			"note":     existingNote,
			"existed":  true,
			"url":      fmt.Sprintf("/truyen/%d?source=%d", existingNovelID, existingSourceID),
		}, nil
	}

	prov, live := getLiveProvider(parsed.Provider)
	if !live {
		def, _ := getProviderDef(parsed.Provider)
		return nil, validation(fmt.Sprintf("Nguồn %s (%s) hiện ở trạng thái %s (%s). Anh hãy thử dán link của truyện này từ twkan.com, shuhaige.net, uukanshu.cc, czbooks.net, ptwxz.com, qimao.com hoặc tadu.com nhé!",
			def.Name, parsed.Provider, def.Kind, def.Note))
	}

	meta, err := prov.FetchMetadata(ctx, parsed.ExternalID, parsed.CanonicalURL)
	if err != nil {
		return nil, fmt.Errorf("không đọc được metadata từ %s: %w", parsed.Provider, err)
	}

	// Quick TOC peek (8s budget) for live Pull-on-Read sources so chapter count is immediately accurate
	if def, ok := getProviderDef(parsed.Provider); ok && def.PullSupported {
		tocCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		toc, terr := prov.FetchTOC(tocCtx, parsed.ExternalID, parsed.CanonicalURL)
		cancel()
		if terr == nil && len(toc) > 0 {
			meta.ChapterCount = len(toc)
			meta.LatestChapter = toc[len(toc)-1].OriginalTitle
			novelID, sourceID, uerr := UpsertNovelAndSource(ctx, db, meta)
			if uerr != nil {
				return nil, uerr
			}
			_ = saveSourceTOC(ctx, db, sourceID, toc)
			titleVI := capitalize(convert(meta.OriginalTitle))
			return object{
				"novelId":  novelID,
				"sourceId": sourceID,
				"provider": parsed.Provider,
				"title":    titleVI,
				"chapters": len(toc),
				"health":   meta.Health,
				"existed":  false,
				"url":      fmt.Sprintf("/truyen/%d?source=%d", novelID, sourceID),
			}, nil
		}
	}

	novelID, sourceID, err := UpsertNovelAndSource(ctx, db, meta)
	if err != nil {
		return nil, err
	}
	titleVI := capitalize(convert(meta.OriginalTitle))
	return object{
		"novelId":  novelID,
		"sourceId": sourceID,
		"provider": parsed.Provider,
		"title":    titleVI,
		"chapters": meta.ChapterCount,
		"health":   meta.Health,
		"existed":  false,
		"url":      fmt.Sprintf("/truyen/%d?source=%d", novelID, sourceID),
	}, nil
}

// saveSourceTOC batch-upserts Tier-1 Lazy TOC rows for a single novel_source.
func saveSourceTOC(ctx context.Context, db *sql.DB, sourceID int64, entries []TOCEntry) error {
	if len(entries) == 0 {
		return nil
	}
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const batchSize = 250
	for start := 0; start < len(entries); start += batchSize {
		end := min(start+batchSize, len(entries))
		chunk := entries[start:end]
		placeholders := make([]string, 0, len(chunk))
		args := make([]any, 0, len(chunk)*4)
		for _, e := range chunk {
			placeholders = append(placeholders, "(?,?,?,?)")
			args = append(args, sourceID, e.Seq, cut(e.ExternalID, 120), cut(e.OriginalTitle, 250))
		}
		upsertClause := ` ON DUPLICATE KEY UPDATE external_chapter_id=VALUES(external_chapter_id), original_title=VALUES(original_title)`
		if isSQLite() {
			upsertClause = ` ON CONFLICT(source_id, seq) DO UPDATE SET external_chapter_id=excluded.external_chapter_id, original_title=excluded.original_title`
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO source_chapters(source_id, seq, external_chapter_id, original_title) VALUES`+
				strings.Join(placeholders, ",")+upsertClause,
			args...)
		if err != nil {
			return err
		}
	}
	// Prune stale trailing chapters if upstream shortened
	_, _ = tx.ExecContext(ctx, "DELETE FROM source_chapters WHERE source_id=? AND seq>?", sourceID, len(entries))

	ts := now()
	latest := entries[len(entries)-1].OriginalTitle
	_, err = tx.ExecContext(ctx,
		"UPDATE novel_sources SET chapter_count=?, latest_chapter_title=?, toc_fetched_at=?, last_checked_at=?, updated_at=? WHERE id=?",
		len(entries), cut(latest, 250), ts, ts, ts, sourceID)
	if err != nil {
		return err
	}
	if isSQLite() {
		_, _ = tx.ExecContext(ctx, `
			UPDATE novels
			SET best_chapter_count = COALESCE(
				NULLIF((SELECT MAX(chapter_count) FROM novel_sources WHERE novel_id = novels.id AND toc_fetched_at > 0), 0),
				(SELECT MAX(chapter_count) FROM novel_sources WHERE novel_id = novels.id),
				?
			), updated_at = ?
			WHERE id = (SELECT novel_id FROM novel_sources WHERE id = ?)`, len(entries), ts, sourceID)
	} else {
		_, _ = tx.ExecContext(ctx, `
			UPDATE novels n
			JOIN novel_sources ns ON ns.novel_id = n.id
			SET n.best_chapter_count = COALESCE(
				NULLIF((SELECT MAX(chapter_count) FROM novel_sources WHERE novel_id = n.id AND toc_fetched_at > 0), 0),
				(SELECT MAX(chapter_count) FROM novel_sources WHERE novel_id = n.id),
				?
			), n.updated_at = ?
			WHERE ns.id = ?`, len(entries), ts, sourceID)
	}

	return tx.Commit()
}

// tocFetchLocks prevents thundering herd when multiple readers open the same uncached book simultaneously.
var tocFetchLocks sync.Map

func ensureSourceTOC(ctx context.Context, db *sql.DB, src novelSourceRow, forceRefresh bool) error {
	prov, ok := getLiveProvider(src.Provider)
	if !ok {
		return nil
	}
	def, _ := getProviderDef(src.Provider)
	if !def.PullSupported {
		return nil
	}
	if src.Health != "active" && src.Health != "vip_only" {
		return nil
	}

	var existing int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_chapters WHERE source_id=?", src.ID).Scan(&existing)
	stale := src.TOCFetchedAt == 0 || (now()-src.TOCFetchedAt) > lazyTOCTTL.Milliseconds()
	if existing > 0 && !stale && !forceRefresh {
		return nil
	}

	// Single-flight per sourceID
	muVal, _ := tocFetchLocks.LoadOrStore(src.ID, &sync.Mutex{})
	mu := muVal.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()

	// Double-check after acquiring lock
	if !forceRefresh {
		var fetchedAt int64
		_ = db.QueryRowContext(ctx, "SELECT toc_fetched_at FROM novel_sources WHERE id=?", src.ID).Scan(&fetchedAt)
		if fetchedAt > 0 && (now()-fetchedAt) <= lazyTOCTTL.Milliseconds() {
			var cnt int
			_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_chapters WHERE source_id=?", src.ID).Scan(&cnt)
			if cnt > 0 {
				return nil
			}
		}
	}

	fetchCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	endSpan := startObsSpan(ctx, "upstream.fetch_toc", "upstream", src.Provider)
	t0 := time.Now()
	entries, err := prov.FetchTOC(fetchCtx, src.ExternalID, src.SourceURL)
	obs.recordProviderCall(src.Provider, "toc", time.Since(t0), err, false)
	endSpan("", err)
	if err != nil {
		// If we already had cached chapters, keep serving them gracefully!
		if existing > 0 {
			return nil
		}
		return err
	}
	return saveSourceTOC(ctx, db, src.ID, entries)
}

type novelSourceRow struct {
	ID                 int64
	NovelID            int64
	Provider           string
	ExternalID         string
	SourceURL          string
	CoverURL           string
	ChapterCount       int
	LatestChapterTitle string
	Health             string
	HealthNote         string
	LegacyStoryID      sql.NullInt64
	TOCFetchedAt       int64
}

func healthRank(h string) int {
	switch h {
	case "active":
		return 0
	case "vip_only":
		return 1
	case "blocked":
		return 2
	case "mismatch":
		return 3
	case "dead":
		return 4
	default:
		return 5
	}
}

// providerSpeedTier prioritizes fast, low-latency mirrors from Singapore EC2 when chapter counts are comparable.
func providerSpeedTier(provider string) int {
	switch provider {
	case "ptwxz", "uukanshu", "czbooks", "biquge365", "sto55", "shuhaige", "trxs":
		return 2
	case "qimao", "zongheng", "tadu", "17k", "ttshu8", "quanben":
		return 1
	default:
		return 0
	}
}

func sortNovelSources(list []novelSourceRow) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if ha, hb := healthRank(a.Health), healthRank(b.Health); ha != hb {
			return ha < hb
		}
		da, _ := getProviderDef(a.Provider)
		dbDef, _ := getProviderDef(b.Provider)
		pullA := (da.Enabled && da.PullSupported) || a.LegacyStoryID.Valid
		pullB := (dbDef.Enabled && dbDef.PullSupported) || b.LegacyStoryID.Valid
		if pullA != pullB {
			return pullA
		}
		if a.ChapterCount != b.ChapterCount {
			return a.ChapterCount > b.ChapterCount
		}
		if sa, sb := providerSpeedTier(a.Provider), providerSpeedTier(b.Provider); sa != sb {
			return sa > sb
		}
		if da.CoverRank != dbDef.CoverRank {
			return da.CoverRank > dbDef.CoverRank
		}
		return a.ID < b.ID
	})
}

func loadNovelSources(ctx context.Context, db *sql.DB, novelID int64) ([]novelSourceRow, error) {
	rs, err := db.QueryContext(ctx, `
		SELECT id, novel_id, provider, external_id, source_url, cover_url,
		       chapter_count, latest_chapter_title, health, health_note,
		       legacy_story_id, toc_fetched_at
		FROM novel_sources
		WHERE novel_id=?
		ORDER BY id ASC`, novelID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var list []novelSourceRow
	for rs.Next() {
		var s novelSourceRow
		if err := rs.Scan(&s.ID, &s.NovelID, &s.Provider, &s.ExternalID, &s.SourceURL, &s.CoverURL,
			&s.ChapterCount, &s.LatestChapterTitle, &s.Health, &s.HealthNote,
			&s.LegacyStoryID, &s.TOCFetchedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	sortNovelSources(list)
	return list, nil
}

func pickNovelSource(sources []novelSourceRow, preferredID int64) (novelSourceRow, bool) {
	if len(sources) == 0 {
		return novelSourceRow{}, false
	}
	if preferredID > 0 {
		for _, s := range sources {
			if s.ID == preferredID {
				return s, true
			}
		}
	}
	// Prefer an active pullable source that ALREADY has a warm cached TOC (within 85% of max chapter count)
	// so opening the book serves the full TOC in 0ms without scraping!
	maxCh := 0
	for _, s := range sources {
		if s.Health == "active" && s.ChapterCount > maxCh {
			maxCh = s.ChapterCount
		}
	}
	for _, s := range sources {
		if s.Health == "active" && s.TOCFetchedAt > 0 {
			def, _ := getProviderDef(s.Provider)
			if (def.Enabled && def.PullSupported) || s.LegacyStoryID.Valid {
				if maxCh == 0 || s.ChapterCount*100 >= maxCh*85 {
					return s, true
				}
			}
		}
	}
	// Next prefer active fast pullable source
	for _, s := range sources {
		if s.Health == "active" {
			def, _ := getProviderDef(s.Provider)
			if (def.Enabled && def.PullSupported) || s.LegacyStoryID.Valid {
				return s, true
			}
		}
	}
	return sources[0], true
}

func providerDisplayName(id string) string {
	if id == "local" {
		return "Thong Thả"
	}
	if def, ok := getProviderDef(id); ok && def.Name != "" {
		return def.Name
	}
	return id
}

func startBookMetadata(ctx context.Context, prov NovelProvider, src novelSourceRow) <-chan *SourceMeta {
	result := make(chan *SourceMeta, 1)
	go func() {
		defer close(result)
		fetchCtx, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
		defer cancel()
		endSpan := startObsSpan(ctx, "upstream.fetch_meta", "upstream", src.Provider)
		t0 := time.Now()
		meta, err := prov.FetchMetadata(fetchCtx, src.ExternalID, src.SourceURL)
		obs.recordProviderCall(src.Provider, "meta", time.Since(t0), err, false)
		endSpan("", err)
		if err == nil {
			result <- meta
		}
	}()
	return result
}

// ensureNovelTOCWithHedge loads activeSrc's TOC, and if activeSrc is unindexed (first visit)
// and hasn't answered within 1.8s when alternate active mirrors exist, races a fast mirror in parallel!
func ensureNovelTOCWithHedge(ctx context.Context, db *sql.DB, activeSrc novelSourceRow, sources []novelSourceRow, allowHedge, forceRefresh bool) (novelSourceRow, error) {
	if !allowHedge || forceRefresh || activeSrc.TOCFetchedAt > 0 {
		err := ensureSourceTOC(ctx, db, activeSrc, forceRefresh)
		return activeSrc, err
	}
	var altSrc *novelSourceRow
	for i := range sources {
		s := sources[i]
		if s.ID == activeSrc.ID || s.Health != "active" {
			continue
		}
		def, _ := getProviderDef(s.Provider)
		if def.Enabled && def.PullSupported {
			cp := s
			altSrc = &cp
			break
		}
	}
	if altSrc == nil {
		err := ensureSourceTOC(ctx, db, activeSrc, false)
		return activeSrc, err
	}

	type tocRes struct {
		src novelSourceRow
		err error
	}
	ch := make(chan tocRes, 2)
	go func() {
		ch <- tocRes{src: activeSrc, err: ensureSourceTOC(ctx, db, activeSrc, false)}
	}()

	timer := time.NewTimer(1800 * time.Millisecond)
	defer timer.Stop()

	select {
	case r1 := <-ch:
		if r1.err == nil {
			return r1.src, nil
		}
		// Primary errored quickly -> immediately try alternate mirror!
		err2 := ensureSourceTOC(ctx, db, *altSrc, false)
		if err2 == nil {
			return *altSrc, nil
		}
		return activeSrc, r1.err
	case <-timer.C:
		// Primary is slow (>1.8s) -> launch hedged request on fast mirror in parallel!
		go func(alt novelSourceRow) {
			ch <- tocRes{src: alt, err: ensureSourceTOC(ctx, db, alt, false)}
		}(*altSrc)
		rFirst := <-ch
		if rFirst.err == nil {
			return rFirst.src, nil
		}
		rSecond := <-ch
		if rSecond.err == nil {
			return rSecond.src, nil
		}
		return activeSrc, rFirst.err
	case <-ctx.Done():
		return activeSrc, ctx.Err()
	}
}

// Small bounded RAM cache for translated TOC chapter-title lists (factual seq + title ONLY, zero chapter body!).
// Eliminates re-translating 3,000+ Chinese chapter titles on CPU across ?fast=1 and repeat book opens (300ms -> 0.2ms!).
type tocTitleCacheEntry struct {
	fetchedAt int64
	dictVer   int
	rows      []map[string]any
}

var (
	tocTitleCacheMu  sync.RWMutex
	tocTitleCacheMap = make(map[int64]tocTitleCacheEntry, 64)
)

func loadTranslatedSourceTOC(ctx context.Context, db *sql.DB, sourceID, tocFetchedAt int64, storyDictID int) ([]map[string]any, error) {
	dictOverridesMu.RLock()
	dVer := len(globalOverrides) + len(storyOverrides[storyDictID])
	dictOverridesMu.RUnlock()

	if tocFetchedAt > 0 {
		tocTitleCacheMu.RLock()
		if hit, ok := tocTitleCacheMap[sourceID]; ok && hit.fetchedAt == tocFetchedAt && hit.dictVer == dVer {
			tocTitleCacheMu.RUnlock()
			obs.caches.TOCHits.Add(1)
			startObsSpan(ctx, "cache.toc_titles", "cache", fmt.Sprintf("%d chapters", len(hit.rows)))("hit", nil)
			return hit.rows, nil
		}
		tocTitleCacheMu.RUnlock()
		obs.caches.TOCMisses.Add(1)
	}

	chRows, cerr := rows(ctx, db, `
		SELECT seq AS id, original_title AS title, r2_cached AS cached, 'ok' AS quality
		FROM source_chapters WHERE source_id=? ORDER BY seq`, sourceID)
	if cerr != nil {
		return nil, cerr
	}
	for _, ch := range chRows {
		t := str(ch["title"])
		if hasHan(t) {
			ch["title"] = titleVIWithStory(t, storyDictID)
		}
	}
	if tocFetchedAt > 0 && len(chRows) > 0 {
		tocTitleCacheMu.Lock()
		if len(tocTitleCacheMap) >= 64 {
			for k := range tocTitleCacheMap {
				delete(tocTitleCacheMap, k)
				break
			}
		}
		tocTitleCacheMap[sourceID] = tocTitleCacheEntry{
			fetchedAt: tocFetchedAt,
			dictVer:   dVer,
			rows:      chRows,
		}
		tocTitleCacheMu.Unlock()
	}
	return chRows, nil
}

// GetNovelDetail serves GET /api/books/{id}?source={sid}&refresh=1 using the 3-tier schema.
func GetNovelDetail(ctx context.Context, db *sql.DB, novelID, preferredSourceID int64, forceRefresh bool) (object, error) {
	return GetNovelDetailMode(ctx, db, novelID, preferredSourceID, forceRefresh, false, false)
}

// GetNovelDetailMode supports:
// - fastSnapshot=true (?fast=1): returns pure local SQLite metadata + cached TOC in ~2-10ms with ZERO upstream HTTP calls!
// - metaOnly=true (?meta=1): fetches ONLY ephemeral RAM synopsis when ?fast=1 already delivered the full cached TOC (avoids sending 3,000 chapters twice!).
func GetNovelDetailMode(ctx context.Context, db *sql.DB, novelID, preferredSourceID int64, forceRefresh, fastSnapshot, metaOnly bool) (object, error) {
	var (
		id, createdAt, updatedAt                             int64
		origTitle, origAuthor, title, author, genre, status  string
		origDesc, desc, coverURL, coverSource                string
		bestChapters, sourceCount, readCount, audioCount     int
		legacyStoryID                                        sql.NullInt64
	)
	err := db.QueryRowContext(ctx, `
		SELECT id, original_title, original_author, title, author, genre, status,
		       COALESCE(original_description,''), COALESCE(description,''),
		       cover_url, cover_source, best_chapter_count, source_count,
		       read_count, audio_count, legacy_story_id, created_at, updated_at
		FROM novels WHERE id=?`, novelID).Scan(
		&id, &origTitle, &origAuthor, &title, &author, &genre, &status,
		&origDesc, &desc, &coverURL, &coverSource, &bestChapters, &sourceCount,
		&readCount, &audioCount, &legacyStoryID, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	storyDictID := int(id)
	if legacyStoryID.Valid {
		storyDictID = int(legacyStoryID.Int64)
	}

	// Layer 2: Check rights_blacklist
	blocked, rightsHolder, officialURL := isRightsBlocked(ctx, db, id, origTitle, title)

	// Layer 4: Zero-Storage factual metadata (no copied synopsis, no local cover binary, no audio; keep external cover_url string)
	desc = ""
	coverURL = strings.TrimSpace(coverURL)
	hasLocalCover := 0
	audioCount = 0

	sources, err := loadNovelSources(ctx, db, id)
	if err != nil {
		return nil, err
	}
	if coverURL == "" {
		for _, s := range sources {
			if strings.TrimSpace(s.CoverURL) != "" {
				coverURL = strings.TrimSpace(s.CoverURL)
				break
			}
		}
	}
	if blocked {
		coverURL = ""
	}
	activeSrc, hasSrc := pickNovelSource(sources, preferredSourceID)

	// Overlap the two independent upstream reads (skipped completely in ?fast=1 instant snapshot mode!).
	var metadata <-chan *SourceMeta
	if !fastSnapshot && !blocked && allowServerStream() && hasSrc && activeSrc.Health == "active" {
		if prov, ok := getLiveProvider(activeSrc.Provider); ok {
			metadata = startBookMetadata(ctx, prov, activeSrc)
		}
	}

	chapters := []map[string]any{}
	var tocErrMsg string
	if hasSrc && !metaOnly {
		def, _ := getProviderDef(activeSrc.Provider)
		if def.PullSupported && (activeSrc.Health == "active" || activeSrc.Health == "vip_only") {
			if !fastSnapshot {
				pickedSrc, terr := ensureNovelTOCWithHedge(ctx, db, activeSrc, sources, preferredSourceID == 0, forceRefresh)
				if terr != nil {
					tocErrMsg = terr.Error()
				} else {
					activeSrc = pickedSrc
					_ = db.QueryRowContext(ctx, "SELECT chapter_count, toc_fetched_at FROM novel_sources WHERE id=?", activeSrc.ID).Scan(&activeSrc.ChapterCount, &activeSrc.TOCFetchedAt)
				}
			}
			if chRows, cerr := loadTranslatedSourceTOC(ctx, db, activeSrc.ID, activeSrc.TOCFetchedAt, storyDictID); cerr == nil {
				chapters = chRows
			}
		} else if activeSrc.LegacyStoryID.Valid {
			chRows, cerr := rows(ctx, db, `
				SELECT seq AS id, title, active_audio AS audio, quality, source_number
				FROM chapters WHERE story_id=? AND published=1 ORDER BY seq`, activeSrc.LegacyStoryID.Int64)
			if cerr == nil {
				for _, ch := range chRows {
					t := str(ch["title"])
					if hasHan(t) {
						ch["title"] = titleVIWithStory(t, storyDictID)
					} else if strings.Contains(t, "{") {
						ch["title"] = reBraceChoice.ReplaceAllString(t, "$1")
					}
				}
				chapters = chRows
			}
		}
	}

	// Build public sources array
	srcJSON := make([]object, 0, len(sources))
	for _, s := range sources {
		def, _ := getProviderDef(s.Provider)
		cnt := s.ChapterCount
		if hasSrc && s.ID == activeSrc.ID && len(chapters) > 0 {
			cnt = len(chapters)
		}
		srcJSON = append(srcJSON, object{
			"id":           s.ID,
			"provider":     s.Provider,
			"name":         providerDisplayName(s.Provider),
			"externalId":   s.ExternalID,
			"sourceUrl":    s.SourceURL,
			"chapterCount": cnt,
			"health":       s.Health,
			"healthNote":   s.HealthNote,
			"pullable":     def.PullSupported || s.LegacyStoryID.Valid,
			"tocFetchedAt": s.TOCFetchedAt,
		})
	}

	// Ephemeral RAM-only synopsis: NEVER persisted in DB; fetched on book open, safety-filtered in RAM, returned raw for client translation.
	ephemeralDesc := ""
	if metadata != nil {
		if meta := <-metadata; meta != nil {
			// Persist accurate numeric stats (e.g. Qimao views & popularity) without storing synopsis/cover
			if meta.WordCount > 0 || meta.SourceViews > 0 || meta.SourceLikes > 0 || meta.SourcePopularity > 0 || meta.Rating > 0 {
				go func(nid int64, wc, vw, lk, pop int64, rt float64) {
					bgCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
					defer c()
					if isSQLite() {
						sqliteWriteMu.Lock()
						_, _ = db.ExecContext(bgCtx, `UPDATE novels SET
							word_count = MAX(word_count, ?),
							source_views = MAX(source_views, ?),
							source_likes = MAX(source_likes, ?),
							source_popularity = MAX(source_popularity, ?),
							rating = MAX(rating, ?)
							WHERE id = ?`, wc, vw, lk, pop, rt, nid)
						sqliteWriteMu.Unlock()
					} else {
						_, _ = db.ExecContext(bgCtx, `UPDATE novels SET
							word_count = GREATEST(word_count, ?),
							source_views = GREATEST(source_views, ?),
							source_likes = GREATEST(source_likes, ?),
							source_popularity = GREATEST(source_popularity, ?),
							rating = GREATEST(rating, ?)
							WHERE id = ?`, wc, vw, lk, pop, rt, nid)
					}
				}(id, meta.WordCount, meta.SourceViews, meta.SourceLikes, meta.SourcePopularity, meta.Rating)
			}
			if strings.TrimSpace(meta.Description) != "" {
				rawDesc := cut(strings.TrimSpace(meta.Description), 3000)
				if isBad, reason := checkContentSafety(origTitle + "\n" + title + "\n" + rawDesc); isBad {
					recordComplianceBlock(ctx, db, reason, 1)
					go quarantineNovelAuto(context.Background(), db, id, origTitle, title, reason, "Bộ lọc Văn án RAM")
					blocked = true
					rightsHolder = "Bộ lọc An toàn RAM"
				} else {
					ephemeralDesc = rawDesc
				}
			}
		}
	}
	// Tier 2b: Check each of the first 25 chapter titles INDIVIDUALLY (never concatenate into one soft-score bucket,
	// so unrelated harmless words across different chapters cannot cause false positives on clean books).
	if !blocked && len(chapters) > 0 {
		limit := len(chapters)
		if limit > 25 {
			limit = 25
		}
		for i := 0; i < limit; i++ {
			chTitle := str(chapters[i]["title"])
			if chTitle == "" {
				continue
			}
			if isBad, reason := checkContentSafety(chTitle); isBad {
				recordComplianceBlock(ctx, db, reason, 1)
				go quarantineNovelAuto(context.Background(), db, id, origTitle, title, reason, "Bộ lọc Mục lục RAM")
				blocked = true
				ephemeralDesc = ""
				rightsHolder = "Bộ lọc An toàn RAM"
				break
			}
		}
	}

	// If novel is blocked/quarantined (safety or copyright), strip chapters, sources & synopsis completely
	if blocked {
		chapters = []object{}
		srcJSON = []object{}
		ephemeralDesc = ""
		bestChapters = 0
	}

	out := object{
		"id":                   id,
		"title":                title,
		"author":               author,
		"originalTitle":        origTitle,
		"hanvietTitle":         NovelHanVietTitle(origTitle, title),
		"genre":                genre,
		"status":               status,
		"description":          desc,
		"ephemeralDescription": ephemeralDesc,
		"cover":                coverURL,
		"hasCover":             hasLocalCover,
		"total":                len(chapters),
		"bestTotal":            max(bestChapters, len(chapters)),
		"audioCount":           audioCount,
		"reads":                readCount,
		"sourceCount":          len(sources),
		"sources":              srcJSON,
		"chapters":             chapters,
		"created_at":           createdAt,
		"updated_at":           updatedAt,
		"rightsBlocked":        blocked,
		"rightsHolder":         rightsHolder,
		"officialUrl":          officialURL,
		"streamAllowed":        allowServerStream() && !blocked,
		"hydrating":            fastSnapshot && !blocked,
	}
	if hasSrc {
		out["activeSourceId"] = activeSrc.ID
		out["activeSource"] = object{
			"id":           activeSrc.ID,
			"provider":     activeSrc.Provider,
			"name":         providerDisplayName(activeSrc.Provider),
			"health":       activeSrc.Health,
			"healthNote":   activeSrc.HealthNote,
			"tocFetchedAt": activeSrc.TOCFetchedAt,
			"tocError":     tocErrMsg,
		}
	}
	return out, nil
}

// pullChapterFromSource serves chapter `seq` from a single novel_source strictly in RAM (Zero-Storage).
// Never reads/writes R2 or DB chapter bodies; runs RAM Content Safety Firewall; returns raw Chinese text for client-side translation.
func pullChapterFromSource(ctx context.Context, db *sql.DB, src novelSourceRow, seq, storyDictID int, _ bool, _ bool) (any, string, error) {
	if !allowServerStream() {
		return nil, "", errStreamDisabled
	}
	def, _ := getProviderDef(src.Provider)

	// Path A: Only native local stories (never legacy pirated TXT bundles)
	if src.Provider == "local" && src.LegacyStoryID.Valid {
		legacyPath := fmt.Sprintf("/api/books/%d/%d", src.LegacyStoryID.Int64, seq)
		res, err := book(ctx, db, legacyPath, false, false)
		if err == nil {
			if obj, ok := res.(object); ok {
				obj["sourceId"] = src.ID
				obj["provider"] = src.Provider
				obj["cached"] = false
			}
		}
		return res, "", err
	}

	// Path B: Non-readable dead/blocked/VIP source (Layer 3: never bypass VIP/blocked)
	if src.Health != "active" {
		return nil, "", fmt.Errorf("nguồn %s ở trạng thái %s (không tự động vượt rào)", src.Provider, src.Health)
	}

	// Path C: Zero-Storage RAM-Only Pull-on-Read!
	if !def.Enabled || !def.PullSupported {
		return nil, "", fmt.Errorf("nguồn %s đã tắt theo chính sách tuân thủ", src.Provider)
	}
	prov, ok := getLiveProvider(src.Provider)
	if !ok {
		return nil, "", sql.ErrNoRows
	}

	var chExtID, origTitle string
	err := db.QueryRowContext(ctx,
		"SELECT external_chapter_id, original_title FROM source_chapters WHERE source_id=? AND seq=?",
		src.ID, seq,
	).Scan(&chExtID, &origTitle)
	if err == sql.ErrNoRows {
		if terr := ensureSourceTOC(ctx, db, src, false); terr != nil {
			return nil, "", terr
		}
		err = db.QueryRowContext(ctx,
			"SELECT external_chapter_id, original_title FROM source_chapters WHERE source_id=? AND seq=?",
			src.ID, seq,
		).Scan(&chExtID, &origTitle)
	}
	if err != nil {
		return nil, "", err
	}

	// Pull single chapter strictly into RAM — zero DB storage, zero R2 cache!
	fetchCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	endFetch := startObsSpan(ctx, "upstream.fetch_chapter", "upstream", fmt.Sprintf("%s ch.%d", src.Provider, seq))
	tFetch := time.Now()
	body, ferr := prov.FetchChapter(fetchCtx, src.ExternalID, src.SourceURL, chExtID)
	obs.recordProviderCall(src.Provider, "chapter", time.Since(tFetch), ferr, false)
	endFetch("", ferr)
	cancel()
	if ferr != nil {
		return nil, origTitle, ferr
	}
	rawBody := cleanAudioChapterText(body)
	if utf8.RuneCountInString(rawBody) < 10 {
		return nil, origTitle, validation("Nội dung chương sau khi lọc quảng cáo quá ngắn.")
	}

	// Layer 1 + Tier 3: RAM Content Safety Firewall (sovereignty + explicit 18+ filter + auto-quarantine)
	endSafe := startObsSpan(ctx, "safety.firewall", "safety", fmt.Sprintf("%d chars", utf8.RuneCountInString(rawBody)))
	if blocked, reason := checkContentSafety(origTitle + "\n" + rawBody); blocked {
		endSafe("error", errContentBlocked)
		recordComplianceBlock(ctx, db, reason, 1)
		go recordChapterSafetyHit(context.Background(), db, src.NovelID, seq, origTitle, "", reason)
		return nil, origTitle, errContentBlocked
	}
	endSafe("ok", nil)

	// Layer 6: Always return original raw Chinese text; translation runs opt-in on user's device.
	res := object{
		"id":        seq,
		"page":      fmt.Sprintf("ns%dc%d", src.ID, seq),
		"title":     origTitle,
		"body":      rawBody,
		"quality":   "ok",
		"engine":    "raw",
		"sourceId":  src.ID,
		"provider":  src.Provider,
		"cached":    false,
		"ephemeral": true,
	}
	return res, origTitle, nil
}

// GetNovelChapter serves GET /api/books/{id}/{seq}?source={sid}
// Strictly Zero-Storage RAM-only, runs Rights Blacklist + Content Safety Firewall, returns raw Chinese text.
func GetNovelChapter(ctx context.Context, db *sql.DB, novelID int64, seq int, preferredSourceID int64, vi, withTokens bool) (any, error) {
	// Emergency 1-second kill-switch
	if !allowServerStream() {
		return object{
			"id":      seq,
			"page":    fmt.Sprintf("n%dc%d", novelID, seq),
			"title":   fmt.Sprintf("Chương %d", seq),
			"body":    "",
			"quality": "stream_disabled",
			"engine":  "raw",
			"note":    errStreamDisabled.Error(),
		}, nil
	}

	var legacyStoryID sql.NullInt64
	var origTitleMeta, titleMeta string
	_ = db.QueryRowContext(ctx, "SELECT legacy_story_id, COALESCE(original_title,''), COALESCE(title,'') FROM novels WHERE id=?", novelID).Scan(&legacyStoryID, &origTitleMeta, &titleMeta)

	// Layer 2: Rights Blacklist check before any upstream fetch
	if blocked, holder, officialURL := isRightsBlocked(ctx, db, novelID, origTitleMeta, titleMeta); blocked {
		msg := errRightsBlocked.Error()
		if holder != "" {
			msg = fmt.Sprintf("Tác phẩm đang thuộc diện hạn chế theo yêu cầu bảo vệ bản quyền từ %s.", holder)
		}
		if officialURL != "" {
			msg += " Vui lòng đọc tại kênh chính thức: " + officialURL
		}
		return nil, fmt.Errorf("%w: %s", errRightsBlocked, msg)
	}

	sources, err := loadNovelSources(ctx, db, novelID)
	if err != nil {
		return nil, err
	}
	if len(sources) == 0 {
		return nil, sql.ErrNoRows
	}
	activeSrc, _ := pickNovelSource(sources, preferredSourceID)

	storyDictID := int(novelID)
	if legacyStoryID.Valid {
		storyDictID = int(legacyStoryID.Int64)
	}

	if !withTokens && novelID > 0 {
		go func(nid int64, lid sql.NullInt64) {
			qCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, _ = db.ExecContext(qCtx, "UPDATE novels SET read_count=read_count+1 WHERE id=?", nid)
			if lid.Valid {
				_, _ = db.ExecContext(qCtx, "UPDATE stories SET read_count=COALESCE(read_count,0)+1 WHERE id=?", lid.Int64)
			}
		}(novelID, legacyStoryID)
	}

	// Non-readable dead/blocked source when explicitly selected and no failover requested
	if activeSrc.Health != "active" && activeSrc.Health != "vip_only" {
		// Try auto-failover to an active mirror first if user didn't force this dead mirror
		if preferredSourceID == 0 {
			for _, alt := range sources {
				if alt.ID == activeSrc.ID || alt.Health != "active" {
					continue
				}
				altDef, _ := getProviderDef(alt.Provider)
				if !altDef.PullSupported && !alt.LegacyStoryID.Valid {
					continue
				}
				if res, _, ferr := pullChapterFromSource(ctx, db, alt, seq, storyDictID, vi, withTokens); ferr == nil {
					if obj, ok := res.(object); ok {
						obj["failoverFrom"] = activeSrc.Provider
					}
					return res, nil
				}
			}
		}
		return object{
			"id":       seq,
			"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
			"title":    fmt.Sprintf("Chương %d", seq),
			"body":     "",
			"quality":  activeSrc.Health,
			"sourceId": activeSrc.ID,
			"provider": activeSrc.Provider,
			"note":     activeSrc.HealthNote,
		}, nil
	}

	// Primary attempt
	res, origTitle, primaryErr := pullChapterFromSource(ctx, db, activeSrc, seq, storyDictID, false, false)
	if primaryErr == nil {
		return res, nil
	}
	if errors.Is(primaryErr, errContentBlocked) || errors.Is(primaryErr, errRightsBlocked) {
		return nil, primaryErr
	}

	// Auto-Failover: on upstream fetch error, seamlessly try the next active pullable mirror!
	for _, alt := range sources {
		if alt.ID == activeSrc.ID || alt.Health != "active" {
			continue
		}
		altDef, _ := getProviderDef(alt.Provider)
		if !altDef.Enabled || !altDef.PullSupported {
			continue
		}
		if altRes, _, altErr := pullChapterFromSource(ctx, db, alt, seq, storyDictID, false, false); altErr == nil {
			obs.recordProviderCall(alt.Provider, "chapter", 0, nil, true)
			startObsSpan(ctx, "upstream.failover", "upstream", activeSrc.Provider+" -> "+alt.Provider)("failover", nil)
			if obj, ok := altRes.(object); ok {
				obj["failoverFrom"] = activeSrc.Provider
			}
			return altRes, nil
		} else if errors.Is(altErr, errContentBlocked) {
			return nil, altErr
		}
	}

	// All mirrors failed — return graceful VIP or error payload
	displayTitle := fmt.Sprintf("Chương %d", seq)
	if origTitle != "" {
		displayTitle = titleVIWithStory(origTitle, storyDictID)
	}
	if errors.Is(primaryErr, errVIPChapter) {
		return object{
			"id":       seq,
			"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
			"title":    displayTitle,
			"body":     "",
			"quality":  "vip",
			"sourceId": activeSrc.ID,
			"provider": activeSrc.Provider,
			"note":     fmt.Sprintf("Chương này bị khóa VIP trên nguồn %s. Vui lòng quay lại trang truyện và chọn nguồn miễn phí khác.", providerDisplayName(activeSrc.Provider)),
		}, nil
	}
	if errors.Is(primaryErr, sql.ErrNoRows) {
		return nil, sql.ErrNoRows
	}
	return object{
		"id":       seq,
		"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
		"title":    displayTitle,
		"body":     "",
		"quality":  "error",
		"sourceId": activeSrc.ID,
		"provider": activeSrc.Provider,
		"note":     fmt.Sprintf("Nguồn %s tạm thời không trả được chương này (%v). Hãy thử lại sau hoặc chọn nguồn khác ở trang truyện.", providerDisplayName(activeSrc.Provider), primaryErr),
	}, nil
}

// ListUnifiedLibrary serves GET /api/library directly from the normalized `novels` table.
func ListUnifiedLibrary(ctx context.Context, db *sql.DB, p url.Values) (object, error) {
	q := clean(p.Get("q"), 150)
	genreFilter := clean(p.Get("genre"), 100)
	if genreFilter == "all" {
		genreFilter = ""
	}
	statusFilter := strings.TrimSpace(clean(p.Get("status"), 32))
	formatFilter := p.Get("format")
	sizeFilter := p.Get("size")
	minChapters, _ := strconv.Atoi(p.Get("minChapters"))
	maxChapters, _ := strconv.Atoi(p.Get("maxChapters"))
	if minChapters < 0 {
		minChapters = 0
	}
	if maxChapters < 0 {
		maxChapters = 0
	}
	sortBy := p.Get("sort")

	genres := getCachedGenres(ctx, db)

	// Fast Zero-Compromise Full-Corpus SQLite Search: streams ALL FTS5 rowids + filters/sorts in RAM (~42MB)
	// so broad queries ("kiếm", "đế bá", "tiên") return 100% REAL totals (18k-109k+) and ALL pages in ~15-35ms!
	if q != "" && isSQLite() {
		if res, ok, serr := executeSQLiteFullSearch(ctx, db, p, q, genreFilter, statusFilter, formatFilter, sizeFilter, minChapters, maxChapters, sortBy, genres); serr != nil {
			return nil, serr
		} else if ok {
			return res, nil
		}
	}

	var terms []string
	var args []any
	usedPrefix := false
	if q != "" {
		if isSQLite() {
			candIDs, ferr := resolveSQLiteSearchIDs(ctx, db, q)
			if ferr != nil {
				return nil, ferr
			}
			if len(candIDs) == 0 {
				return object{"total": 0, "page": 1, "pages": 1, "genres": genres, "items": []map[string]any{}}, nil
			}
			ph := make([]string, len(candIDs))
			for i, cid := range candIDs {
				ph[i] = "?"
				args = append(args, cid)
			}
			terms = append(terms, "n.id IN ("+strings.Join(ph, ",")+")")
		} else {
			// Stage 1: B-Tree index_merge prefix search (idx_novel_title + idx_novel_author + uq_novel_orig_title + idx_novel_orig_author -> ~2ms!)
			pv := prefixLike(q)
			terms = append(terms, "(n.title LIKE ? ESCAPE '!' OR n.author LIKE ? ESCAPE '!' OR n.original_title LIKE ? ESCAPE '!' OR n.original_author LIKE ? ESCAPE '!')")
			args = append(args, pv, pv, pv, pv)
			usedPrefix = true
		}
	}
	// Always exclude archived junshi (Quân sự, lịch sử) from public library pagination & results.
	terms = append(terms, "n.genre != 'Quân sự, lịch sử'")
	if genreFilter != "" {
		terms = append(terms, "n.genre=?")
		args = append(args, genreFilter)
	}
	switch strings.ToLower(statusFilter) {
	case "completed", "done", "full", "hoàn thành":
		terms = append(terms, "n.status=?")
		args = append(args, "Hoàn thành")
	case "ongoing", "đang ra":
		terms = append(terms, "n.status=?")
		args = append(args, "Đang ra")
	default:
		// "new" (Tân thư nổi bật) automatically focuses on active newer series (30..450 chapters)
		// Backed by composite indexes idx_novel_status_ch & idx_novel_status_trend.
		if sortBy == "new" && minChapters == 0 && maxChapters == 0 {
			terms = append(terms, "n.status='Đang ra' AND n.best_chapter_count BETWEEN 30 AND 450")
		} else if sortBy == "classic" {
			terms = append(terms, "n.status='Hoàn thành' AND n.best_chapter_count >= 150")
		}
	}
	switch formatFilter {
	case "audio":
		terms = append(terms, "n.audio_count > 0")
	case "ready":
		terms = append(terms, "(n.best_chapter_count > 0 OR n.source_count > 0)")
	case "text":
		terms = append(terms, "((n.best_chapter_count > 0 OR n.source_count > 0) AND n.audio_count = 0)")
	}
	if minChapters > 0 && maxChapters > 0 {
		if minChapters > maxChapters {
			minChapters, maxChapters = maxChapters, minChapters
		}
		terms = append(terms, "n.best_chapter_count BETWEEN ? AND ?")
		args = append(args, minChapters, maxChapters)
	} else if minChapters > 0 {
		terms = append(terms, "n.best_chapter_count >= ?")
		args = append(args, minChapters)
	} else if maxChapters > 0 {
		terms = append(terms, "n.best_chapter_count BETWEEN 1 AND ?")
		args = append(args, maxChapters)
	} else {
		switch sizeFilter {
		case "short":
			terms = append(terms, "n.best_chapter_count BETWEEN 1 AND 9")
		case "mid":
			terms = append(terms, "n.best_chapter_count BETWEEN 10 AND 100")
		case "long":
			terms = append(terms, "n.best_chapter_count > 100")
		case "500":
			terms = append(terms, "n.best_chapter_count >= 500")
		case "1000":
			terms = append(terms, "n.best_chapter_count >= 1000")
		}
	}

	clause := where(terms)
	cacheKey := clause + "|" + fmt.Sprint(args)
	countTTL := 10 * time.Minute
	if q != "" {
		countTTL = 60 * time.Second
	}
	var total int
	cachedOK := false
	countCacheMu.RLock()
	if countCacheDB == db {
		if entry, ok := countCacheMap[cacheKey]; ok && time.Since(entry.at) < countTTL {
			total = entry.n
			cachedOK = true
		}
	}
	countCacheMu.RUnlock()

	// O(1) instant total count for unfiltered public library (avoids 1.28M-row scan!)
	if !cachedOK && q == "" && len(args) == 0 && clause == " WHERE n.genre != 'Quân sự, lịch sử'" {
		if st, serr := GetLibraryStats(ctx, db); serr == nil && st != nil {
			if stTot, ok := st["total"].(int64); ok && stTot > 0 {
				var junshiCnt int64
				if gm, ok := st["genres"].(map[string]int64); ok {
					junshiCnt = gm["Quân sự, lịch sử"]
				}
				if stTot >= junshiCnt {
					total = int(stTot - junshiCnt)
					cachedOK = true
				}
			}
		}
	}

	if !cachedOK {
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels n"+clause, args...).Scan(&total); err != nil {
			return nil, err
		}
		// Stage 2b (MySQL): only if prefix index search returned 0 matches, fall back to substring LIKE '%q%'
		if total == 0 && usedPrefix && q != "" {
			v := like(q)
			args[0], args[1], args[2], args[3] = v, v, v, v
			cacheKey = clause + "|" + fmt.Sprint(args)
			_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels n"+clause, args...).Scan(&total)
		}
		countCacheMu.Lock()
		if countCacheDB != db || len(countCacheMap) > 512 {
			countCacheDB = db
			countCacheMap = map[string]struct {
				n  int
				at time.Time
			}{}
		}
		countCacheMap[cacheKey] = struct {
			n  int
			at time.Time
		}{n: total, at: time.Now()}
		countCacheMu.Unlock()
	}

	limit := 18
	if rawLimit, err := strconv.Atoi(p.Get("limit")); err == nil && rawLimit > 0 {
		if rawLimit > 60 {
			rawLimit = 60
		}
		limit = rawLimit
	}
	pg, _ := strconv.Atoi(p.Get("page"))
	page, pages := paginate(total, pg, limit)
	offset := (page - 1) * limit

	orderBy := "n.hot_score DESC, n.id DESC"
	if isSQLite() {
		orderBy = "n.quality_score DESC, n.id DESC"
	}
	var orderArgs []any
	switch sortBy {
	case "trending":
		if isSQLite() {
			orderBy = "n.trend_score DESC, n.id DESC"
		}
	case "new":
		if isSQLite() {
			orderBy = "n.trend_score DESC, n.id DESC"
		}
	case "classic":
		if isSQLite() {
			orderBy = "n.classic_score DESC, n.id DESC"
		}
	case "chapters":
		if isSQLite() {
			orderBy = "n.best_chapter_count DESC, n.quality_score DESC, n.id DESC"
		} else {
			orderBy = "n.best_chapter_count DESC, n.id DESC"
		}
	case "views":
		if isSQLite() {
			orderBy = "n.source_views DESC, n.quality_score DESC, n.id DESC"
		} else {
			orderBy = "n.source_views DESC, n.hot_score DESC, n.id DESC"
		}
	case "az":
		orderBy = "n.title ASC, n.id DESC"
	default:
		if q != "" && isSQLite() {
			orderBy, orderArgs = buildSearchRelevanceOrderSQL(q)
		}
	}

	queryArgs := make([]any, 0, len(args)+len(orderArgs)+2)
	queryArgs = append(queryArgs, args...)
	queryArgs = append(queryArgs, orderArgs...)
	queryArgs = append(queryArgs, limit, offset)

	extraCols := ""
	if isSQLite() {
		extraCols = `,
		       n.quality_score AS qualityScore,
		       n.trend_score AS trendScore,
		       n.classic_score AS classicScore,
		       COALESCE(n.rank_badges,'') AS rankBadges`
	}

	// On SQLite non-search score/title sorts, disqualify secondary chapter-count range indexes
	// (idx_novel_chapters / idx_novel_status_ch) via unary "+n.best_chapter_count" so ORDER BY ... LIMIT
	// walks the target score/title B-Tree index in <3ms instead of temp B-Tree sorting 300k+ rows!
	selectClause := clause
	if isSQLite() && q == "" && sortBy != "chapters" && strings.Contains(clause, "n.best_chapter_count") {
		selectClause = strings.ReplaceAll(clause, "n.best_chapter_count", "+n.best_chapter_count")
	}

	items, err := rows(ctx, db, `
		SELECT n.id, n.title, n.author, n.original_title AS originalTitle,
		       n.genre, n.status, '' AS description,
		       COALESCE(n.cover_url,'') AS cover,
		       0 AS hasCover,
		       n.best_chapter_count AS total,
		       n.word_count AS wordCount,
		       n.source_views AS sourceViews,
		       n.source_likes AS sourceLikes,
		       n.source_popularity AS sourcePopularity,
		       n.rating AS rating,
		       n.hot_score AS hotScore`+extraCols+`,
		       0 AS audioCount,
		       n.read_count AS `+"`reads`"+`,
		       n.source_count AS sourceCount
		FROM novels n`+selectClause+` ORDER BY `+orderBy+` LIMIT ? OFFSET ?`,
		queryArgs...)
	if err != nil {
		return nil, err
	}
	filtered := make([]map[string]any, 0, len(items))
	missingCoverIDs := make([]any, 0)
	missingCoverRow := make(map[int64]map[string]any)
	for _, it := range items {
		nid, _ := strconv.ParseInt(fmt.Sprint(it["id"]), 10, 64)
		origT := fmt.Sprint(it["originalTitle"])
		titleT := fmt.Sprint(it["title"])
		if blocked, _, _ := isRightsBlocked(ctx, db, nid, origT, titleT); blocked {
			continue
		}
		tot, _ := strconv.Atoi(fmt.Sprint(it["total"]))
		sc, _ := strconv.Atoi(fmt.Sprint(it["sourceCount"]))
		it["pending"] = tot == 0 && sc == 0
		if hvTitle := NovelHanVietTitle(origT, titleT); hvTitle != "" {
			it["hanvietTitle"] = hvTitle
		}
		if strings.TrimSpace(fmt.Sprint(it["cover"])) == "" && nid > 0 {
			missingCoverIDs = append(missingCoverIDs, nid)
			missingCoverRow[nid] = it
		}
		filtered = append(filtered, it)
	}
	if len(missingCoverIDs) > 0 {
		ph := make([]string, len(missingCoverIDs))
		for i := range missingCoverIDs {
			ph[i] = "?"
		}
		crs, cerr := db.QueryContext(ctx,
			`SELECT novel_id, COALESCE(cover_url,'')
			 FROM novel_sources
			 WHERE novel_id IN (`+strings.Join(ph, ",")+`) AND cover_url != ''
			 ORDER BY chapter_count DESC`, missingCoverIDs...)
		if cerr == nil {
			for crs.Next() {
				var nid int64
				var scover string
				if crs.Scan(&nid, &scover) == nil && scover != "" {
					if r, ok := missingCoverRow[nid]; ok && fmt.Sprint(r["cover"]) == "" {
						r["cover"] = scover
					}
				}
			}
			crs.Close()
		}
	}

	return object{"total": total, "page": page, "pages": pages, "genres": genres, "items": filtered}, nil
}

// ListBooksByIDs serves GET /api/books?ids=1,2,3 in <1ms using primary-key lookups ONLY
// (no TOC load, no external scrape — built for instant ShelfView / recent reading resolution).
func ListBooksByIDs(ctx context.Context, db *sql.DB, rawIDs string) ([]map[string]any, error) {
	parts := strings.Split(rawIDs, ",")
	seen := make(map[int64]bool, len(parts))
	ph := make([]string, 0, min(len(parts), 100))
	args := make([]any, 0, min(len(parts), 100))
	for _, p := range parts {
		if len(args) >= 100 {
			break
		}
		id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		ph = append(ph, "?")
		args = append(args, id)
	}
	if len(args) == 0 {
		return []map[string]any{}, nil
	}
	items, err := rows(ctx, db, `
		SELECT n.id, n.title, n.author, n.genre, '' AS description,
		       'vi' AS language, n.status, '' AS tags,
		       n.original_title, n.original_author, n.created_at, n.updated_at,
		       COALESCE(n.cover_url,'') AS cover,
		       0 AS hasCover,
		       n.best_chapter_count AS total,
		       0 AS audioCount,
		       n.read_count AS `+"`reads`"+`,
		       n.source_count AS sourceCount
		FROM novels n
		WHERE n.id IN (`+strings.Join(ph, ",")+`) AND n.genre != 'Quân sự, lịch sử'`,
		args...)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(items))
	missingIDs := make([]any, 0)
	rowByID := make(map[int64]map[string]any, len(items))
	for _, it := range items {
		nid, _ := strconv.ParseInt(fmt.Sprint(it["id"]), 10, 64)
		origT := fmt.Sprint(it["original_title"])
		titleT := fmt.Sprint(it["title"])
		if blocked, _, _ := isRightsBlocked(ctx, db, nid, origT, titleT); blocked {
			continue
		}
		if strings.TrimSpace(fmt.Sprint(it["cover"])) == "" && nid > 0 {
			missingIDs = append(missingIDs, nid)
			rowByID[nid] = it
		}
		out = append(out, it)
	}
	if len(missingIDs) > 0 {
		mph := make([]string, len(missingIDs))
		for i := range missingIDs {
			mph[i] = "?"
		}
		if crs, cerr := db.QueryContext(ctx,
			`SELECT novel_id, COALESCE(cover_url,'')
			 FROM novel_sources
			 WHERE novel_id IN (`+strings.Join(mph, ",")+`) AND cover_url != ''
			 ORDER BY chapter_count DESC`, missingIDs...); cerr == nil {
			for crs.Next() {
				var nid int64
				var sc string
				if crs.Scan(&nid, &sc) == nil && sc != "" {
					if r, ok := rowByID[nid]; ok && fmt.Sprint(r["cover"]) == "" {
						r["cover"] = sc
					}
				}
			}
			crs.Close()
		}
	}
	return out, nil
}

// ListFeaturedBooks serves GET /api/books (text-only factual metadata for Home & Leaderboard in <1ms!).
// Uses stale-while-revalidate + singleflight so 1,000+ concurrent users never pile onto SQLite.
func ListFeaturedBooks(ctx context.Context, db *sql.DB) ([]map[string]any, error) {
	featuredCacheMu.RLock()
	if featuredCacheDB == db && len(featuredCacheRows) > 0 {
		cached := featuredCacheRows
		stale := time.Since(featuredCacheAt) >= 5*time.Minute
		featuredCacheMu.RUnlock()
		if stale {
			obs.caches.BooksStale.Add(1)
			startObsSpan(ctx, "cache.books", "cache", "featured 60")("stale", nil)
			featuredCacheMu.Lock()
			if !featuredCacheRefreshing {
				featuredCacheRefreshing = true
				go func() {
					defer func() {
						featuredCacheMu.Lock()
						featuredCacheRefreshing = false
						featuredCacheMu.Unlock()
					}()
					bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer cancel()
					_, _ = queryFeaturedBooks(bgCtx, db)
				}()
			}
			featuredCacheMu.Unlock()
		} else {
			obs.caches.BooksHits.Add(1)
			startObsSpan(ctx, "cache.books", "cache", "featured 60")("hit", nil)
		}
		return cached, nil
	}
	featuredCacheMu.RUnlock()
	obs.caches.BooksMisses.Add(1)
	endSpan := startObsSpan(ctx, "db.query_featured", "db", "featured 60")
	res, err := queryFeaturedBooks(ctx, db)
	endSpan("miss", err)
	return res, err
}

func queryFeaturedBooks(ctx context.Context, db *sql.DB) ([]map[string]any, error) {

	const cols = `
		SELECT n.id, n.title, n.author, n.genre, '' AS description,
		       'vi' AS language, n.status, '' AS tags,
		       n.original_title, n.original_author, n.created_at, n.updated_at,
		       COALESCE(n.cover_url,'') AS cover,
		       0 AS hasCover,
		       n.best_chapter_count AS total,
		       n.word_count AS wordCount,
		       n.source_views AS sourceViews,
		       n.source_likes AS sourceLikes,
		       n.source_popularity AS sourcePopularity,
		       n.rating AS rating,
		       n.hot_score AS hotScore,
		       0 AS audioCount,
		       0 AS chars, 0 AS issues,
		       n.read_count AS ` + "`reads`" + `,
		       0 AS listens,
		       n.source_count AS sourceCount,
		       '' AS latest
		FROM novels n `

	// 1. Pin 剑来 first via direct UNIQUE index lookup (0.1ms)
	pinned, _ := rows(ctx, db, cols+"WHERE n.original_title='剑来' LIMIT 1")
	// 2. Prioritize curated quality_score masterpieces (or multi-source fallback before first scoring pass)
	var multiHot []map[string]any
	if isSQLite() {
		var hasQual int
		_ = db.QueryRowContext(ctx, "SELECT 1 FROM novels WHERE quality_score > 0 LIMIT 1").Scan(&hasQual)
		if hasQual == 1 {
			multiHot, _ = rows(ctx, db, cols+"WHERE n.genre != 'Quân sự, lịch sử' AND +n.best_chapter_count >= 50 ORDER BY n.quality_score DESC, n.id DESC LIMIT 140")
		}
	}
	if len(multiHot) == 0 {
		multiHot, _ = rows(ctx, db, cols+"WHERE n.genre != 'Quân sự, lịch sử' AND n.source_count >= 2 AND n.best_chapter_count >= 50 ORDER BY n.source_count DESC, n.hot_score DESC, n.id DESC LIMIT 120")
	}
	// 3. Fallback pool if DB has fewer than 60 books (e.g. unit test DB)
	var topHot []map[string]any
	if len(multiHot) < 60 {
		var err error
		topHot, err = rows(ctx, db, cols+"WHERE n.genre != 'Quân sự, lịch sử' ORDER BY n.hot_score DESC, n.id DESC LIMIT 160")
		if err != nil {
			return nil, err
		}
	}

	seen := make(map[int64]bool, 64)
	authSeen := make(map[string]int, 64)
	out := make([]map[string]any, 0, 60)
	appendRow := func(r map[string]any) {
		if len(out) >= 60 {
			return
		}
		id, _ := strconv.ParseInt(fmt.Sprint(r["id"]), 10, 64)
		sc, _ := strconv.Atoi(fmt.Sprint(r["sourceCount"]))
		tot, _ := strconv.Atoi(fmt.Sprint(r["total"]))
		if id <= 0 || seen[id] || (sc <= 0 && tot <= 0) {
			return
		}
		origT := fmt.Sprint(r["original_title"])
		titleT := fmt.Sprint(r["title"])
		if blocked, _, _ := isRightsBlocked(ctx, db, id, origT, titleT); blocked {
			return
		}
		if !isHomepageClean(origT, titleT) {
			return
		}
		auth := strings.TrimSpace(fmt.Sprint(r["author"]))
		if auth != "" && auth != "Đang cập nhật" && authSeen[auth] >= 2 {
			return
		}
		if auth != "" {
			authSeen[auth]++
		}
		seen[id] = true
		out = append(out, r)
	}
	for _, r := range pinned {
		appendRow(r)
	}
	for _, r := range multiHot {
		appendRow(r)
	}
	for _, r := range topHot {
		appendRow(r)
	}

	// 3. Batch-populate latest_chapter_title for just the 60 selected IDs in 1 indexed IN(...) query (0.5ms!)
	if len(out) > 0 {
		ph := make([]string, len(out))
		idArgs := make([]any, len(out))
		rowByID := make(map[int64]map[string]any, len(out))
		for i, r := range out {
			nid, _ := strconv.ParseInt(fmt.Sprint(r["id"]), 10, 64)
			ph[i] = "?"
			idArgs[i] = nid
			rowByID[nid] = r
		}
		lrs, lerr := db.QueryContext(ctx,
			`SELECT novel_id, latest_chapter_title, COALESCE(cover_url,''), chapter_count
			 FROM novel_sources
			 WHERE novel_id IN (`+strings.Join(ph, ",")+`) AND (latest_chapter_title != '' OR cover_url != '')
			 ORDER BY chapter_count DESC`, idArgs...)
		if lerr == nil {
			for lrs.Next() {
				var nid int64
				var lat, srcCover string
				var ch int
				if lrs.Scan(&nid, &lat, &srcCover, &ch) == nil {
					if r, ok := rowByID[nid]; ok {
						if lat != "" && fmt.Sprint(r["latest"]) == "" {
							r["latest"] = lat
						}
						if srcCover != "" && fmt.Sprint(r["cover"]) == "" {
							r["cover"] = srcCover
						}
					}
				}
			}
			lrs.Close()
		}
	}

	featuredCacheMu.Lock()
	featuredCacheDB = db
	featuredCacheRows = out
	featuredCacheAt = time.Now()
	featuredCacheMu.Unlock()
	return out, nil
}

// RelatedNovels serves GET /api/books/{id}/related in <1ms using idx_novel_genre_hot (genre, hot_score DESC, id DESC).
func RelatedNovels(ctx context.Context, db *sql.DB, novelID int64) ([]map[string]any, error) {
	var g string
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(genre,'') FROM novels WHERE id=?", novelID).Scan(&g)
	const relCols = `
		SELECT n.id, n.title, n.author, n.genre, n.status, n.read_count AS ` + "`reads`" + `,
		       COALESCE(n.cover_url,'') AS cover,
		       0 AS hasCover,
		       n.best_chapter_count AS total,
		       0 AS audioCount,
		       n.source_count AS sourceCount
		FROM novels n `
	relOrder := "n.hot_score DESC, n.id DESC"
	if isSQLite() {
		relOrder = "n.quality_score DESC, n.id DESC"
	}
	if g != "" {
		list, err := rows(ctx, db, relCols+`WHERE n.genre = ? AND n.id != ? AND n.best_chapter_count > 0 ORDER BY `+relOrder+` LIMIT 6`, g, novelID)
		if err == nil && len(list) >= 4 {
			return list, nil
		}
	}
	return rows(ctx, db, relCols+`WHERE n.id != ? AND n.best_chapter_count > 0 ORDER BY `+relOrder+` LIMIT 6`, novelID)
}

// SyncCatalogEntryToNovels mirrors a newly crawled catalogEntry into novels + novel_sources.
func SyncCatalogEntryToNovels(ctx context.Context, db *sql.DB, e catalogEntry) error {
	if e.SourceID == "" || e.OriginalTitle == "" || e.Provider == "" {
		return nil
	}
	extID := strings.TrimPrefix(e.SourceID, e.Provider+"_")
	switch e.Provider {
	case "txt520":
		extID = strings.TrimPrefix(extID, "t520_")
	case "ptwxz":
		extID = strings.TrimPrefix(extID, "ptw_")
	}
	meta := &SourceMeta{
		Provider:       e.Provider,
		ExternalID:     extID,
		SourceURL:      e.SourceURL,
		OriginalTitle:  e.OriginalTitle,
		OriginalAuthor: e.OriginalAuthor,
		Genre:          sections[e.Section],
		Status:         e.Status,
		Description:    "",
		CoverURL:       "",
		ChapterCount:   e.ChapterCount,
		Health:         "active",
	}
	_, _, err := UpsertNovelAndSource(ctx, db, meta)
	return err
}

// CheckSourcesHealth probes live sources for a novel (or top sources) and updates health status.
func CheckSourcesHealth(ctx context.Context, db *sql.DB, novelID int64) (object, error) {
	sources, err := loadNovelSources(ctx, db, novelID)
	if err != nil {
		return nil, err
	}
	checked, alive, failed := 0, 0, 0
	for _, s := range sources {
		prov, ok := getLiveProvider(s.Provider)
		if !ok {
			continue
		}
		checked++
		pCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		toc, terr := prov.FetchTOC(pCtx, s.ExternalID, s.SourceURL)
		cancel()
		if terr == nil && len(toc) > 0 {
			alive++
			_ = saveSourceTOC(ctx, db, s.ID, toc)
			newHealth := "active"
			if def, ok := getProviderDef(s.Provider); ok && def.DefaultHealth == "vip_only" {
				newHealth = "vip_only"
			}
			_, _ = db.ExecContext(ctx, "UPDATE novel_sources SET health=?, last_checked_at=? WHERE id=?", newHealth, now(), s.ID)
		} else {
			failed++
			_, _ = db.ExecContext(ctx, "UPDATE novel_sources SET last_checked_at=? WHERE id=?", now(), s.ID)
		}
	}
	return object{
		"checked": checked,
		"alive":   alive,
		"failed":  failed,
		"message": fmt.Sprintf("Đã kiểm tra %d nguồn sống: %d hoạt động tốt, %d lỗi.", checked, alive, failed),
	}, nil
}

var (
	statsCacheMu  sync.RWMutex
	statsCacheDB  *sql.DB
	statsCacheAt  time.Time
	statsCacheObj object
)

// GetLibraryStats serves GET /api/stats with cached real-time genre breakdown, total, multi-source, and completed counts.
// Uses a single grouped scan + stale-while-revalidate so concurrent users never block on 700k+ row scans.
func GetLibraryStats(ctx context.Context, db *sql.DB) (object, error) {
	if db == nil {
		return object{"total": 0, "multiSource": 0, "completed": 0, "genres": map[string]int64{}}, nil
	}
	statsCacheMu.RLock()
	if statsCacheDB == db && statsCacheObj != nil {
		cached := statsCacheObj
		stale := time.Since(statsCacheAt) >= 10*time.Minute
		statsCacheMu.RUnlock()
		if stale {
			obs.caches.StatsStale.Add(1)
			startObsSpan(ctx, "cache.stats", "cache", "library stats")("stale", nil)
			statsCacheMu.Lock()
			if !statsCacheRefreshing {
				statsCacheRefreshing = true
				go func() {
					defer func() {
						statsCacheMu.Lock()
						statsCacheRefreshing = false
						statsCacheMu.Unlock()
					}()
					bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()
					_, _ = queryLibraryStats(bgCtx, db)
				}()
			}
			statsCacheMu.Unlock()
		} else {
			obs.caches.StatsHits.Add(1)
			startObsSpan(ctx, "cache.stats", "cache", "library stats")("hit", nil)
		}
		return cached, nil
	}
	statsCacheMu.RUnlock()
	obs.caches.StatsMisses.Add(1)
	endSpan := startObsSpan(ctx, "db.query_stats", "db", "library stats")
	res, err := queryLibraryStats(ctx, db)
	endSpan("miss", err)
	return res, err
}

func queryLibraryStats(ctx context.Context, db *sql.DB) (object, error) {
	genres := map[string]int64{}
	var total, multiSource, completed int64
	// Uses covering index idx_novel_genre_hot (genre, ...) — zero table heap scan, minimal RAM!
	rs, err := db.QueryContext(ctx, "SELECT COALESCE(genre,'Khác'), COUNT(*) FROM novels GROUP BY genre")
	if err != nil {
		return nil, err
	}
	for rs.Next() {
		var g string
		var cnt int64
		if rs.Scan(&g, &cnt) == nil {
			if strings.TrimSpace(g) == "" {
				g = "Khác"
			}
			genres[g] += cnt
			total += cnt
		}
	}
	rs.Close()

	// Fast indexed / lightweight counts instead of a wide full-table scan
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels WHERE status = 'Hoàn thành'").Scan(&completed)
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels WHERE source_count > 1").Scan(&multiSource)

	res := object{
		"total":       total,
		"multiSource": multiSource,
		"completed":   completed,
		"genres":      genres,
	}
	statsCacheMu.Lock()
	statsCacheDB = db
	statsCacheObj = res
	statsCacheAt = time.Now()
	statsCacheMu.Unlock()
	return res, nil
}
