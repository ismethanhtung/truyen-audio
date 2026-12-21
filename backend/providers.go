package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
)

type providerDef struct {
	ID      string
	Name    string
	Host    string
	Kind    string
	Note    string
	Enabled bool
}

var providerRegistry = []providerDef{
	{ID: "txt80", Name: "TXT80 (八零电子书)", Host: "www.txt80.cc", Kind: "TXT trọn bộ", Note: "Kho TXT lớn >63k bộ, hỗ trợ nhập & cập nhật chương lên R2.", Enabled: true},
	{ID: "txt520", Name: "TXT520", Host: "www.txt520.com", Kind: "TXT trọn bộ", Note: "Kho TXT >52k bộ có sẵn mô tả chi tiết & dung lượng.", Enabled: true},
	{ID: "zxcs", Name: "Tri Hiên Tàng Thư (ZXCS)", Host: "www.zxcs.click", Kind: "TXT tinh hiệu", Note: "Bản 精校版 đã hiệu đính sạch, ảnh bìa gốc không watermark.", Enabled: true},
	{ID: "tadu", Name: "Tháp Độc (Tadu)", Host: "www.tadu.com", Kind: "Chính chủ miễn phí", Note: "Nền tảng chính chủ miễn phí, ảnh bìa gốc HD + mô tả đầy đủ.", Enabled: true},
	{ID: "ptwxz", Name: "Phiêu Thiên (PTWXZ)", Host: "www.ptwxz.com", Kind: "Theo chương", Note: "Nguồn đọc theo chương HTML cho truyện đang ra.", Enabled: true},
	{ID: "ixdzs", Name: "Ái Hạ (ixdzs8)", Host: "www.ixdzs8.com", Kind: "TXT / Web", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false},
	{ID: "wanbentxt", Name: "WanbenTXT", Host: "www.wanbentxt.com", Kind: "TXT full", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false},
	{ID: "qishuta", Name: "Kỳ Thư Tháp (Qishuta)", Host: "www.qishuta.org", Kind: "TXT trọn bộ", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false},
}

func fetchExternalDoc(ctx context.Context, rawURL string) (*goquery.Document, error) {
	client := &http.Client{Transport: sourceTransport, Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 3<<20))
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(b) {
		if text, _, derr := decode(b, "auto"); derr == nil {
			b = []byte(text)
		}
	}
	return goquery.NewDocumentFromReader(bytes.NewReader(b))
}

type catalogEntry struct {
	SourceID       string
	Provider       string
	Number         int64
	Section        string
	Title          string
	OriginalTitle  string
	Author         string
	OriginalAuthor string
	Status         string
	SourceStatus   string
	CoverURL       string
	CoverClean     bool
	SourceURL      string
	SourceDate     string
	FileSize       string
	Description    string
}

