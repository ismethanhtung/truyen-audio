package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
)

// providerDef & providerRegistry are defined in provider_interface.go (25+ live & archived sources).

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
			e.Author = convertAuthor(e.OriginalAuthor, 0)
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
	if err := tx.Commit(); err != nil {
		return added, updated, err
	}
	for _, e := range entries {
		SyncCatalogEntryToNovels(ctx, db, e)
	}
	return added, updated, nil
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

func scanQimao(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	reQimaoID := regexp.MustCompile(`/shuku/(\d+)/?`)
	for p := 1; p <= 3; p++ {
		u := fmt.Sprintf("https://www.qimao.com/shuku/a-a-a-a-a-a-a-click-%d/", p)
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		seen := map[string]bool{}
		doc.Find("a[href*='/shuku/']").Each(func(_ int, a *goquery.Selection) {
			href := strings.TrimSpace(a.AttrOr("href", ""))
			m := reQimaoID.FindStringSubmatch(href)
			if m == nil || seen[m[1]] {
				return
			}
			rawTitle := strings.TrimSpace(a.AttrOr("title", ""))
			if rawTitle == "" {
				rawTitle = strings.TrimSpace(a.Text())
			}
			if rawTitle == "" || utf8.RuneCountInString(rawTitle) > 60 {
				return
			}
			seen[m[1]] = true
			card := a.Closest("li")
			author := strings.TrimSpace(card.Find(".s-txt a, .author, em a").First().Text())
			desc := strings.TrimSpace(card.Find(".s-des, p.intro").First().Text())
			coverSrc := strings.TrimSpace(card.Find("img").First().AttrOr("data-src", ""))
			if coverSrc == "" {
				coverSrc = strings.TrimSpace(card.Find("img").First().AttrOr("src", ""))
			}
			if strings.HasPrefix(coverSrc, "//") {
				coverSrc = "https:" + coverSrc
			}
			idNum, _ := strconv.ParseInt(m[1], 10, 64)
			all = append(all, catalogEntry{
				SourceID:       "qimao_" + m[1],
				Provider:       "qimao",
				Number:         idNum,
				Section:        "xuanhuan",
				OriginalTitle:  rawTitle,
				OriginalAuthor: author,
				Status:         "Đang ra",
				SourceStatus:   "正版免费",
				CoverURL:       coverSrc,
				CoverClean:     coverSrc != "",
				SourceURL:      fmt.Sprintf("https://www.qimao.com/shuku/%s/", m[1]),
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
		"message": fmt.Sprintf("Qimao: đã quét %d trang (%d truyện) → +%d truyện mới, %d cập nhật (kèm ảnh bìa HD, chưa tải chương).", pages, len(all), added, updated),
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
	case "qimao":
		return scanQimao(ctx, db)
	case "tadu":
		return scanTadu(ctx, db)
	case "ptwxz":
		return scanPTWXZ(ctx, db)
	default:
		return nil, validation("Nguồn này hiện đang bị chặn bot hoặc chưa hỗ trợ quét trực tiếp.")
	}
}

// fetchTXT520Book downloads a full TXT novel directly from www.txt520.com.
func fetchTXT520Book(ctx context.Context, b sourceLink) (input, []part, *sourceInfo, error) {
	var in input
	fail := func(e error) (input, []part, *sourceInfo, error) { return in, nil, nil, e }
	doc, err := fetchExternalDoc(ctx, b.URL)
	if err != nil {
		return fail(err)
	}
	rawTitle := strings.TrimSpace(reParenCount.ReplaceAllString(doc.Find(".nav_name h1").First().Text(), ""))
	rawAuthor := strings.TrimSpace(doc.Find(".nav_autor").First().Text())
	rawAuthor = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawAuthor, "作者："), "作者:"))
	desc := strings.TrimSpace(doc.Find(".nav_desc, .desc, .intro").First().Text())
	downHref := strings.TrimSpace(doc.Find("a[href*='/e/DownSys/page/']").First().AttrOr("href", ""))
	if rawTitle == "" || downHref == "" {
		return fail(validation("TXT520: không tìm thấy liên kết tải TXT."))
	}
	if strings.HasPrefix(downHref, "/") {
		downHref = "https://www.txt520.com" + downHref
	}
	downDoc, err := fetchExternalDoc(ctx, downHref)
	if err != nil {
		return fail(err)
	}
	rawDown := strings.TrimSpace(downDoc.Find("#downurl").First().AttrOr("href", ""))
	if rawDown == "" {
		return fail(validation("TXT520: trang tải không có liên kết TXT."))
	}
	baseU, _ := url.Parse(downHref)
	resolved, err := baseU.Parse(rawDown)
	if err != nil {
		return fail(err)
	}
	client := &http.Client{Transport: sourceTransport, Timeout: 90 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", resolved.String(), nil)
	if err != nil {
		return fail(err)
	}
	req.Header.Set("Referer", downHref)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fail(fmt.Errorf("TXT520 tải TXT trả HTTP %d", resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 56<<20))
	if err != nil {
		return fail(err)
	}
	text, enc, err := decode(data, "auto")
	if err != nil {
		return fail(err)
	}
	list, err := split(text)
	if err != nil {
		return fail(err)
	}
	if len(list) == 0 {
		return fail(validation("TXT520: không tách được chương hợp lệ."))
	}
	in.OriginalTitle = rawTitle
	in.OriginalAuthor = rawAuthor
	in.Title = capitalize(convert(rawTitle))
	in.Author = convertAuthor(rawAuthor, 0)
	if in.Author == "" {
		in.Author = "Đang cập nhật"
	}
	in.Genre = sections[b.Section]
	in.Description = convert(cut(desc, 10000))
	in.Status = "Hoàn thành"
	in.Language = "zh"
	in.Filename = b.Key + ".txt"
	in.Source = data
	in.Encoding = enc
	meta := &sourceInfo{sourceLink: b, description: desc, expected: len(data)}
	return in, list, meta, nil
}

var (
	rePTag     = regexp.MustCompile(`(?is)<p[^>]*>(.*?)</p>`)
	reHTMLTags = regexp.MustCompile(`<[^>]+>`)
	reBRTags   = regexp.MustCompile(`(?i)<br\s*/?>`)
)

func stripTaduHTML(raw string) string {
	matches := rePTag.FindAllStringSubmatch(raw, -1)
	var lines []string
	if len(matches) > 0 {
		for _, m := range matches {
			line := strings.TrimSpace(html.UnescapeString(reHTMLTags.ReplaceAllString(m[1], "")))
			line = strings.TrimLeft(line, "\u3000 ")
			if line != "" {
				lines = append(lines, line)
			}
		}
	} else {
		s := reBRTags.ReplaceAllString(raw, "\n")
		s = html.UnescapeString(reHTMLTags.ReplaceAllString(s, ""))
		for _, l := range strings.Split(s, "\n") {
			l = strings.TrimSpace(strings.TrimLeft(l, "\u3000 "))
			if l != "" {
				lines = append(lines, l)
			}
		}
	}
	return strings.Join(lines, "\n\n")
}

// fetchTaduBook fetches metadata + all chapters concurrently from Tadu's clean JSON chapter API.
func fetchTaduBook(ctx context.Context, b sourceLink) (input, []part, *sourceInfo, error) {
	var in input
	fail := func(e error) (input, []part, *sourceInfo, error) { return in, nil, nil, e }
	bookID := strings.TrimPrefix(b.Key, "tadu_")
	if bookID == "" {
		return fail(validation("Mã truyện Tadu không hợp lệ."))
	}
	var doc *goquery.Document
	var rawTitle, rawAuthor, desc, coverURL string
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if wait(ctx, time.Duration(attempt)*800*time.Millisecond) != nil {
				return fail(ctx.Err())
			}
		}
		var err error
		doc, err = fetchExternalDoc(ctx, "https://www.tadu.com/book/"+bookID)
		if err != nil {
			if attempt == 2 {
				return fail(err)
			}
			continue
		}
		rawTitle = strings.TrimSpace(doc.Find("a.bkNm").First().Text())
		if rawTitle == "" {
			rawTitle = strings.TrimSpace(doc.Find("a.bkNm").First().AttrOr("data-name", ""))
		}
		if rawTitle == "" {
			if t := strings.TrimSpace(doc.Find("title").First().Text()); t != "" {
				rawTitle = strings.TrimSpace(strings.Split(t, "_")[0])
			}
		}
		rawAuthor = strings.TrimSpace(doc.Find(".author").First().Text())
		rawAuthor = strings.TrimSpace(strings.TrimSuffix(strings.ReplaceAll(rawAuthor, "\u00a0", " "), "著"))
		desc = strings.TrimSpace(doc.Find("p.intro").First().Text())
		coverURL = strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
		if rawTitle != "" {
			break
		}
	}
	if rawTitle == "" {
		return fail(validation("Tadu: tạm bị giới hạn tải trang truyện, vui lòng thử lại sau vài giây."))
	}

	type chItem struct {
		idx   int
		title string
		ref   string
	}
	var items []chItem
	reTaduCh := regexp.MustCompile(`^/book/` + regexp.QuoteMeta(bookID) + `/\d+/?$`)
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if wait(ctx, time.Duration(attempt)*800*time.Millisecond) != nil {
				return fail(ctx.Err())
			}
		}
		catDoc, err := fetchExternalDoc(ctx, "https://www.tadu.com/book/catalogue/"+bookID)
		if err != nil {
			if attempt == 2 {
				return fail(fmt.Errorf("Tadu mục lục: %w", err))
			}
			continue
		}
		items = items[:0]
		seen := map[string]bool{}
		catDoc.Find("a[href*='/book/" + bookID + "/']").Each(func(_ int, a *goquery.Selection) {
			href := strings.TrimSpace(a.AttrOr("href", ""))
			if href == "" || seen[href] || !reTaduCh.MatchString(href) {
				return
			}
			seen[href] = true
			t := strings.TrimSpace(a.Text())
			if t == "" {
				t = fmt.Sprintf("第%d章", len(items)+1)
			}
			items = append(items, chItem{idx: len(items) + 1, title: t, ref: "https://www.tadu.com" + href})
		})
		if len(items) > 0 {
			break
		}
	}
	if len(items) == 0 {
		return fail(validation("Tadu: không tìm thấy danh sách chương."))
	}

	// Download cover concurrently
	var coverBytes []byte
	var coverWG sync.WaitGroup
	if coverURL != "" {
		coverWG.Add(1)
		go func() {
			defer coverWG.Done()
			if data, cerr := fetch(ctx, coverURL, "cover", b.URL, false); cerr == nil && len(data) > 500 {
				coverBytes = data
			}
		}()
	}

	// Fetch chapters concurrently (8 workers) via /getPartContentByCodeTable/{bookID}/{idx}
	results := make([]part, len(items))
	client := &http.Client{Transport: sourceTransport, Timeout: 20 * time.Second}
	jobs := make(chan chItem, len(items))
	for _, it := range items {
		jobs <- it
	}
	close(jobs)

	var wg sync.WaitGroup
	workers := 8
	if len(items) < workers {
		workers = len(items)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range jobs {
				if ctx.Err() != nil {
					return
				}
				apiURL := fmt.Sprintf("https://www.tadu.com/getPartContentByCodeTable/%s/%d", bookID, it.idx)
				req, rerr := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
				if rerr != nil {
					continue
				}
				req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
				req.Header.Set("Referer", it.ref)
				resp, rerr := client.Do(req)
				if rerr != nil {
					continue
				}
				rawBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
				resp.Body.Close()
				if resp.StatusCode != 200 {
					continue
				}
				var payload struct {
					Status int `json:"status"`
					Data   struct {
						Content string `json:"content"`
					} `json:"data"`
				}
				if json.Unmarshal(rawBody, &payload) == nil && payload.Status == 200 && payload.Data.Content != "" {
					body := stripTaduHTML(payload.Data.Content)
					if utf8.RuneCountInString(body) >= 10 {
						results[it.idx-1] = part{title: it.title, body: body}
					}
				}
			}
		}()
	}
	wg.Wait()
	coverWG.Wait()

	var list []part
	var totalBytes int
	var combined strings.Builder
	for _, p := range results {
		if p.body != "" {
			list = append(list, p)
			totalBytes += len(p.title) + len(p.body)
			combined.WriteString(p.title)
			combined.WriteString("\n\n")
			combined.WriteString(p.body)
			combined.WriteString("\n\n")
		}
	}
	if len(list) == 0 {
		return fail(validation("Tadu: không tải được nội dung chương (có thể truyện bị khóa VIP)."))
	}

	in.OriginalTitle = rawTitle
	in.OriginalAuthor = rawAuthor
	in.Title = capitalize(convert(rawTitle))
	in.Author = convertAuthor(rawAuthor, 0)
	if in.Author == "" {
		in.Author = "Đang cập nhật"
	}
	in.Genre = sections[b.Section]
	if in.Genre == "" {
		in.Genre = "Huyền huyễn"
	}
	in.Description = convert(cut(desc, 10000))
	in.Status = "Hoàn thành"
	in.Language = "zh"
	in.Filename = b.Key + ".txt"
	in.Source = []byte(combined.String())
	in.Encoding = "utf-8"
	if len(coverBytes) > 0 && imageOK(coverBytes) {
		in.Cover = coverBytes
	}
	meta := &sourceInfo{sourceLink: b, description: desc, expected: totalBytes}
	return in, list, meta, nil
}

