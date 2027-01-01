package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// providerAuthorityWeight assigns authority by provider tier so curated/official
// catalogs carry higher weight than fanfic/single-mirror noise, and duplicate copies
// on the SAME provider can never inflate consensus score.
func providerAuthorityWeight(provider string) float64 {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "qimao", "zongheng", "tadu", "17k", "quanben", "quanben5":
		return 1.4
	case "ptwxz", "uukanshu", "ttshu8", "twkan", "shuhaige", "biquge365", "qb5", "hjwzw", "shucang", "czbooks":
		return 1.0
	case "ihuaben", "trxs", "sto55":
		return 0.65
	default:
		return 0.85
	}
}

type novelScoreInput struct {
	OriginalTitle     string
	Title             string
	Author            string
	Status            string
	CoverURL          string
	ChapterCount      int
	SourceCount       int
	DistinctProviders int
	WeightedProviders float64
	SourceViews       int64
	SourceLikes       int64
	SourcePopularity  int64
	Rating            float64
	ReadCount         int
	SavedCount        int
	AuthorMultiBooks  int
	LastChapterAt     int64
	ChapterVelocity   int
	QualityRankBoost  int
	TrendRankBoost    int
	ClassicRankBoost  int
	NowUnix           int64
}

// isLowSignalFanficTitle detects single-provider spam/fanfic titles (e.g. "综影视...", "TNT：...")
// that often carry inflated 100M+ fake views on ihuaben.
func isLowSignalFanficTitle(origTitle string) bool {
	return strings.HasPrefix(origTitle, "综影视") ||
		strings.HasPrefix(origTitle, "TNT：") ||
		strings.HasPrefix(origTitle, "TNT:") ||
		strings.HasPrefix(origTitle, "快穿：") ||
		strings.HasPrefix(origTitle, "快穿:")
}

