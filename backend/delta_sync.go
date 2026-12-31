package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type deltaExistingSource struct {
	chapterCount  int
	latestChapter string
	novelStatus   string
}

type deltaPageDiff struct {
	toUpsert       []catalogEntry
	newCount       int
	updatedCount   int
	unchangedCount int
}

// checkDeltaPageChanges compares a freshly parsed catalog page against novel_sources + crawl_seen
// in <1ms so Smart Delta Sync can stop scanning a shard immediately upon hitting yesterday's frontier
// and avoid redundant DB writes for unchanged novels.
func checkDeltaPageChanges(ctx context.Context, db *sql.DB, provider string, entries []catalogEntry) deltaPageDiff {
	var diff deltaPageDiff
	if len(entries) == 0 || db == nil {
		return diff
	}

	extIDs := make([]string, 0, len(entries))
	seen := make(map[string]bool, len(entries))
	for _, e := range entries {
		id := catalogExternalID(e)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		extIDs = append(extIDs, id)
	}
	if len(extIDs) == 0 {
		return diff
	}

	ph := strings.Repeat("?,", len(extIDs)-1) + "?"
	args := make([]any, 0, len(extIDs)+1)
	args = append(args, provider)
	for _, id := range extIDs {
		args = append(args, id)
	}

	existing := make(map[string]deltaExistingSource, len(extIDs))
	rows, err := db.QueryContext(ctx, `
		SELECT ns.external_id, ns.chapter_count, COALESCE(ns.latest_chapter_title, ''), COALESCE(n.status, '')
		FROM novel_sources ns
		LEFT JOIN novels n ON n.id = ns.novel_id
		WHERE ns.provider = ? AND ns.external_id IN (`+ph+`)`, args...)
	if err == nil {
		for rows.Next() {
			var id string
			var ex deltaExistingSource
			if rows.Scan(&id, &ex.chapterCount, &ex.latestChapter, &ex.novelStatus) == nil {
				existing[id] = ex
			}
		}
		rows.Close()
	}

	// Also check crawl_seen(accepted=0) so previously rejected 18+/danmei/sovereignty items
	// on page 1 do not masquerade as "brand new" books and defeat Early-Stop.
	rejected := make(map[string]bool)
	seenArgs := make([]any, 0, len(extIDs)+1)
	seenArgs = append(seenArgs, "crawl:"+provider)
	for _, id := range extIDs {
		seenArgs = append(seenArgs, id)
	}
	sRows, sErr := db.QueryContext(ctx,
		`SELECT external_id FROM crawl_seen WHERE job = ? AND accepted = 0 AND external_id IN (`+ph+`)`,
		seenArgs...)
	if sErr == nil {
		for sRows.Next() {
			var id string
			if sRows.Scan(&id) == nil {
				rejected[id] = true
			}
		}
		sRows.Close()
	}

	for _, e := range entries {
		id := catalogExternalID(e)
		if id == "" {
			continue
		}
		if ex, ok := existing[id]; ok {
			chapGrew := e.ChapterCount > ex.chapterCount
			latestChanged := e.ChapterCount == 0 && ex.chapterCount == 0 &&
				strings.TrimSpace(e.LatestChapter) != "" &&
				strings.TrimSpace(e.LatestChapter) != strings.TrimSpace(ex.latestChapter)
			completedNow := e.Status == "Hoàn thành" && ex.novelStatus != "Hoàn thành"
			if chapGrew || latestChanged || completedNow {
				diff.toUpsert = append(diff.toUpsert, e)
				diff.updatedCount++
			} else {
				diff.unchangedCount++
			}
			continue
		}
		if rejected[id] {
			diff.unchangedCount++
			continue
		}
		diff.toUpsert = append(diff.toUpsert, e)
		diff.newCount++
	}
	return diff
}