// fetchPTWXZBook fetches metadata + all HTML chapters concurrently from ptwxz.com.
func fetchPTWXZBook(ctx context.Context, b sourceLink) (input, []part, *sourceInfo, error) {
	var in input
	fail := func(e error) (input, []part, *sourceInfo, error) { return in, nil, nil, e }
	m := ptwxzPattern.FindStringSubmatch(strings.TrimPrefix(b.URL, "https://www.ptwxz.com"))
	if m == nil {
		return fail(validation("Liên kết PTWXZ không hợp lệ."))
	}
	dir, bookID := m[1], m[2]
	infoDoc, err := fetchExternalDoc(ctx, b.URL)
	if err != nil {
		return fail(err)
	}
	rawTitle := strings.TrimSpace(infoDoc.Find("h1").First().Text())
	rawAuthor := ""
	infoDoc.Find("td").Each(func(_ int, td *goquery.Selection) {
		t := strings.TrimSpace(td.Text())
		if strings.Contains(t, "作") && strings.Contains(t, "者：") && rawAuthor == "" {
			if _, after, ok := strings.Cut(t, "者："); ok {
				rawAuthor = strings.TrimSpace(after)
			}
		}
	})
	if rawTitle == "" {
		return fail(validation("PTWXZ: không đọc được tên truyện."))
	}

	catURL := fmt.Sprintf("https://www.ptwxz.com/html/%s/%s/index.html", dir, bookID)
	catDoc, err := fetchExternalDoc(ctx, catURL)
	if err != nil {
		return fail(fmt.Errorf("PTWXZ mục lục: %w", err))
	}
	type chItem struct {
		idx   int
		title string
		href  string
	}
	var items []chItem
	reCh := regexp.MustCompile(`^\d+\.html$`)
	catDoc.Find(".centent a[href], li a[href]").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		if !reCh.MatchString(href) {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		items = append(items, chItem{idx: len(items) + 1, title: t, href: href})
	})
	if len(items) == 0 {
		return fail(validation("PTWXZ: không tìm thấy danh sách chương."))
	}

	results := make([]part, len(items))
	client := &http.Client{Transport: sourceTransport, Timeout: 20 * time.Second}
	jobs := make(chan chItem, len(items))
	for _, it := range items {
		jobs <- it
	}
	close(jobs)

	rePTBody := regexp.MustCompile(`(?is)&nbsp;&nbsp;&nbsp;&nbsp;(.*?)(?:<div\s+class="bottomlink"|<script|</div>)`)
	var wg sync.WaitGroup
	workers := 8
	if len(items) < workers {
		workers = len(items)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for it := range jobs {
				if ctx.Err() != nil {
					return
				}
				u := fmt.Sprintf("https://www.ptwxz.com/html/%s/%s/%s", dir, bookID, it.href)
				req, rerr := http.NewRequestWithContext(ctx, "GET", u, nil)
				if rerr != nil {
					continue
				}
				req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
				req.Header.Set("Referer", catURL)
				resp, rerr := client.Do(req)
				if rerr != nil {
					continue
				}
				rawBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
				resp.Body.Close()
				if resp.StatusCode != 200 {
					continue
				}
				decoded, _, derr := decode(rawBytes, "gb18030")
				if derr != nil {
					decoded = string(rawBytes)
				}
				bm := rePTBody.FindStringSubmatch(decoded)
				if bm == nil {
					continue
				}
				body := stripTaduHTML(bm[1])
				if utf8.RuneCountInString(body) >= 10 {
					results[it.idx-1] = part{title: it.title, body: body}
				}
			}
		}()
	}
	wg.Wait()

	var list []part
	var totalBytes int
	var combined strings.Builder
	for _, p := range results {
		if p.body != "" {
			list = append(list, p)
			totalBytes += len(p.title) + len(p.body)
			combined.WriteString(p.title)
			combined.WriteString("\n\n")
			combined.WriteString(p.body)
			combined.WriteString("\n\n")
		}
	}
	if len(list) == 0 {
		return fail(validation("PTWXZ: không tải được nội dung chương."))
	}

	in.OriginalTitle = rawTitle
	in.OriginalAuthor = rawAuthor
	in.Title = capitalize(convert(rawTitle))
	in.Author = convertAuthor(rawAuthor, 0)
	if in.Author == "" {
		in.Author = "Đang cập nhật"
	}
	in.Genre = sections[b.Section]
	if in.Genre == "" {
		in.Genre = "Huyền huyễn"
	}
	in.Status = "Đang ra"
	in.Language = "zh"
	in.Filename = b.Key + ".txt"
	in.Source = []byte(combined.String())
	in.Encoding = "utf-8"
	meta := &sourceInfo{sourceLink: b, expected: totalBytes}
	return in, list, meta, nil
}

