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
	SourceID         string
	Provider         string
	Number           int64
	Section          string
	Title            string
	OriginalTitle    string
	Author           string
	OriginalAuthor   string
	Status           string
	SourceStatus     string
	CoverURL         string
	CoverClean       bool
	SourceURL        string
	SourceDate       string
	FileSize         string
	Description      string
	ChapterCount     int
	WordCount        int64
	SourceViews      int64
	SourceLikes      int64
	SourcePopularity int64
	Rating           float64
	LatestChapter    string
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
	var blockedCat, blockedSov, blockedAdult, blockedRights int64
	var safeEntries []catalogEntry
	ts := now()
	for _, e := range entries {
		if e.SourceID == "" || e.OriginalTitle == "" {
			continue
		}
		// Ingestion Safety Gate 1: Category Gate
		// - danmei / guanchang: reject completely; junshi: archive in DB + auto-block in rights_blacklist.
		isJunshi := isJunshiSection(e.Section)
		if !isJunshi && isSectionBlocked(e.Section, e.OriginalTitle, e.SourceStatus) {
			blockedCat++
			continue
		}
		// Ingestion Safety Gate 2: Sovereignty & Explicit 18+ keyword filter
		if blocked, reason := checkContentSafety(e.OriginalTitle + "\n" + e.OriginalAuthor + "\n" + e.Description); blocked {
			if reason == "sovereignty" {
				blockedSov++
			} else {
				blockedAdult++
			}
			continue
		}
		if e.Title == "" {
			e.Title = capitalize(convert(e.OriginalTitle))
		}
		if isJunshi {
			blockedCat++
		}
		// Ingestion Safety Gate 3: Rights Blacklist (Vietnam licensed works)
		if !isJunshi {
			if isBlk, _, _ := isRightsBlocked(ctx, db, 0, e.OriginalTitle, e.Title); isBlk {
				blockedRights++
				continue
			}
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
		// Zero-Synopsis compliance: strip description; retain external cover_url metadata (unused in UI).
		e.CoverURL = cut(strings.TrimSpace(e.CoverURL), 500)
		e.Description = ""
		coverState := "legacy"
		synState := "pending"
		desc := ""
		safeEntries = append(safeEntries, e)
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
			cut(e.SourceID, 64), e.Provider, e.Number, e.Section, cut(e.Title, 740), cut(e.OriginalTitle, 240),
			cut(e.Author, 470), cut(e.OriginalAuthor, 150), cut(e.Status, 75), cut(e.SourceStatus, 75),
			cut(e.CoverURL, 1190), coverState, cut(e.SourceURL, 500), cut(e.SourceDate, 10), cut(e.FileSize, 30),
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
	if blockedCat > 0 {
		recordComplianceBlock(ctx, db, "category", blockedCat)
	}
	if blockedSov > 0 {
		recordComplianceBlock(ctx, db, "sovereignty", blockedSov)
	}
	if blockedAdult > 0 {
		recordComplianceBlock(ctx, db, "adult", blockedAdult)
	}
	if blockedRights > 0 {
		recordComplianceBlock(ctx, db, "rights", blockedRights)
	}
	for _, e := range safeEntries {
		if syncErr := SyncCatalogEntryToNovels(ctx, db, e); syncErr != nil && err == nil {
			err = fmt.Errorf("sync catalog entry %s: %w", e.SourceID, syncErr)
		}
		if isJunshiSection(e.Section) {
			var nid int64
			if db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title=? LIMIT 1", normalizeOrigTitle(e.OriginalTitle)).Scan(&nid) == nil && nid > 0 {
				quarantineNovelAuto(ctx, db, nid, normalizeOrigTitle(e.OriginalTitle), e.Title, "category_junshi", "Bộ lọc Thể loại (Quân sự / Lịch sử)")
			}
		}
	}
	return added, updated, err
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

func cleanTaduCoverURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.Contains(s, "coverBg") {
		return ""
	}
	if strings.HasPrefix(s, "//") {
		s = "https:" + s
	}
	// Normalize double slash after host (e.g. https://media3.tadu.com//2022/...)
	if idx := strings.Index(s, "://"); idx > 0 {
		scheme := s[:idx+3]
		rest := s[idx+3:]
		for strings.Contains(rest, "//") {
			rest = strings.ReplaceAll(rest, "//", "/")
		}
		s = scheme + rest
	}
	return s
}