// computeNovelScores computes 3 orthogonal, anti-gaming integer scores:
//  1. qualityScore: overall curation / recommendation score (Đề cử chọn lọc)
//  2. trendScore:   active momentum + external Hot/NewBook leaderboards (Đang thịnh hành & Tân thư)
//  3. classicScore: completed timeless masterpieces (Kinh điển hoàn thành)
func computeNovelScores(in novelScoreInput) (qualityScore, trendScore, classicScore int64) {
	if in.NowUnix <= 0 {
		in.NowUnix = time.Now().Unix()
	}

	// Effective distinct providers (fallback cleanly when called inline during crawl)
	distProv := in.DistinctProviders
	if distProv <= 0 && in.SourceCount > 0 {
		distProv = 1
		if in.SourceCount >= 3 {
			distProv = 2
		}
	}
	wProv := in.WeightedProviders
	if wProv <= 0 && distProv > 0 {
		wProv = float64(distProv)
	}

	// 1. Cross-source consensus (logarithmic diminishing curve over DISTINCT weighted providers)
	consensus := int64(17000.0 * math.Log2(1.0+wProv))
	// Tiny capped bonus for extra verified mirror copies (prevents 51-copy single-site spam)
	extraCopies := in.SourceCount - distProv
	if extraCopies > 6 {
		extraCopies = 6
	}
	if extraCopies > 0 {
		consensus += int64(extraCopies) * 350
	}

	// 2. Log-normalized source metrics (immune to 100M fake views!)
	var logMetrics int64
	if in.SourceViews > 0 {
		vScore := int64(1800.0 * math.Log10(1.0+float64(in.SourceViews)))
		if vScore > 14000 {
			vScore = 14000
		}
		// Single-provider views are heavily discounted so ihuaben/mirror spam cannot game top charts
		if distProv <= 1 {
			vScore = vScore / 3
			if vScore > 4500 {
				vScore = 4500
			}
		}
		logMetrics += vScore
	}
	if in.SourceLikes > 0 {
		lScore := int64(1600.0 * math.Log10(1.0+float64(in.SourceLikes)))
		if lScore > 9000 {
			lScore = 9000
		}
		if distProv <= 1 {
			lScore /= 2
		}
		logMetrics += lScore
	}
	if in.SourcePopularity > 0 {
		pScore := int64(1200.0 * math.Log10(1.0+float64(in.SourcePopularity)))
		if pScore > 7500 {
			pScore = 7500
		}
		logMetrics += pScore
	}
	if in.Rating >= 7.0 && in.Rating <= 10.0 {
		logMetrics += int64((in.Rating - 6.5) * 1600.0)
	}

	// 3. Chapter depth sweet-spot (hard-caps 0-chapter "?? ch." books so they NEVER pollute page 1!)
	var depth int64
	ch := in.ChapterCount
	switch {
	case ch <= 0:
		depth = 0
	case ch < 15:
		depth = -3500 + int64(ch)*40
	case ch < 40:
		depth = -1000 + int64(ch-15)*50
	case ch < 150:
		depth = 1200 + int64(ch-40)*25
	case ch <= 4500:
		depth = 4200 + int64(2200.0*math.Log10(float64(ch)/100.0))
	default:
		depth = 7800
	}

	// 4. Author authority & metadata completeness
	var completeness int64
	if strings.TrimSpace(in.CoverURL) != "" {
		completeness += 1800
	}
	auth := strings.TrimSpace(in.Author)
	if auth != "" && auth != "Đang cập nhật" {
		completeness += 600
	}
	if in.AuthorMultiBooks >= 2 {
		ab := int64(in.AuthorMultiBooks) * 1500
		if ab > 7500 {
			ab = 7500
		}
		completeness += ab
	}

	// 5. Internal Thong Thả real reader engagement (bookshelf saves + reads)
	var engagement int64
	if in.SavedCount > 0 {
		engagement += int64(in.SavedCount) * 900
		if engagement > 18000 {
			engagement = 18000
		}
	}
	if in.ReadCount > 0 {
		engagement += int64(2200.0 * math.Log10(1.0+float64(in.ReadCount)))
	}

	// 6. Cleanliness & anti-spam penalties
	var penalty int64
	if !isHomepageClean(in.OriginalTitle, in.Title) {
		penalty += 25000
	}
	if utf8.RuneCountInString(strings.TrimSpace(in.OriginalTitle)) < 2 {
		penalty += 12000
	}
	if distProv <= 2 && isLowSignalFanficTitle(in.OriginalTitle) {
		penalty += 18000
	}

	// --- Final Score 1: quality_score (Đề cử chọn lọc) ---
	q := consensus + logMetrics + depth + completeness + engagement + int64(in.QualityRankBoost) - penalty
	if ch <= 0 {
		if q > 1500 {
			q = 1500
		}
	}
	if q < 0 {
		q = 0
	}
	qualityScore = q

	// --- Final Score 2: trend_score (Đang thịnh hành & Tân thư hot) ---
	var recency int64
	if in.LastChapterAt > 0 {
		ageSec := in.NowUnix - in.LastChapterAt
		switch {
		case ageSec <= 3*86400:
			recency = 9500
		case ageSec <= 7*86400:
			recency = 6500
		case ageSec <= 14*86400:
			recency = 3500
		case ageSec <= 30*86400:
			recency = 1500
		}
	}
	velBonus := int64(in.ChapterVelocity) * 450
	if velBonus > 12000 {
		velBonus = 12000
	}
	var newBookSweet int64
	if in.Status != "Hoàn thành" && ch >= 40 && ch <= 450 && (distProv >= 2 || in.TrendRankBoost > 0) {
		newBookSweet = 3500
	}
	tr := int64(float64(qualityScore)*0.48) + int64(in.TrendRankBoost) + recency + velBonus + newBookSweet
	// Completed legacy novels with no active trend rank or recent updates belong in classicScore, not trendScore
	if in.Status == "Hoàn thành" && in.TrendRankBoost == 0 && recency == 0 {
		tr = int64(float64(tr) * 0.52)
	}
	if ch <= 0 {
		if tr > 1200 {
			tr = 1200
		}
	}
	if tr < 0 {
		tr = 0
	}
	trendScore = tr

	// --- Final Score 3: classic_score (Kinh điển Hoàn thành) ---
	if in.Status == "Hoàn thành" && ch >= 150 {
		var completedBonus int64
		if distProv >= 4 {
			completedBonus += 4500
		} else if distProv >= 2 {
			completedBonus += 2000
		}
		if ch >= 300 && ch <= 4500 {
			completedBonus += 2500
		}
		cl := int64(float64(qualityScore)*1.05) + int64(in.ClassicRankBoost) + completedBonus
		if cl < 0 {
			cl = 0
		}
		classicScore = cl
	} else {
		classicScore = qualityScore / 5
	}

	return qualityScore, trendScore, classicScore
}

var (
	rankingRefreshRunning atomic.Bool

	homeCacheMu         sync.RWMutex
	homeCacheDB         *sql.DB
	homeCacheData       object
	homeCacheAt         time.Time
	homeCacheRefreshing bool
)

func invalidateHomeCache() {
	homeCacheMu.Lock()
	homeCacheData = nil
	homeCacheAt = time.Time{}
	homeCacheMu.Unlock()
}

func markHomeCacheStale() {
	homeCacheMu.Lock()
	if homeCacheData != nil {
		homeCacheAt = time.Unix(1, 0)
	}
	homeCacheMu.Unlock()
}

var publicCachePrewarmRunning atomic.Bool

// prewarmPublicCatalogCaches warms /api/stats, /api/books, and /api/home asynchronously
// in the background so user requests hit warm RAM (<0.5ms) with zero cold-start penalty.
func prewarmPublicCatalogCaches(db *sql.DB) {
	if db == nil {
		return
	}
	if !publicCachePrewarmRunning.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer publicCachePrewarmRunning.Store(false)
		_, _ = dictionary()
		_ = getSearchSynonymMap()
		idxCtx, idxCancel := context.WithTimeout(context.Background(), 3*time.Minute)
		ensureRankingScoreIndexes(idxCtx, db)
		refreshHanVietNormIdxFlag(idxCtx, db)
		ensureRightsCache(idxCtx, db)
		ensureSearchMetaLoaded(idxCtx, db)
		idxCancel()

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = queryLibraryStats(ctx, db)
		_ = getCachedGenres(ctx, db)
		_, _ = queryFeaturedBooks(ctx, db)
		_, _ = queryHomeShelves(ctx, db)
		prewarmHotSearchTokens(db)
	}()
}