// Background full-catalog crawlers per provider (metadata only, zero TXT downloads).
var providerCrawls = struct {
	sync.Mutex
	cancels map[string]context.CancelFunc
}{cancels: map[string]context.CancelFunc{}}

func startProviderCrawl(db *sql.DB, providerID string) (object, error) {
	switch providerID {
	case "txt520", "zxcs", "tadu", "ptwxz", "qimao":
	default:
		return nil, validation("Nguồn này không hỗ trợ quét toàn bộ kho từ bảng điều khiển.")
	}
	providerCrawls.Lock()
	if _, running := providerCrawls.cancels[providerID]; running {
		providerCrawls.Unlock()
		return object{"state": "running", "message": "Nguồn " + providerID + " đang chạy quét toàn bộ kho."}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	providerCrawls.cancels[providerID] = cancel
	providerCrawls.Unlock()

	jobKey := "crawl:" + providerID
	_, _ = db.Exec("INSERT INTO sync_jobs(job_key,state,note,updated_at) VALUES(?,'running','Đang bắt đầu quét toàn bộ kho...',?) ON DUPLICATE KEY UPDATE state='running',note='Đang tiếp tục quét toàn bộ kho...',updated_at=VALUES(updated_at)", jobKey, now())

	go func() {
		defer func() {
			providerCrawls.Lock()
			delete(providerCrawls.cancels, providerID)
			providerCrawls.Unlock()
		}()
		runFullProviderCrawl(ctx, db, providerID, jobKey)
	}()

	return object{"state": "running", "message": "Đã bật quét toàn bộ kho metadata cho " + providerID + " (chạy nền trên EC2, chưa tải TXT)."}, nil
}

func stopProviderCrawl(db *sql.DB, providerID string) (object, error) {
	providerCrawls.Lock()
	cancel, ok := providerCrawls.cancels[providerID]
	if ok {
		cancel()
		delete(providerCrawls.cancels, providerID)
	}
	providerCrawls.Unlock()
	jobKey := "crawl:" + providerID
	_, _ = db.Exec("UPDATE sync_jobs SET state='paused', note='Đã tạm dừng theo yêu cầu.', updated_at=? WHERE job_key=?", now(), jobKey)
	return object{"state": "paused", "message": "Đã dừng quét kho " + providerID + "."}, nil
}

func runFullProviderCrawl(ctx context.Context, db *sql.DB, providerID, jobKey string) {
	totalPages := 0
	var totalAdded int64
	mark := func(state, note string) {
		_, _ = db.Exec("UPDATE sync_jobs SET state=?, next_page=?, inserted=?, note=?, updated_at=? WHERE job_key=?",
			state, totalPages, totalAdded, cut(note, 290), now(), jobKey)
	}
	defer func() {
		if ctx.Err() != nil {
			mark("paused", fmt.Sprintf("Đã dừng tại trang %d (+%d truyện mới).", totalPages, totalAdded))
		}
	}()

	switch providerID {
	case "txt520":
		cats := []struct{ path, sec string }{
			{"ds", "dushi"}, {"xuanhuan", "xuanhuan"}, {"xiuzhen", "wuxia"}, {"wuxia", "wuxia"},
			{"yq", "yanqing"}, {"yanqing", "yanqing"}, {"wangyou", "wangyou"}, {"junshi", "junshi"},
			{"lishi", "junshi"}, {"kehuan", "kehuan"}, {"chuanyue", "qita"}, {"danmei", "danmei"},
		}
		for _, c := range cats {
			emptyPages := 0
			for p := 1; p <= 500; p++ {
				if ctx.Err() != nil {
					return
				}
				u := "https://www.txt520.com/" + c.path + "/"
				if p > 1 {
					u = fmt.Sprintf("https://www.txt520.com/%s/index_%d.html", c.path, p)
				}
				doc, err := fetchExternalDoc(ctx, u)
				if err != nil {
					break
				}
				var entries []catalogEntry
				doc.Find("a.title").Each(func(_ int, a *goquery.Selection) {
					href, _ := a.Attr("href")
					idNum := parseNum(href)
					rawTitle := strings.TrimSpace(reParenCount.ReplaceAllString(a.Find("b").Text(), ""))
					if idNum <= 0 || rawTitle == "" {
						return
					}
					parent := a.Parent()
					writer := strings.TrimSpace(parent.Find(".bookWriter span").First().Text())
					writer = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(writer, "作者:"), "作者："))
					entries = append(entries, catalogEntry{
						SourceID: fmt.Sprintf("t520_%d", idNum), Provider: "txt520", Number: idNum, Section: c.sec,
						OriginalTitle: rawTitle, OriginalAuthor: writer, Status: "Hoàn thành", SourceStatus: "完本",
						SourceURL: "https://www.txt520.com" + href, SourceDate: strings.TrimSpace(parent.Find(".pubdate").Text()),
						FileSize: strings.TrimSpace(parent.Find(".size").Text()), Description: strings.TrimSpace(parent.Find("p.desc").Text()),
					})
				})
				if len(entries) == 0 {
					emptyPages++
					if emptyPages >= 2 {
						break
					}
					continue
				}
				emptyPages = 0
				added, _, _ := upsertCatalogEntries(ctx, db, entries)
				totalPages++
				totalAdded += added
				mark("running", fmt.Sprintf("TXT520 [%s] trang %d · +%d truyện mới", c.path, p, totalAdded))
				if wait(ctx, 350*time.Millisecond) != nil {
					return
				}
			}
		}

	case "zxcs":
		cats := []struct{ path, sec string }{
			{"dushi", "dushi"}, {"xuanhuan", "xuanhuan"}, {"xianxia", "wuxia"},
			{"kehuan", "kehuan"}, {"lishi", "junshi"}, {"youxi", "wangyou"}, {"erciyuan", "danmei"},
		}
		for _, c := range cats {
			for p := 1; p <= 200; p++ {
				if ctx.Err() != nil {
					return
				}
				u := "https://www.zxcs.click/" + c.path + "/"
				if p > 1 {
					u = fmt.Sprintf("https://www.zxcs.click/%s/index_%d.html", c.path, p)
				}
				doc, err := fetchExternalDoc(ctx, u)
				if err != nil {
					break
				}
				seen := map[int64]bool{}
				var entries []catalogEntry
				doc.Find("a[href$='.html'][title]").Each(func(_ int, a *goquery.Selection) {
					href, _ := a.Attr("href")
					if !strings.Contains(href, "/"+c.path+"/") {
						return
					}
					idNum := parseNum(href)
					rawTitle := strings.TrimSpace(a.AttrOr("title", ""))
					if idNum <= 0 || rawTitle == "" || seen[idNum] {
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
					entries = append(entries, catalogEntry{
						SourceID: fmt.Sprintf("zxcs_%d", idNum), Provider: "zxcs", Number: idNum, Section: c.sec,
						OriginalTitle: rawTitle, Status: "Hoàn thành", SourceStatus: "精校版",
						CoverURL: coverSrc, CoverClean: coverSrc != "", SourceURL: fullURL,
					})
				})
				if len(entries) == 0 {
					break
				}
				added, _, _ := upsertCatalogEntries(ctx, db, entries)
				totalPages++
				totalAdded += added
				mark("running", fmt.Sprintf("ZXCS [%s] trang %d · +%d truyện mới", c.path, p, totalAdded))
				if wait(ctx, 350*time.Millisecond) != nil {
					return
				}
			}
		}

	case "tadu":
		for p := 1; p <= 500; p++ {
			if ctx.Err() != nil {
				return
			}
			u := fmt.Sprintf("https://www.tadu.com/store/98-a-0-5-a-20-p-%d-98", p)
			doc, err := fetchExternalDoc(ctx, u)
			if err != nil {
				break
			}
			var entries []catalogEntry
			doc.Find("a.bookNm").Each(func(_ int, a *goquery.Selection) {
				href, _ := a.Attr("href")
				idNum := parseNum(href)
				rawTitle := strings.TrimSpace(a.Text())
				if idNum <= 0 || rawTitle == "" {
					return
				}
				card := a.Closest("li")
				coverSrc := strings.TrimSpace(card.Find("img").AttrOr("data-src", ""))
				if coverSrc == "" {
					coverSrc = strings.TrimSpace(card.Find("img").AttrOr("src", ""))
				}
				if strings.Contains(coverSrc, "coverBg") {
					coverSrc = ""
				}
				entries = append(entries, catalogEntry{
					SourceID: fmt.Sprintf("tadu_%d", idNum), Provider: "tadu", Number: idNum, Section: "xuanhuan",
					OriginalTitle: rawTitle, OriginalAuthor: strings.TrimSpace(card.Find("a.authorNm").Text()),
					Status: "Hoàn thành", SourceStatus: "正版免费", CoverURL: coverSrc, CoverClean: coverSrc != "",
					SourceURL: "https://www.tadu.com" + href, Description: strings.TrimSpace(card.Find("a.bookIntro").Text()),
				})
			})
			if len(entries) == 0 {
				break
			}
			added, _, _ := upsertCatalogEntries(ctx, db, entries)
			totalPages++
			totalAdded += added
			mark("running", fmt.Sprintf("Tadu trang %d · +%d truyện mới", p, totalAdded))
			if wait(ctx, 350*time.Millisecond) != nil {
				return
			}
		}

	case "ptwxz":
		for cat := 1; cat <= 9; cat++ {
			sec := map[int]string{1: "xuanhuan", 2: "wuxia", 3: "dushi", 4: "junshi", 5: "wangyou", 6: "kehuan", 7: "yanqing", 8: "danmei", 9: "qita"}[cat]
			for p := 1; p <= 100; p++ {
				if ctx.Err() != nil {
					return
				}
				u := fmt.Sprintf("https://www.ptwxz.com/booksort%d/0/%d.html", cat, p)
				doc, err := fetchExternalDoc(ctx, u)
				if err != nil {
					break
				}
				var entries []catalogEntry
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
					status := "Đang ra"
					if strings.Contains(tds.Eq(5).Text(), "完") {
						status = "Hoàn thành"
					}
					fullURL := href
					if strings.HasPrefix(fullURL, "/") {
						fullURL = "https://www.ptwxz.com" + fullURL
					}
					entries = append(entries, catalogEntry{
						SourceID: fmt.Sprintf("ptw_%d", idNum), Provider: "ptwxz", Number: idNum, Section: sec,
						OriginalTitle: rawTitle, OriginalAuthor: strings.TrimSpace(tds.Eq(2).Text()),
						Status: status, SourceStatus: status, SourceURL: fullURL,
					})
				})
				if len(entries) == 0 {
					break
				}
				added, _, _ := upsertCatalogEntries(ctx, db, entries)
				totalPages++
				totalAdded += added
				mark("running", fmt.Sprintf("PTWXZ mục %d trang %d · +%d truyện mới", cat, p, totalAdded))
				if wait(ctx, 350*time.Millisecond) != nil {
					return
				}
			}
		}

	case "qimao":
		reQimaoID := regexp.MustCompile(`/shuku/(\d+)/?`)
		for p := 1; p <= 200; p++ {
			if ctx.Err() != nil {
				return
			}
			u := fmt.Sprintf("https://www.qimao.com/shuku/a-a-a-a-a-a-a-click-%d/", p)
			doc, err := fetchExternalDoc(ctx, u)
			if err != nil {
				break
			}
			var entries []catalogEntry
			seen := map[string]bool{}
			doc.Find("a[href*='/shuku/']").Each(func(_ int, a *goquery.Selection) {
				href := strings.TrimSpace(a.AttrOr("href", ""))
				m := reQimaoID.FindStringSubmatch(href)
				if m == nil || seen[m[1]] {
					return
				}
				rawTitle := strings.TrimSpace(a.AttrOr("title", ""))
				if rawTitle == "" {
					rawTitle = strings.TrimSpace(a.Text())
				}
				if rawTitle == "" || utf8.RuneCountInString(rawTitle) > 60 {
					return
				}
				seen[m[1]] = true
				card := a.Closest("li")
				author := strings.TrimSpace(card.Find(".s-txt a, .author, em a").First().Text())
				desc := strings.TrimSpace(card.Find(".s-des, p.intro").First().Text())
				coverSrc := strings.TrimSpace(card.Find("img").First().AttrOr("data-src", ""))
				if coverSrc == "" {
					coverSrc = strings.TrimSpace(card.Find("img").First().AttrOr("src", ""))
				}
				if strings.HasPrefix(coverSrc, "//") {
					coverSrc = "https:" + coverSrc
				}
				idNum, _ := strconv.ParseInt(m[1], 10, 64)
				entries = append(entries, catalogEntry{
					SourceID: "qimao_" + m[1], Provider: "qimao", Number: idNum, Section: "xuanhuan",
					OriginalTitle: rawTitle, OriginalAuthor: author, Status: "Đang ra", SourceStatus: "正版免费",
					CoverURL: coverSrc, CoverClean: coverSrc != "",
					SourceURL: fmt.Sprintf("https://www.qimao.com/shuku/%s/", m[1]), Description: desc,
				})
			})
			if len(entries) == 0 {
				break
			}
			added, _, _ := upsertCatalogEntries(ctx, db, entries)
			totalPages++
			totalAdded += added
			mark("running", fmt.Sprintf("Qimao trang %d · +%d truyện mới", p, totalAdded))
			if wait(ctx, 400*time.Millisecond) != nil {
				return
			}
		}
	}
	mark("finished", fmt.Sprintf("Hoàn tất quét %d trang (+%d truyện mới).", totalPages, totalAdded))
}
