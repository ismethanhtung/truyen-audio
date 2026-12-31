package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ExternalRankEntry represents a single ranked title fetched from an official
// public Chinese novel leaderboard (metadata only: title, author, position).
// Zero chapter content or copyrighted synopses are ever fetched or stored.
type ExternalRankEntry struct {
	Platform       string
	Board          string // "yuepiao", "bestseller", "hot", "newbook", "completed", "allvisit", "monthvisit", "weekvisit", "goodnum", "allvote"
	Category       string // "quality" | "trend" | "new" | "classic"
	RankPos        int
	OriginalTitle  string
	OriginalAuthor string
}

type rankSignalAgg struct {
	QualityBoost int
	TrendBoost   int
	ClassicBoost int
	Badges       []string
	Platforms    map[string]bool
}

var rankHTTPClient = &http.Client{Timeout: 10 * time.Second}

func rankFetchBytes(ctx context.Context, method, targetURL string, form url.Values) ([]byte, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.5")
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := rankHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 2<<20))
}

// 1. Zongheng Official Public JSON Leaderboard API
func fetchZonghengRanks(ctx context.Context) []ExternalRankEntry {
	boards := []struct {
		rankType string
		board    string
		cat      string
		pages    int
	}{
		{"1", "yuepiao", "trend", 3},
		{"3", "bestseller", "quality", 3},
		{"4", "newbook", "new", 3},
		{"5", "click", "trend", 2},
		{"9", "completed", "classic", 2},
	}
	var out []ExternalRankEntry
	for _, b := range boards {
		pos := 0
		for pg := 1; pg <= b.pages; pg++ {
			form := url.Values{
				"rankType": {b.rankType},
				"pageNum":  {fmt.Sprint(pg)},
				"pageSize": {"20"},
				"period":   {"0"},
			}
			raw, err := rankFetchBytes(ctx, http.MethodPost, "https://www.zongheng.com/api/rank/details", form)
			if err != nil {
				break
			}
			var parsed struct {
				Result struct {
					ResultList []struct {
						BookName   string `json:"bookName"`
						AuthorName string `json:"authorName"`
					} `json:"resultList"`
				} `json:"result"`
			}
			if json.Unmarshal(raw, &parsed) != nil || len(parsed.Result.ResultList) == 0 {
				break
			}
			for _, item := range parsed.Result.ResultList {
				t := normalizeOrigTitle(TradToSimp(strings.TrimSpace(item.BookName)))
				if t == "" {
					continue
				}
				pos++
				out = append(out, ExternalRankEntry{
					Platform:       "zongheng",
					Board:          b.board,
					Category:       b.cat,
					RankPos:        pos,
					OriginalTitle:  t,
					OriginalAuthor: strings.TrimSpace(item.AuthorName),
				})
			}
		}
	}
	return out
}

// 2. Qimao Official Public JSON Leaderboard API
func fetchQimaoRanks(ctx context.Context) []ExternalRankEntry {
	boards := []struct {
		isGirl   string
		rankType string
		board    string
		cat      string
		pages    int
	}{
		{"0", "1", "boy_hot", "trend", 3},
		{"0", "2", "boy_new", "new", 3},
		{"0", "3", "boy_over", "classic", 3},
		{"1", "1", "girl_hot", "trend", 2},
		{"1", "2", "girl_new", "new", 2},
		{"1", "3", "girl_over", "classic", 2},
	}
	var out []ExternalRankEntry
	for _, b := range boards {
		pos := 0
		for pg := 1; pg <= b.pages; pg++ {
			u := fmt.Sprintf("https://www.qimao.com/api/rank/book-list?is_girl=%s&rank_type=%s&date_type=2&page=%d", b.isGirl, b.rankType, pg)
			raw, err := rankFetchBytes(ctx, http.MethodGet, u, nil)
			if err != nil {
				break
			}
			var parsed struct {
				Data struct {
					TableData []struct {
						Title  string `json:"title"`
						Author string `json:"author"`
					} `json:"table_data"`
				} `json:"data"`
			}
			if json.Unmarshal(raw, &parsed) != nil || len(parsed.Data.TableData) == 0 {
				break
			}
			for _, item := range parsed.Data.TableData {
				t := normalizeOrigTitle(TradToSimp(strings.TrimSpace(item.Title)))
				if t == "" {
					continue
				}
				pos++
				out = append(out, ExternalRankEntry{
					Platform:       "qimao",
					Board:          b.board,
					Category:       b.cat,
					RankPos:        pos,
					OriginalTitle:  t,
					OriginalAuthor: strings.TrimSpace(item.Author),
				})
			}
		}
	}
	return out
}