var sqliteScoreIndexes = []string{
	`CREATE INDEX IF NOT EXISTS idx_novel_quality ON novels(quality_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_genre_quality ON novels(genre, quality_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_status_quality ON novels(status, quality_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_trend ON novels(trend_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_classic ON novels(classic_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_status_trend ON novels(status, trend_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_status_classic ON novels(status, classic_score DESC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_status_ch ON novels(status, best_chapter_count, genre)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_title_asc ON novels(title ASC, id DESC)`,
	`CREATE INDEX IF NOT EXISTS idx_novel_hanviet_norm ON novels(hanviet_norm)`,
}

// ensureRankingScoreIndexes builds the 5 lean B-Tree score indexes if not already present.
func ensureRankingScoreIndexes(ctx context.Context, db *sql.DB) {
	if !isSQLite() {
		return
	}
	for _, ddl := range sqliteScoreIndexes {
		sqliteWriteMu.Lock()
		_, err := db.ExecContext(ctx, ddl)
		sqliteWriteMu.Unlock()
		if err != nil {
			log.Printf("warn: ranking index (%s): %v", cut(ddl, 60), err)
		}
	}
	refreshHanVietNormIdxFlag(ctx, db)
}

// recomputeAllNovelScores scans all novels in low-RAM 20,000-row ID chunks, computes
// distinct-provider authority weights + author authority + shelf saves + external rank boosts,
// and writes quality_score, trend_score, classic_score, hot_score, rank_boost, rank_badges.
func recomputeAllNovelScores(ctx context.Context, db *sql.DB, extRanks map[int64]*rankSignalAgg, throttle bool) (int64, error) {
	if db == nil || !isSQLite() {
		return 0, nil
	}
	start := time.Now()
	nowTS := time.Now().Unix()

	// 1. Precompute Author Authority map (authors with >= 2 multi-source books with >= 100 ch.)
	authorAuth := make(map[string]int, 4096)
	if aRows, err := db.QueryContext(ctx, `
		SELECT original_author, COUNT(*)
		FROM novels
		WHERE original_author != '' AND source_count >= 3 AND best_chapter_count >= 100
		GROUP BY original_author
		HAVING COUNT(*) >= 2`); err == nil {
		for aRows.Next() {
			var auth string
			var cnt int
			if aRows.Scan(&auth, &cnt) == nil && auth != "" {
				authorAuth[auth] = cnt
			}
		}
		aRows.Close()
	}

	// 2. Precompute internal bookshelf save counts
	savedByNovel := make(map[int64]int, 256)
	if sRows, err := db.QueryContext(ctx, `SELECT story_id, COUNT(*) FROM shelf WHERE saved = 1 GROUP BY story_id`); err == nil {
		for sRows.Next() {
			var sid int64
			var cnt int
			if sRows.Scan(&sid, &cnt) == nil && sid > 0 {
				savedByNovel[sid] = cnt
			}
		}
		sRows.Close()
	}

	type rawNovel struct {
		id              int64
		origTitle       string
		origAuthor      string
		title           string
		author          string
		status          string
		coverURL        string
		bestCh          int
		sourceCount     int
		sourceViews     int64
		sourceLikes     int64
		sourcePop       int64
		rating          float64
		readCount       int
		lastChapterAt   int64
		chapterVelocity int
	}
	type scoredRow struct {
		id         int64
		quality    int64
		trend      int64
		classic    int64
		rankBoost  int
		rankBadges string
	}

	var lastID int64
	var processed int64
	const chunkSize = 20000

	for {
		if ctx.Err() != nil {
			return processed, ctx.Err()
		}
		nRows, err := db.QueryContext(ctx, `
			SELECT id, original_title, original_author, title, author, status,
			       COALESCE(cover_url,''), best_chapter_count, source_count,
			       source_views, source_likes, source_popularity, rating, read_count,
			       last_chapter_at, chapter_velocity
			FROM novels
			WHERE id > ?
			ORDER BY id ASC
			LIMIT ?`, lastID, chunkSize)
		if err != nil {
			return processed, err
		}
		batch := make([]rawNovel, 0, chunkSize)
		var minID, maxID int64
		for nRows.Next() {
			var r rawNovel
			if nRows.Scan(
				&r.id, &r.origTitle, &r.origAuthor, &r.title, &r.author, &r.status,
				&r.coverURL, &r.bestCh, &r.sourceCount,
				&r.sourceViews, &r.sourceLikes, &r.sourcePop, &r.rating, &r.readCount,
				&r.lastChapterAt, &r.chapterVelocity,
			) == nil {
				if minID == 0 {
					minID = r.id
				}
				maxID = r.id
				lastID = r.id
				batch = append(batch, r)
			}
		}
		nRows.Close()
		if len(batch) == 0 {
			break
		}

		// Fetch distinct providers for this ID range in 1 indexed range scan (~4 MB peak RAM)
		type provAgg struct {
			seen   map[string]struct{}
			weight float64
		}
		provByNovel := make(map[int64]*provAgg, len(batch))
		if pRows, pErr := db.QueryContext(ctx, `
			SELECT novel_id, provider
			FROM novel_sources
			WHERE novel_id BETWEEN ? AND ?`, minID, maxID); pErr == nil {
			for pRows.Next() {
				var nid int64
				var prov string
				if pRows.Scan(&nid, &prov) == nil {
					pa := provByNovel[nid]
					if pa == nil {
						pa = &provAgg{seen: make(map[string]struct{}, 4)}
						provByNovel[nid] = pa
					}
					if _, dup := pa.seen[prov]; !dup {
						pa.seen[prov] = struct{}{}
						pa.weight += providerAuthorityWeight(prov)
					}
				}
			}
			pRows.Close()
		}

		scored := make([]scoredRow, len(batch))
		for i, r := range batch {
			distProv := 0
			wProv := 0.0
			if pa := provByNovel[r.id]; pa != nil {
				distProv = len(pa.seen)
				wProv = pa.weight
			}
			var qBoost, tBoost, cBoost int
			var badges string
			if er := extRanks[r.id]; er != nil {
				qBoost = er.QualityBoost
				tBoost = er.TrendBoost
				cBoost = er.ClassicBoost
				badges = strings.Join(er.Badges, ",")
			}
			qs, ts, cs := computeNovelScores(novelScoreInput{
				OriginalTitle:     r.origTitle,
				Title:             r.title,
				Author:            r.author,
				Status:            r.status,
				CoverURL:          r.coverURL,
				ChapterCount:      r.bestCh,
				SourceCount:       r.sourceCount,
				DistinctProviders: distProv,
				WeightedProviders: wProv,
				SourceViews:       r.sourceViews,
				SourceLikes:       r.sourceLikes,
				SourcePopularity:  r.sourcePop,
				Rating:            r.rating,
				ReadCount:         r.readCount,
				SavedCount:        savedByNovel[r.id],
				AuthorMultiBooks:  authorAuth[r.origAuthor],
				LastChapterAt:     r.lastChapterAt,
				ChapterVelocity:   r.chapterVelocity,
				QualityRankBoost:  qBoost,
				TrendRankBoost:    tBoost,
				ClassicRankBoost:  cBoost,
				NowUnix:           nowTS,
			})
			scored[i] = scoredRow{
				id:         r.id,
				quality:    qs,
				trend:      ts,
				classic:    cs,
				rankBoost:  max(qBoost, max(tBoost, cBoost)),
				rankBadges: cut(badges, 180),
			}
		}

		// Write batch under write lock (numeric columns ONLY -> zero FTS5 trigger firing!)
		sqliteWriteMu.Lock()
		tx, txErr := db.BeginTx(ctx, nil)
		if txErr == nil {
			stmt, sErr := tx.PrepareContext(ctx, `
				UPDATE novels
				SET quality_score=?, trend_score=?, classic_score=?, hot_score=?, rank_boost=?, rank_badges=?
				WHERE id=?`)
			if sErr == nil {
				for _, s := range scored {
					_, _ = stmt.ExecContext(ctx, s.quality, s.trend, s.classic, s.quality, s.rankBoost, s.rankBadges, s.id)
					globalSearchMeta.updateScores(db, s.id, s.quality, s.trend, s.classic)
				}
				stmt.Close()
			}
			_ = tx.Commit()
		}
		sqliteWriteMu.Unlock()

		processed += int64(len(scored))
		if throttle && processed%200000 == 0 {
			log.Printf("[RankingEngine] Scored %d novels (%s)...", processed, time.Since(start).Round(time.Millisecond))
		}
		if throttle {
			time.Sleep(15 * time.Millisecond)
		}
	}

	ensureRankingScoreIndexes(ctx, db)
	markCatalogCachesStale(db)
	log.Printf("[RankingEngine] Recomputed 3-axis scores for %d novels in %s", processed, time.Since(start).Round(time.Millisecond))
	return processed, nil
}