func parseTaduCatalogDoc(doc *goquery.Document, defaultSection string) []catalogEntry {
	var entries []catalogEntry
	seen := map[int64]bool{}
	doc.Find("a.bookNm").Each(func(_ int, a *goquery.Selection) {
		href, _ := a.Attr("href")
		idNum := parseNum(href)
		rawTitle := strings.TrimSpace(a.Text())
		if idNum <= 0 || rawTitle == "" || seen[idNum] {
			return
		}
		seen[idNum] = true
		card := a.Closest("li")
		// Exact verified Tadu DOM: img[data-src] (cover), a.classifyLt (genre), a.updateNew (latest chapter), .condition span (words), .condition a (status)
		coverSrc := cleanTaduCoverURL(card.Find("img").First().AttrOr("data-src", ""))
		if coverSrc == "" {
			coverSrc = cleanTaduCoverURL(card.Find("img").First().AttrOr("src", ""))
		}
		catText := strings.TrimSpace(card.Find("a.classifyLt").First().Text())
		sec := defaultSection
		if catText != "" {
			mapped := mapQimaoCategory(catText)
			if isJunshiSection(defaultSection) && mapped != "guanchang" && mapped != "danmei" {
				sec = "junshi"
			} else if mapped != "qita" || sec == "" {
				sec = mapped
			}
		}
		var wordCount int64
		status := "Đang ra"
		card.Find(".condition span").Each(func(_ int, el *goquery.Selection) {
			t := strings.TrimSpace(el.Text())
			if wordCount == 0 && strings.Contains(t, "字") {
				wordCount = parseChineseCount(t)
			}
		})
		condStatus := strings.TrimSpace(card.Find(".condition a").First().Text())
		if strings.Contains(condStatus, "完") {
			status = "Hoàn thành"
		}
		latestCh := strings.TrimSpace(card.Find("a.updateNew").First().Text())
		latestCh = strings.TrimPrefix(strings.TrimPrefix(latestCh, "最新更新："), "最新更新:")
		latestCh = strings.TrimSpace(latestCh)
		// Exact chapter number from latest chapter title only — NEVER estimate from word_count!
		chCount := extractChapterCountFromTitle(latestCh)
		// Tadu store listing does NOT display views/likes -> keep 0 (100% accurate, zero confusion)
		entries = append(entries, catalogEntry{
			SourceID:       fmt.Sprintf("tadu_%d", idNum),
			Provider:       "tadu",
			Number:         idNum,
			Section:        sec,
			OriginalTitle:  rawTitle,
			OriginalAuthor: strings.TrimSpace(card.Find("a.authorNm").Text()),
			Status:         status,
			SourceStatus:   strings.TrimSpace(catText + " " + condStatus),
			CoverURL:       coverSrc,
			CoverClean:     coverSrc != "",
			SourceURL:      "https://www.tadu.com" + href,
			Description:    strings.TrimSpace(card.Find("a.bookIntro").Text()),
			WordCount:      wordCount,
			LatestChapter:  latestCh,
			ChapterCount:   chCount,
		})
	})
	return entries
}