var (
	reUUKanshuRankLink = regexp.MustCompile(`<a[^>]+href="(?:https?://uukanshu\.cc)?/book/\d+/"[^>]*>([^<]{2,40})</a>`)
	rePTWXZRankLink    = regexp.MustCompile(`bookinfo/\d+/\d+\.html"[^>]*>([^<]{2,40})</a>`)
)

// 3. UUKanshu Public Leaderboards (organically mirrors Qidian + Fanqie + Zongheng top hits)
func fetchUUKanshuRanks(ctx context.Context) []ExternalRankEntry {
	boards := []struct {
		slug  string
		cat   string
		pages int
	}{
		{"allvisit", "classic", 3},
		{"monthvisit", "trend", 3},
		{"weekvisit", "trend", 3},
		{"goodnum", "quality", 3},
		{"postdate", "new", 2},
	}
	var out []ExternalRankEntry
	for _, b := range boards {
		pos := 0
		seen := map[string]bool{}
		for pg := 1; pg <= b.pages; pg++ {
			u := fmt.Sprintf("https://uukanshu.cc/top/%s_%d.html", b.slug, pg)
			raw, err := rankFetchBytes(ctx, http.MethodGet, u, nil)
			if err != nil {
				break
			}
			matches := reUUKanshuRankLink.FindAllStringSubmatch(string(raw), -1)
			added := 0
			for _, m := range matches {
				label := strings.TrimSpace(m[1])
				if label == "" || label == "閱讀" || label == "阅读" || label == "立即閱讀" {
					continue
				}
				t := normalizeOrigTitle(TradToSimp(label))
				if t == "" || seen[t] {
					continue
				}
				seen[t] = true
				pos++
				added++
				out = append(out, ExternalRankEntry{
					Platform:      "uukanshu",
					Board:         b.slug,
					Category:      b.cat,
					RankPos:       pos,
					OriginalTitle: t,
				})
			}
			if added == 0 {
				break
			}
		}
	}
	return out
}

// 4. PTWXZ Public Leaderboards (strong classic & Qidian/Zongheng hit coverage)
func fetchPTWXZRanks(ctx context.Context) []ExternalRankEntry {
	boards := []struct {
		slug  string
		cat   string
		pages int
	}{
		{"allvisit", "classic", 3},
		{"monthvisit", "trend", 3},
		{"allvote", "quality", 3},
		{"goodnum", "quality", 3},
	}
	var out []ExternalRankEntry
	for _, b := range boards {
		pos := 0
		seen := map[string]bool{}
		for pg := 1; pg <= b.pages; pg++ {
			u := fmt.Sprintf("https://www.ptwxz.com/booktop%s/0/%d.html", b.slug, pg)
			raw, err := rankFetchBytes(ctx, http.MethodGet, u, nil)
			if err != nil {
				break
			}
			// PTWXZ pages are GBK/GB18030 encoded
			htmlText := decodeGBKOrUTF8(raw)
			matches := rePTWXZRankLink.FindAllStringSubmatch(htmlText, -1)
			added := 0
			for _, m := range matches {
				t := normalizeOrigTitle(TradToSimp(strings.TrimSpace(m[1])))
				if t == "" || seen[t] {
					continue
				}
				seen[t] = true
				pos++
				added++
				out = append(out, ExternalRankEntry{
					Platform:      "ptwxz",
					Board:         b.slug,
					Category:      b.cat,
					RankPos:       pos,
					OriginalTitle: t,
				})
			}
			if added == 0 {
				break
			}
		}
	}
	return out
}

// rankPositionPoints maps a 1-indexed leaderboard rank position to a smooth boost score.
func rankPositionPoints(platform string, pos int) int {
	if pos <= 0 {
		return 0
	}
	mult := 1.0
	switch platform {
	case "zongheng", "qimao":
		mult = 1.15
	case "uukanshu", "ptwxz":
		mult = 1.0
	}
	var base int
	switch {
	case pos <= 5:
		base = 24000 - (pos-1)*800
	case pos <= 15:
		base = 20000 - (pos-6)*500
	case pos <= 35:
		base = 15000 - (pos-16)*250
	case pos <= 60:
		base = 10000 - (pos-36)*160
	default:
		base = 6000 - (pos-61)*50
		if base < 2500 {
			base = 2500
		}
	}
	return int(float64(base) * mult)
}