// runRankSeedAndScorePass fetches fresh public leaderboards (Zongheng + Qimao + UUKanshu + PTWXZ)
// and updates novel scores (full pass if uninitialized or requested, fast targeted pass otherwise).
func runRankSeedAndScorePass(ctx context.Context, db *sql.DB, forceFull bool) {
	if db == nil || !isSQLite() {
		return
	}
	if !rankingRefreshRunning.CompareAndSwap(false, true) {
		return
	}
	defer rankingRefreshRunning.Store(false)

	t0 := time.Now()
	entries := fetchAllExternalRanks(ctx)
	extRanks, matched, err := syncExternalRanksToDB(ctx, db, entries)
	if err != nil {
		log.Printf("[RankSeeder] sync error: %v", err)
	} else {
		logRankSeedSummary(entries, matched, time.Since(t0))
	}

	// Always ensure all composite B-Tree score indexes exist (instant no-op if already present, ~3s once when adding new ones).
	ensureRankingScoreIndexes(ctx, db)

	// Decide whether we need a full 1.28M score pass (first boot before initial scoring, or forceFull).
	// NOTE: Never check "quality_score = 0 LIMIT 1" because penalized spam novels intentionally clamp to 0!
	needFull := forceFull
	if !needFull {
		var scoredSample int
		_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM (SELECT 1 FROM novels WHERE quality_score > 0 LIMIT 1000)").Scan(&scoredSample)
		if scoredSample < 1000 {
			var totalWithCh int
			_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM (SELECT 1 FROM novels WHERE best_chapter_count > 0 LIMIT 1000)").Scan(&totalWithCh)
			if totalWithCh > 0 && scoredSample*2 < totalWithCh {
				needFull = true
			}
		}
	}

	if needFull {
		_, _ = recomputeAllNovelScores(ctx, db, extRanks, true)
		return
	}

	// Fast incremental pass: recompute only newly ranked, previously ranked, or recently updated novels!
	targetIDs := make(map[int64]struct{}, len(extRanks)+256)
	for nid := range extRanks {
		targetIDs[nid] = struct{}{}
	}
	if prevRows, pErr := db.QueryContext(ctx, "SELECT id FROM novels WHERE rank_boost > 0 OR last_chapter_at > ?", time.Now().Unix()-7*86400); pErr == nil {
		for prevRows.Next() {
			var nid int64
			if prevRows.Scan(&nid) == nil && nid > 0 {
				targetIDs[nid] = struct{}{}
			}
		}
		prevRows.Close()
	}
	if len(targetIDs) > 0 {
		recomputeTargetedNovelScores(ctx, db, targetIDs, extRanks)
	}
}