// taduShards covers all web novel channels on Tadu (Male 98, Female 122, ACG 270; skips Published 79).
// URL format: /store/{cat}-{status}-0-0-a-20-p-{page}-{channel} where slot 2 status is a=all, t=连载, f=完结.
// All 6 categories hitting Tadu's 500-page (10,000-book) cap (99, 103, 135, 104, 129, 133) are split by t/f.
// 108 (历史架空) and 113 (军事战争) are archived as junshi and auto-blacklisted in rights_blacklist.
var taduShards = []catalogShard{
	// Male channel (98) — 3 capped categories split by t (Đang ra) / f (Hoàn thành)
	{"99-t-98", "xuanhuan", "Nam · Đông phương Huyền huyễn (Đang ra)"},
	{"99-f-98", "xuanhuan", "Nam · Đông phương Huyền huyễn (Hoàn thành)"},
	{"103-t-98", "dushi", "Nam · Hiện đại Đô thị (Đang ra)"},
	{"103-f-98", "dushi", "Nam · Hiện đại Đô thị (Hoàn thành)"},
	{"135-t-98", "xuanhuan", "Nam · Não động Sáng ý (Đang ra)"},
	{"135-f-98", "xuanhuan", "Nam · Não động Sáng ý (Hoàn thành)"},
	{"107-a-98", "xuanhuan", "Nam · Tây phương Kỳ huyễn"},
	{"109-a-98", "wuxia", "Nam · Võ hiệp Tiên hiệp"},
	{"111-a-98", "kehuan", "Nam · Khoa huyễn Mạt thế"},
	{"112-a-98", "wangyou", "Nam · Võng du Cạnh kỹ"},
	{"128-a-98", "kehuan", "Nam · Linh dị Huyền nghi"},
	{"281-a-98", "wenxue", "Nam · Đoản thiên"},
	{"108-a-98", "junshi", "Nam · Lịch sử Giá không (lưu kho chặn)"},
	{"113-a-98", "junshi", "Nam · Quân sự Chiến tranh (lưu kho chặn)"},
	// Female channel (122) — 3 capped categories split by t (Đang ra) / f (Hoàn thành)
	{"104-t-122", "yanqing", "Nữ · Hiện đại Ngôn tình (Đang ra)"},
	{"104-f-122", "yanqing", "Nữ · Hiện đại Ngôn tình (Hoàn thành)"},
	{"129-t-122", "yanqing", "Nữ · Cổ đại Ngôn tình (Đang ra)"},
	{"129-f-122", "yanqing", "Nữ · Cổ đại Ngôn tình (Hoàn thành)"},
	{"133-t-122", "yanqing", "Nữ · Huyễn tưởng Ngôn tình (Đang ra)"},
	{"133-f-122", "yanqing", "Nữ · Huyễn tưởng Ngôn tình (Hoàn thành)"},
	{"105-a-122", "yanqing", "Nữ · Lãng mạn Thanh xuân"},
	{"288-a-122", "kehuan", "Nữ · Huyền nghi"},
	{"291-a-122", "wenxue", "Nữ · Đoản thiên"},
	// ACG / 2D channel (270)
	{"271-a-270", "xuanhuan", "ACG · Dị năng Huyễn tưởng"},
	{"272-a-270", "yanqing", "ACG · Thanh xuân Vườn trường"},
	{"273-a-270", "tongren", "ACG · Đồng nhân Anime"},
	{"274-a-270", "tongren", "ACG · Đời thường Biến thân"},
	{"275-a-270", "xuanhuan", "ACG · Kiếm & Ma pháp"},
}