// recordDeltaSeen records newly evaluated external IDs into crawl_seen(job='crawl:'+provider)
// so both future Delta Sync runs and background Full Crawl (e.g. TTShu8 reconcileTT) know
// which IDs were accepted vs rejected by the 3-tier safety gates.
func recordDeltaSeen(ctx context.Context, db *sql.DB, provider string, attempted []catalogEntry) {
	if db == nil || len(attempted) == 0 {
		return
	}
	ids := make([]string, 0, len(attempted))
	uniq := make(map[string]bool, len(attempted))
	for _, e := range attempted {
		id := catalogExternalID(e)
		if id != "" && !uniq[id] {
			uniq[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}

	ph := strings.Repeat("?,", len(ids)-1) + "?"
	qArgs := make([]any, 0, len(ids)+1)
	qArgs = append(qArgs, provider)
	for _, id := range ids {
		qArgs = append(qArgs, id)
	}
	accepted := make(map[string]bool, len(ids))
	rs, err := db.QueryContext(ctx, `SELECT external_id FROM novel_sources WHERE provider = ? AND external_id IN (`+ph+`)`, qArgs...)
	if err == nil {
		for rs.Next() {
			var id string
			if rs.Scan(&id) == nil {
				accepted[id] = true
			}
		}
		rs.Close()
	}

	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
	}
	_, _ = db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS crawl_seen(job VARCHAR(128), external_id VARCHAR(64), accepted INTEGER NOT NULL, PRIMARY KEY(job,external_id))")

	job := "crawl:" + provider
	for start := 0; start < len(ids); start += 150 {
		chunk := ids[start:min(start+150, len(ids))]
		vals := make([]string, 0, len(chunk))
		vArgs := make([]any, 0, len(chunk)*3)
		for _, id := range chunk {
			vals = append(vals, "(?,?,?)")
			accInt := 0
			if accepted[id] {
				accInt = 1
			}
			vArgs = append(vArgs, job, id, accInt)
		}
		q := "INSERT INTO crawl_seen(job,external_id,accepted) VALUES " + strings.Join(vals, ",")
		if isSQLite() {
			q += " ON CONFLICT(job,external_id) DO UPDATE SET accepted=max(accepted,excluded.accepted)"
		} else {
			q += " ON DUPLICATE KEY UPDATE accepted=GREATEST(accepted,VALUES(accepted))"
		}
		_, _ = db.ExecContext(ctx, q, vArgs...)
	}
}

type shardDeltaConfig struct {
	providerID  string
	name        string
	shards      []catalogShard
	maxPages    int
	workers     int
	pageDelay   time.Duration
	pageTimeout time.Duration
	buildURL    func(sh catalogShard, page int) string
	parse       func(doc *goquery.Document, section string) []catalogEntry
}

type deltaSyncStats struct {
	Provider       string `json:"provider"`
	Pages          int    `json:"pages"`
	NewItems       int64  `json:"added"`
	UpdatedItems   int64  `json:"updated"`
	EarlyStops     int    `json:"earlyStops"`
	ShardsTotal    int    `json:"shards"`
	DurationMs     int64  `json:"durationMs"`
	Message        string `json:"message"`
}

func runShardDeltaSync(ctx context.Context, db *sql.DB, cfg shardDeltaConfig) (deltaSyncStats, error) {
	started := time.Now()
	if cfg.workers <= 0 {
		cfg.workers = 2
	}
	if cfg.maxPages <= 0 {
		cfg.maxPages = 5
	}
	if cfg.pageTimeout <= 0 {
		cfg.pageTimeout = 18 * time.Second
	}

	var pagesScanned int64
	var newTotal int64
	var updatedTotal int64
	var earlyStops int64

	shardCh := make(chan catalogShard, len(cfg.shards))
	for _, sh := range cfg.shards {
		if !isJunshiSection(sh.Section) && isSectionBlocked(sh.Section, sh.Label) {
			continue
		}
		shardCh <- sh
	}
	close(shardCh)

	var wg sync.WaitGroup
	nWorkers := min(cfg.workers, max(1, len(cfg.shards)))
	for w := 0; w < nWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for sh := range shardCh {
				if ctx.Err() != nil {
					return
				}
				prevSig := ""
				firstSig := ""
				for page := 1; page <= cfg.maxPages; page++ {
					if ctx.Err() != nil {
						return
					}
					u := cfg.buildURL(sh, page)
					if u == "" {
						break
					}
					pCtx, cancel := context.WithTimeout(ctx, cfg.pageTimeout)
					doc, err := fetchExternalDoc(pCtx, u)
					cancel()
					if err != nil {
						break
					}
					entries := cfg.parse(doc, sh.Section)
					if len(entries) == 0 {
						break
					}
					sig := pageSignature(entries)
					if sig != "" && (sig == prevSig || (page > 1 && sig == firstSig)) {
						break
					}
					if page == 1 {
						firstSig = sig
					}
					prevSig = sig
					atomic.AddInt64(&pagesScanned, 1)

					diff := checkDeltaPageChanges(ctx, db, cfg.providerID, entries)
					if len(diff.toUpsert) > 0 {
						_, _, uErr := fastBatchUpsertEntries(ctx, db, diff.toUpsert)
						if uErr == nil {
							recordDeltaSeen(ctx, db, cfg.providerID, diff.toUpsert)
							atomic.AddInt64(&newTotal, int64(diff.newCount))
							atomic.AddInt64(&updatedTotal, int64(diff.updatedCount))
						}
					}

					// Smart Early-Stop:
					// 1) 0 new AND 0 updated on this page -> hit known frontier, stop immediately!
					// 2) On page >= 2, 0 new books AND <=5% minor chapter updates -> frontier reached!
					if diff.newCount == 0 && (diff.updatedCount == 0 || (page >= 2 && diff.updatedCount*20 <= len(entries))) {
						atomic.AddInt64(&earlyStops, 1)
						break
					}

					if cfg.pageDelay > 0 {
						if wait(ctx, cfg.pageDelay) != nil {
							return
						}
					}
				}
				if cfg.pageDelay > 0 {
					if wait(ctx, cfg.pageDelay) != nil {
						return
					}
				}
			}
		}()
	}
	wg.Wait()

	dur := time.Since(started)
	st := deltaSyncStats{
		Provider:     cfg.providerID,
		Pages:        int(pagesScanned),
		NewItems:     newTotal,
		UpdatedItems: updatedTotal,
		EarlyStops:   int(earlyStops),
		ShardsTotal:  len(cfg.shards),
		DurationMs:   dur.Milliseconds(),
	}
	st.Message = fmt.Sprintf(
		"%s (Delta Sync %.1fs): quét %d trang (%d/%d mục tự dừng sớm) → +%d truyện mới, %d cập nhật chương/trạng thái.",
		cfg.name, dur.Seconds(), st.Pages, st.EarlyStops, st.ShardsTotal, st.NewItems, st.UpdatedItems,
	)
	saveDeltaJobNote(db, "delta:"+cfg.providerID, "finished", st.Pages, st.NewItems+st.UpdatedItems, st.Message)
	if st.NewItems > 0 || st.UpdatedItems > 0 {
		markCatalogCachesStale(db)
	}
	return st, nil
}

