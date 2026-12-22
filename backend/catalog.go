package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const booksSelect = `SELECT s.id,s.title,s.author,s.genre,s.description,s.language,s.status,s.tags,
    s.original_title,s.original_author,s.created_at,s.updated_at,
    (s.cover_hash IS NOT NULL OR s.cover IS NOT NULL) hasCover,
    count(c.id) total,count(c.active_audio) audioCount,coalesce(sum(c.chars),0) chars,
    sum(CASE WHEN c.quality!='ok' THEN 1 ELSE 0 END) issues,
    s.read_count AS ` + "`reads`" + `,s.listens,
    (SELECT title FROM chapters WHERE story_id=s.id AND published=1 ORDER BY seq DESC LIMIT 1) latest
    FROM stories s
    LEFT JOIN chapters c ON c.story_id=s.id AND c.published=1`
const booksQuery = booksSelect + " GROUP BY s.id ORDER BY s.id=2 DESC,s.id DESC"
const bookQuery = booksSelect + " WHERE s.id=? GROUP BY s.id"

// Preserve numeric JSON fields and retain nulls for optional metadata.
func rows(ctx context.Context, db *sql.DB, query string, args ...any) ([]map[string]any, error) {
	rs, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	cols, err := rs.ColumnTypes()
	if err != nil {
		return nil, err
	}
	vals := make([]sql.NullString, len(cols))
	dest := make([]any, len(cols))
	for i := range vals {
		dest[i] = &vals[i]
	}
	out := []map[string]any{}
	for rs.Next() {
		if err := rs.Scan(dest...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			var value any
			if vals[i].Valid {
				raw := vals[i].String
				switch c.DatabaseTypeName() {
				case "INT", "BIGINT", "TINYINT", "DECIMAL", "UNSIGNED BIGINT", "UNSIGNED INT", "DOUBLE":
					value = json.Number(raw)
				default:
					value = raw
				}
			}
			row[c.Name()] = value
		}
		out = append(out, row)
	}
	return out, rs.Err()
}

type chapter struct {
	ID    string  `json:"id"`
	Title *string `json:"title"`
	Seq   int     `json:"seq"`
	Audio *int    `json:"audio"`
	Kind  *string `json:"kind"`
}
type story struct {
	ID       int       `json:"id"`
	Title    string    `json:"title"`
	Author   string    `json:"author"`
	Chapters []chapter `json:"chapters"`
}

func stories(ctx context.Context, db *sql.DB) ([]story, error) {
	rs, err := db.QueryContext(ctx, `SELECT s.id,s.title,s.author,c.id,c.title,c.seq,c.active_audio,c.kind
 FROM stories s LEFT JOIN chapters c ON c.story_id=s.id AND c.published=1 ORDER BY s.id,c.seq`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []story{}
	for rs.Next() {
		var b story
		var c chapter
		var id *string
		var seq *int
		if err := rs.Scan(&b.ID, &b.Title, &b.Author, &id, &c.Title, &seq, &c.Audio, &c.Kind); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].ID != b.ID {
			b.Chapters = []chapter{}
			out = append(out, b)
		}
		if id != nil && seq != nil {
			c.ID = *id
			c.Seq = *seq
			last := &out[len(out)-1]
			last.Chapters = append(last.Chapters, c)
		}
	}
	return out, rs.Err()
}

