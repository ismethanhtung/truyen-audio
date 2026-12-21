package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"unicode"
)

const booksSelect = `SELECT s.id,s.title,s.author,m.genre,m.description,m.language,m.status,m.tags,
    m.original_title,m.original_author,m.created_at,m.updated_at,
    (i.cover_hash IS NOT NULL OR i.cover IS NOT NULL) hasCover,
    count(p.id) total,count(p.active_audio) audioCount,coalesce(sum(p.chars),0) chars,
    sum(CASE WHEN p.quality!='ok' THEN 1 ELSE 0 END) issues,
    coalesce(stats.read_count,0) AS ` + "`reads`" + `,coalesce(stats.listens,0) listens,
    (SELECT title FROM pages WHERE story=s.id AND published=1 ORDER BY seq DESC LIMIT 1) latest
    FROM stories s LEFT JOIN book_metadata m ON m.story=s.id
    LEFT JOIN story_imports i ON i.story=s.id LEFT JOIN book_stats stats ON stats.story=s.id
    LEFT JOIN pages p ON p.story=s.id AND p.published=1`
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
	rs, err := db.QueryContext(ctx, `SELECT s.id,s.title,s.author,p.id,p.title,p.seq,p.active_audio,p.kind
 FROM stories s LEFT JOIN pages p ON p.story=s.id AND p.published=1 ORDER BY s.id,p.seq`)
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
	var img []byte
	err := db.QueryRowContext(ctx, "SELECT COALESCE(a.packed,i.cover) FROM story_imports i LEFT JOIN assets a ON i.cover_hash=a.hash WHERE i.story=?", id).Scan(&img)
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

func book(ctx context.Context, db *sql.DB, path string, vietnamese bool) (any, error) {
	if match := chapterPath.FindStringSubmatch(path); match != nil {
		list, err := rows(ctx, db, `SELECT id AS page,seq AS id,title,body,active_audio AS audio,quality,source_hash
 FROM pages WHERE story=? AND seq=? AND published=1`, match[1], match[2])
		if err != nil {
			return nil, err
		}
		if len(list) == 0 {
			return nil, sql.ErrNoRows
		}
		chapter := list[0]
		if chapter["quality"] != "ok" {
			chapter["body"] = ""
		} else if vietnamese && (hasHan(chapter["title"]) || hasHan(chapter["body"])) {
			return translate(ctx, db, chapter)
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
	chapters, err := rows(ctx, db, `SELECT seq AS id,title,active_audio AS audio,quality,source_number
 FROM pages WHERE story=? AND published=1 ORDER BY seq`, id)
	if err != nil {
		return nil, err
	}
	for _, chapter := range chapters {
		if hasHan(chapter["title"]) {
			chapter["title"] = titleVI(str(chapter["title"]))
		}
	}
	list[0]["chapters"] = chapters
	return list[0], nil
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