// deltaSyncTTShu8 combines:
//   1) /sort/1..10/ page 1..2 with Early-Stop (catches active chapter updates with chapter_count)
//   2) Tail sitemap (last 2 info_*.xml files) + sitemap/update_1.xml diffed against novel_sources & crawl_seen,
//      fetching only genuinely unseen /info/{id}.html pages!
func deltaSyncTTShu8(ctx context.Context, db *sql.DB) (deltaSyncStats, error) {
	started := time.Now()
	st, err := runShardDeltaSync(ctx, db, shardDeltaConfig{
		providerID: "ttshu8",
		name:       "TTShu8",
		shards:     ttshu8BaseShards,
		maxPages:   2,
		workers:    2,
		pageDelay:  450 * time.Millisecond,
		buildURL: func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://www.ttshu8.net/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.ttshu8.net/%s/%d/", sh.Path, p)
		},
		parse: parseTtshu8CatalogDoc,
	})
	if err != nil {
		return st, err
	}

	// Tail Sitemap + update_1.xml incremental check
	sCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	idxDoc, idxErr := fetchExternalDoc(sCtx, ttRoot+"sitemap.xml")
	cancel()
	var tailNew int64
	var tailChecked int
	if idxErr == nil && idxDoc != nil {
		infoMaps := ttLocations(idxDoc, "sitemap > loc", ttInfoMap)
		xmlTargets := []string{ttRoot + "sitemap/update_1.xml"}
		if n := len(infoMaps); n > 0 {
			if n >= 2 {
				xmlTargets = append(xmlTargets, infoMaps[n-2])
			}
			xmlTargets = append(xmlTargets, infoMaps[n-1])
		}

		candidateSet := make(map[string]bool)
		var candidates []string
		for _, u := range xmlTargets {
			xCtx, xCancel := context.WithTimeout(ctx, 15*time.Second)
			xDoc, xErr := fetchExternalDoc(xCtx, u)
			xCancel()
			if xErr != nil || xDoc == nil {
				continue
			}
			st.Pages++
			ids := ttLocations(xDoc, "url > loc", ttBookInfo)
			if isSQLite() && len(ids) > 0 {
				sqliteWriteMu.Lock()
				_, _ = db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS tt_manifest(external_id TEXT PRIMARY KEY)")
				sqliteWriteMu.Unlock()
				_ = stageTT(ctx, db, ids)
			}
			// Walk from newest (tail of XML) backwards
			for i := len(ids) - 1; i >= 0; i-- {
				id := ids[i]
				if !candidateSet[id] {
					candidateSet[id] = true
					candidates = append(candidates, id)
				}
			}
			if wait(ctx, 350*time.Millisecond) != nil {
				break
			}
		}

		// Filter out IDs already present in novel_sources OR already audited in crawl_seen
		var unseen []string
		for start := 0; start < len(candidates) && len(unseen) < 60; start += 200 {
			chunk := candidates[start:min(start+200, len(candidates))]
			ph := strings.Repeat("?,", len(chunk)-1) + "?"
			known := make(map[string]bool, len(chunk))

			nsArgs := make([]any, 0, len(chunk)+1)
			nsArgs = append(nsArgs, "ttshu8")
			for _, id := range chunk {
				nsArgs = append(nsArgs, id)
			}
			if rs, qErr := db.QueryContext(ctx, `SELECT external_id FROM novel_sources WHERE provider = ? AND external_id IN (`+ph+`)`, nsArgs...); qErr == nil {
				for rs.Next() {
					var id string
					if rs.Scan(&id) == nil {
						known[id] = true
					}
				}
				rs.Close()
			}

			csArgs := make([]any, 0, len(chunk)+1)
			csArgs = append(csArgs, "crawl:ttshu8")
			for _, id := range chunk {
				csArgs = append(csArgs, id)
			}
			if rs, qErr := db.QueryContext(ctx, `SELECT external_id FROM crawl_seen WHERE job = ? AND external_id IN (`+ph+`)`, csArgs...); qErr == nil {
				for rs.Next() {
					var id string
					if rs.Scan(&id) == nil {
						known[id] = true
					}
				}
				rs.Close()
			}

			for _, id := range chunk {
				if !known[id] {
					unseen = append(unseen, id)
					if len(unseen) >= 60 {
						break
					}
				}
			}
		}

		// Fetch unseen /info/{id}.html in polite 2-worker waves
		if len(unseen) > 0 {
			var fetched []catalogEntry
			for i := 0; i < len(unseen); i += 2 {
				if ctx.Err() != nil {
					break
				}
				batchIDs := unseen[i:min(i+2, len(unseen))]
				wave := make([]catalogEntry, len(batchIDs))
				var wg sync.WaitGroup
				for j, id := range batchIDs {
					wg.Add(1)
					go func(idx int, bid string) {
						defer wg.Done()
						iCtx, iCancel := context.WithTimeout(ctx, 15*time.Second)
						doc, fErr := fetchExternalDoc(iCtx, ttRoot+"info/"+bid+".html")
						iCancel()
						if fErr == nil && doc != nil {
							wave[idx], _ = parseTTInfo(doc, bid)
						}
					}(j, id)
				}
				wg.Wait()
				for _, e := range wave {
					if e.SourceID != "" {
						fetched = append(fetched, e)
						tailChecked++
					}
				}
				if wait(ctx, 450*time.Millisecond) != nil {
					break
				}
			}
			st.Pages += tailChecked
			if len(fetched) > 0 {
				added, _, uErr := fastBatchUpsertEntries(ctx, db, fetched)
				if uErr == nil {
					recordDeltaSeen(ctx, db, "ttshu8", fetched)
					tailNew = added
					st.NewItems += added
				}
			}
		}
	}

	st.DurationMs = time.Since(started).Milliseconds()
	st.Message = fmt.Sprintf(
		"TTShu8 (Delta Sync + Sitemap đuôi %.1fs): quét %d trang (%d ID mới từ sitemap đuôi) → +%d truyện mới, %d cập nhật chương.",
		float64(st.DurationMs)/1000.0, st.Pages, tailChecked, st.NewItems, st.UpdatedItems,
	)
	saveDeltaJobNote(db, "delta:ttshu8", "finished", st.Pages, st.NewItems+st.UpdatedItems, st.Message)
	if tailNew > 0 {
		markCatalogCachesStale(db)
	}
	return st, nil
}