func upsertCatalogEntries(ctx context.Context, db *sql.DB, entries []catalogEntry) (int64, int64, error) {
	if len(entries) == 0 {
		return 0, 0, nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()
	var added, updated int64
	ts := now()
	for _, e := range entries {
		if e.SourceID == "" || e.OriginalTitle == "" {
			continue
		}
		if e.Title == "" {
			e.Title = capitalize(convert(e.OriginalTitle))
		}
		if e.Author == "" && e.OriginalAuthor != "" {
			e.Author = convert(e.OriginalAuthor)
		}
		if e.Author == "" {
			e.Author = "Đang cập nhật"
		}
		if e.Section == "" || sections[e.Section] == "" {
			e.Section = "qita"
		}
		if e.Status == "" {
			e.Status = "Hoàn thành"
		}
		coverState := "legacy"
		if e.CoverClean && e.CoverURL != "" {
			coverState = "clean"
		}
		synState := "pending"
		desc := ""
		if strings.TrimSpace(e.Description) != "" {
			desc = convert(cut(strings.TrimSpace(e.Description), 1200))
			if desc != "" {
				synState = "saved"
			}
		}
		res, qerr := tx.ExecContext(ctx,
			`INSERT INTO source_catalog(
				source_id,source_provider,source_number,section,title,original_title,author,original_author,
				status,source_status,cover_url,cover_state,source_url,source_date,file_size,
				description,synopsis_state,synopsis_checked_at,updated_at
			) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE
				status=VALUES(status),file_size=IF(VALUES(file_size)!='',VALUES(file_size),file_size),
				source_date=IF(VALUES(source_date)!='',VALUES(source_date),source_date),
				cover_url=IF(cover_state!='clean' AND VALUES(cover_url)!='',VALUES(cover_url),cover_url),
				cover_state=IF(VALUES(cover_state)='clean','clean',cover_state),
				description=IF(COALESCE(description,'')='' AND VALUES(description)!='',VALUES(description),description),
				synopsis_state=IF(synopsis_state='pending' AND VALUES(synopsis_state)='saved','saved',synopsis_state),
				updated_at=VALUES(updated_at)`,
			e.SourceID, e.Provider, e.Number, e.Section, cut(e.Title, 740), cut(e.OriginalTitle, 240),
			cut(e.Author, 470), cut(e.OriginalAuthor, 150), cut(e.Status, 75), cut(e.SourceStatus, 75),
			cut(e.CoverURL, 1190), coverState, cut(e.SourceURL, 295), cut(e.SourceDate, 10), cut(e.FileSize, 30),
			desc, synState, ts, ts,
		)
		if qerr != nil {
			return added, updated, qerr
		}
		n, _ := res.RowsAffected()
		if n == 1 {
			added++
		} else if n == 2 {
			updated++
		}
	}
	return added, updated, tx.Commit()
}

var reDigits = regexp.MustCompile(`\d+`)
var reParenCount = regexp.MustCompile(`\s*[\(（]\d+-\d+[\)）]\s*$`)

func parseNum(s string) int64 {
	m := reDigits.FindString(s)
	n, _ := strconv.ParseInt(m, 10, 64)
	return n
}

func scanTXT520(ctx context.Context, db *sql.DB) (object, error) {
	cats := []struct{ path, sec string }{
		{"ds", "dushi"}, {"xuanhuan", "xuanhuan"}, {"xiuzhen", "wuxia"},
		{"yanqing", "yanqing"}, {"wangyou", "wangyou"}, {"junshi", "junshi"}, {"kehuan", "kehuan"},
	}
	var all []catalogEntry
	pages := 0
	for _, c := range cats {
		doc, err := fetchExternalDoc(ctx, "https://www.txt520.com/"+c.path+"/")
		if err != nil {
			continue
		}
		pages++
		doc.Find("a.title").Each(func(_ int, a *goquery.Selection) {
			href, _ := a.Attr("href")
			idNum := parseNum(href)
			if idNum <= 0 {
				return
			}
			rawTitle := strings.TrimSpace(reParenCount.ReplaceAllString(a.Find("b").Text(), ""))
			if rawTitle == "" {
				return
			}
			parent := a.Parent()
			writer := strings.TrimSpace(parent.Find(".bookWriter span").First().Text())
			writer = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(writer, "作者:"), "作者："))
			pubDate := strings.TrimSpace(parent.Find(".pubdate").Text())
			fsize := strings.TrimSpace(parent.Find(".size").Text())
			desc := strings.TrimSpace(parent.Find("p.desc").Text())
			fullURL := "https://www.txt520.com" + href
			all = append(all, catalogEntry{
				SourceID:       fmt.Sprintf("t520_%d", idNum),
				Provider:       "txt520",
				Number:         idNum,
				Section:        c.sec,
				OriginalTitle:  rawTitle,
				OriginalAuthor: writer,
				Status:         "Hoàn thành",
				SourceStatus:   "完本",
				SourceURL:      fullURL,
				SourceDate:     pubDate,
				FileSize:       fsize,
				Description:    desc,
			})
		})
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages":   pages,
		"added":   added,
		"updated": updated,
		"message": fmt.Sprintf("TXT520: đã quét %d chuyên mục (%d truyện) → +%d truyện mới, %d cập nhật (chỉ metadata, chưa tải TXT).", pages, len(all), added, updated),
	}, nil
}

func scanZXCS(ctx context.Context, db *sql.DB) (object, error) {
	cats := []struct{ path, sec string }{
		{"dushi", "dushi"}, {"xuanhuan", "xuanhuan"}, {"xianxia", "wuxia"},
		{"kehuan", "kehuan"}, {"lishi", "junshi"}, {"youxi", "wangyou"},
	}
	var all []catalogEntry
	pages := 0
	for _, c := range cats {
		doc, err := fetchExternalDoc(ctx, "https://www.zxcs.click/"+c.path+"/")
		if err != nil {
			continue
		}
		pages++
		seen := map[int64]bool{}
		doc.Find("a[href$='.html'][title]").Each(func(_ int, a *goquery.Selection) {
			href, _ := a.Attr("href")
			if !strings.Contains(href, "/"+c.path+"/") {
				return
			}
			idNum := parseNum(href)
			if idNum <= 0 || seen[idNum] {
				return
			}
			rawTitle := strings.TrimSpace(a.AttrOr("title", ""))
			if rawTitle == "" {
				return
			}
			seen[idNum] = true
			img := a.Find("img").First()
			if img.Length() == 0 {
				img = a.Parent().Find("img").First()
			}
			coverSrc := strings.TrimSpace(img.AttrOr("src", ""))
			if strings.HasPrefix(coverSrc, "/") && !strings.Contains(coverSrc, "placeholder") {
				coverSrc = "https://www.zxcs.click" + coverSrc
			} else if !strings.HasPrefix(coverSrc, "http") {
				coverSrc = ""
			}
			fullURL := href
			if strings.HasPrefix(fullURL, "/") {
				fullURL = "https://www.zxcs.click" + fullURL
			}
			all = append(all, catalogEntry{
				SourceID:      fmt.Sprintf("zxcs_%d", idNum),
				Provider:      "zxcs",
				Number:        idNum,
				Section:       c.sec,
				OriginalTitle: rawTitle,
				Status:        "Hoàn thành",
				SourceStatus:  "精校版",
				CoverURL:      coverSrc,
				CoverClean:    coverSrc != "",
				SourceURL:     fullURL,
			})
		})
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages":   pages,
		"added":   added,
		"updated": updated,
		"message": fmt.Sprintf("ZXCS (Tinh hiệu): đã quét %d chuyên mục (%d truyện) → +%d truyện mới, %d cập nhật (kèm ảnh bìa sạch, chưa tải TXT).", pages, len(all), added, updated),
	}, nil
}