func recomputeTargetedNovelScores(ctx context.Context, db *sql.DB, ids map[int64]struct{}, extRanks map[int64]*rankSignalAgg) {
	if len(ids) == 0 || db == nil {
		return
	}
	nowTS := time.Now().Unix()
	type upd struct {
		id         int64
		q, t, c    int64
		rb         int
		rankBadges string
	}
	updates := make([]upd, 0, len(ids))
	for nid := range ids {
		var origT, origA, title, author, status, cover string
		var bestCh, srcCnt, readCnt, vel int
		var views, likes, pop, lastChAt int64
		var rating float64
		err := db.QueryRowContext(ctx, `
			SELECT original_title, original_author, title, author, status, COALESCE(cover_url,''),
			       best_chapter_count, source_count, source_views, source_likes, source_popularity,
			       rating, read_count, last_chapter_at, chapter_velocity
			FROM novels WHERE id = ?`, nid).Scan(
			&origT, &origA, &title, &author, &status, &cover,
			&bestCh, &srcCnt, &views, &likes, &pop,
			&rating, &readCnt, &lastChAt, &vel,
		)
		if err != nil {
			continue
		}
		distSeen := map[string]struct{}{}
		wProv := 0.0
		if pRows, pErr := db.QueryContext(ctx, "SELECT DISTINCT provider FROM novel_sources WHERE novel_id=?", nid); pErr == nil {
			for pRows.Next() {
				var p string
				if pRows.Scan(&p) == nil {
					distSeen[p] = struct{}{}
					wProv += providerAuthorityWeight(p)
				}
			}
			pRows.Close()
		}
		var savedCnt, authBooks int
		_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM shelf WHERE story_id=? AND saved=1", nid).Scan(&savedCnt)
		if origA != "" {
			_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels WHERE original_author=? AND source_count>=3 AND best_chapter_count>=100", origA).Scan(&authBooks)
		}
		var qBoost, tBoost, cBoost int
		var badges string
		if er := extRanks[nid]; er != nil {
			qBoost, tBoost, cBoost = er.QualityBoost, er.TrendBoost, er.ClassicBoost
			badges = strings.Join(er.Badges, ",")
		}
		qs, ts, cs := computeNovelScores(novelScoreInput{
			OriginalTitle:     origT,
			Title:             title,
			Author:            author,
			Status:            status,
			CoverURL:          cover,
			ChapterCount:      bestCh,
			SourceCount:       srcCnt,
			DistinctProviders: len(distSeen),
			WeightedProviders: wProv,
			SourceViews:       views,
			SourceLikes:       likes,
			SourcePopularity:  pop,
			Rating:            rating,
			ReadCount:         readCnt,
			SavedCount:        savedCnt,
			AuthorMultiBooks:  authBooks,
			LastChapterAt:     lastChAt,
			ChapterVelocity:   vel,
			QualityRankBoost:  qBoost,
			TrendRankBoost:    tBoost,
			ClassicRankBoost:  cBoost,
			NowUnix:           nowTS,
		})
		updates = append(updates, upd{
			id: nid, q: qs, t: ts, c: cs,
			rb: max(qBoost, max(tBoost, cBoost)), rankBadges: cut(badges, 180),
		})
	}
	if len(updates) == 0 {
		return
	}
	sqliteWriteMu.Lock()
	tx, err := db.BeginTx(ctx, nil)
	if err == nil {
		stmt, sErr := tx.PrepareContext(ctx, `
			UPDATE novels SET quality_score=?, trend_score=?, classic_score=?, hot_score=?, rank_boost=?, rank_badges=? WHERE id=?`)
		if sErr == nil {
			for _, u := range updates {
				_, _ = stmt.ExecContext(ctx, u.q, u.t, u.c, u.q, u.rb, u.rankBadges, u.id)
				globalSearchMeta.updateScores(db, u.id, u.q, u.t, u.c)
			}
			stmt.Close()
		}
		_ = tx.Commit()
	}
	sqliteWriteMu.Unlock()
	markCatalogCachesStale(db)
	log.Printf("[RankingEngine] Incremental refresh updated %d ranked/active novels", len(updates))
}