// s17kDeltaShards covers all 12 real free-only categories on 17K (status=0 covers both ongoing & completed,
// sort=0 sorts strictly by latest update timestamp, free=1 只看免费, style=0 30 books/page).
var s17kDeltaShards = []catalogShard{
	{"2_21_0_0_0", "xuanhuan", "Huyền huyễn Miễn phí"},
	{"2_24_0_0_0", "wuxia", "Tiên hiệp Miễn phí"},
	{"2_3_0_0_0", "dushi", "Đô thị Miễn phí"},
	{"2_22_0_0_0", "junshi", "Lịch sử Quân sự Miễn phí (lưu kho chặn)"},
	{"2_23_0_0_0", "wangyou", "Võng du Miễn phí"},
	{"2_14_0_0_0", "kehuan", "Khoa huyễn Miễn phí"},
	{"2_29_0_0_0", "kehuan", "Huyền nghi Miễn phí"},
	{"2_30_0_0_0", "tongren", "Khinh tiểu thuyết Miễn phí"},
	{"3_17_0_0_0", "yanqing", "Hiện ngôn Miễn phí"},
	{"3_5_0_0_0", "yanqing", "Cổ ngôn Miễn phí"},
	{"3_18_0_0_0", "yanqing", "Huyễn ngôn Miễn phí"},
	{"3_20_0_0_0", "yanqing", "Thanh xuân Miễn phí"},
}