func scanTadu(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for page := 1; page <= 5; page++ {
		u := fmt.Sprintf("https://www.tadu.com/store/98-a-0-5-a-20-p-%d-98", page)
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		doc.Find("a.bookNm").Each(func(_ int, a *goquery.Selection) {
			href, _ := a.Attr("href")
			idNum := parseNum(href)
			if idNum <= 0 {
				return
			}
			rawTitle := strings.TrimSpace(a.Text())
			if rawTitle == "" {
				return
			}
			card := a.Closest("li")
			author := strings.TrimSpace(card.Find("a.authorNm").Text())
			intro := strings.TrimSpace(card.Find("a.bookIntro").Text())
			coverSrc := strings.TrimSpace(card.Find("img").AttrOr("data-src", ""))
			if coverSrc == "" {
				coverSrc = strings.TrimSpace(card.Find("img").AttrOr("src", ""))
			}
			if strings.Contains(coverSrc, "coverBg") {
				coverSrc = ""
			}
			all = append(all, catalogEntry{
				SourceID:       fmt.Sprintf("tadu_%d", idNum),
				Provider:       "tadu",
				Number:         idNum,
				Section:        "xuanhuan",
				OriginalTitle:  rawTitle,
				OriginalAuthor: author,
				Status:         "Hoàn thành",
				SourceStatus:   "正版免费",
				CoverURL:       coverSrc,
				CoverClean:     coverSrc != "",
				SourceURL:      "https://www.tadu.com" + href,
				Description:    intro,
			})
		})
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages":   pages,
		"added":   added,
		"updated": updated,
		"message": fmt.Sprintf("Tadu: đã quét %d trang (%d truyện) → +%d truyện mới, %d cập nhật (kèm ảnh bìa HD & mô tả, chưa tải TXT).", pages, len(all), added, updated),
	}, nil
}

func scanPTWXZ(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for cat := 1; cat <= 6; cat++ {
		u := fmt.Sprintf("https://www.ptwxz.com/booksort%d/0/1.html", cat)
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		sec := map[int]string{1: "xuanhuan", 2: "wuxia", 3: "dushi", 4: "junshi", 5: "wangyou", 6: "kehuan"}[cat]
		doc.Find("tr").Each(func(_ int, tr *goquery.Selection) {
			tds := tr.Find("td")
			if tds.Length() < 4 {
				return
			}
			a := tds.Eq(0).Find("a").First()
			href, _ := a.Attr("href")
			idNum := parseNum(href)
			rawTitle := strings.TrimSpace(a.Text())
			if idNum <= 0 || rawTitle == "" {
				return
			}
			author := strings.TrimSpace(tds.Eq(2).Text())
			status := "Đang ra"
			if strings.Contains(tds.Eq(5).Text(), "完") {
				status = "Hoàn thành"
			}
			fullURL := href
			if strings.HasPrefix(fullURL, "/") {
				fullURL = "https://www.ptwxz.com" + fullURL
			}
			all = append(all, catalogEntry{
				SourceID:       fmt.Sprintf("ptw_%d", idNum),
				Provider:       "ptwxz",
				Number:         idNum,
				Section:        sec,
				OriginalTitle:  rawTitle,
				OriginalAuthor: author,
				Status:         status,
				SourceStatus:   status,
				SourceURL:      fullURL,
			})
		})
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages":   pages,
		"added":   added,
		"updated": updated,
		"message": fmt.Sprintf("PTWXZ: đã quét %d chuyên mục (%d truyện) → +%d truyện mới, %d cập nhật (chỉ metadata, chưa tải chương).", pages, len(all), added, updated),
	}, nil
}

func fetchNewByProvider(ctx context.Context, db *sql.DB, providerID string) (object, error) {
	switch providerID {
	case "", "txt80":
		return fetchNewFromSource(ctx, db)
	case "txt520":
		return scanTXT520(ctx, db)
	case "zxcs":
		return scanZXCS(ctx, db)
	case "tadu":
		return scanTadu(ctx, db)
	case "ptwxz":
		return scanPTWXZ(ctx, db)
	default:
		return nil, validation("Nguồn này hiện đang bị chặn bot hoặc chưa hỗ trợ quét trực tiếp.")
	}
}