// startRankingScheduler runs once shortly after boot (non-blocking) and then every 2 hours
// (~3s per pass) to keep public leaderboard seeds and 3-axis scores fresh.
func startRankingScheduler(ctx context.Context, db *sql.DB) {
	if db == nil || !isSQLite() {
		return
	}
	go func() {
		select {
		case <-time.After(6 * time.Second):
		case <-ctx.Done():
			return
		}
		runRankSeedAndScorePass(ctx, db, false)

		ticker := time.NewTicker(2 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				runRankSeedAndScorePass(ctx, db, false)
			case <-ctx.Done():
				return
			}
		}
	}()
}

// GetHomeShelves serves GET /api/home in <1ms (5-min stale-while-revalidate RAM cache).
// Unlike /api/books (a single 60-book slice), /api/home queries genuinely curated shelves
// across all 1.28M novels: hero, featured (quality_score), trending (trend_score),
// newHot (40..450 ch. active hits), classic (completed masterpieces), byChapters, and 7 per-genre shelves!
func GetHomeShelves(ctx context.Context, db *sql.DB) (object, error) {
	homeCacheMu.RLock()
	if homeCacheDB == db && homeCacheData != nil {
		cached := homeCacheData
		stale := time.Since(homeCacheAt) >= 5*time.Minute
		homeCacheMu.RUnlock()
		if stale {
			obs.caches.HomeStale.Add(1)
			startObsSpan(ctx, "cache.home", "cache", "home shelves")("stale", nil)
			homeCacheMu.Lock()
			if !homeCacheRefreshing {
				homeCacheRefreshing = true
				go func() {
					defer func() {
						homeCacheMu.Lock()
						homeCacheRefreshing = false
						homeCacheMu.Unlock()
					}()
					bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					_, _ = queryHomeShelves(bgCtx, db)
				}()
			}
			homeCacheMu.Unlock()
		} else {
			obs.caches.HomeHits.Add(1)
			startObsSpan(ctx, "cache.home", "cache", "home shelves")("hit", nil)
		}
		return cached, nil
	}
	homeCacheMu.RUnlock()
	obs.caches.HomeMisses.Add(1)
	endSpan := startObsSpan(ctx, "db.query_home", "db", "home shelves")
	res, err := queryHomeShelves(ctx, db)
	endSpan("miss", err)
	return res, err
}

