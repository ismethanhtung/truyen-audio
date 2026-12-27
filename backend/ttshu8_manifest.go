package main

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const ttRoot = "https://www.ttshu8.net/"

var ttInfoMap = regexp.MustCompile(`^https://www\.ttshu8\.net/sitemap/info_[0-9]+\.xml$`)
var ttBookInfo = regexp.MustCompile(`^https://www\.ttshu8\.net/info/([0-9]{1,16})\.html$`)

// Stage IDs only. Never follow chapter or search links from the sitemap.
func ttLocations(doc *goquery.Document, selector string, pattern *regexp.Regexp) []string {
	var list []string
	doc.Find(selector).Each(func(_ int, node *goquery.Selection) {
		match := pattern.FindStringSubmatch(strings.TrimSpace(node.Text()))
		if len(match) > 0 {
			list = append(list, match[len(match)-1])
		}
	})
	return list
}
func stageTT(ctx context.Context, db *sql.DB, ids []string) error {
	sqliteWriteMu.Lock()
	defer sqliteWriteMu.Unlock()
	for len(ids) > 0 {
		n := min(len(ids), 400)
		args := make([]any, n)
		for i, id := range ids[:n] {
			args[i] = id
		}
		q := "INSERT INTO tt_manifest(external_id) VALUES " + strings.Repeat("(?),", n-1) + "(?) ON CONFLICT(external_id) DO NOTHING"
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			return err
		}
		ids = ids[n:]
	}
	return nil
}

func parseTTInfo(doc *goquery.Document, id string) (catalogEntry, error) {
	head := doc.Find("h1.f21h").First()
	author := strings.TrimSpace(head.Find("em a").First().Text())
	title := strings.TrimSpace(head.Contents().First().Text())

	genre := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(doc.Find("tr.infotop td").First().Text()), "小说分类："))
	sections := map[string]string{"玄幻魔法": "xuanhuan", "武侠修真": "wuxia", "都市言情": "dushi", "历史军事": "junshi", "侦探推理": "kehuan", "网游动漫": "wangyou", "科幻小说": "kehuan", "恐怖灵异": "kehuan", "散文诗词": "wenxue", "其他类型": "qita"}
	section := sections[genre]
	if title == "" || author == "" || section == "" {
		return catalogEntry{}, fmt.Errorf("TTShu8 thiếu metadata ID %s", id)
	}
	return catalogEntry{SourceID: "ttshu8_" + id, Number: parseNum(id), Provider: "ttshu8", OriginalTitle: title, OriginalAuthor: author, Section: section, SourceStatus: genre, SourceURL: ttRoot + "book/" + id + "/"}, nil
}

func reconcileTT(ctx context.Context, db *sql.DB, p *crawlProgress, mark func(string, string)) error {
	if !isSQLite() {
		return nil
	}
	sqliteWriteMu.Lock()
	_, schemaErr := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS tt_manifest(external_id TEXT PRIMARY KEY)")
	sqliteWriteMu.Unlock()
	if schemaErr != nil {
		return schemaErr
	}
	if !p.Indexed {
		idx, err := fetchExternalDoc(ctx, ttRoot+"sitemap.xml")
		if err != nil {
			return err
		}
		maps := ttLocations(idx, "sitemap > loc", ttInfoMap)
		if len(maps) == 0 {
			return fmt.Errorf("TTShu8 thiếu sitemap info")
		}
		for i, u := range maps {
			if p.MapsDone[u] {
				continue
			}
			doc, err := fetchExternalDoc(ctx, u)
			if err != nil {
				return err
			}
			ids := ttLocations(doc, "url > loc", ttBookInfo)
			if len(ids) == 0 || len(ids) != doc.Find("url").Length() {
				return fmt.Errorf("sitemap %d sai định dạng", i+1)
			}
			if err := stageTT(ctx, db, ids); err != nil {
				return err
			}
			if p.MapsDone == nil {
				p.MapsDone = map[string]bool{}
			}
			p.MapsDone[u] = true
			if err := p.save(ctx, db); err != nil {
				return err
			}
			mark("running", fmt.Sprintf("TTShu8 · đối chiếu sitemap %d/%d", i+1, len(maps)))
			if wait(ctx, 400*time.Millisecond) != nil {
				return ctx.Err()
			}
		}
		p.Indexed = true
		if err := p.save(ctx, db); err != nil {
			return err
		}
	}
	var total int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tt_manifest").Scan(&total); err != nil {
		return err
	}
	workers := 3
	for ctx.Err() == nil {
		rows, err := db.QueryContext(ctx, "SELECT m.external_id FROM tt_manifest m LEFT JOIN crawl_seen s ON s.job=? AND s.external_id=m.external_id WHERE s.external_id IS NULL AND m.rowid>? ORDER BY m.rowid LIMIT 30", p.Job, p.AfterID)
		if err != nil {
			return err
		}
		var ids []string
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		if len(ids) == 0 {
			if p.AfterID == 0 {
				return nil
			}
			p.AfterID = 0
			if err := p.save(ctx, db); err != nil {
				return err
			}
			var missing int
			if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM tt_manifest m LEFT JOIN crawl_seen s ON s.job=? AND s.external_id=m.external_id WHERE s.external_id IS NULL", p.Job).Scan(&missing); err != nil {
				return err
			}
			if missing == 0 {
				return nil
			}
			return fmt.Errorf("TTShu8 còn %d ID cần kiểm tra lại", missing)
		}
		var entries []catalogEntry
		var failed int
		start := 0
		for start < len(ids) {
			n := min(workers, len(ids)-start)
			wave := make([]catalogEntry, n)
			var wg sync.WaitGroup
			for i, id := range ids[start : start+n] {
				wg.Add(1)
				go func() {
					defer wg.Done()
					doc, e := fetchExternalDoc(ctx, ttRoot+"info/"+id+".html")
					if e == nil {
						wave[i], _ = parseTTInfo(doc, id)
					}
				}()
			}
			wg.Wait()
			before := failed
			for _, e := range wave {
				if e.SourceID == "" {
					failed++
				} else {
					entries = append(entries, e)
				}
			}
			if failed > before {
				workers = 1
			} else {
				workers = min(6, workers+1)
			}
			start += n
			if failed >= 3 {
				break
			}
			if wait(ctx, 350*time.Millisecond) != nil {
				return ctx.Err()
			}
		}
		added, _, err := fastBatchUpsertEntries(ctx, db, entries)
		if err != nil {
			return err
		}
		p.Written += added
		if err := db.QueryRowContext(ctx, "SELECT rowid FROM tt_manifest WHERE external_id=?", ids[start-1]).Scan(&p.AfterID); err != nil {
			return err
		}
		if err := p.save(ctx, db); err != nil {
			return err
		}
		if failed >= 3 {
			return fmt.Errorf("TTShu8 %d lỗi metadata, chờ thử lại", failed)
		}
		mark("running", fmt.Sprintf("TTShu8 · sitemap %d ID · đã xét %d · %d luồng", total, p.AfterID, workers))
	}
	return ctx.Err()
}
