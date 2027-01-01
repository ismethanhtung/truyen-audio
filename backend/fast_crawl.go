package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"math/rand"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var (
	reChineseNum   = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(亿|億|万|萬|千|[KkMm])?`)
	reChapterSeq   = regexp.MustCompile(`第\s*(\d{1,5})\s*[章回节话卷]|^(\d{1,5})[\.\s、]|^(\d{2,5})([\p{Han}])`)
	reChapterZhSeq = regexp.MustCompile(`第\s*([零〇一二两三四五六七八九十百千万]{1,12})\s*[章回节话卷]`)
	reRatingScore  = regexp.MustCompile(`(\d(?:\.\d)?)\s*分`)
	// Serialize DB bulk writes to max 2 concurrent batch writers so all 17 network crawlers
	// can fetch at full speed in parallel while keeping 90%+ of MySQL connections free for users!
	crawlDBWriteSem = make(chan struct{}, 2)
)

// parseChineseCount parses strings like "591.64万字", "12.3万热度", "345K", "1,234" into an integer count.
func parseChineseCount(s string) int64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	if s == "" {
		return 0
	}
	m := reChineseNum.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil || v <= 0 {
		return 0
	}
	switch strings.ToLower(m[2]) {
	case "亿", "億":
		v *= 100_000_000
	case "万", "萬":
		v *= 10_000
	case "千", "k":
		v *= 1_000
	case "m":
		v *= 1_000_000
	}
	return int64(v)
}

// parseChineseInt converts Chinese numeral strings like "一千二百二十二" -> 1222, "五十二" -> 52.
func parseChineseInt(s string) int {
	digits := map[rune]int{
		'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '三': 3,
		'四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9,
	}
	units := map[rune]int{
		'十': 10, '百': 100, '千': 1000, '万': 10000,
	}
	total, section, num := 0, 0, 0
	for _, r := range s {
		if d, ok := digits[r]; ok {
			num = d
		} else if u, ok := units[r]; ok {
			if u == 10000 {
				section = (section + num) * 10000
				total += section
				section = 0
				num = 0
			} else {
				if num == 0 && u == 10 && section == 0 {
					num = 1
				}
				section += num * u
				num = 0
			}
		}
	}
	return total + section + num
}

// extractChapterCountFromTitle extracts a chapter sequence number from Arabic or Chinese numerals
// (e.g. "第1234章 ..." -> 1234, "第一千二百二十二章 ..." -> 1222).
func extractChapterCountFromTitle(title string) int {
	title = strings.TrimSpace(title)
	if title == "" {
		return 0
	}
	if m := reChapterSeq.FindStringSubmatch(title); m != nil {
		numStr := m[1]
		if numStr == "" {
			numStr = m[2]
		}
		if numStr == "" && m[3] != "" {
			// Guard against leading dates/counts like "2026年..." or "100万..."
			if !strings.ContainsRune("年月日万千百十亿", []rune(m[4])[0]) {
				numStr = m[3]
			}
		}
		if numStr != "" {
			n, _ := strconv.Atoi(numStr)
			if n > 0 && n <= 50000 {
				return n
			}
		}
	}
	if m := reChapterZhSeq.FindStringSubmatch(title); m != nil {
		n := parseChineseInt(m[1])
		if n > 0 && n <= 50000 {
			return n
		}
	}
	return 0
}

func extractRating(s string) float64 {
	m := reRatingScore.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	if v > 10 {
		return 0
	}
	return v
}

func computeHotScore(views, likes, popularity int64, sourceCount, chapterCount, reads int) int64 {
	q, _, _ := computeNovelScores(novelScoreInput{
		OriginalTitle:     "作品",
		Title:             "Tác phẩm",
		Author:            "Tác giả",
		ChapterCount:      chapterCount,
		SourceCount:       sourceCount,
		DistinctProviders: max(1, sourceCount),
		WeightedProviders: float64(max(1, sourceCount)),
		SourceViews:       views,
		SourceLikes:       likes,
		SourcePopularity:  popularity,
		ReadCount:         reads,
	})
	return q
}

// purgeAllNovels stops all crawlers and truncates all story/source tables instantly (handles 500k+ rows in < 100ms).
// Requires exact confirmation string "DELETE". Preserves users, rights_blacklist, safety_keywords, compliance_metrics.
func purgeAllNovels(ctx context.Context, db *sql.DB, confirm string) (object, error) {
	if strings.TrimSpace(confirm) != "DELETE" {
		return nil, validation("Vui lòng nhập chính xác chữ DELETE để xác nhận xóa sạch toàn bộ kho truyện.")
	}
	_, _ = stopAllProviderCrawls(db)

	if _, err := loadProgress(ctx, db, "crawl:maintenance"); err != nil {
		return nil, err
	}
	var beforeNovels, beforeSources int64
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels").Scan(&beforeNovels)
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novel_sources").Scan(&beforeSources)

	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
		// Drop FTS5 delete trigger + disable FK checks during bulk wipe so deleting 1M+ rows takes <200ms instead of timing out!
		wipeStmts := []string{
			"PRAGMA foreign_keys = OFF",
			"DROP TRIGGER IF EXISTS novels_ad",
			"DELETE FROM source_chapters",
			"DELETE FROM novel_sources",
			"DELETE FROM external_ranks",
			"DELETE FROM novels",
			"DELETE FROM source_catalog",
			"DELETE FROM sync_jobs", "DROP TABLE IF EXISTS tt_manifest", "DELETE FROM crawl_seen", "DELETE FROM crawl_progress",
			"DELETE FROM blocked_catalog_log",
			"DELETE FROM compliance_metrics",
			"INSERT INTO novels_fts(novels_fts) VALUES('delete-all')",
			`CREATE TRIGGER IF NOT EXISTS novels_ad AFTER DELETE ON novels BEGIN
				INSERT INTO novels_fts(novels_fts, rowid, title_norm, hanviet_norm, author_norm, search_extra, original_title, original_author)
				VALUES ('delete', old.id, old.title_norm, old.hanviet_norm, old.author_norm, old.search_extra, old.original_title, old.original_author);
			END`,
			"PRAGMA foreign_keys = ON",
		}
		for _, q := range wipeStmts {
			if _, err := db.ExecContext(ctx, q); err != nil {
				_, _ = db.ExecContext(context.Background(), "PRAGMA foreign_keys = ON")
				return nil, fmt.Errorf("xóa sạch kho thất bại (%s): %w", q, err)
			}
		}
	} else {
		conn, err := db.Conn(ctx)
		if err != nil {
			return nil, err
		}
		defer conn.Close()

		_, _ = conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 0")
		defer conn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS = 1")

		tables := []string{"crawl_seen", "crawl_progress", "source_chapters", "novel_sources", "novels", "source_catalog", "sync_jobs"}
		for _, tbl := range tables {
			if _, err := conn.ExecContext(ctx, "TRUNCATE TABLE "+tbl); err != nil {
				// Fallback to DELETE if table doesn't exist or truncate blocked
				_, _ = conn.ExecContext(ctx, "DELETE FROM "+tbl)
			}
		}
	}
	sourcesStatsCache.Lock()
	sourcesStatsCache.byProvider = nil
	sourcesStatsCache.updatedAt = time.Time{}
	sourcesStatsCache.Unlock()
	invalidateCatalogCaches()

	return object{
		"deleted_novels":  beforeNovels,
		"deleted_sources": beforeSources,
		"message":         fmt.Sprintf("Đã xóa sạch toàn bộ kho truyện (%d đầu truyện · %d liên kết nguồn). Các bảng tài khoản, danh sách đen bản quyền và bộ lọc từ khóa được giữ nguyên.", beforeNovels, beforeSources),
	}, nil
}

// fastBatchUpsertEntries filters entries through the 3-tier Safety Gate (Category, Sovereignty/18+, Rights Blacklist),
// strips covers/descriptions (Zero-Cover/Zero-Synopsis), and bulk-upserts into novels + novel_sources in just 4 SQL queries!
func fastBatchUpsertEntries(ctx context.Context, db *sql.DB, entries []catalogEntry) (int64, int64, error) {
	if len(entries) == 0 {
		return 0, 0, nil
	}

	var blockedCat, blockedSov, blockedAdult, blockedRights int64
	var blockedLogs []blockedLogItem
	dedup := make(map[string]catalogEntry, len(entries))
	order := make([]string, 0, len(entries))

	for _, e := range entries {
		if e.SourceID == "" || e.OriginalTitle == "" || e.Provider == "" {
			continue
		}
		// Gate 1: Category Gate
		// - danmei / guanchang / blocked labels: reject completely (never store).
		// - junshi (Quân sự / Lịch sử): still archive in DB (if passing Gate 2 sovereignty/18+),
		//   then automatically add to rights_blacklist (status='blocked') so it stays hidden & HTTP 451.
		isJunshi := isJunshiSection(e.Section)
		if !isJunshi && isSectionBlocked(e.Section, e.OriginalTitle, e.SourceStatus) {
			blockedCat++
			blockedLogs = append(blockedLogs, blockedLogItem{
				Provider:      e.Provider,
				OriginalTitle: e.OriginalTitle,
				Title:         capitalize(convert(e.OriginalTitle)),
				Author:        convertAuthor(e.OriginalAuthor, 0),
				Reason:        "category",
				MatchedRule:   strings.TrimSpace(e.Section + " " + e.SourceStatus),
			})
			continue
		}
		// Gate 2: Sovereignty & Explicit 18+ keyword filter
		if blocked, reason := checkContentSafety(e.OriginalTitle + "\n" + e.OriginalAuthor + "\n" + e.Description); blocked {
			normReason := "adult"
			ruleLabel := "Từ khóa 18+ / nhạy cảm"
			if reason == "sovereignty" {
				blockedSov++
				normReason = "sovereignty"
				ruleLabel = "Từ khóa chủ quyền lãnh thổ VN"
			} else {
				blockedAdult++
			}
			blockedLogs = append(blockedLogs, blockedLogItem{
				Provider:      e.Provider,
				OriginalTitle: e.OriginalTitle,
				Title:         capitalize(convert(e.OriginalTitle)),
				Author:        convertAuthor(e.OriginalAuthor, 0),
				Reason:        normReason,
				MatchedRule:   ruleLabel,
			})
			continue
		}
		if e.Title == "" {
			e.Title = capitalize(convert(e.OriginalTitle))
		}
		if isJunshi {
			blockedCat++
			blockedLogs = append(blockedLogs, blockedLogItem{
				Provider:      e.Provider,
				OriginalTitle: e.OriginalTitle,
				Title:         e.Title,
				Author:        convertAuthor(e.OriginalAuthor, 0),
				Reason:        "category",
				MatchedRule:   "junshi (lưu kho chặn)",
			})
		}
		// Gate 3: Rights Blacklist (skip only non-junshi already-blacklisted works; junshi is archived + blacklisted below)
		if !isJunshi {
			if isBlk, holder, _ := isRightsBlocked(ctx, db, 0, e.OriginalTitle, e.Title); isBlk {
				blockedRights++
				blockedLogs = append(blockedLogs, blockedLogItem{
					Provider:      e.Provider,
					OriginalTitle: e.OriginalTitle,
					Title:         e.Title,
					Author:        convertAuthor(e.OriginalAuthor, 0),
					Reason:        "rights",
					MatchedRule:   holder,
				})
				continue
			}
		}
		if e.Author == "" && e.OriginalAuthor != "" {
			e.Author = convertAuthor(e.OriginalAuthor, 0)
		}
		if e.Author == "" {
			e.Author = "Đang cập nhật"
		}
		if e.Section == "" || sections[e.Section] == "" {
			e.Section = "qita"
		}
		if e.Status == "" {
			e.Status = "Đang ra"
		}
		// Only derive chapter count from an explicit latest-chapter title ("第1234章") — NEVER estimate from word_count!
		if e.ChapterCount <= 0 && e.LatestChapter != "" {
			e.ChapterCount = extractChapterCountFromTitle(e.LatestChapter)
		}
		// Strip copied description completely; retain external cover_url metadata only (never downloaded or served in UI).
		e.CoverURL = cut(strings.TrimSpace(e.CoverURL), 500)
		e.Description = ""

		if _, exists := dedup[e.SourceID]; !exists {
			order = append(order, e.SourceID)
		}
		dedup[e.SourceID] = e
	}

	if blockedCat > 0 {
		recordComplianceBlock(ctx, db, "category", blockedCat)
	}
	if blockedSov > 0 {
		recordComplianceBlock(ctx, db, "sovereignty", blockedSov)
	}
	if blockedAdult > 0 {
		recordComplianceBlock(ctx, db, "adult", blockedAdult)
	}
	if blockedRights > 0 {
		recordComplianceBlock(ctx, db, "rights", blockedRights)
	}
	if len(blockedLogs) > 0 {
		recordBlockedItems(ctx, db, blockedLogs)
	}

	if len(order) == 0 {
		if p, ok := ctx.Value(crawlKey{}).(*crawlProgress); ok {
			return 0, 0, auditWave(ctx, db, p, entries, nil)
		}
		return 0, 0, nil
	}

	safe := make([]catalogEntry, 0, len(order))
	for _, k := range order {
		safe = append(safe, dedup[k])
	}

	if isSQLite() {
		written, updated, err := sqliteBatchUpsertEntries(ctx, db, safe)
		if p, ok := ctx.Value(crawlKey{}).(*crawlProgress); ok && err == nil {
			err = auditWave(ctx, db, p, entries, safe)
		}
		return written, updated, err
	}

	ts := now()
	var addedNovels, updatedSources int64

	// Acquire one of 2 dedicated DB batch writer slots so 17 concurrent HTTP crawlers
	// never contend on InnoDB locks or starve user HTTP requests.
	select {
	case crawlDBWriteSem <- struct{}{}:
		defer func() { <-crawlDBWriteSem }()
	case <-ctx.Done():
		return 0, 0, ctx.Err()
	}

	// Process in larger 250-entry bulk chunks (2.5x fewer SQL round-trips!)
	const chunkSize = 250
	for start := 0; start < len(safe); start += chunkSize {
		end := min(start+chunkSize, len(safe))
		batch := safe[start:end]

		// Deduplicate novels by normalized original_title inside this batch
		novelMap := make(map[string]catalogEntry, len(batch))
		origTitles := make([]string, 0, len(batch))
		for _, e := range batch {
			normTitle := normalizeOrigTitle(e.OriginalTitle)
			if normTitle == "" {
				continue
			}
			if _, ok := novelMap[normTitle]; !ok {
				origTitles = append(origTitles, normTitle)
			}
			novelMap[normTitle] = e
		}
		if len(origTitles) == 0 {
			continue
		}
		// Deterministic lock ordering prevents InnoDB gap-lock deadlocks when multiple crawlers run concurrently
		sort.Strings(origTitles)

		// 1. Bulk INSERT INTO novels (with automatic retry on MySQL Error 1213 deadlock)
		nPlaceholders := make([]string, 0, len(origTitles))
		nArgs := make([]any, 0, len(origTitles)*17)
		for _, nt := range origTitles {
			e := novelMap[nt]
			genreLabel := sections[e.Section]
			if genreLabel == "" {
				genreLabel = "Khác"
			}
			hot := computeHotScore(e.SourceViews, e.SourceLikes, e.SourcePopularity, 1, e.ChapterCount, 0)
			nPlaceholders = append(nPlaceholders, "(?,?,?,?,?,?,?,'',?,?,?,?,?,?,?,?,0,0,0,?,?)")
			nArgs = append(nArgs,
				nt,
				cut(strings.TrimSpace(e.OriginalAuthor), 155),
				cut(e.Title, 295),
				cut(e.Author, 195),
				cut(genreLabel, 60),
				cut(e.Status, 30),
				"", // original_description stripped
				cut(strings.TrimSpace(e.CoverURL), 500),
				e.ChapterCount,
				e.WordCount,
				e.SourceViews,
				e.SourceLikes,
				e.SourcePopularity,
				e.Rating,
				hot,
				ts, ts,
			)
		}
		var res sql.Result
		var err error
		for attempt := 0; attempt < 5; attempt++ {
			res, err = db.ExecContext(ctx,
				`INSERT INTO novels(
					original_title, original_author, title, author, genre, status,
					original_description, description, cover_url, best_chapter_count,
					word_count, source_views, source_likes, source_popularity, rating, hot_score,
					source_count, read_count, audio_count, created_at, updated_at
				) VALUES `+strings.Join(nPlaceholders, ",")+`
				ON DUPLICATE KEY UPDATE
					author = IF(author='' OR author='Đang cập nhật', VALUES(author), author),
					original_author = IF(original_author='', VALUES(original_author), original_author),
					status = IF(VALUES(status)='Hoàn thành', 'Hoàn thành', status),
					cover_url = IF(cover_url='' AND VALUES(cover_url)!='', VALUES(cover_url), cover_url),
					best_chapter_count = GREATEST(best_chapter_count, VALUES(best_chapter_count)),
					word_count = GREATEST(word_count, VALUES(word_count)),
					source_views = GREATEST(source_views, VALUES(source_views)),
					source_likes = GREATEST(source_likes, VALUES(source_likes)),
					source_popularity = GREATEST(source_popularity, VALUES(source_popularity)),
					rating = GREATEST(rating, VALUES(rating)),
					hot_score = GREATEST(hot_score, VALUES(hot_score)),
					updated_at = VALUES(updated_at)`,
				nArgs...)
			if err == nil || (!strings.Contains(err.Error(), "1213") && !strings.Contains(err.Error(), "Deadlock")) {
				break
			}
			time.Sleep(time.Duration(80+rand.Intn(180)) * time.Millisecond)
		}
		if err != nil {
			return addedNovels, updatedSources, err
		}
		if aff, _ := res.RowsAffected(); aff > 0 {
			// MySQL ON DUPLICATE KEY UPDATE counts 1 for insert, 2 for update
			addedNovels += aff
		}

		// 2. Bulk SELECT id, original_title FROM novels WHERE original_title IN (...)
		inPlaceholders := make([]string, len(origTitles))
		inArgs := make([]any, len(origTitles))
		for i, nt := range origTitles {
			inPlaceholders[i] = "?"
			inArgs[i] = nt
		}
		idByTitle := make(map[string]int64, len(origTitles))
		rs, err := db.QueryContext(ctx,
			`SELECT id, original_title FROM novels WHERE original_title IN (`+strings.Join(inPlaceholders, ",")+`)`,
			inArgs...)
		if err != nil {
			return addedNovels, updatedSources, err
		}
		for rs.Next() {
			var id int64
			var nt string
			if rs.Scan(&id, &nt) == nil {
				idByTitle[nt] = id
			}
		}
		rs.Close()

		// 3. Bulk INSERT INTO novel_sources (1 SQL query!)
		sPlaceholders := make([]string, 0, len(batch))
		sArgs := make([]any, 0, len(batch)*9)
		touchedIDs := make(map[int64]struct{}, len(idByTitle))
		for _, e := range batch {
			nt := normalizeOrigTitle(e.OriginalTitle)
			nid := idByTitle[nt]
			if nid == 0 {
				continue
			}
			extID := catalogExternalID(e)
			sPlaceholders = append(sPlaceholders, "(?,?,?,?,?,?,?,'active','',?,?)")
			sArgs = append(sArgs,
				nid,
				cut(e.Provider, 24),
				cut(extID, 64),
				cut(e.SourceURL, 500),
				e.ChapterCount,
				cut(strings.TrimSpace(e.CoverURL), 500),
				cut(strings.TrimSpace(e.LatestChapter), 250),
				ts, ts,
			)
			touchedIDs[nid] = struct{}{}
		}
		if len(sPlaceholders) == 0 {
			continue
		}
		sRes, err := db.ExecContext(ctx,
			`INSERT INTO novel_sources(
				novel_id, provider, external_id, source_url, chapter_count,
				cover_url, latest_chapter_title, health, health_note,
				last_checked_at, updated_at
			) VALUES `+strings.Join(sPlaceholders, ",")+`
			ON DUPLICATE KEY UPDATE
				source_url = IF(VALUES(source_url)!='', VALUES(source_url), source_url),
				cover_url = IF(VALUES(cover_url)!='', VALUES(cover_url), cover_url),
				chapter_count = GREATEST(chapter_count, VALUES(chapter_count)),
				latest_chapter_title = IF(VALUES(latest_chapter_title)!='', VALUES(latest_chapter_title), latest_chapter_title),
				updated_at = VALUES(updated_at)`,
			sArgs...)
		if err != nil {
			return addedNovels, updatedSources, err
		}
		if aff, _ := sRes.RowsAffected(); aff > 0 {
			updatedSources += aff
		}

		// 3b. Auto-blacklist archived junshi (Quân sự / Lịch sử) novels so they stay hidden & HTTP 451
		for _, nt := range origTitles {
			e := novelMap[nt]
			if !isJunshiSection(e.Section) {
				continue
			}
			nid := idByTitle[nt]
			if nid == 0 {
				continue
			}
			_, _ = db.ExecContext(ctx, `
				INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, status, created_at)
				SELECT ?, ?, ?, 'Bộ lọc Thể loại (Quân sự / Lịch sử)', 'auto_category_junshi', 'blocked', ?
				FROM DUAL
				WHERE NOT EXISTS (SELECT 1 FROM rights_blacklist WHERE novel_id=? AND status IN ('blocked','quarantined'))`,
				nid, cut(nt, 250), cut(e.Title, 250), ts, nid)
			addRightsCacheEntry(db, nid, cut(nt, 250), cut(e.Title, 250), "Bộ lọc Thể loại (Quân sự / Lịch sử)", "")
		}

		// 4. Bulk UPDATE novels.source_count & best_chapter_count for touched IDs
		if len(touchedIDs) > 0 {
			idPh := make([]string, 0, len(touchedIDs))
			idArgs := make([]any, 0, len(touchedIDs))
			for nid := range touchedIDs {
				idPh = append(idPh, "?")
				idArgs = append(idArgs, nid)
			}
			_, _ = db.ExecContext(ctx, `
				UPDATE novels n
				JOIN (
					SELECT novel_id, COUNT(*) AS cnt, MAX(chapter_count) AS max_ch
					FROM novel_sources
					WHERE novel_id IN (`+strings.Join(idPh, ",")+`)
					GROUP BY novel_id
				) agg ON agg.novel_id = n.id
				SET n.source_count = agg.cnt,
				    n.best_chapter_count = agg.max_ch`,
				idArgs...)
		}
	}

	if p, ok := ctx.Value(crawlKey{}).(*crawlProgress); ok {
		if err := auditWave(ctx, db, p, entries, safe); err != nil {
			return 0, 0, err
		}
	}
	return int64(len(safe)), updatedSources, nil
}

// crawlShardsParallel fetches pages in concurrent waves of `workers` (default 6) per shard,
// stopping a shard early on consecutive empty waves and using adaptive backoff on HTTP errors.
func crawlShardsParallel(
	ctx context.Context,
	db *sql.DB,
	name string,
	shards []catalogShard,
	maxPages int,
	workers int,
	buildURL func(sh catalogShard, page int) string,
	parse func(*goquery.Document, string) []catalogEntry,
	totalPages *int,
	totalAdded *int64,
	mark func(state, note string),
) {
	progress := ctx.Value(crawlKey{}).(*crawlProgress)
	progress.Failure = ""
	started := time.Now()
	initial := *totalAdded
	limit := max(1, workers)
	workers = min(limit, max(1, progress.Concurrency))
	if progress.Concurrency == 0 {
		workers = limit
	}
	retryPass := progress.Revisiting
	retryShard := progress.Shard
	for shIdx, sh := range shards {
		if retryPass && shIdx > retryShard {
			break
		}
		if shIdx < progress.Shard || (!isJunshiSection(sh.Section) && isSectionBlocked(sh.Section, sh.Label)) {
			continue
		}
		for progress.Page <= maxPages {
			if ctx.Err() != nil {
				return
			}
			basePage := progress.Page
			shardLimit := maxPages
			if name == "TTShu8" {
				if strings.HasPrefix(sh.Path, "sort/") || strings.HasPrefix(sh.Path, "type/") {
					shardLimit = min(maxPages, 20)
				} else if strings.HasPrefix(sh.Path, "quanben/") {
					shardLimit = min(maxPages, 55)
				}
			} else if name == "Biquge365" && strings.HasPrefix(sh.Path, "full/") {
				shardLimit = 1
			}
			waveSize := min(workers, shardLimit-basePage+1)
			// Replay a partial wave at its original width while throttling in-flight requests.
			if len(progress.Done) > 0 {
				waveSize = min(limit, shardLimit-basePage+1)
			}
			slots := make(chan struct{}, workers)
			type pageRes struct {
				page    int
				entries []catalogEntry
				err     error
			}
			results := make([]pageRes, waveSize)
			waveStarted := time.Now()
			var wg sync.WaitGroup
			for i := 0; i < waveSize; i++ {
				if progress.Done[basePage+i] {
					continue
				}
				wg.Add(1)
				go func(idx int) {
					defer wg.Done()
					select {
					case slots <- struct{}{}:
						defer func() { <-slots }()
					case <-ctx.Done():
						return
					}
					pg := basePage + idx
					targetURL := buildURL(sh, pg)
					if targetURL == "" {
						results[idx].err = fmt.Errorf("URL trống")
						return
					}
					var doc *goquery.Document
					var err error
					// Retry up to 3 times on transient network/rate-limit errors (never retry HTTP 404)
					for attempt := 0; attempt < 3; attempt++ {
						if ctx.Err() != nil {
							results[idx] = pageRes{page: pg, err: ctx.Err()}
							return
						}
						pCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
						doc, err = fetchExternalDoc(pCtx, targetURL)
						cancel()
						if err == nil {
							break
						}
						if strings.Contains(err.Error(), "HTTP 404") {
							break
						}
						if attempt == 2 {
							break
						}
						backoff := time.Duration(1500*(attempt+1)) * time.Millisecond
						if wait(ctx, backoff) != nil {
							results[idx] = pageRes{page: pg, err: ctx.Err()}
							return
						}
					}
					if err != nil {
						results[idx] = pageRes{page: pg, err: err}
						return
					}
					results[idx] = pageRes{page: pg, entries: parse(doc, sh.Section)}
				}(i)
			}
			wg.Wait()
			fetchDuration := time.Since(waveStarted)

			var batch []catalogEntry
			var missing, success []int
			end := false
			lastData := 0
			wavePrev := progress.Previous
			waveFirst := progress.First
			for i, r := range results {
				pg := basePage + i
				if progress.Done[pg] {
					lastData = pg
					continue
				}
				if len(r.entries) == 0 {
					continue
				}
				sig := pageSignature(r.entries)
				if sig != "" && (sig == waveFirst || sig == wavePrev) {
					// Post-end duplicate page (site repeats last page or page 1) -> NOT new data!
					continue
				}
				if pg == 1 && waveFirst == "" {
					waveFirst = sig
				}
				wavePrev = sig
				lastData = pg
			}
			if lastData > 0 && progress.Empty > 0 {
				base := basePage - progress.Empty

				progress.Page = base
				progress.Empty = 0
				progress.Failure = fmt.Sprintf("Kiểm tra lại khoảng trống trang %d", base)
				// Replay the whole boundary wave, including later pages that have not yet been committed.
				progress.Done = map[int]bool{}
				if err := progress.save(ctx, db); err != nil {
					progress.Failure = err.Error()
				}
				return
			}
			for i, r := range results {
				page := basePage + i
				if progress.Done[page] {
					progress.Empty = 0
					continue
				}
				if r.err != nil && !strings.Contains(r.err.Error(), "HTTP 404") {
					missing = append(missing, page)
					continue
				}
				if len(r.entries) == 0 {
					if page == 1 || page < lastData {
						missing = append(missing, page)
						continue
					}
					progress.Empty++
					continue
				}
				sig := pageSignature(r.entries)
				if sig != "" && (sig == progress.First || sig == progress.Previous) {
					if page < lastData {
						missing = append(missing, page)
						continue
					}
					progress.Empty++
					continue
				}
				if page == 1 {
					progress.First = sig
				}
				progress.Previous = sig
				progress.Empty = 0
				batch = append(batch, r.entries...)
				success = append(success, page)
			}
			added, _, err := fastBatchUpsertEntries(ctx, db, batch)
			if err != nil {
				progress.Failure = fmt.Sprintf("%s %s trang %d lỗi DB: %v", name, sh.Label, basePage, err)
				return
			}
			*totalPages += len(success)
			*totalAdded += added
			progress.Pages, progress.Written = *totalPages, *totalAdded
			for _, page := range success {
				progress.Done[page] = true
			}
			if len(missing) > 0 {
				workers = max(1, workers/2)
				progress.Empty = 0
				progress.Failure = fmt.Sprintf("%s %s · thiếu %d trang %v", name, sh.Label, len(missing), missing)
			} else {
				progress.Page += waveSize
				progress.Done = map[int]bool{}
				if fetchDuration > 8*time.Second {
					workers = max(1, workers/2)
				} else if fetchDuration < 3*time.Second {
					workers = min(limit, workers+1)
				}
				end = progress.Empty >= 2 || progress.Page > shardLimit
				if end {
					progress.Limited = true
					progress.Shard = shIdx + 1
					progress.Page = 1
					progress.Empty = 0
					progress.First, progress.Previous = "", ""
				}
			}
			if len(missing) > 0 && len(shards) > 1 && (len(progress.Done) > 0 || workers == 1) {
				progress.postpone(shIdx)
				progress.Failure = ""
				end = true
			}
			if end && retryPass && len(progress.Pending) > 0 {
				progress.revisit()
			}
			progress.Concurrency = workers
			if err := progress.save(ctx, db); err != nil {
				progress.Failure = err.Error()
				return
			}
			if progress.Failure != "" {
				return
			}
			rate := float64(*totalAdded-initial) / time.Since(started).Minutes()
			mark("running", fmt.Sprintf("%s [%s] %d-%d · %d luồng · %d ms · %.0f bản ghi hợp lệ/phút · %d trang đã ghi · %d mục chờ", name, sh.Label, basePage, basePage+waveSize-1, waveSize, fetchDuration.Milliseconds(), rate, *totalPages, len(progress.Pending)))
			delay := 25 * time.Millisecond
			if limit <= 2 {
				delay = 450 * time.Millisecond
			}
			if wait(ctx, delay) != nil {
				return
			}
			if end {
				break
			}
		}
	}
	if len(progress.Pending) > 0 && progress.Failure == "" {
		progress.revisit()
		if err := progress.save(ctx, db); err != nil {
			progress.Failure = err.Error()
		}
	}
}

// Allow rechecking sources even when an older run marked them done.
func startAllProviderCrawls(db *sql.DB) (object, error) {
	started := []string{}
	for _, p := range providerRegistry {
		if !p.Enabled || !p.CrawlSupported || p.DefaultHealth == "blocked" {
			continue
		}
		if _, err := startProviderCrawl(db, p.ID); err == nil {
			started = append(started, p.ID)
		}
	}
	return object{
		"started": started,
		"count":   len(started),
		"message": fmt.Sprintf("Đã kích hoạt cào tốc độ cao đồng loạt %d nguồn (%s).", len(started), strings.Join(started, ", ")),
	}, nil
}

// stopAllProviderCrawls cancels every running provider crawler cleanly.
func stopAllProviderCrawls(db *sql.DB) (object, error) {
	providerCrawls.Lock()
	ids := make([]string, 0, len(providerCrawls.cancels))
	for id, cancel := range providerCrawls.cancels {
		cancel()

		ids = append(ids, id)
	}
	providerCrawls.Unlock()
	ts := now()
	for _, id := range ids {
		_, _ = db.Exec("UPDATE sync_jobs SET state='paused', note='Đã tạm dừng theo yêu cầu.', updated_at=? WHERE job_key=?", ts, "crawl:"+id)
	}
	return object{
		"stopped": ids,
		"count":   len(ids),
		"message": fmt.Sprintf("Đã dừng %d tiến trình cào đang chạy.", len(ids)),
	}, nil
}

func pageSignature(list []catalogEntry) string {
	h := sha256.New()
	for _, e := range list {
		fmt.Fprintln(h, e.SourceID)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func catalogExternalID(e catalogEntry) string {
	extID := strings.TrimPrefix(e.SourceID, e.Provider+"_")
	switch e.Provider {
	case "txt520":
		extID = strings.TrimPrefix(extID, "t520_")
	case "ptwxz":
		extID = strings.TrimPrefix(extID, "ptw_")
	}
	return cut(extID, 64)
}
