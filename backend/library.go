package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func like(s string) string {
	return "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(clean(s, 150)) + "%"
}
func where(conditions []string) string {
	if len(conditions) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(conditions, " AND ")
}
func paginate(n, page, size int) (int, int) {
	last := max(1, (n+size-1)/size)
	return min(max(1, page), 10000, last), last
}
func first(ctx context.Context, db *sql.DB, q string, args ...any) (object, error) {
	list, e := rows(ctx, db, q, args...)
	if e != nil {
		return nil, e
	}
	if len(list) == 0 {
		return nil, sql.ErrNoRows
	}
	return list[0], nil
}
func sectionByGenre(genre string) (string, bool) {
	for code, label := range sections {
		if code != "all" && label == genre {
			return code, true
		}
	}
	return "", false
}

func libraryGenres(ctx context.Context, db *sql.DB) ([]string, error) {
	seen := map[string]struct{}{}
	for code, label := range sections {
		if code != "all" {
			seen[label] = struct{}{}
		}
	}
	rs, err := db.QueryContext(ctx, "SELECT DISTINCT COALESCE(genre,'Chưa phân loại') FROM stories")
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	for rs.Next() {
		var g string
		if err := rs.Scan(&g); err != nil {
			return nil, err
		}
		if g != "" {
			seen[g] = struct{}{}
		}
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	genres := make([]string, 0, len(seen))
	for g := range seen {
		genres = append(genres, g)
	}
	sort.Strings(genres)
	return genres, nil
}

func library(ctx context.Context, db *sql.DB, p url.Values) (object, error) {
	q := clean(p.Get("q"), 150)
	genreFilter := clean(p.Get("genre"), 100)
	if genreFilter == "all" {
		genreFilter = ""
	}
	formatFilter := p.Get("format")
	sizeFilter := p.Get("size")
	sortBy := p.Get("sort")

	genres, err := libraryGenres(ctx, db)
	if err != nil {
		return nil, err
	}

	// 1. Query local stories (small table, always < 1ms)
	var sTerms []string
	var sArgs []any
	if q != "" {
		v := like(q)
		sTerms = append(sTerms, "(s.title LIKE ? ESCAPE '!' OR s.author LIKE ? ESCAPE '!' OR COALESCE(s.original_title,'') LIKE ? ESCAPE '!')")
		sArgs = append(sArgs, v, v, v)
	}
	if genreFilter != "" {
		sTerms = append(sTerms, "COALESCE(s.genre,'Chưa phân loại')=?")
		sArgs = append(sArgs, genreFilter)
	}
	var hTerms []string
	if f := map[string]string{"audio": "audioCount>0", "text": "total>0 AND audioCount=0", "ready": "total>0"}[formatFilter]; f != "" {
		hTerms = append(hTerms, f)
	}
	if f := map[string]string{"short": "total BETWEEN 1 AND 9", "mid": "total BETWEEN 10 AND 100", "long": "total>100"}[sizeFilter]; f != "" {
		hTerms = append(hTerms, f)
	}
	storyOrder := "s.id=2 DESC, s.id DESC"
	switch sortBy {
	case "chapters":
		storyOrder = "total DESC, s.id DESC"
	case "az":
		storyOrder = "s.title ASC, s.id DESC"
	}
	storySQL := `SELECT s.id, s.title, s.author, COALESCE(s.original_title,'') AS originalTitle,
		COALESCE(s.genre,'Chưa phân loại') AS genre, COALESCE(s.description,'') AS description,
		(s.cover_hash IS NOT NULL OR s.cover IS NOT NULL) AS hasCover,
		COUNT(c.id) AS total, COUNT(c.active_audio) AS audioCount
		FROM stories s
		LEFT JOIN chapters c ON c.story_id=s.id AND c.published=1` + where(sTerms) + " GROUP BY s.id"
	if len(hTerms) > 0 {
		storySQL += " HAVING " + strings.Join(hTerms, " AND ")
	}
	storySQL += " ORDER BY " + storyOrder
	storyItems, err := rows(ctx, db, storySQL, sArgs...)
	if err != nil {
		return nil, err
	}
	for _, item := range storyItems {
		item["pending"] = false
		item["cover"] = ""
	}

	// 2. If format/size filter is active, source_catalog (0 chapters) cannot match
	includeCatalog := len(hTerms) == 0
	var cTerms []string
	var cArgs []any
	if includeCatalog {
		cTerms = append(cTerms, "story_id IS NULL")
		if genreFilter != "" {
			if sec, ok := sectionByGenre(genreFilter); ok {
				cTerms = append(cTerms, "section=?")
				cArgs = append(cArgs, sec)
			} else {
				includeCatalog = false
			}
		}
		if includeCatalog && q != "" {
			v := like(q)
			cTerms = append(cTerms, "(title LIKE ? ESCAPE '!' OR author LIKE ? ESCAPE '!' OR original_title LIKE ? ESCAPE '!')")
			cArgs = append(cArgs, v, v, v)
		}
	}

	catalogTotal := 0
	if includeCatalog {
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_catalog"+where(cTerms), cArgs...).Scan(&catalogTotal); err != nil {
			return nil, err
		}
	}

	total := len(storyItems) + catalogTotal
	pg, _ := strconv.Atoi(p.Get("page"))
	page, pages := paginate(total, pg, 18)
	offset := (page - 1) * 18
	limit := 18

	// 3. Slice stories + fetch ONLY the needed <= 18 rows from source_catalog via index
	items := make([]map[string]any, 0, limit)
	if offset < len(storyItems) {
		end := min(len(storyItems), offset+limit)
		items = append(items, storyItems[offset:end]...)
	}
	remaining := limit - len(items)
	if remaining > 0 && includeCatalog && catalogTotal > 0 {
		catOffset := max(0, offset-len(storyItems))
		catOrder := "source_number DESC, source_id DESC"
		if sortBy == "az" {
			catOrder = "title ASC, source_number DESC, source_id DESC"
		}
		catSQL := `SELECT source_id, source_number, section, title, author, original_title AS originalTitle,
			COALESCE(description,'') AS description, cover_url
			FROM source_catalog` + where(cTerms) + " ORDER BY " + catOrder + " LIMIT ? OFFSET ?"
		catItems, err := rows(ctx, db, catSQL, append(cArgs, remaining, catOffset)...)
		if err != nil {
			return nil, err
		}
		for _, item := range catItems {
			item["id"] = item["source_id"]
			item["genre"] = sections[str(item["section"])]
			if item["genre"] == "" {
				item["genre"] = "Chưa phân loại"
			}
			item["cover"] = safeURL(str(item["cover_url"]), "cover")
			item["hasCover"] = 0
			item["total"] = 0
			item["audioCount"] = 0
			item["pending"] = true
			delete(item, "source_id")
			delete(item, "section")
			delete(item, "cover_url")
			items = append(items, item)
		}
	}

	return object{"total": total, "page": page, "pages": pages, "genres": genres, "items": items}, nil
}
func sourceBook(ctx context.Context, db *sql.DB, key string) (object, error) {
	var id int
	e := db.QueryRowContext(ctx, "SELECT story_id FROM source_catalog WHERE source_id=? AND story_id IS NOT NULL", key).Scan(&id)
	if e == nil {
		return object{"canonicalId": id}, nil
	}
	if e != sql.ErrNoRows {
		return nil, e
	}
	row, e := first(ctx, db, `SELECT title,author,section,status,cover_url,source_url,synopsis_state AS descriptionState,COALESCE(description,'') AS description
 FROM source_catalog WHERE source_id=?`, key)
	if e != nil {
		return nil, e
	}
	desc := ""
	if row["descriptionState"] == "saved" {
		words := strings.Fields(str(row["description"]))
		desc = strings.Join(words[:min(len(words), 25)], " ")
		if len(words) > 25 || utf8.RuneCountInString(desc) > 240 {
			desc = cut(desc, 240) + "…"
		}
	}
	row["description"] = desc
	row["genre"] = sections[str(row["section"])]
	row["chapters"] = []any{}
	row["cover"] = safeURL(str(row["cover_url"]), "cover")
	if b, ok := link(str(row["source_url"])); ok && b.Key == key {
		row["sourceUrl"] = b.URL
	}
	delete(row, "source_url")
	delete(row, "cover_url")
	delete(row, "section")
	return row, nil
}
func formatUpdatedDate(ts int64) string {
	if ts <= 0 {
		return ""
	}
	if ts > 1e11 {
		return time.UnixMilli(ts).Format("2006-01-02")
	}
	return time.Unix(ts, 0).Format("2006-01-02")
}

