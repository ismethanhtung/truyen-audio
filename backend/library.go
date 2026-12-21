package main

import (
	"context"
	"database/sql"
	"net/url"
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
func library(ctx context.Context, db *sql.DB, p url.Values) (object, error) {
	var terms []string
	var args []any
	if q := clean(p.Get("q"), 150); q != "" {
		terms = append(terms, "(title LIKE ? ESCAPE '!' OR author LIKE ? ESCAPE '!' OR originalTitle LIKE ? ESCAPE '!')")
		v := like(q)
		args = append(args, v, v, v)
	}
	if g := p.Get("genre"); g != "" && g != "all" {
		terms = append(terms, "genre=?")
		args = append(args, clean(g, 100))
	}
	if f := map[string]string{"audio": "audioCount>0", "text": "total>0 AND audioCount=0", "ready": "total>0"}[p.Get("format")]; f != "" {
		terms = append(terms, f)
	}
	if f := map[string]string{"short": "total BETWEEN 1 AND 9", "mid": "total BETWEEN 10 AND 100", "long": "total>100"}[p.Get("size")]; f != "" {
		terms = append(terms, f)
	}
	clause := where(terms)
	all, e := rows(ctx, db, dataset+" SELECT DISTINCT genre FROM library ORDER BY genre")
	if e != nil {
		return nil, e
	}
	genres := []string{}
	for _, row := range all {
		genres = append(genres, str(row["genre"]))
	}
	var total int
	if e = db.QueryRowContext(ctx, dataset+" SELECT COUNT(*) FROM library"+clause, args...).Scan(&total); e != nil {
		return nil, e
	}
	pg, _ := strconv.Atoi(p.Get("page"))
	page, pages := paginate(total, pg, 18)
	stable := "source_number DESC,source_key DESC"
	order := "ROW_NUMBER() OVER (PARTITION BY (source_key IS NOT NULL) ORDER BY COALESCE(id=2,0) DESC, " + stable + "), (source_key IS NOT NULL)"
	switch p.Get("sort") {
	case "chapters":
		order = "total DESC," + stable
	case "az":
		order = "title ASC," + stable
	}
	items, e := rows(ctx, db, dataset+" SELECT * FROM library"+clause+" ORDER BY "+order+" LIMIT 18 OFFSET ?", append(args, (page-1)*18)...)
	for _, item := range items {
		item["pending"] = item["id"] == nil
		if item["id"] == nil {
			item["id"] = item["source_key"]
		}
		item["cover"] = safeURL(str(item["remote_cover"]), "cover")
		delete(item, "source_key")
		delete(item, "remote_cover")
	}
	return object{"total": total, "page": page, "pages": pages, "genres": genres, "items": items}, e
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
	items, e := rows(ctx, db, `SELECT c.*,c.story_id AS story FROM source_catalog c`+clause+" ORDER BY c.source_number DESC,c.source_id DESC LIMIT ? OFFSET ?", append(args, limit, (page-1)*limit)...)
	return object{"progress": progress, "counts": counts, "synopses": syn, "total": n, "page": page, "pages": pages, "limit": limit, "sections": sections, "items": items}, e
}