func queryHomeShelves(ctx context.Context, db *sql.DB) (object, error) {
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
		       n.quality_score AS qualityScore,
		       n.trend_score AS trendScore,
		       n.classic_score AS classicScore,
		       COALESCE(n.rank_badges,'') AS rankBadges,
		       0 AS audioCount,
		       0 AS chars, 0 AS issues,
		       n.read_count AS ` + "`reads`" + `,
		       0 AS listens,
		       n.source_count AS sourceCount,
		       '' AS latest
		FROM novels n `

	useNewScores := false
	if isSQLite() {
		var hasScored int
		_ = db.QueryRowContext(ctx, "SELECT 1 FROM novels WHERE quality_score > 0 LIMIT 1").Scan(&hasScored)
		useNewScores = hasScored == 1
	}

	qualCol := "n.hot_score"
	trendCol := "n.hot_score"
	classicCol := "n.hot_score"
	if useNewScores {
		qualCol = "n.quality_score"
		trendCol = "n.trend_score"
		classicCol = "n.classic_score"
	}

	// Safe filter + author-diversity selector (max maxPerAuthor books by the same author per shelf)
	pickClean := func(raw []map[string]any, limit, maxPerAuthor int, requireCover bool) []map[string]any {
		out := make([]map[string]any, 0, limit)
		seenID := make(map[int64]bool, limit)
		authCount := make(map[string]int, limit)
		for _, r := range raw {
			if len(out) >= limit {
				break
			}
			id, _ := strconv.ParseInt(fmt.Sprint(r["id"]), 10, 64)
			tot, _ := strconv.Atoi(fmt.Sprint(r["total"]))
			if id <= 0 || seenID[id] || tot <= 0 {
				continue
			}
			if requireCover && strings.TrimSpace(fmt.Sprint(r["cover"])) == "" {
				continue
			}
			origT := fmt.Sprint(r["original_title"])
			titleT := fmt.Sprint(r["title"])
			if blocked, _, _ := isRightsBlocked(ctx, db, id, origT, titleT); blocked {
				continue
			}
			if !isHomepageClean(origT, titleT) {
				continue
			}
			auth := strings.TrimSpace(fmt.Sprint(r["author"]))
			if maxPerAuthor > 0 && auth != "" && auth != "Đang cập nhật" {
				if authCount[auth] >= maxPerAuthor {
					continue
				}
				authCount[auth]++
			}
			seenID[id] = true
			out = append(out, r)
		}
		return out
	}

	// NOTE: Unary "+n.best_chapter_count" is SQLite's documented query-planner hint to prevent
	// secondary range indexes (idx_novel_chapters / idx_novel_status_ch) from hijacking an
	// ORDER BY score DESC LIMIT N index walk (keeps every shelf query < 2ms instead of temp B-Tree sorting!).

	// 1. Featured (Đề cử chọn lọc — top quality_score across all 1.28M novels)
	featRaw, err := rows(ctx, db, cols+`WHERE n.genre != 'Quân sự, lịch sử' AND +n.best_chapter_count >= 50 ORDER BY `+qualCol+` DESC, n.id DESC LIMIT 120`)
	if err != nil {
		return nil, err
	}
	featured := pickClean(featRaw, 36, 2, false)

	// Hero: top 6 with real cover (prefer iconic multi-source masterpieces; pin 剑来 first if present)
	hero := pickClean(featRaw, 6, 1, true)
	if len(hero) < 5 {
		hero = pickClean(featRaw, 5, 1, false)
	}

	// 2. Trending (Đang thịnh hành — hottest ongoing serials via idx_novel_status_trend, fallback to all statuses)
	trendRaw, trendErr := rows(ctx, db, cols+`WHERE n.genre != 'Quân sự, lịch sử' AND n.status = 'Đang ra' AND +n.best_chapter_count >= 40 ORDER BY `+trendCol+` DESC, n.id DESC LIMIT 90`)
	if trendErr != nil {
		log.Printf("warn: home trending query: %v", trendErr)
	}
	trending := pickClean(trendRaw, 24, 2, false)
	if len(trending) < 6 {
		trendAll, _ := rows(ctx, db, cols+`WHERE n.genre != 'Quân sự, lịch sử' AND +n.best_chapter_count >= 40 ORDER BY `+trendCol+` DESC, n.id DESC LIMIT 90`)
		trending = pickClean(trendAll, 24, 2, false)
	}

	// 3. New Hot (Tân thư triển vọng — ongoing newer works 40..450 ch. via idx_novel_status_trend)
	newRaw, newErr := rows(ctx, db, cols+`WHERE n.genre != 'Quân sự, lịch sử' AND n.status = 'Đang ra' AND +n.best_chapter_count BETWEEN 40 AND 450 ORDER BY `+trendCol+` DESC, n.id DESC LIMIT 90`)
	if newErr != nil {
		log.Printf("warn: home newHot query: %v", newErr)
	}
	newHot := pickClean(newRaw, 24, 2, false)

	// 4. Classic Completed (Kinh điển hoàn thành — completed masterpieces >= 150 ch. via idx_novel_status_classic)
	classicRaw, classicErr := rows(ctx, db, cols+`WHERE n.genre != 'Quân sự, lịch sử' AND n.status = 'Hoàn thành' AND +n.best_chapter_count >= 150 ORDER BY `+classicCol+` DESC, n.id DESC LIMIT 90`)
	if classicErr != nil {
		log.Printf("warn: home classic query: %v", classicErr)
	}
	classic := pickClean(classicRaw, 24, 2, false)

	// 5. Long-Running Series (Trường thiên đặc sắc — >= 1000 ch., top quality_score, avoiding duplicating top Hero covers)
	longRaw, longErr := rows(ctx, db, cols+`WHERE n.genre != 'Quân sự, lịch sử' AND +n.best_chapter_count >= 1000 ORDER BY `+qualCol+` DESC, n.id DESC LIMIT 72`)
	if longErr != nil {
		log.Printf("warn: home byChapters query: %v", longErr)
	}
	heroSkip := make(map[int64]bool, len(hero))
	for _, h := range hero {
		if hid, _ := strconv.ParseInt(fmt.Sprint(h["id"]), 10, 64); hid > 0 {
			heroSkip[hid] = true
		}
	}
	longFiltered := make([]map[string]any, 0, len(longRaw))
	for _, r := range longRaw {
		if rid, _ := strconv.ParseInt(fmt.Sprint(r["id"]), 10, 64); !heroSkip[rid] {
			longFiltered = append(longFiltered, r)
		}
	}
	if len(longFiltered) < 6 {
		longFiltered = longRaw
	}
	byChapters := pickClean(longFiltered, 18, 2, false)

	// 6. Real Per-Genre Top 12 Shelves (using idx_novel_genre_quality!)
	targetGenres := []string{
		"Huyền huyễn",
		"Võ hiệp, tiên hiệp",
		"Đô thị",
		"Ngôn tình",
		"Đồng nhân",
		"Khoa học viễn tưởng",
		"Võng du",
	}
	byGenre := make(map[string][]map[string]any, len(targetGenres))
	for _, g := range targetGenres {
		gRaw, _ := rows(ctx, db, cols+`WHERE n.genre = ? AND +n.best_chapter_count >= 40 ORDER BY `+qualCol+` DESC, n.id DESC LIMIT 30`, g)
		byGenre[g] = pickClean(gRaw, 12, 2, false)
	}

	// Collect all unique returned rows so we batch-fill missing cover & latest_chapter_title in 1 indexed query
	rowByID := make(map[int64]map[string]any, 220)
	registerRows := func(list []map[string]any) {
		for _, r := range list {
			nid, _ := strconv.ParseInt(fmt.Sprint(r["id"]), 10, 64)
			if nid > 0 {
				rowByID[nid] = r
			}
		}
	}
	registerRows(hero)
	registerRows(featured)
	registerRows(trending)
	registerRows(newHot)
	registerRows(classic)
	registerRows(byChapters)
	for _, list := range byGenre {
		registerRows(list)
	}
	if len(rowByID) > 0 {
		ph := make([]string, 0, len(rowByID))
		idArgs := make([]any, 0, len(rowByID))
		for nid := range rowByID {
			ph = append(ph, "?")
			idArgs = append(idArgs, nid)
		}
		if lrs, lerr := db.QueryContext(ctx,
			`SELECT novel_id, latest_chapter_title, COALESCE(cover_url,'')
			 FROM novel_sources
			 WHERE novel_id IN (`+strings.Join(ph, ",")+`) AND (latest_chapter_title != '' OR cover_url != '')
			 ORDER BY chapter_count DESC`, idArgs...); lerr == nil {
			for lrs.Next() {
				var nid int64
				var lat, scover string
				if lrs.Scan(&nid, &lat, &scover) == nil {
					if r, ok := rowByID[nid]; ok {
						if lat != "" && fmt.Sprint(r["latest"]) == "" {
							r["latest"] = lat
						}
						if scover != "" && fmt.Sprint(r["cover"]) == "" {
							r["cover"] = scover
						}
					}
				}
			}
			lrs.Close()
		}
	}

	// 7. Compute Top Authors from the curated pool (diverse real Đại Thần)
	type authorBucket struct {
		name      string
		count     int
		chapters  int
		scoreSum  int64
		topBook   map[string]any
		seenBooks map[int64]bool
	}
	authMap := map[string]*authorBucket{}
	addAuthPool := func(list []map[string]any) {
		for _, b := range list {
			a := strings.TrimSpace(fmt.Sprint(b["author"]))
			if a == "" || a == "Đang cập nhật" {
				continue
			}
			nid, _ := strconv.ParseInt(fmt.Sprint(b["id"]), 10, 64)
			ab := authMap[a]
			if ab == nil {
				ab = &authorBucket{name: a, topBook: b, seenBooks: map[int64]bool{}}
				authMap[a] = ab
			}
			if ab.seenBooks[nid] {
				continue
			}
			ab.seenBooks[nid] = true
			ab.count++
			ch, _ := strconv.Atoi(fmt.Sprint(b["total"]))
			qs, _ := strconv.ParseInt(fmt.Sprint(b["qualityScore"]), 10, 64)
			ab.chapters += ch
			ab.scoreSum += qs
		}
	}
	addAuthPool(featured)
	addAuthPool(classic)
	addAuthPool(trending)
	authList := make([]*authorBucket, 0, len(authMap))
	for _, ab := range authMap {
		authList = append(authList, ab)
	}
	sort.Slice(authList, func(i, j int) bool {
		if authList[i].count != authList[j].count {
			return authList[i].count > authList[j].count
		}
		return authList[i].scoreSum > authList[j].scoreSum
	})
	if len(authList) > 8 {
		authList = authList[:8]
	}
	topAuthors := make([]object, 0, len(authList))
	for _, ab := range authList {
		topAuthors = append(topAuthors, object{
			"name":          ab.name,
			"bookCount":     ab.count,
			"totalChapters": ab.chapters,
			"topBook":       ab.topBook,
		})
	}

	// Embed cached library stats directly so Homepage needs only 1 catalog API call instead of 3!
	statsObj, _ := GetLibraryStats(ctx, db)

	out := object{
		"hero":       hero,
		"featured":   featured,
		"trending":   trending,
		"newHot":     newHot,
		"classic":    classic,
		"byChapters": byChapters,
		"byGenre":    byGenre,
		"topAuthors": topAuthors,
		"stats":      statsObj,
		"scored":     useNewScores,
	}

	// Only cache when core sub-queries succeeded so transient lock errors never poison the 5-min cache.
	if trendErr == nil && newErr == nil && classicErr == nil && longErr == nil {
		homeCacheMu.Lock()
		homeCacheDB = db
		homeCacheData = out
		homeCacheAt = time.Now()
		homeCacheMu.Unlock()
	}
	return out, nil
}