// deltaSyncProvider runs Smart Delta Sync (Early-Stop on known frontier + Tail Sitemap) for a single provider.
func deltaSyncProvider(ctx context.Context, db *sql.DB, providerID string) (deltaSyncStats, error) {
	switch providerID {
	case "czbooks":
		// 15 main categories sorted strictly by latest update (/c/{cat}/new)
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "czbooks",
			name:       "CZBooks",
			shards:     czbooksShards[:15],
			maxPages:   6,
			workers:    8,
			buildURL: func(sh catalogShard, p int) string {
				if p == 1 {
					return fmt.Sprintf("https://czbooks.net/c/%s/new", sh.Path)
				}
				return fmt.Sprintf("https://czbooks.net/c/%s/new/%d", sh.Path, p)
			},
			parse: parseCzbooksCatalogDoc,
		})

	case "qimao":
		// Male (0) + Female (1) Original channels sorted by verified update_time (skips Published channel 2;
		// each card carries its exact a.s-category tag so mapQimaoCategory blocks 官场 and auto-blacklists 军事/历史).
		qmChannels := []catalogShard{
			{"0", "xuanhuan", "Nam tần gốc (update_time)"},
			{"1", "yanqing", "Nữ tần gốc (update_time)"},
		}
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "qimao",
			name:       "Qimao",
			shards:     qmChannels,
			maxPages:   12,
			workers:    1,
			pageDelay:  450 * time.Millisecond,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://www.qimao.com/shuku/%s-a-a-a-a-a-a-update_time-%d/", sh.Path, p)
			},
			parse: parseQimaoCatalogDoc,
		})

	case "tadu":
		// Male (98) + Female (122) + ACG (270) channels sorted by 0 (latest update); each card carries a.classifyLt genre tag.
		tdChannels := []catalogShard{
			{"98", "xuanhuan", "Nam tần"},
			{"122", "yanqing", "Nữ tần"},
			{"270", "tongren", "Nhị thứ nguyên"},
		}
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "tadu",
			name:       "Tadu",
			shards:     tdChannels,
			maxPages:   10,
			workers:    3,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://www.tadu.com/store/%s-a-0-0-a-20-p-%d-%s", sh.Path, p, sh.Path)
			},
			parse: parseTaduCatalogDoc,
		})

	case "ptwxz":
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "ptwxz",
			name:       "PTWXZ",
			shards:     ptwxzShards,
			maxPages:   5,
			workers:    1,
			pageDelay:  450 * time.Millisecond,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://www.piaotia.com/booksort%s/0/%d.html", sh.Path, p)
			},
			parse: parsePTWXZCatalogDoc,
		})

	case "uukanshu":
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "uukanshu",
			name:       "UUkanshu",
			shards:     uukanshuShards,
			maxPages:   5,
			workers:    4,
			buildURL: func(sh catalogShard, p int) string {
				if sh.Path == "quanben" {
					if p > 2 {
						return ""
					}
					return fmt.Sprintf("https://uukanshu.cc/quanben/%d.html", p)
				}
				return fmt.Sprintf("https://uukanshu.cc/class_%s_%d.html", sh.Path, p)
			},
			parse: func(doc *goquery.Document, section string) []catalogEntry {
				status := "Đang ra"
				if strings.Contains(doc.Find("title").First().Text(), "全本") {
					status = "Hoàn thành"
				}
				return parseUukanshuCatalogDocWithStatus(doc, section, status)
			},
		})

	case "trxs":
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "trxs",
			name:       "TRXS",
			shards:     trxsShards,
			maxPages:   5,
			workers:    2,
			buildURL: func(sh catalogShard, p int) string {
				if sh.Path == "tags-150" {
					if p > 2 {
						return ""
					}
					return fmt.Sprintf("https://www.trxs.cc/tags-150-%d.html", p-1)
				}
				if p == 1 {
					return "https://www.trxs.cc/tongren/"
				}
				return fmt.Sprintf("https://www.trxs.cc/tongren/index_%d.html", p)
			},
			parse: func(doc *goquery.Document, _ string) []catalogEntry {
				status := "Đang ra"
				if strings.Contains(doc.Find("title").First().Text(), "全本") {
					status = "Hoàn thành"
				}
				return parseTrxsCatalogDocWithStatus(doc, status)
			},
		})

	case "quanben5":
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "quanben5",
			name:       "Quanben5",
			shards:     quanben5Shards,
			maxPages:   4,
			workers:    4,
			buildURL: func(sh catalogShard, p int) string {
				if p == 1 {
					return fmt.Sprintf("https://www.quanben5.com/category/%s.html", sh.Path)
				}
				return fmt.Sprintf("https://www.quanben5.com/category/%s_%d.html", sh.Path, p)
			},
			parse: parseQuanben5CatalogDoc,
		})

	case "17k":
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "17k",
			name:       "17K (Miễn phí)",
			shards:     s17kDeltaShards,
			maxPages:   5,
			workers:    4,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://www.17k.com/all/book/%s_0_1_0_%d.html", sh.Path, p)
			},
			parse: parse17kCatalogDoc,
		})

	case "3ywx":
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID:  "3ywx",
			name:        "3YWX",
			shards:      ywxShards[:8],
			maxPages:    3,
			workers:     2,
			pageTimeout: 12 * time.Second,
			buildURL: func(sh catalogShard, p int) string {
				if p == 1 {
					return fmt.Sprintf("https://www.3ywx.com/%s/", sh.Path)
				}
				return fmt.Sprintf("https://www.3ywx.com/%s/%d.html", sh.Path, p)
			},
			parse: parse3ywxCatalogDoc,
		})

	case "ttshu8":
		return deltaSyncTTShu8(ctx, db)

	case "biquge365":
		// 8 real categories (/sort/1..8) sorted strictly by latest update date (12-28 first!), Early-Stop @ 8 workers!
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "biquge365",
			name:       "Biquge365",
			shards:     biquge365Shards[:8],
			maxPages:   6,
			workers:    8,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://www.biquge365.net/%s_%d/", sh.Path, p)
			},
			parse: parseBiquge365CatalogDoc,
		})

	case "zongheng":
		// Official FREE (v0) Male + Female channels sorted by u0 (latest update timestamp), Early-Stop @ 2 workers.
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "zongheng",
			name:       "Zongheng (Miễn phí)",
			shards:     zonghengFreeShards,
			maxPages:   8,
			workers:    2,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://book.zongheng.com/store/c0/c0/%s/u0/p%d/v0/s9/t0/u0/i1/ALL.html", sh.Path, p)
			},
			parse: parseZonghengCatalogDoc,
		})

	case "hjwzw":
		// 12 real categories (newest/recently updated first), Early-Stop @ 4 workers.
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "hjwzw",
			name:       "HJWZW",
			shards:     hjwzwShards[:12],
			maxPages:   4,
			workers:    4,
			buildURL: func(sh catalogShard, p int) string {
				esc := url.PathEscape(sh.Path)
				if p == 1 {
					return fmt.Sprintf("https://tw.hjwzw.com/List/%s", esc)
				}
				return fmt.Sprintf("https://tw.hjwzw.com/List/%s_%d", esc, p)
			},
			parse: parseHjwzwCatalogDoc,
		})

	case "shucang":
		// 16 categories sorted by newest update (0_{cat}_0_1.html), 1 page each @ 2 polite workers (~3s total, 0 rate limits).
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "shucang",
			name:       "Shucang",
			shards:     buildShucangDeltaShards(),
			maxPages:   1,
			workers:    2,
			pageDelay:  250 * time.Millisecond,
			buildURL: func(sh catalogShard, p int) string {
				if p > 1 {
					return ""
				}
				return fmt.Sprintf("https://www.shucang.cc/library/%s.html", sh.Path)
			},
			parse: parseShucangCatalogDoc,
		})

	case "sto55":
		// 9 real categories (newest update first) + /full_ (completed), Early-Stop @ 4 workers (~1-2s on Cloudflare SIN!).
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "sto55",
			name:       "Sto55",
			shards:     sto55Shards,
			maxPages:   5,
			workers:    4,
			buildURL: func(sh catalogShard, p int) string {
				if sh.Path == "full" {
					if p > 2 {
						return ""
					}
					return fmt.Sprintf("https://sto55.com/full_%d.html", p)
				}
				return fmt.Sprintf("https://sto55.com/class_%s_%d.html", sh.Path, p)
			},
			parse: func(doc *goquery.Document, section string) []catalogEntry {
				status := "Đang ra"
				t := doc.Find("title").First().Text()
				if strings.Contains(t, "全本") || strings.Contains(t, "完本") || strings.Contains(t, "完結") || strings.Contains(t, "完结") ||
					doc.Find("a[href*='/full_2.html'], a[href*='/full_3.html']").Length() > 0 {
					status = "Hoàn thành"
				}
				return parseSto55CatalogDocWithStatus(doc, section, status)
			},
		})

	case "ihuaben":
		// 12 core official channels sorted by /createtime (newest first), Early-Stop @ 4 workers (~2-3s!).
		return runShardDeltaSync(ctx, db, shardDeltaConfig{
			providerID: "ihuaben",
			name:       "Ihuaben",
			shards:     ihuabenCoreShards,
			maxPages:   5,
			workers:    4,
			buildURL: func(sh catalogShard, p int) string {
				return fmt.Sprintf("https://www.ihuaben.com/category/%s/createtime/%d.html", sh.Path, p)
			},
			parse: parseIhuabenCatalogDoc,
		})

	default:
		return deltaSyncStats{}, validation("Nguồn này hiện đang tạm tắt hoặc chưa hỗ trợ cập nhật nhanh.")
	}
}