func stored(ctx context.Context, db *sql.DB, in input) (object, error) {
	var terms []string
	var args []any
	if in.WithoutContent {
		terms = append(terms, "n.best_chapter_count=0 AND n.legacy_story_id IS NULL")
	}
	if in.Filter != "" && in.Filter != "all" {
		terms = append(terms, "EXISTS (SELECT 1 FROM novel_sources ns WHERE ns.novel_id=n.id AND ns.provider=?)")
		args = append(args, in.Filter)
	}
	if in.Section != "" && in.Section != "all" {
		if label := sections[in.Section]; label != "" {
			terms = append(terms, "n.genre=?")
			args = append(args, label)
		} else {
			terms = append(terms, "n.genre=?")
			args = append(args, in.Section)
		}
	}
	if in.Status != "" {
		terms = append(terms, "n.status=?")
		args = append(args, in.Status)
	}
	qClean := clean(in.Query, 150)
	ftsArgIdx := -1
	if q := qClean; q != "" {
		if isSQLite() {
			if idNum, err := strconv.ParseInt(q, 10, 64); err == nil && idNum > 0 {
				terms = append(terms, "(n.id=? OR EXISTS (SELECT 1 FROM novel_sources ns WHERE ns.novel_id=n.id AND ns.external_id=?))")
				args = append(args, idNum, q)
			} else if ftsQ := buildFTS5Query(q); ftsQ != "" {
				ftsArgIdx = len(args)
				terms = append(terms, "n.id IN (SELECT rowid FROM novels_fts WHERE novels_fts MATCH ?)")
				args = append(args, ftsQ)
			} else {
				nv := like(normalizeVI(q))
				terms = append(terms, "(n.title_norm LIKE ? ESCAPE '!' OR n.hanviet_norm LIKE ? ESCAPE '!' OR n.author_norm LIKE ? ESCAPE '!' OR n.original_title LIKE ? ESCAPE '!')")
				args = append(args, nv, nv, nv, like(q))
			}
		} else {
			v := like(q)
			if idNum, err := strconv.ParseInt(q, 10, 64); err == nil && idNum > 0 {
				terms = append(terms, "(n.id=? OR n.title LIKE ? ESCAPE '!' OR n.original_title LIKE ? ESCAPE '!' OR n.author LIKE ? ESCAPE '!' OR n.original_author LIKE ? ESCAPE '!' OR EXISTS (SELECT 1 FROM novel_sources ns WHERE ns.novel_id=n.id AND (ns.external_id=? OR CONCAT(ns.provider, ':', ns.external_id)=?)))")
				args = append(args, idNum, v, v, v, v, q, q)
			} else {
				terms = append(terms, "(n.title LIKE ? ESCAPE '!' OR n.original_title LIKE ? ESCAPE '!' OR n.author LIKE ? ESCAPE '!' OR n.original_author LIKE ? ESCAPE '!' OR EXISTS (SELECT 1 FROM novel_sources ns WHERE ns.novel_id=n.id AND (ns.external_id=? OR CONCAT(ns.provider, ':', ns.external_id)=?)))")
				args = append(args, v, v, v, v, q, q)
			}
		}
	}
	limit := in.Limit
	switch limit {
	case 12, 25, 50, 100:
	default:
		limit = 50
	}
	clause := where(terms)

	// Cached total counts (5 min TTL + background refresh so Admin never blocks on 1.4M-row scans!)
	var counts object
	adminCountsMu.RLock()
	hasAdminCounts := adminCountsDB == db && adminCounts != nil
	freshAdminCounts := hasAdminCounts && time.Since(adminCountsAt) < 5*time.Minute
	if hasAdminCounts {
		counts = adminCounts
	}
	adminCountsMu.RUnlock()

	fetchAdminCounts := func(qctx context.Context) (object, error) {
		countsSQL := `SELECT
			COUNT(*) AS n,
			0 AS covers,
			(SELECT COUNT(*) FROM novel_sources) AS sources,
			COUNT(CASE WHEN n.best_chapter_count > 0 OR n.source_count > 0 THEN 1 END) AS ready,
			0 AS synopses
			FROM novels n`
		var cN, cCovers, cSources, cReady, cSynopses int64
		if e := db.QueryRowContext(qctx, countsSQL).Scan(&cN, &cCovers, &cSources, &cReady, &cSynopses); e != nil {
			return nil, e
		}
		return object{
			"n":        cN,
			"covers":   cCovers,
			"sources":  cSources,
			"ready":    cReady,
			"synopses": cSynopses,
		}, nil
	}

	var n int
	cacheKey := "adm:" + clause + "|" + fmt.Sprint(args)
	countCached := false
	if clause == "" && hasAdminCounts {
		if totalAll, ok := counts["n"].(int64); ok {
			n = int(totalAll)
			countCached = true
		}
	}
	if !countCached {
		countCacheMu.RLock()
		if countCacheDB == db {
			if ent, ok := countCacheMap[cacheKey]; ok && time.Since(ent.at) < 2*time.Minute {
				n = ent.n
				countCached = true
			}
		}
		countCacheMu.RUnlock()
	}
	if !countCached {
		if e := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels n"+clause, args...).Scan(&n); e != nil {
			return nil, e
		}
		if n == 0 && ftsArgIdx >= 0 && qClean != "" {
			if rescueQ := buildSynonymRescueFTS5Query(qClean); rescueQ != "" && rescueQ != fmt.Sprint(args[ftsArgIdx]) {
				args[ftsArgIdx] = rescueQ
				cacheKey = "adm:" + clause + "|" + fmt.Sprint(args)
				_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels n"+clause, args...).Scan(&n)
			}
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
		}{n: n, at: time.Now()}
		countCacheMu.Unlock()
	}
	page, pages := paginate(n, in.Page, limit)

	if counts == nil {
		fresh, e := fetchAdminCounts(ctx)
		if e != nil {
			return nil, e
		}
		counts = fresh
		adminCountsMu.Lock()
		adminCountsDB = db
		adminCounts = counts
		adminCountsAt = time.Now()
		adminCountsMu.Unlock()
	} else if !freshAdminCounts {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if fresh, e := fetchAdminCounts(bgCtx); e == nil {
				adminCountsMu.Lock()
				adminCountsDB = db
				adminCounts = fresh
				adminCountsAt = time.Now()
				adminCountsMu.Unlock()
			}
		}()
	}

	secMap := make(map[string]string, len(sections))
	labelSeen := make(map[string]struct{}, len(sections))
	for k, v := range sections {
		secMap[k] = v
		labelSeen[v] = struct{}{}
	}
	for _, g := range getCachedGenres(ctx, db) {
		if _, ok := labelSeen[g]; !ok {
			secMap[g] = g
			labelSeen[g] = struct{}{}
		}
	}

	// Uses idx_novel_updated (updated_at DESC, id DESC) -> <2ms, or smart relevance rank when searching!
	admOrderBy := "n.updated_at DESC, n.id DESC"
	var admOrderArgs []any
	if qClean != "" && isSQLite() && ftsArgIdx >= 0 {
		admOrderBy, admOrderArgs = buildSearchRelevanceOrderSQL(qClean)
	}
	admQueryArgs := make([]any, 0, len(args)+len(admOrderArgs)+2)
	admQueryArgs = append(admQueryArgs, args...)
	admQueryArgs = append(admQueryArgs, admOrderArgs...)
	admQueryArgs = append(admQueryArgs, limit, (page-1)*limit)

	items, e := rows(ctx, db, `SELECT
		n.id, n.title, n.original_title, n.author, n.original_author,
		n.genre, n.status, COALESCE(n.cover_url,'') AS cover_url,
		n.best_chapter_count AS chapters, n.source_count,
		n.word_count, n.source_views, n.source_likes, n.source_popularity, n.rating, n.hot_score, n.read_count,
		n.legacy_story_id, n.created_at, n.updated_at,
		(COALESCE(n.description,'') != '') AS has_description,
		0 AS has_legacy_cover
		FROM novels n`+clause+` ORDER BY `+admOrderBy+` LIMIT ? OFFSET ?`,
		admQueryArgs...)
	if e != nil {
		return nil, e
	}

	type srcBrief struct {
		Provider     string
		ExternalID   string
		SourceURL    string
		Health       string
		ChapterCount int
	}
	byNovel := map[int64][]srcBrief{}
	if len(items) > 0 {
		placeholders := make([]string, len(items))
		idArgs := make([]any, len(items))
		for i, it := range items {
			placeholders[i] = "?"
			nid, _ := strconv.ParseInt(fmt.Sprint(it["id"]), 10, 64)
			idArgs[i] = nid
		}
		nsRows, nsErr := db.QueryContext(ctx,
			`SELECT novel_id, provider, external_id, source_url, health, chapter_count
			 FROM novel_sources
			 WHERE novel_id IN (`+strings.Join(placeholders, ",")+`)
			 ORDER BY novel_id, id ASC`,
			idArgs...)
		if nsErr != nil {
			return nil, nsErr
		}
		defer nsRows.Close()
		for nsRows.Next() {
			var nid int64
			var sb srcBrief
			if err := nsRows.Scan(&nid, &sb.Provider, &sb.ExternalID, &sb.SourceURL, &sb.Health, &sb.ChapterCount); err != nil {
				return nil, err
			}
			byNovel[nid] = append(byNovel[nid], sb)
		}
		if err := nsRows.Err(); err != nil {
			return nil, err
		}
	}

	for _, it := range items {
		nid, _ := strconv.ParseInt(fmt.Sprint(it["id"]), 10, 64)
		it["story"] = nid
		it["has_description"] = fmt.Sprint(it["has_description"]) == "1" || fmt.Sprint(it["has_description"]) == "true"

		genre := str(it["genre"])
		if sec, ok := sectionByGenre(genre); ok {
			it["section"] = sec
		} else {
			it["section"] = genre
		}

		upd, _ := strconv.ParseInt(fmt.Sprint(it["updated_at"]), 10, 64)
		it["source_date"] = formatUpdatedDate(upd)

		if str(it["cover_url"]) == "" && (fmt.Sprint(it["has_legacy_cover"]) == "1" || fmt.Sprint(it["has_legacy_cover"]) == "true") && it["legacy_story_id"] != nil {
			// The cover handler resolves the novel ID to its legacy story.
			it["cover_url"] = "/api/books/" + strconv.FormatInt(nid, 10) + "/cover"
		}
		delete(it, "has_legacy_cover")

		srcs := byNovel[nid]
		sort.SliceStable(srcs, func(i, j int) bool {
			if in.Filter != "" && in.Filter != "all" {
				im := srcs[i].Provider == in.Filter
				jm := srcs[j].Provider == in.Filter
				if im != jm {
					return im
				}
			}
			ri, rj := healthRank(srcs[i].Health), healthRank(srcs[j].Health)
			if ri != rj {
				return ri < rj
			}
			di, _ := getProviderDef(srcs[i].Provider)
			dj, _ := getProviderDef(srcs[j].Provider)
			if di.PullSupported != dj.PullSupported {
				return di.PullSupported
			}
			return srcs[i].ChapterCount > srcs[j].ChapterCount
		})

		sourceCount, _ := strconv.Atoi(fmt.Sprint(it["source_count"]))
		if len(srcs) > sourceCount {
			sourceCount = len(srcs)
		}
		it["source_count"] = sourceCount

		if len(srcs) > 0 {
			primary := srcs[0]
			it["provider"] = primary.Provider
			it["source_id"] = primary.Provider + ":" + primary.ExternalID
			it["source_url"] = primary.SourceURL

			seenProv := map[string]struct{}{}
			provs := make([]string, 0, len(srcs))
			var txtURL string
			for _, s := range srcs {
				if _, ok := seenProv[s.Provider]; !ok {
					seenProv[s.Provider] = struct{}{}
					provs = append(provs, s.Provider)
				}
				if txtURL == "" && (s.Provider == "txt80" || s.Provider == "txt520" || s.Provider == "zxcs") && s.SourceURL != "" {
					txtURL = s.SourceURL
				}
			}
			it["providers"] = provs
			if it["legacy_story_id"] == nil && txtURL != "" {
				it["txt_source_url"] = txtURL
			}
		} else {
			it["provider"] = ""
			it["providers"] = []string{}
			it["source_id"] = strconv.FormatInt(nid, 10)
			it["source_url"] = ""
		}
	}

	return object{
		"counts":   counts,
		"synopses": object{"saved": counts["synopses"]},
		"total":    n,
		"page":     page,
		"pages":    pages,
		"limit":    limit,
		"sections": secMap,
		"items":    items,
	}, nil
}