func cover(ctx context.Context, db *sql.DB, w http.ResponseWriter, id string) error {
	// 1. Prefer clean HD CDN cover_url from novels (proxied with 7-day Cloudflare Edge Cache -> 0 MB EC2 storage)
	var coverURL string
	var legacyID sql.NullInt64
	if db.QueryRowContext(ctx, "SELECT COALESCE(cover_url,''), legacy_story_id FROM novels WHERE id=?", id).Scan(&coverURL, &legacyID) == nil && coverURL != "" {
		if safe := safeURL(coverURL, "cover"); safe != "" {
			if raw, code, err := httpGetBytes(ctx, safe, ""); err == nil && code == 200 && len(raw) > 200 {
				w.Header().Set("X-Content-Type-Options", "nosniff")
				mime := http.DetectContentType(raw)
				if !strings.HasPrefix(mime, "image/") {
					mime = "image/jpeg"
				}
				w.Header().Set("Content-Type", mime)
				w.Header().Set("Content-Length", strconv.Itoa(len(raw)))
				w.Write(raw)
				return nil
			}
		}
	}
	// 2. Fallback to legacy local blob in stories/assets
	lookupID := id
	if legacyID.Valid && legacyID.Int64 > 0 {
		lookupID = strconv.FormatInt(legacyID.Int64, 10)
	}
	var img []byte
	err := db.QueryRowContext(ctx, "SELECT COALESCE(a.packed,s.cover) FROM stories s LEFT JOIN assets a ON s.cover_hash=a.hash WHERE s.id=?", lookupID).Scan(&img)
	if err != nil {
		return err
	}
	if len(img) == 0 {
		return sql.ErrNoRows
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	mime := "image/png"
	if img[0] == 255 {
		mime = "image/jpeg"
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.Itoa(len(img)))
	w.Write(img)
	return nil
}

func book(ctx context.Context, db *sql.DB, path string, vietnamese, withTokens bool) (any, error) {
	if match := chapterPath.FindStringSubmatch(path); match != nil {
		list, err := rows(ctx, db, `SELECT id AS page,seq AS id,title,body,active_audio AS audio,quality,source_hash
 FROM chapters WHERE story_id=? AND seq=? AND published=1`, match[1], match[2])
		if err != nil {
			return nil, err
		}
		if len(list) == 0 {
			return nil, sql.ErrNoRows
		}
		chapter := list[0]
		if chapter["quality"] != "ok" {
			chapter["body"] = ""
		} else {
			sid, _ := strconv.Atoi(match[1])
			if !withTokens && sid > 0 {
				go func(id int) {
					qCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					defer cancel()
					_, _ = db.ExecContext(qCtx, "UPDATE stories SET read_count=COALESCE(read_count,0)+1 WHERE id=?", id)
				}(sid)
			}
			if str(chapter["body"]) == "" && r2 != nil {
				sq, _ := strconv.Atoi(match[2])
				if body, rerr := r2.GetChapter(ctx, int64(sid), sq); rerr == nil {
					chapter["body"] = body
				} else if rerr != sql.ErrNoRows {
					return nil, rerr
				}
			}
			rawBody := str(chapter["body"])
			if vietnamese && (hasHan(chapter["title"]) || hasHan(rawBody)) {
				res, err := translate(ctx, db, sid, chapter)
				if err == nil && withTokens && hasHan(rawBody) {
					if obj, ok := res.(object); ok {
						obj["tokens"] = tokenizeWithStory(rawBody, sid)
					}
				}
				return res, err
			}
			if vietnamese {
				if t := str(chapter["title"]); strings.Contains(t, "{") {
					chapter["title"] = reBraceChoice.ReplaceAllString(t, "$1")
				}
				if b := str(chapter["body"]); strings.Contains(b, "{") {
					chapter["body"] = reBraceChoice.ReplaceAllString(b, "$1")
				}
			}
		}
		return chapter, nil
	}
	id := bookPath.FindStringSubmatch(path)[1]
	list, err := rows(ctx, db, bookQuery, id)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, sql.ErrNoRows
	}
	sid, _ := strconv.Atoi(id)
	// Translate description live from raw Chinese original_description if available
	var origDesc string
	if db.QueryRowContext(ctx, "SELECT COALESCE(original_description,'') FROM source_catalog WHERE story_id=? AND original_description IS NOT NULL AND original_description != '' LIMIT 1", sid).Scan(&origDesc) == nil && origDesc != "" {
		list[0]["description"] = convertWithStory(cut(origDesc, 10000), sid)
	} else if desc := str(list[0]["description"]); hasHan(desc) {
		list[0]["description"] = convertWithStory(desc, sid)
	} else if strings.Contains(desc, "{") {
		list[0]["description"] = reBraceChoice.ReplaceAllString(desc, "$1")
	}

	chapters, err := rows(ctx, db, `SELECT seq AS id,title,active_audio AS audio,quality,source_number
 FROM chapters WHERE story_id=? AND published=1 ORDER BY seq`, id)
	if err != nil {
		return nil, err
	}
	for _, chapter := range chapters {
		if hasHan(chapter["title"]) {
			chapter["title"] = titleVIWithStory(str(chapter["title"]), sid)
		} else if t := str(chapter["title"]); strings.Contains(t, "{") {
			chapter["title"] = reBraceChoice.ReplaceAllString(t, "$1")
		}
	}
	list[0]["chapters"] = chapters
	return list[0], nil
}

func relatedBooks(ctx context.Context, db *sql.DB, id string) (any, error) {
	var g string
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(genre,'') FROM stories WHERE id=?", id).Scan(&g)
	return rows(ctx, db, `SELECT s.id, s.title, s.author, s.genre, s.status, s.read_count AS `+"`reads`"+`,
		(s.cover_hash IS NOT NULL OR s.cover IS NOT NULL) AS hasCover,
		COUNT(DISTINCT c.id) AS total,
		COUNT(DISTINCT CASE WHEN c.active_audio IS NOT NULL THEN c.id END) AS audioCount
		FROM stories s
		LEFT JOIN chapters c ON c.story_id=s.id AND c.published=1
		WHERE s.id != ?
		GROUP BY s.id
		ORDER BY (s.genre = ?) DESC, s.read_count DESC, s.id DESC
		LIMIT 6`, id, g)
}

func hasHan(value any) bool {
	text, _ := value.(string)
	for _, r := range text {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}