func saveDeltaJobNote(db *sql.DB, jobKey, state string, pages int, changed int64, note string) {
	if db == nil {
		return
	}
	ts := now()
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
		_, _ = db.Exec(`
			INSERT INTO sync_jobs(job_key, state, next_page, source_pages, inserted, note, updated_at)
			VALUES(?, ?, ?, 0, ?, ?, ?)
			ON CONFLICT(job_key) DO UPDATE SET
				state=excluded.state,
				next_page=excluded.next_page,
				inserted=excluded.inserted,
				note=excluded.note,
				updated_at=excluded.updated_at`,
			jobKey, state, pages, changed, cut(note, 290), ts)
		return
	}
	_, _ = db.Exec(`
		INSERT INTO sync_jobs(job_key, state, next_page, source_pages, inserted, note, updated_at)
		VALUES(?, ?, ?, 0, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			state=VALUES(state),
			next_page=VALUES(next_page),
			inserted=VALUES(inserted),
			note=VALUES(note),
			updated_at=VALUES(updated_at)`,
		jobKey, state, pages, changed, cut(note, 290), ts)
}

var deltaAllState struct {
	sync.Mutex
	running bool
	cancel  context.CancelFunc
}

// deltaAllTargets lists all 15 active clean web-novel sources (excludes blocked/dead/3ywx & static Public Domain).
var deltaAllTargets = []string{
	"czbooks", "biquge365", "sto55", "ihuaben", "shucang", "zongheng", "hjwzw", "17k", "tadu", "uukanshu", "trxs", "quanben5", "ptwxz", "qimao", "ttshu8",
}