// fetchAllExternalRanks concurrently fetches all 4 WAF-free public Chinese rank sources.
func fetchAllExternalRanks(ctx context.Context) []ExternalRankEntry {
	var wg sync.WaitGroup
	results := make([][]ExternalRankEntry, 4)
	fetchers := []func(context.Context) []ExternalRankEntry{
		fetchZonghengRanks,
		fetchQimaoRanks,
		fetchUUKanshuRanks,
		fetchPTWXZRanks,
	}
	for i, fn := range fetchers {
		wg.Add(1)
		go func(idx int, f func(context.Context) []ExternalRankEntry) {
			defer wg.Done()
			subCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			results[idx] = f(subCtx)
		}(i, fn)
	}
	wg.Wait()
	var merged []ExternalRankEntry
	for _, r := range results {
		merged = append(merged, r...)
	}
	return merged
}

// syncExternalRanksToDB stores freshly fetched public leaderboard entries into external_ranks,
// matches them to existing novels via UNIQUE(original_title), and returns per-novel aggregated boosts.
func syncExternalRanksToDB(ctx context.Context, db *sql.DB, entries []ExternalRankEntry) (map[int64]*rankSignalAgg, map[string]int, error) {
	aggByNovel := make(map[int64]*rankSignalAgg, len(entries))
	matchedPerPlatform := map[string]int{}
	if len(entries) == 0 || db == nil {
		return aggByNovel, matchedPerPlatform, nil
	}

	// Lookup novel_id by normalized original_title (fast UNIQUE index lookup)
	titleToID := make(map[string]int64, len(entries))
	for _, e := range entries {
		if _, seen := titleToID[e.OriginalTitle]; seen {
			continue
		}
		var nid int64
		if err := db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title = ? LIMIT 1", e.OriginalTitle).Scan(&nid); err == nil && nid > 0 {
			titleToID[e.OriginalTitle] = nid
		} else {
			titleToID[e.OriginalTitle] = 0
		}
	}

	ts := now()
	if isSQLite() {
		sqliteWriteMu.Lock()
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		if isSQLite() {
			sqliteWriteMu.Unlock()
		}
		return aggByNovel, matchedPerPlatform, err
	}
	_, _ = tx.ExecContext(ctx, "DELETE FROM external_ranks")
	stmt, sErr := tx.PrepareContext(ctx, `
		INSERT INTO external_ranks(platform, board, rank_pos, original_title, original_author, novel_id, updated_at)
		VALUES (?,?,?,?,?,?,?)
		ON CONFLICT(platform, board, rank_pos) DO UPDATE SET
			original_title=excluded.original_title,
			original_author=excluded.original_author,
			novel_id=excluded.novel_id,
			updated_at=excluded.updated_at`)
	if sErr == nil {
		for _, e := range entries {
			nid := titleToID[e.OriginalTitle]
			var nidArg any
			if nid > 0 {
				nidArg = nid
			}
			_, _ = stmt.ExecContext(ctx, e.Platform, e.Board, e.RankPos, cut(e.OriginalTitle, 250), cut(e.OriginalAuthor, 150), nidArg, ts)
		}
		stmt.Close()
	}
	_ = tx.Commit()
	if isSQLite() {
		sqliteWriteMu.Unlock()
	}

	// Build aggregated per-novel signals (respecting multi-platform compounding with clean caps)
	for _, e := range entries {
		nid := titleToID[e.OriginalTitle]
		if nid <= 0 {
			continue
		}
		agg := aggByNovel[nid]
		if agg == nil {
			agg = &rankSignalAgg{Platforms: map[string]bool{}}
			aggByNovel[nid] = agg
		}
		if !agg.Platforms[e.Platform] {
			agg.Platforms[e.Platform] = true
			matchedPerPlatform[e.Platform]++
		}
		pts := rankPositionPoints(e.Platform, e.RankPos)
		switch e.Category {
		case "new":
			agg.TrendBoost += pts
			agg.QualityBoost += pts / 2
		case "trend":
			agg.TrendBoost += pts
			agg.QualityBoost += int(float64(pts) * 0.85)
		case "classic":
			agg.ClassicBoost += pts
			agg.QualityBoost += int(float64(pts) * 0.90)
		default: // "quality"
			agg.QualityBoost += pts
			agg.TrendBoost += pts / 2
			agg.ClassicBoost += pts / 2
		}
		if len(agg.Badges) < 3 {
			agg.Badges = append(agg.Badges, fmt.Sprintf("%s:%s:%d", e.Platform, e.Board, e.RankPos))
		}
	}

	// Multi-platform confirmation bonus + hard caps so boosts stay well-calibrated
	for _, agg := range aggByNovel {
		if len(agg.Platforms) >= 2 {
			multiBonus := (len(agg.Platforms) - 1) * 7000
			agg.QualityBoost += multiBonus
			agg.TrendBoost += multiBonus
			agg.ClassicBoost += multiBonus
		}
		if agg.QualityBoost > 55000 {
			agg.QualityBoost = 55000
		}
		if agg.TrendBoost > 55000 {
			agg.TrendBoost = 55000
		}
		if agg.ClassicBoost > 55000 {
			agg.ClassicBoost = 55000
		}
	}
	return aggByNovel, matchedPerPlatform, nil
}