func scanTadu(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for page := 1; page <= 5; page++ {
		u := fmt.Sprintf("https://www.tadu.com/store/98-a-0-0-a-20-p-%d-98", page)
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseTaduCatalogDoc(doc, "xuanhuan")...)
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

func parsePTWXZCatalogDoc(doc *goquery.Document, sec string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find("tr").Each(func(_ int, tr *goquery.Selection) {
		tds := tr.Find("td")
		if tds.Length() < 4 {
			return
		}
		a := tds.Eq(0).Find("a").First()
		href, _ := a.Attr("href")
		fullURL := resolveAbsURL("https://www.ptwxz.com/", href)
		parsed, ok := ParseNovelURL(fullURL)
		if !ok || parsed.Provider != "ptwxz" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		idNum, _ := strconv.ParseInt(parsed.ExternalID, 10, 64)
		dir := parsed.DirPrefix
		if dir == "" {
			dir = ptwxzDirFromID(parsed.ExternalID)
		}
		status := "Đang ra"
		if strings.Contains(tds.Eq(5).Text(), "完") {
			status = "Hoàn thành"
		}
		latestCh := strings.TrimSpace(tds.Eq(1).Text())
		sizeText := strings.TrimSpace(tds.Eq(3).Text())
		rawBytes := parseChineseCount(sizeText)
		// PTWXZ td[3] is file size in GBK/UTF-8 bytes (e.g. "11015K" ≈ 11MB), NOT character count!
		// Divide by ~2 bytes/char to avoid 4x inflated wordCount & chapter estimates.
		wordCount := rawBytes / 2
		// Exact chapter number from latest chapter title only — NEVER estimate from byte/word size!
		chCount := extractChapterCountFromTitle(latestCh)
		coverURL := fmt.Sprintf("https://www.piaotia.com/files/article/image/%s/%s/%ss.jpg", dir, parsed.ExternalID, parsed.ExternalID)
		out = append(out, catalogEntry{
			SourceID:       "ptwxz_" + parsed.ExternalID,
			Provider:       "ptwxz",
			Number:         idNum,
			Section:        sec,
			OriginalTitle:  rawTitle,
			OriginalAuthor: strings.TrimSpace(tds.Eq(2).Text()),
			Status:         status,
			SourceStatus:   status,
			CoverURL:       coverURL,
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     strings.TrimSpace(tds.Eq(4).Text()),
			FileSize:       sizeText,
			LatestChapter:  latestCh,
			WordCount:      wordCount,
			ChapterCount:   chCount,
		})
	})
	return out
}

// ptwxzShards lists all 9 real categories on www.ptwxz.com (301 -> www.piaotia.com).
// booksort4 (历史军事) is crawled and archived in DB, then auto-added to rights_blacklist (hidden + HTTP 451).
var ptwxzShards = []catalogShard{
	{"1", "xuanhuan", "Huyền huyễn (booksort1)"},
	{"2", "wuxia", "Võ hiệp / Tiên hiệp (booksort2)"},
	{"3", "dushi", "Đô thị / Ngôn tình (booksort3)"},
	{"4", "junshi", "Lịch sử / Quân sự (booksort4 · lưu kho chặn)"},
	{"5", "wangyou", "Võng du / Cạnh kỹ (booksort5)"},
	{"6", "kehuan", "Khoa huyễn (booksort6)"},
	{"7", "qita", "Kinh dị / Linh dị (booksort7)"},
	{"8", "tongren", "Đồng nhân (booksort8)"},
	{"9", "qita", "Khác (booksort9)"},
}

func scanPTWXZ(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range ptwxzShards {
		u := fmt.Sprintf("https://www.piaotia.com/booksort%s/0/1.html", sh.Path)
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		all = append(all, parsePTWXZCatalogDoc(doc, sh.Section)...)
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

func mapQimaoCategory(cat string) string {
	switch {
	case strings.Contains(cat, "官场"), strings.Contains(cat, "思想政治"):
		return "guanchang"
	case strings.Contains(cat, "耽美"), strings.Contains(cat, "纯爱"), strings.Contains(cat, "百合"), strings.Contains(strings.ToLower(cat), "bl"), strings.Contains(strings.ToLower(cat), "po18"), strings.Contains(cat, "肉文"), strings.Contains(cat, "情色"):
		return "danmei"
	case strings.Contains(cat, "军事"), strings.Contains(cat, "抗战"), strings.Contains(cat, "历史"), strings.Contains(cat, "战争"), strings.Contains(cat, "军旅"), strings.Contains(cat, "谍战"), strings.Contains(cat, "革命"):
		return "junshi"
	case strings.Contains(cat, "同人"), strings.Contains(cat, "衍生"), strings.Contains(cat, "二次元"), strings.Contains(cat, "轻小说"), strings.Contains(cat, "N次元"):
		return "tongren"
	case strings.Contains(cat, "仙侠"), strings.Contains(cat, "武侠"), strings.Contains(cat, "修真"), strings.Contains(cat, "洪荒"):
		return "wuxia"
	case strings.Contains(cat, "都市"), strings.Contains(cat, "职场"), strings.Contains(cat, "现实"), strings.Contains(cat, "现言"), strings.Contains(cat, "乡村"), strings.Contains(cat, "娱乐"), strings.Contains(cat, "校园"):
		return "dushi"
	case strings.Contains(cat, "科幻"), strings.Contains(cat, "末世"), strings.Contains(cat, "悬疑"), strings.Contains(cat, "灵异"), strings.Contains(cat, "侦探"), strings.Contains(cat, "推理"), strings.Contains(cat, "奇闻"), strings.Contains(cat, "探险"):
		return "kehuan"
	case strings.Contains(cat, "游戏"), strings.Contains(cat, "网游"), strings.Contains(cat, "竞技"), strings.Contains(cat, "体育"), strings.Contains(cat, "篮球"), strings.Contains(cat, "足球"):
		return "wangyou"
	case strings.Contains(cat, "言情"), strings.Contains(cat, "古言"), strings.Contains(cat, "宫闱"), strings.Contains(cat, "宅斗"), strings.Contains(cat, "甜宠"), strings.Contains(cat, "豪门"), strings.Contains(cat, "种田"), strings.Contains(cat, "权谋"), strings.Contains(cat, "情缘"), strings.Contains(cat, "年代"), strings.Contains(cat, "民国"), strings.Contains(cat, "快穿"):
		return "yanqing"
	case strings.Contains(cat, "玄幻"), strings.Contains(cat, "奇幻"), strings.Contains(cat, "异世"), strings.Contains(cat, "诸天"), strings.Contains(cat, "王朝"):
		return "xuanhuan"
	default:
		return "qita"
	}
}

func estimateChaptersFromWords(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	// Example: "591.64万字" -> ~5,916,400 chars / 2500 chars per chapter ≈ 2366 chapters
	s = strings.TrimSuffix(s, "字")
	mult := 1.0
	if strings.HasSuffix(s, "万") {
		mult = 10000.0
		s = strings.TrimSuffix(s, "万")
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v <= 0 {
		return 0
	}
	est := int((v * mult) / 2500.0)
	if est < 1 {
		est = 1
	}
	return est
}

var reQimaoNuxtLatest = regexp.MustCompile(`book_id:"(\d+)",latest_chapter_url:[^,]+,latest_chapter_title:"((?:[^"\\]|\\.)*)"`)

func parseQimaoCatalogDoc(doc *goquery.Document, defaultSection string) []catalogEntry {
	// Extract latest_chapter_title per book_id from embedded Nuxt SSR payload (0 extra HTTP requests!)
	latestByID := map[string]string{}
	doc.Find("script").Each(func(_ int, s *goquery.Selection) {
		txt := s.Text()
		if !strings.Contains(txt, "latest_chapter_title:") {
			return
		}
		for _, m := range reQimaoNuxtLatest.FindAllStringSubmatch(txt, -1) {
			rawTitle := m[2]
			if unq, err := strconv.Unquote(`"` + rawTitle + `"`); err == nil {
				rawTitle = unq
			}
			rawTitle = strings.TrimSpace(rawTitle)
			if rawTitle != "" {
				latestByID[m[1]] = rawTitle
			}
		}
	})

	var entries []catalogEntry
	seen := map[string]bool{}
	reQimaoID := regexp.MustCompile(`/shuku/(\d{4,})/?`)
	doc.Find("li.qm-cover-text-item, li").Each(func(_ int, card *goquery.Selection) {
		a := card.Find(".s-tit a[href*='/shuku/']").First()
		if a.Length() == 0 {
			a = card.Find("a[href*='/shuku/']").First()
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reQimaoID.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		rawTitle := strings.TrimSpace(a.AttrOr("title", ""))
		if rawTitle == "" {
			rawTitle = strings.TrimSpace(a.Text())
		}
		if rawTitle == "" {
			rawTitle = strings.TrimSpace(card.Find("img").First().AttrOr("alt", ""))
		}
		if rawTitle == "" || utf8.RuneCountInString(rawTitle) > 60 {
			return
		}
		seen[m[1]] = true
		author := strings.TrimSpace(card.Find("a.s-author, .s-author, .s-txt a, .author, em a").First().Text())
		catText := strings.TrimSpace(card.Find("a.s-category, .s-category").First().Text())
		statusText := strings.TrimSpace(card.Find("em.s-status, .s-status").First().Text())
		wordsText := strings.TrimSpace(card.Find("em.s-words-num, .s-words-num").First().Text())
		updateTime := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(card.Find("em.s-update-time, .s-update-time").First().Text()), "更新"))
		scoreText := strings.TrimSpace(card.Find(".s-score, em.s-score").First().Text())
		desc := strings.TrimSpace(card.Find(".s-desc, .s-des, p.intro").First().Text())
		coverURL := strings.TrimSpace(card.Find("img.book-cover-src, .qm-book-cover img, img").First().AttrOr("src", ""))
		if coverURL == "" {
			coverURL = strings.TrimSpace(card.Find("img.book-cover-src, .qm-book-cover img, img").First().AttrOr("data-src", ""))
		}
		if strings.HasPrefix(coverURL, "//") {
			coverURL = "https:" + coverURL
		}
		wordCount := parseChineseCount(wordsText)
		// Strictly separate Qimao metrics: 次阅读 -> SourceViews, 人气/热度 -> SourcePopularity (never conflate!)
		var sourceViews, sourcePopularity int64
		card.Find("em, span").Each(func(_ int, el *goquery.Selection) {
			t := strings.TrimSpace(el.Text())
			if t == "" {
				return
			}
			if sourceViews == 0 && strings.Contains(t, "次阅读") {
				sourceViews = parseChineseCount(t)
			}
			if sourcePopularity == 0 && (strings.Contains(t, "人气") || strings.Contains(t, "热度")) {
				sourcePopularity = parseChineseCount(t)
			}
		})
		rating := extractRating(scoreText)
		if rating == 0 {
			rating = extractRating(card.Text())
		}

		status := "Đang ra"
		if strings.Contains(statusText, "完结") || strings.Contains(statusText, "完本") {
			status = "Hoàn thành"
		} else if strings.Contains(statusText, "连载") {
			status = "Đang ra"
		}
		sec := mapQimaoCategory(catText)
		if isJunshiSection(defaultSection) && sec != "guanchang" && sec != "danmei" {
			sec = "junshi"
		} else if sec == "qita" && defaultSection != "" && defaultSection != "Đang ra" && defaultSection != "Hoàn thành" {
			sec = defaultSection
		}
		idNum, _ := strconv.ParseInt(m[1], 10, 64)
		latestCh := latestByID[m[1]]
		chCount := extractChapterCountFromTitle(latestCh)
		entries = append(entries, catalogEntry{
			SourceID:         "qimao_" + m[1],
			Provider:         "qimao",
			Number:           idNum,
			Section:          sec,
			OriginalTitle:    rawTitle,
			OriginalAuthor:   author,
			Status:           status,
			SourceStatus:     catText,
			CoverURL:         coverURL,
			SourceDate:       cut(updateTime, 10),
			FileSize:         wordsText,
			SourceURL:        fmt.Sprintf("https://www.qimao.com/shuku/%s/", m[1]),
			Description:      desc,
			LatestChapter:    latestCh,
			ChapterCount:     chCount,
			WordCount:        wordCount,
			SourceViews:      sourceViews,
			SourcePopularity: sourcePopularity,
			Rating:           rating,
		})
	})
	return entries
}

// qimaoShards covers all original web novels on Qimao (Male channel 0 + Female channel 1).
// The 3 categories that exceed the 9,990-item (666-page) cap (1 现代言情, 2 古代言情, 203 都市)
// are split into their real subcategories, skipping 203-315 (官场 -> guanchang).
// 56 (历史) and 60 (军事) are archived under junshi and auto-blacklisted in rights_blacklist.
var qimaoShards = []catalogShard{
	// Male channel (男生原创) — non-capped parent categories
	{"202-a", "xuanhuan", "Huyền huyễn (202)"},
	{"205-a", "wuxia", "Võ hiệp / Tiên hiệp (205)"},
	{"207-a", "tongren", "N Thứ Nguyên / Đồng nhân (207)"},
	{"204-a", "kehuan", "Kỳ văn / Linh dị (204)"},
	{"64-a", "kehuan", "Khoa huyễn (64)"},
	{"75-a", "wangyou", "Game / Võng du (75)"},
	{"206-a", "wangyou", "Thể thao / Cạnh kỹ (206)"},
	{"306-a", "dushi", "Hiện thực Nam (306)"},
	{"56-a", "junshi", "Lịch sử (56 · lưu kho chặn)"},
	{"60-a", "junshi", "Quân sự (60 · lưu kho chặn)"},
	// Male channel — 203 都市 split into 8 clean subcategories (explicitly skipping 203-315 官场)
	{"203-220", "dushi", "Đô thị cao thủ (203-220)"},
	{"203-219", "dushi", "Đô thị cao võ (203-219)"},
	{"203-223", "dushi", "Đô thị sinh hoạt (203-223)"},
	{"203-221", "dushi", "Thương chiến chức trường (203-221)"},
	{"203-48", "dushi", "Hương thôn sinh hoạt (203-48)"},
	{"203-46", "dushi", "Minh tinh giải trí (203-46)"},
	{"203-222", "dushi", "Nhiệt huyết học đường (203-222)"},
	{"203-314", "dushi", "Linh khí phục tô (203-314)"},
	// Female channel (女生原创) — non-capped parent categories
	{"4-a", "yanqing", "Huyễn tưởng ngôn tình (4)"},
	{"307-a", "dushi", "Hiện thực Nữ (307)"},
	{"277-a", "tongren", "Diễn sinh ngôn tình (277)"},
	// Female channel — 1 现代言情 split into 9 subcategories
	{"1-8", "yanqing", "Tổng tài hào môn (1-8)"},
	{"1-278", "yanqing", "Niên đại trọng sinh (1-278)"},
	{"1-279", "yanqing", "Đô thị kỳ huyễn (1-279)"},
	{"1-13", "yanqing", "Giải trí minh tinh (1-13)"},
	{"1-275", "yanqing", "Thanh xuân vườn trường (1-275)"},
	{"1-11", "yanqing", "Chức trường tình duyên (1-11)"},
	{"1-274", "yanqing", "Hiện thực sinh hoạt (1-274)"},
	{"1-12", "yanqing", "Dân quốc cựu ảnh (1-12)"},
	{"1-312", "yanqing", "Hiện đại huyền nghi (1-312)"},
	// Female channel — 2 古代言情 split into 7 subcategories
	{"2-209", "yanqing", "Cung vi trạch đấu (2-209)"},
	{"2-16", "yanqing", "Chủng điền kinh thương (2-16)"},
	{"2-216", "yanqing", "Cổ đại tình duyên (2-216)"},
	{"2-280", "yanqing", "Quyền mưu thiên hạ (2-280)"},
	{"2-281", "yanqing", "Võ hiệp giang hồ (2-281)"},
	{"2-282", "yanqing", "Viễn cổ đại lục (2-282)"},
	{"2-311", "yanqing", "Cổ đại huyền nghi (2-311)"},
}

func scanQimao(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for p := 1; p <= 3; p++ {
		u := fmt.Sprintf("https://www.qimao.com/shuku/a-a-a-a-a-a-a-update_time-%d/", p)
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseQimaoCatalogDoc(doc, "")...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages":   pages,
		"added":   added,
		"updated": updated,
		"message": fmt.Sprintf("Qimao: đã quét %d trang (%d truyện) → +%d mới, %d cập nhật (đủ tác giả, thể loại, ước tính số chương).", pages, len(all), added, updated),
	}, nil
}

func fetchNewByProvider(ctx context.Context, db *sql.DB, providerID string) (object, error) {
	switch providerID {
	case "czbooks", "biquge365", "qimao", "tadu", "ptwxz", "uukanshu", "trxs", "quanben5", "17k", "3ywx", "ttshu8":
		st, err := deltaSyncProvider(ctx, db, providerID)
		if err != nil {
			return nil, err
		}
		return object{
			"provider":   st.Provider,
			"pages":      st.Pages,
			"added":      st.NewItems,
			"updated":    st.UpdatedItems,
			"earlyStops": st.EarlyStops,
			"shards":     st.ShardsTotal,
			"durationMs": st.DurationMs,
			"message":    st.Message,
		}, nil
	case "", "txt80":
		return fetchNewFromSource(ctx, db)
	case "txt520":
		return scanTXT520(ctx, db)
	case "zxcs":
		return scanZXCS(ctx, db)
	case "shuhaige":
		return scanShuhaige(ctx, db)
	case "twkan":
		return scanTwkan(ctx, db)
	case "xbanxia":
		return scanXbanxia(ctx, db)
	case "quanben":
		return scanQuanben(ctx, db)
	default:
		return nil, validation("Nguồn này hiện đang bị chặn bot hoặc chưa hỗ trợ cập nhật nhanh.")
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
		in.Genre = "Khác"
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
		in.Genre = "Khác"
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
	def, ok := getProviderDef(providerID)
	if !ok || !def.Enabled || !def.CrawlSupported || providerID == "txt80" {
		return nil, validation("Nguồn này không hỗ trợ quét toàn bộ kho từ bảng điều khiển.")
	}
	providerCrawls.Lock()
	if _, running := providerCrawls.cancels[providerID]; running {
		providerCrawls.Unlock()
		return object{"state": "running", "message": "Nguồn " + providerID + " đang chạy quét toàn bộ kho."}, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	providerCrawls.cancels[providerID] = cancel
	var startErr error

	jobKey := "crawl:" + providerID
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, startErr = db.Exec("INSERT INTO sync_jobs(job_key,state,note,updated_at) VALUES(?,'running','Đang bắt đầu quét toàn bộ kho...',?) ON CONFLICT(job_key) DO UPDATE SET state='running',note='Đang tiếp tục quét toàn bộ kho...',updated_at=excluded.updated_at", jobKey, now())
		sqliteWriteMu.Unlock()
	} else {
		_, startErr = db.Exec("INSERT INTO sync_jobs(job_key,state,note,updated_at) VALUES(?,'running','Đang bắt đầu quét toàn bộ kho...',?) ON DUPLICATE KEY UPDATE state='running',note='Đang tiếp tục quét toàn bộ kho...',updated_at=VALUES(updated_at)", jobKey, now())
	}

	if startErr != nil {
		cancel()
		delete(providerCrawls.cancels, providerID)
		providerCrawls.Unlock()
		return nil, startErr
	}
	providerCrawls.Unlock()
	go func() {
		defer func() {
			providerCrawls.Lock()
			delete(providerCrawls.cancels, providerID)
			providerCrawls.Unlock()
		}()
		runRecoverable(ctx, db, providerID, jobKey)
	}()

	return object{"state": "running", "message": "Đã bật quét toàn bộ kho metadata cho " + providerID + " (chạy nền trên EC2, chưa tải TXT)."}, nil
}

func stopProviderCrawl(db *sql.DB, providerID string) (object, error) {
	providerCrawls.Lock()
	cancel, ok := providerCrawls.cancels[providerID]
	if ok {
		cancel()
	}
	providerCrawls.Unlock()
	jobKey := "crawl:" + providerID
	_, _ = db.Exec("UPDATE sync_jobs SET state='paused', note='Đã tạm dừng theo yêu cầu.', updated_at=? WHERE job_key=?", now(), jobKey)
	return object{"state": "paused", "message": "Đã dừng quét kho " + providerID + "."}, nil
}

func runFullProviderCrawl(ctx context.Context, db *sql.DB, providerID, jobKey string) {
	progress := ctx.Value(crawlKey{}).(*crawlProgress)
	totalPages := progress.Pages
	totalAdded := progress.Written
	mark := func(state, note string) {
		if ctx.Err() != nil {
			return
		}
		if isSQLite() {
			sqliteWriteMu.Lock()
			_, _ = db.Exec("UPDATE sync_jobs SET state=?, next_page=?, inserted=?, note=?, updated_at=? WHERE job_key=?",
				state, totalPages, totalAdded, cut(note, 290), now(), jobKey)
			sqliteWriteMu.Unlock()
			return
		}
		_, _ = db.Exec("UPDATE sync_jobs SET state=?, next_page=?, inserted=?, note=?, updated_at=? WHERE job_key=?",
			state, totalPages, totalAdded, cut(note, 290), now(), jobKey)
	}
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
		// 28 clean shards across Male (98), Female (122), ACG (270) using real slot-2 status split (t/f)
		// for all 6 capped categories (99, 103, 135, 104, 129, 133). 4 workers for smooth parallel operation.
		crawlShardsParallel(ctx, db, "Tadu", taduShards, 500, 4, func(sh catalogShard, p int) string {
			parts := strings.Split(sh.Path, "-")
			return fmt.Sprintf("https://www.tadu.com/store/%s-%s-0-0-a-20-p-%d-%s", parts[0], parts[1], p, parts[2])
		}, parseTaduCatalogDoc, &totalPages, &totalAdded, mark)

	case "ptwxz":
		// Sweep all 9 real categories (booksort1..9) directly on https://www.piaotia.com
		// (avoids 2x 301 hops per page from ptwxz.com -> http://piaotia -> https://piaotia).
		// Piaotia rate-limits bursts >~22 req/10s; 1 worker + 450ms delay (~1.6 req/s) runs continuously with 0 stalls!
		crawlShardsParallel(ctx, db, "PTWXZ", ptwxzShards, 250, 1, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://www.piaotia.com/booksort%s/0/%d.html", sh.Path, p)
		}, parsePTWXZCatalogDoc, &totalPages, &totalAdded, mark)

	case "qimao":
		// 37 non-overlapping category/subcategory shards across Male (0) + Female (1) original novels.
		// Valid sort "click", 1 worker polite pacing (450ms delay) for Aliyun WAF stability.
		crawlShardsParallel(ctx, db, "Qimao", qimaoShards, 666, 1, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://www.qimao.com/shuku/a-%s-a-a-a-a-click-%d/", sh.Path, p)
		}, parseQimaoCatalogDoc, &totalPages, &totalAdded, mark)

	default:
		runExtraProviderCrawl(ctx, db, providerID, &totalPages, &totalAdded, mark)
	}
	if providerID == "ttshu8" && ctx.Err() == nil && (progress.Failure == "" || progress.Revisiting) {
		if err := reconcileTT(ctx, db, progress, mark); err != nil {
			progress.Failure = err.Error()
		}
		totalAdded = progress.Written
	}
	if ctx.Err() != nil || progress.Failure != "" {
		return
	}
	if totalPages == 0 {
		progress.Failure = "0 trang có dữ liệu"
		return
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM crawl_progress WHERE job=?", jobKey); err != nil {
		progress.Failure = err.Error()
		return
	}
	var found, accepted int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*),COALESCE(SUM(accepted),0) FROM crawl_seen WHERE job=?", jobKey).Scan(&found, &accepted); err != nil {
		progress.Failure = err.Error()
		return
	}
	if progress.Limited {
		mark("partial", fmt.Sprintf("%d trang · %d ID hợp lệ / %d ID gặp từ khi theo dõi · chưa xác minh hết danh mục", totalPages, accepted, found))
		return
	}
	mark("finished", fmt.Sprintf("%d trang API · %d ID hợp lệ / %d ID đã gặp", totalPages, accepted, found))
}