// deltaFastTargets lists the 12 frequently-updating sources safe for 20-minute automatic polling.
// Completed archives (quanben5, hjwzw) and firewall-sensitive ttshu8 run on the deeper 60-minute cycle (and on manual click).
var deltaFastTargets = []string{
	"czbooks", "biquge365", "sto55", "ihuaben", "shucang", "zongheng", "17k", "tadu", "uukanshu", "trxs", "ptwxz", "qimao",
}

func isDeltaAllRunning() bool {
	deltaAllState.Lock()
	defer deltaAllState.Unlock()
	return deltaAllState.running
}

// startDeltaSyncAll launches a bounded-concurrency background Smart Delta Sync across all 15 active crawlable providers,
// skipping any provider that currently has an active Full Crawl running so requests never collide.
func startDeltaSyncAll(db *sql.DB, trigger string) (object, error) {
	return startDeltaSyncTargets(db, deltaAllTargets, trigger)
}

func startDeltaSyncTargets(db *sql.DB, targetPool []string, trigger string) (object, error) {
	deltaAllState.Lock()
	if deltaAllState.running {
		deltaAllState.Unlock()
		return object{
			"state":   "running",
			"message": "Tiến trình cập nhật mới tự động đang chạy nền.",
		}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	deltaAllState.running = true
	deltaAllState.cancel = cancel
	deltaAllState.Unlock()

	var targets []string
	for _, id := range targetPool {
		def, ok := getProviderDef(id)
		if !ok || !def.Enabled || !def.CrawlSupported || def.DefaultHealth == "blocked" {
			continue
		}
		providerCrawls.Lock()
		_, fullRunning := providerCrawls.cancels[id]
		providerCrawls.Unlock()
		if fullRunning {
			continue
		}
		targets = append(targets, id)
	}

	initMsg := fmt.Sprintf("Đang cập nhật mới thông minh %d nguồn (%s)...", len(targets), trigger)
	saveDeltaJobNote(db, "delta:all", "running", 0, 0, initMsg)

	go func() {
		defer func() {
			cancel()
			deltaAllState.Lock()
			deltaAllState.running = false
			deltaAllState.cancel = nil
			deltaAllState.Unlock()
		}()

		started := time.Now()
		var totalPages int64
		var totalNew int64
		var totalUpdated int64
		var doneCount int64

		// Run at most 3 providers simultaneously so EC2 RAM/CPU stays well below limits
		sem := make(chan struct{}, 3)
		var wg sync.WaitGroup
		for _, pid := range targets {
			wg.Add(1)
			go func(id string) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}
				pCtx, pCancel := context.WithTimeout(ctx, 3*time.Minute)
				pStart := time.Now()
				st, err := deltaSyncProvider(pCtx, db, id)
				obs.recordProviderCall(id, "delta", time.Since(pStart), err, false)
				pCancel()
				done := atomic.AddInt64(&doneCount, 1)
				if err == nil {
					p := atomic.AddInt64(&totalPages, int64(st.Pages))
					n := atomic.AddInt64(&totalNew, st.NewItems)
					u := atomic.AddInt64(&totalUpdated, st.UpdatedItems)
					saveDeltaJobNote(db, "delta:all", "running", int(p), n+u,
						fmt.Sprintf("Đang cập nhật mới %d/%d nguồn (xong %s) · +%d truyện mới, %d cập nhật chương...",
							done, len(targets), id, n, u))
				}
			}(pid)
		}
		wg.Wait()

		summary := fmt.Sprintf(
			"Hoàn tất cập nhật mới %d nguồn trong %.1fs (%s): quét %d trang → +%d truyện mới, %d cập nhật chương/trạng thái.",
			len(targets), time.Since(started).Seconds(), trigger, totalPages, totalNew, totalUpdated,
		)
		saveDeltaJobNote(db, "delta:all", "finished", int(totalPages), totalNew+totalUpdated, summary)
		log.Printf("[DeltaSync] %s", summary)
	}()

	return object{
		"state":   "running",
		"targets": targets,
		"count":   len(targets),
		"message": fmt.Sprintf("Đã bật Cập nhật mới thông minh (Early-Stop + Sitemap đuôi) cho %d nguồn (%s).", len(targets), strings.Join(targets, ", ")),
	}, nil
}

