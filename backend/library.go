package main

import (
	"context"
	"database/sql"
	"net/url"
	"sort"
	"strconv"
	"strings"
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
func stored(ctx context.Context, db *sql.DB, in input) (object, error) {
	var terms []string
	var args []any
	if in.WithoutContent {
		terms = append(terms, "c.story_id IS NULL")
	}
	if in.Filter != "" && in.Filter != "all" {
		terms = append(terms, "c.source_provider=?")
		args = append(args, in.Filter)
	}
	if in.Section != "all" && sections[in.Section] != "" {
		terms = append(terms, "c.section=?")
		args = append(args, in.Section)
	}
	if in.Status != "" {
		terms = append(terms, "c.status=?")
		args = append(args, in.Status)
	}
	if q := clean(in.Query, 150); q != "" {
		terms = append(terms, "(c.title LIKE ? ESCAPE '!' OR c.original_title LIKE ? ESCAPE '!' OR c.author LIKE ? ESCAPE '!' OR c.original_author LIKE ? ESCAPE '!' OR c.source_id=?)")
		v := like(q)
		args = append(args, v, v, v, v, q)
	}
	limit := in.Limit
	switch limit {
	case 12, 25, 50, 100:
	default:
		limit = 50
	}
	clause := where(terms)
	var n int
	if e := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_catalog c"+clause, args...).Scan(&n); e != nil {
		return nil, e
	}
	page, pages := paginate(n, in.Page, limit)
	counts, e := first(ctx, db, countSQL)
	if e != nil {
		return nil, e
	}
	progress, _ := first(ctx, db, "SELECT * FROM sync_jobs WHERE job_key='catalog'")
	syn, _ := first(ctx, db, `SELECT sync.state,sync.note,totals.checked,totals.saved FROM sync_jobs sync CROSS JOIN (SELECT COUNT(CASE WHEN synopsis_state!='pending' THEN 1 END) checked,COUNT(CASE WHEN synopsis_state='saved' THEN 1 END) saved FROM source_catalog) totals WHERE sync.job_key='synopsis'`)
	items, e := rows(ctx, db, `SELECT c.*,c.story_id AS story,(SELECT COUNT(*) FROM chapters ch WHERE ch.story_id=c.story_id AND ch.published=1) AS chapters FROM source_catalog c`+clause+" ORDER BY c.source_number DESC,c.source_id DESC LIMIT ? OFFSET ?", append(args, limit, (page-1)*limit)...)
	return object{"progress": progress, "counts": counts, "synopses": syn, "total": n, "page": page, "pages": pages, "limit": limit, "sections": sections, "items": items}, e
}