// loadExternalRankSignalsFromDB loads previously stored external_ranks from DB
// so score recalculation can reuse them without re-fetching over HTTP.
func loadExternalRankSignalsFromDB(ctx context.Context, db *sql.DB) map[int64]*rankSignalAgg {
	aggByNovel := make(map[int64]*rankSignalAgg)
	rows, err := db.QueryContext(ctx, `
		SELECT platform, board, rank_pos, novel_id
		FROM external_ranks
		WHERE novel_id IS NOT NULL AND novel_id > 0`)
	if err != nil {
		return aggByNovel
	}
	defer rows.Close()
	for rows.Next() {
		var plat, board string
		var pos int
		var nid int64
		if rows.Scan(&plat, &board, &pos, &nid) != nil || nid <= 0 {
			continue
		}
		agg := aggByNovel[nid]
		if agg == nil {
			agg = &rankSignalAgg{Platforms: map[string]bool{}}
			aggByNovel[nid] = agg
		}
		agg.Platforms[plat] = true
		pts := rankPositionPoints(plat, pos)
		cat := boardCategory(board)
		switch cat {
		case "new":
			agg.TrendBoost += pts
			agg.QualityBoost += pts / 2
		case "trend":
			agg.TrendBoost += pts
			agg.QualityBoost += int(float64(pts) * 0.85)
		case "classic":
			agg.ClassicBoost += pts
			agg.QualityBoost += int(float64(pts) * 0.90)
		default:
			agg.QualityBoost += pts
			agg.TrendBoost += pts / 2
			agg.ClassicBoost += pts / 2
		}
		if len(agg.Badges) < 3 {
			agg.Badges = append(agg.Badges, fmt.Sprintf("%s:%s:%d", plat, board, pos))
		}
	}
	for _, agg := range aggByNovel {
		if len(agg.Platforms) >= 2 {
			multiBonus := (len(agg.Platforms) - 1) * 7000
			agg.QualityBoost += multiBonus
			agg.TrendBoost += multiBonus
			agg.ClassicBoost += multiBonus
		}
		if agg.QualityBoost > 55000 {
			agg.QualityBoost = 55000
		}
		if agg.TrendBoost > 55000 {
			agg.TrendBoost = 55000
		}
		if agg.ClassicBoost > 55000 {
			agg.ClassicBoost = 55000
		}
	}
	return aggByNovel
}

func boardCategory(board string) string {
	switch board {
	case "newbook", "boy_new", "girl_new", "postdate":
		return "new"
	case "yuepiao", "click", "boy_hot", "girl_hot", "monthvisit", "weekvisit":
		return "trend"
	case "completed", "boy_over", "girl_over", "allvisit":
		return "classic"
	default:
		return "quality"
	}
}

func decodeGBKOrUTF8(raw []byte) string {
	s := string(raw)
	if strings.Contains(strings.ToLower(s), "charset=utf-8") || strings.Contains(strings.ToLower(s), `charset="utf-8"`) {
		return s
	}
	if decoded, _, err := decode(raw, "gb18030"); err == nil && decoded != "" {
		return decoded
	}
	return s
}

func logRankSeedSummary(entries []ExternalRankEntry, matched map[string]int, elapsed time.Duration) {
	totalMatched := 0
	for _, n := range matched {
		totalMatched += n
	}
	log.Printf("[RankSeeder] Fetched %d rank entries -> matched %d unique novels across platforms %v in %s",
		len(entries), totalMatched, matched, elapsed.Round(time.Millisecond))
}