func getDeltaSyncStatus(ctx context.Context, db *sql.DB) object {
	job, _ := first(ctx, db, "SELECT state, next_page, inserted, note, updated_at FROM sync_jobs WHERE job_key='delta:all'")
	running := isDeltaAllRunning()
	if job == nil {
		return object{"state": "idle", "running": running}
	}
	if !running && str(job["state"]) == "running" {
		job["state"] = "finished"
	}
	job["running"] = running
	return job
}

// startAutoDeltaSyncScheduler runs 2-tier Smart Delta Sync in the background:
//   - Fast tier (12 live-updating sources) every AUTO_DELTA_SYNC_MINUTES (default 15 minutes; 0 disables).
//   - Full tier (all 15 active sources including ttshu8, quanben5, hjwzw) every 4th cycle (60 min at default 15m).
//   - Backward compatible with legacy AUTO_DELTA_SYNC_HOURS if AUTO_DELTA_SYNC_MINUTES is unset.
func startAutoDeltaSyncScheduler(ctx context.Context, db *sql.DB) {
	minutes := 15
	if raw := strings.TrimSpace(os.Getenv("AUTO_DELTA_SYNC_MINUTES")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			minutes = v
		}
	} else if rawH := strings.TrimSpace(os.Getenv("AUTO_DELTA_SYNC_HOURS")); rawH != "" {
		if v, err := strconv.Atoi(rawH); err == nil {
			minutes = v * 60
		}
	}
	if minutes <= 0 || db == nil {
		return
	}
	if minutes < 5 {
		minutes = 5 // Hard floor 5 minutes to protect upstream IP reputation
	}
	interval := time.Duration(minutes) * time.Minute
	go func() {
		// Wait 5 minutes after server boot before first automatic pass
		firstWait := min(5*time.Minute, interval)
		if wait(ctx, firstWait) != nil {
			return
		}
		tick := 0
		for ctx.Err() == nil {
			tick++
			if tick%4 == 0 {
				_, _ = startDeltaSyncTargets(db, deltaAllTargets, fmt.Sprintf("tự động đủ 15 nguồn · %dp/lần", minutes*4))
			} else {
				_, _ = startDeltaSyncTargets(db, deltaFastTargets, fmt.Sprintf("tự động nhanh 12 nguồn · %dp/lần", minutes))
			}
			if wait(ctx, interval) != nil {
				return
			}
		}
	}()
}
