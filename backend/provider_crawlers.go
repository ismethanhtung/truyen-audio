package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type catalogShard struct {
	Path    string
	Section string
	Label   string
}

// ===================== 1. SHUHAIGE Catalog Crawler =====================

var shuhaigeShards = []catalogShard{
	{"XuanHuan", "xuanhuan", "Huyền huyễn"},
	{"QiHuan", "xuanhuan", "Kỳ huyễn"},
	{"WuXia", "wuxia", "Võ hiệp"},
	{"XianXia", "wuxia", "Tiên hiệp"},
	{"DuShi", "dushi", "Đô thị"},
	{"LiShi", "junshi", "Lịch sử"},
	{"JunShi", "junshi", "Quân sự"},
	{"YouXi", "wangyou", "Võng du"},
	{"KeHuan", "kehuan", "Khoa huyễn"},
	{"YanQing", "yanqing", "Ngôn tình"},
}

func parseShuhaigeCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	add := func(a *goquery.Selection, author, latestCh, catText, wordsText, statusText string) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.shuhaige.net/", href))
		if !ok || parsed.Provider != "shuhaige" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		sec := section
		if catText != "" {
			sec = mapQimaoCategory(catText)
		}
		if sec == "" {
			sec = "qita"
		}
		status := "Đang ra"
		if strings.Contains(statusText, "完") {
			status = "Hoàn thành"
		}
		// Shuhaige's s5 ("字数") reports byte length (2x real character count, e.g. 全职法师 = 1839万字 vs ~9.2M chars).
		wordCount := parseChineseCount(wordsText) / 2
		// Exact chapter number from latest chapter title only — NEVER estimate from word_count!
		chCount := extractChapterCountFromTitle(latestCh)
		out = append(out, catalogEntry{
			SourceID:       "shuhaige_" + parsed.ExternalID,
			Provider:       "shuhaige",
			Number:         parseNum(parsed.ExternalID),
			Section:        sec,
			OriginalTitle:  rawTitle,
			OriginalAuthor: strings.TrimSpace(author),
			Status:         status,
			SourceStatus:   strings.TrimSpace(catText + " " + statusText),
			SourceURL:      parsed.CanonicalURL,
			LatestChapter:  strings.TrimSpace(latestCh),
			WordCount:      wordCount,
			ChapterCount:   chCount,
		})
	}
	doc.Find("#hotcontent .item").Each(func(_ int, item *goquery.Selection) {
		a := item.Find("dt a").First()
		author := item.Find("dt span").First().Text()
		add(a, author, "", "", "", "")
	})
	// Layout B: /shuku/, /allvisit/, /allvote/, /goodnum/, and category #newscontent
	doc.Find("li").Each(func(_ int, li *goquery.Selection) {
		s2 := li.Find(".s2 a").First()
		if s2.Length() == 0 {
			return
		}
		catText := strings.TrimSpace(li.Find(".s1").First().Text())
		latestCh := strings.TrimSpace(li.Find(".s3 a").First().Text())
		s4 := strings.TrimSpace(li.Find(".s4").First().Text())
		s5 := strings.TrimSpace(li.Find(".s5").First().Text())
		s6 := strings.TrimSpace(li.Find(".s6").First().Text())
		author := s4
		wordsText := ""
		if strings.Contains(s5, "字") {
			wordsText = s5
		} else if author == "" {
			author = s5
		}
		add(s2, author, latestCh, catText, wordsText, s6)
	})
	// Layout C: /all/{page}.html (~1,500 books per page: <li><a href="/123/">Title</a>/Author</li>)
	doc.Find(".novelslist ul li").Each(func(_ int, li *goquery.Selection) {
		a := li.Find("a").First()
		if a.Length() == 0 {
			return
		}
		fullText := strings.TrimSpace(li.Text())
		title := strings.TrimSpace(a.Text())
		author := ""
		if idx := strings.Index(fullText, "/"); idx >= 0 && idx+1 < len(fullText) {
			author = strings.TrimSpace(fullText[idx+1:])
		} else if len(fullText) > len(title) {
			author = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(fullText, title), "/"))
		}
		add(a, author, "", "", "", "")
	})
	return out
}

func scanShuhaige(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range shuhaigeShards[:6] {
		doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.shuhaige.net/%s/", sh.Path))
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseShuhaigeCatalogDoc(doc, sh.Section)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("Shuhaige: đã quét %d chuyên mục (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 2. UUKANSHU.CC Catalog Crawler =====================

var uukanshuShards = []catalogShard{
	{"1", "xuanhuan", "Huyền huyễn Kỳ huyễn (class_1)"},
	{"2", "wuxia", "Võ hiệp Tiên hiệp (class_2)"},
	{"3", "dushi", "Hiện đại Đô thị (class_3)"},
	{"4", "junshi", "Lịch sử Quân sự (class_4 · lưu kho chặn)"},
	{"5", "kehuan", "Khoa huyễn (class_5)"},
	{"6", "wangyou", "Game Võng du (class_6)"},
	{"7", "qita", "Kinh dị Linh dị (class_7)"},
	{"8", "yanqing", "Ngôn tình (class_8)"},
	{"9", "tongren", "Anime Đồng nhân (class_9)"},
	{"10", "qita", "Khác (class_10)"},
	{"quanben", "qita", "Toàn bản Hoàn thành (quanben)"},
}

func uukanshuCoverURL(extID string) string {
	return fmt.Sprintf("https://image.uukanshu.cc/%s/%s/%ss.jpg", ptwxzDirFromID(extID), extID, extID)
}

func parseUukanshuCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	return parseUukanshuCatalogDocWithStatus(doc, section, "Đang ra")
}

func parseUukanshuCatalogDocWithStatus(doc *goquery.Document, section, defaultStatus string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	if defaultStatus == "" {
		defaultStatus = "Đang ra"
	}
	sourceStatus := "连载"
	if defaultStatus == "Hoàn thành" {
		sourceStatus = "完本"
	}
	doc.Find(".bookbox").Each(func(_ int, box *goquery.Selection) {
		a := box.Find(".bookname a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://uukanshu.cc/", href))
		if !ok || parsed.Provider != "uukanshu" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := TradToSimp(strings.TrimSpace(a.Text()))
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		var author string
		var wordCount, sourceViews int64
		box.Find(".author").Each(func(_ int, el *goquery.Selection) {
			t := TradToSimp(strings.TrimSpace(el.Text()))
			if t == "" {
				return
			}
			switch {
			case strings.Contains(t, "字数"):
				wordCount = parseChineseCount(t)
			case strings.Contains(t, "阅读量"):
				sourceViews = parseChineseCount(t)
			case author == "":
				author = stripAuthorLabel(t)
			}
		})
		// Exact verified UUkanshu DOM: latest chapter is inside div.cat a ("更新到：第760章 ..."), NOT .update!
		latestCh := TradToSimp(strings.TrimSpace(box.Find(".cat a").First().Text()))
		if latestCh == "" {
			latestCh = TradToSimp(strings.TrimSpace(box.Find(".update a").First().Text()))
		}
		if strings.HasPrefix(latestCh, "简介") || strings.HasPrefix(latestCh, "簡介") {
			latestCh = ""
		}
		desc := TradToSimp(strings.TrimSpace(box.Find(".update, .intro").First().Text()))
		out = append(out, catalogEntry{
			SourceID:       "uukanshu_" + parsed.ExternalID,
			Provider:       "uukanshu",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         defaultStatus,
			SourceStatus:   sourceStatus,
			CoverURL:       uukanshuCoverURL(parsed.ExternalID),
			SourceURL:      parsed.CanonicalURL,
			Description:    desc,
			LatestChapter:  latestCh,
			WordCount:      wordCount,
			SourceViews:    sourceViews,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

func scanUukanshu(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range uukanshuShards[:10] {
		doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://uukanshu.cc/class_%s_1.html", sh.Path))
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseUukanshuCatalogDoc(doc, sh.Section)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("UUkanshu.cc: đã quét %d chuyên mục (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 3. TWKAN Catalog Crawler =====================

var twkanShards = []catalogShard{
	{"1", "yanqing", "Ngôn tình"},
	{"2", "xuanhuan", "Huyền huyễn"},
	{"3", "xuanhuan", "Kỳ huyễn"},
	{"4", "wuxia", "Tiên hiệp"},
	{"5", "dushi", "Đô thị"},
	{"6", "junshi", "Lịch sử"},
	{"7", "wangyou", "Võng du"},
	{"8", "kehuan", "Khoa huyễn"},
	{"9", "tongren", "Đồng nhân"},
}

func parseTwkanCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find("#article_list_content li").Each(func(_ int, li *goquery.Selection) {
		a := li.Find(".newnav h3 a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://twkan.com/", href))
		if !ok || parsed.Provider != "twkan" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := TradToSimp(strings.TrimSpace(a.Text()))
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := TradToSimp(strings.TrimSpace(li.Find(".labelbox label").First().Text()))
		labelText := TradToSimp(li.Find(".labelbox").Text())
		status := "Đang ra"
		if strings.Contains(labelText, "全本") || strings.Contains(labelText, "完结") {
			status = "Hoàn thành"
		}
		latestCh := TradToSimp(strings.TrimSpace(li.Find(".zxzj p, .zxzj a").First().Text()))
		desc := TradToSimp(strings.TrimSpace(li.Find("ol.ellipsis_2").First().Text()))
		out = append(out, catalogEntry{
			SourceID:       "twkan_" + parsed.ExternalID,
			Provider:       "twkan",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   status,
			SourceURL:      parsed.CanonicalURL,
			Description:    desc,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

func scanTwkan(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range twkanShards[:6] {
		doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://twkan.com/novels/class/%s_1.html", sh.Path))
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseTwkanCatalogDoc(doc, sh.Section)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("TWKan: đã quét %d chuyên mục (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 4. XBANXIA Catalog Crawler =====================

var xbanxiaShards = []catalogShard{
	{"1", "yanqing", "Cổ đại ngôn tình"},
	{"2", "yanqing", "Hiện đại ngôn tình"},
	{"3", "xuanhuan", "Huyền huyễn"},
	{"4", "dushi", "Đô thị"},
	{"5", "danmei", "Đam mỹ"},
	{"6", "danmei", "Đồng nhân"},
	{"7", "kehuan", "Khoa huyễn"},
}

func parseXbanxiaCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find(".pop-books2 .pop-book2").Each(func(_ int, card *goquery.Selection) {
		a := card.Find("a[title]").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.xbanxia.cc/", href))
		if !ok || parsed.Provider != "xbanxia" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := TradToSimp(strings.TrimSpace(a.AttrOr("title", a.Text())))
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := TradToSimp(strings.TrimSpace(card.Find(".pop-intro, span").First().Text()))
		cover := resolveAbsURL("https://www.xbanxia.cc/", card.Find("img").First().AttrOr("data-original", card.Find("img").First().AttrOr("src", "")))
		out = append(out, catalogEntry{
			SourceID:       "xbanxia_" + parsed.ExternalID,
			Provider:       "xbanxia",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   "连载",
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
		})
	})
	return out
}

func scanXbanxia(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range xbanxiaShards[:6] {
		doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.xbanxia.cc/list/%s_1.html", sh.Path))
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseXbanxiaCatalogDoc(doc, sh.Section)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("XBanxia: đã quét %d chuyên mục (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 5. TRXS Catalog Crawler =====================

var (
	reTrxsChapterRange = regexp.MustCompile(`[\(（]\s*(?:\d+\s*[-~—–]\s*|连载至|更新至|共)?(\d{1,5})\s*章?\s*[\)）]\s*$`)
	reTrxsTitleSuffix  = regexp.MustCompile(`\s*[\(（]\s*(?:\d+\s*[-~—–]\s*\d+|(?:连载至|更新至|共)\d+章?|全本|完结|精校|番外[^\)]*)\s*[\)）]\s*$`)
)

var trxsShards = []catalogShard{
	{"tongren", "tongren", "Toàn bộ Đồng nhân (/tongren/)"},
	{"tags-150", "tongren", "Đồng nhân Hoàn thành (/tags-150)"},
}

func parseTrxsCatalogDoc(doc *goquery.Document) []catalogEntry {
	return parseTrxsCatalogDocWithStatus(doc, "Đang ra")
}

func parseTrxsCatalogDocWithStatus(doc *goquery.Document, defaultStatus string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	if defaultStatus == "" {
		defaultStatus = "Đang ra"
	}
	sourceStatus := "同人"
	if defaultStatus == "Hoàn thành" {
		sourceStatus = "全本同人"
	}
	doc.Find(".books .bk").Each(func(_ int, bk *goquery.Selection) {
		a := bk.Find("a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.trxs.cc/", href))
		if !ok || parsed.Provider != "trxs" || seen[parsed.ExternalID] {
			return
		}
		rawHeading := strings.TrimSpace(bk.Find("h3").First().Text())
		if rawHeading == "" {
			rawHeading = strings.TrimSpace(a.AttrOr("title", a.Text()))
		}
		if rawHeading == "" {
			return
		}
		seen[parsed.ExternalID] = true
		status := defaultStatus
		if strings.Contains(rawHeading, "(全本)") || strings.Contains(rawHeading, "（全本）") || strings.Contains(rawHeading, "(完结)") || strings.Contains(rawHeading, "（完结）") {
			status = "Hoàn thành"
		}
		var chCount int
		if m := reTrxsChapterRange.FindStringSubmatch(rawHeading); m != nil {
			chCount, _ = strconv.Atoi(m[1])
		}
		rawTitle := strings.TrimSpace(reTrxsTitleSuffix.ReplaceAllString(rawHeading, ""))
		if rawTitle == "" {
			rawTitle = rawHeading
		}
		// Exact verified TRXS DOM:
		// <div class="booknews">作者:加厚芝士  <label class="size">1.23 MB</label> <label class="date">2026-12-27</label></div>
		sizeText := strings.TrimSpace(bk.Find(".booknews label.size").First().Text())
		dateText := strings.TrimSpace(bk.Find(".booknews label.date").First().Text())
		bn := bk.Find(".booknews").First().Clone()
		bn.Find("label").Remove()
		author := stripAuthorLabel(strings.TrimSpace(bn.Text()))
		if author == "" {
			// Fallback if author was wrapped in a non-size/non-date label
			if lbl := strings.TrimSpace(bk.Find(".booknews label:not(.size):not(.date)").First().Text()); lbl != "" {
				author = stripAuthorLabel(lbl)
			}
		}
		// TRXS size is GBK/UTF-8 file size in MB/KB -> divide by 2 bytes/char for realistic word count
		wordCount := parseChineseCount(sizeText) / 2
		desc := strings.TrimSpace(bk.Find("p").First().Text())
		cover := resolveAbsURL("https://www.trxs.cc/", bk.Find("img").First().AttrOr("src", ""))
		out = append(out, catalogEntry{
			SourceID:       "trxs_" + parsed.ExternalID,
			Provider:       "trxs",
			Number:         parseNum(parsed.ExternalID),
			Section:        "tongren",
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   sourceStatus,
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     cut(dateText, 10),
			FileSize:       sizeText,
			Description:    desc,
			WordCount:      wordCount,
			ChapterCount:   chCount,
		})
	})
	return out
}

func scanTrxs(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for p := 1; p <= 3; p++ {
		u := "https://www.trxs.cc/tongren/"
		if p > 1 {
			u = fmt.Sprintf("https://www.trxs.cc/tongren/index_%d.html", p)
		}
		doc, err := fetchExternalDoc(ctx, u)
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseTrxsCatalogDoc(doc)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("TRXS: đã quét %d trang (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 6. QUANBEN.IO Catalog Crawler =====================

var quanbenShards = []catalogShard{
	{"xuanhuan", "xuanhuan", "Huyền huyễn"},
	{"dushi", "dushi", "Đô thị"},
	{"yanqing", "yanqing", "Ngôn tình"},
	{"xianyan", "yanqing", "Hiện ngôn"},
	{"chuanyue", "qita", "Xuyên không"},
	{"qingchun", "yanqing", "Thanh xuân"},
	{"xianxia", "wuxia", "Tiên hiệp"},
	{"lingyi", "kehuan", "Linh dị"},
	{"xuanyi", "kehuan", "Huyền nghi"},
	{"lishi", "junshi", "Lịch sử (lưu kho chặn)"},
	{"junshi", "junshi", "Quân sự (lưu kho chặn)"},
	{"youxi", "wangyou", "Võng du"},
	{"jingji", "wangyou", "Cạnh kỹ"},
	{"kehuan", "kehuan", "Khoa huyễn"},
	{"zhichang", "dushi", "Chức trường"},
	{"qita", "qita", "Khác"},
}

func parseQuanbenCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find(".row .list2").Each(func(_ int, card *goquery.Selection) {
		a := card.Find("h3 a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://quanben.io/", href))
		if !ok || parsed.Provider != "quanben" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := strings.TrimSpace(card.Find(`span[itemprop="author"]`).First().Text())
		desc := strings.TrimSpace(card.Find(`p[itemprop="description"]`).First().Text())
		cover := resolveAbsURL("https://quanben.io/", card.Find("img").First().AttrOr("src", ""))
		out = append(out, catalogEntry{
			SourceID:       "quanben_" + parsed.ExternalID,
			Provider:       "quanben",
			Number:         0,
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Hoàn thành",
			SourceStatus:   "完本",
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
			Description:    desc,
		})
	})
	return out
}

func scanQuanben(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range quanbenShards[:6] {
		doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://quanben.io/c/%s.html", sh.Path))
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseQuanbenCatalogDoc(doc, sh.Section)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("Quanben.io: đã quét %d chuyên mục (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 7. CZBOOKS Catalog Crawler =====================

// Verified real clean categories on czbooks.net (15 main + 15 per-category /finish tabs = 30 shards).
// EXCLUDED blocked/18+/mixed shards:
// - danmei, baihe, blerotic, herotic, hot (hard-blocked BL / 18+ categories)
// - normal (精選排行), all (人氣榜), favorite (收藏榜), global finish (完本榜) (mixed rankings)
// INCLUDED with auto-blacklist:
// - lishi (軍事歷史) -> archived under junshi & auto-blacklisted in rights_blacklist (HTTP 451)
// FIXED genre mappings vs legacy code:
// - wangyou on czbooks.net is 科幻未來 (kehuan), NOT Võng du!
var czbooksShards = []catalogShard{
	// 15 main category lists (~5,988 pages x 72 books/page = ~431k books)
	{"xuanhuan", "xuanhuan", "Huyền huyễn Kỳ huyễn (玄幻奇幻)"},
	{"yanqing", "yanqing", "Ngôn tình (言情)"},
	{"xianxia", "wuxia", "Võ hiệp Tiên hiệp (武俠仙俠)"},
	{"lingyi", "kehuan", "Linh dị (靈異玄幻)"},
	{"erciyuan", "tongren", "Nguyên sang Đồng nhân (原創同人)"},
	{"wangyou", "kehuan", "Khoa huyễn Tương lai (科幻未來)"},
	{"lishi", "junshi", "Quân sự Lịch sử (軍事歷史 · lưu kho chặn)"},
	{"tongren", "tongren", "Nữ sinh Đồng nhân (女生同人)"},
	{"fanatsy", "xuanhuan", "Kỳ huyễn Mạo hiểm (奇幻冒險)"},
	{"girl", "yanqing", "Nữ tính hướng (女性向)"},
	{"short", "qita", "Đoản thiên (短篇)"},
	{"suspense", "kehuan", "Trinh thám Suy lý (推理)"},
	{"japan", "tongren", "Nhật hệ (日系)"},
	{"drama", "dushi", "Điện thị kịch (電視劇)"},
	{"classicbook", "wenxue", "Kinh điển Văn học (經典文學)"},
	// 15 per-category /finish tabs (~1,449 pages -> accurately upgrades ~104k books to Hoàn thành without mixing 18+/BL)
	{"xuanhuan/finish", "xuanhuan", "Huyền huyễn Hoàn thành"},
	{"yanqing/finish", "yanqing", "Ngôn tình Hoàn thành"},
	{"xianxia/finish", "wuxia", "Tiên hiệp Hoàn thành"},
	{"lingyi/finish", "kehuan", "Linh dị Hoàn thành"},
	{"erciyuan/finish", "tongren", "Nguyên sang Đồng nhân Hoàn thành"},
	{"wangyou/finish", "kehuan", "Khoa huyễn Hoàn thành"},
	{"lishi/finish", "junshi", "Quân sự Lịch sử Hoàn thành (lưu kho chặn)"},
	{"tongren/finish", "tongren", "Nữ sinh Đồng nhân Hoàn thành"},
	{"fanatsy/finish", "xuanhuan", "Kỳ huyễn Hoàn thành"},
	{"girl/finish", "yanqing", "Nữ tính hướng Hoàn thành"},
	{"short/finish", "qita", "Đoản thiên Hoàn thành"},
	{"suspense/finish", "kehuan", "Trinh thám Hoàn thành"},
	{"japan/finish", "tongren", "Nhật hệ Hoàn thành"},
	{"drama/finish", "dushi", "Điện thị kịch Hoàn thành"},
	{"classicbook/finish", "wenxue", "Kinh điển Hoàn thành"},
}

func parseCzbooksCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	status := "Đang ra"
	sourceStatus := "连载"
	if doc.Find("li.active a[href*='/finish']").Length() > 0 ||
		strings.Contains(doc.Find("title").First().Text(), "完本") {
		status = "Hoàn thành"
		sourceStatus = "完结"
	}
	return parseCzbooksCatalogDocWithStatus(doc, section, status, sourceStatus)
}

func parseCzbooksCatalogDocWithStatus(doc *goquery.Document, section, status, sourceStatus string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find("ul.novel-list li.novel-item-wrapper").Each(func(_ int, item *goquery.Selection) {
		a := item.Find(".novel-item-cover-wrapper a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://czbooks.net/", href))
		if !ok || parsed.Provider != "czbooks" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := TradToSimp(strings.TrimSpace(item.Find(".novel-item-title").First().Text()))
		if rawTitle == "" {
			rawTitle = TradToSimp(strings.TrimSpace(a.AttrOr("title", "")))
		}
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := TradToSimp(strings.TrimSpace(item.Find(".novel-item-author a").First().Text()))

		// Clean latest chapter title from <a> (strips "最新: " prefix)
		latestCh := TradToSimp(strings.TrimSpace(item.Find(".novel-item-newest-chapter a").First().Text()))
		if latestCh == "" {
			rawLatest := strings.TrimSpace(item.Find(".novel-item-newest-chapter").First().Text())
			rawLatest = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawLatest, "最新:"), "最新："))
			latestCh = TradToSimp(rawLatest)
		}

		// External cover_url string metadata (skip default placeholder image)
		coverURL := ""
		if rawImg := strings.TrimSpace(item.Find(".novel-item-thumbnail img").First().AttrOr("src", "")); rawImg != "" &&
			!strings.Contains(strings.ToLower(rawImg), "default_no_thumbnail") {
			coverURL = resolveAbsURL("https://czbooks.net/", rawImg)
		}

		sourceDate := strings.TrimSpace(item.Find(".novel-item-date").First().Text())
		var likes, views int64
		stats := item.Find(".novel-item-status li, .novel-item-statistic li")
		if stats.Length() >= 1 {
			likes = parseChineseCount(stats.Eq(0).Text())
		}
		if stats.Length() >= 2 {
			views = parseChineseCount(stats.Eq(1).Text())
		}
		out = append(out, catalogEntry{
			SourceID:       "czbooks_" + parsed.ExternalID,
			Provider:       "czbooks",
			Number:         0,
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   sourceStatus,
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    latestCh, // Ephemeral Gate 2 safety scan (stripped before DB save!)
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
			SourceLikes:    likes,
			SourceViews:    views,
		})
	})
	return out
}

func scanCzbooks(ctx context.Context, db *sql.DB) (object, error) {
	var all []catalogEntry
	pages := 0
	for _, sh := range czbooksShards[:6] {
		doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://czbooks.net/c/%s", sh.Path))
		if err != nil {
			continue
		}
		pages++
		all = append(all, parseCzbooksCatalogDoc(doc, sh.Section)...)
	}
	added, updated, err := upsertCatalogEntries(ctx, db, all)
	if err != nil {
		return nil, err
	}
	return object{
		"pages": pages, "added": added, "updated": updated,
		"message": fmt.Sprintf("CZBooks: đã quét %d chuyên mục (%d truyện) → +%d mới, %d cập nhật.", pages, len(all), added, updated),
	}, nil
}

// ===================== 8. NEW HIGH-VOLUME SOURCES (TTShu8, Quanben5, QB5, 3YWX, 17K) =====================

// ttshu8Shards covers all 10 real categories on www.ttshu8.net (/sort/1..10, max 20 pages x 50 books/cat).
// /sort/4 (历史军事) is archived under junshi and auto-blacklisted in rights_blacklist.
// Ranking shards (/allvisit, /allvote, /goodnum, /lastupdate, /postdate) and /all/ are excluded because they
// lack genre labels and mix 18+ works; full 357k coverage comes cleanly from Pha 2 sitemap reconcileTT (/info/{id}.html).
// ttshu8BaseShards covers the 10 primary category feeds (/sort/1..10, max 20 pages x 50 books/cat, with chapter_count).
var ttshu8BaseShards = []catalogShard{
	{"sort/1", "xuanhuan", "Huyền huyễn Ma pháp (sort/1)"},
	{"sort/2", "wuxia", "Võ hiệp Tu chân (sort/2)"},
	{"sort/3", "dushi", "Đô thị Ngôn tình (sort/3)"},
	{"sort/4", "junshi", "Lịch sử Quân sự (sort/4 · lưu kho chặn)"},
	{"sort/5", "kehuan", "Trinh thám Suy lý (sort/5)"},
	{"sort/6", "wangyou", "Võng du Động mạn (sort/6)"},
	{"sort/7", "kehuan", "Khoa huyễn (sort/7)"},
	{"sort/8", "kehuan", "Kinh dị Linh dị (sort/8)"},
	{"sort/9", "wenxue", "Tản văn Thơ ca (sort/9)"},
	{"sort/10", "qita", "Khác (sort/10)"},
}

// buildTtshu8Shards constructs the 189 high-density multi-book shards for Phase 1 (~70k-85k top/completed/active books at 30-50 books/req!):
//   1) 10 /sort/1..10 shards (50 books/page x 20 pages, includes latest_chapter -> chapter_count)
//   2) 9 /quanben/{Cat} shards (50 books/page x up to 55 pages, uncapped completed lists with latest_chapter -> chapter_count)
//   3) 170 /type/{sort}_{cat}_0_{status}_0 shards (17 proven non-duplicate sort x status axes x 10 categories, 30 books/page x 20 pages, includes word_count)
// All discovered IDs are recorded in crawl_seen so Phase 2 (reconcileTT sitemap) automatically skips them!
func buildTtshu8Shards() []catalogShard {
	out := make([]catalogShard, 0, 189)
	out = append(out, ttshu8BaseShards...)

	quanbenCats := []catalogShard{
		{"quanben/XuanHuan", "xuanhuan", "Hoàn thành Huyền huyễn (quanben)"},
		{"quanben/WuXia", "wuxia", "Hoàn thành Võ hiệp (quanben)"},
		{"quanben/DuShi", "dushi", "Hoàn thành Đô thị (quanben)"},
		{"quanben/LiShi", "junshi", "Hoàn thành Lịch sử Quân sự (quanben · lưu kho chặn)"},
		{"quanben/XuanYi", "kehuan", "Hoàn thành Trinh thám (quanben)"},
		{"quanben/YouXi", "wangyou", "Hoàn thành Võng du (quanben)"},
		{"quanben/KeHuan", "kehuan", "Hoàn thành Khoa huyễn (quanben)"},
		{"quanben/QiHuan", "kehuan", "Hoàn thành Linh dị (quanben)"},
		{"quanben/QiTa", "qita", "Hoàn thành Khác (quanben)"},
	}
	out = append(out, quanbenCats...)

	catDefs := []struct {
		id      string
		section string
		label   string
	}{
		{"1", "xuanhuan", "Huyền huyễn"},
		{"2", "wuxia", "Võ hiệp"},
		{"3", "dushi", "Đô thị"},
		{"4", "junshi", "Lịch sử Quân sự (lưu kho chặn)"},
		{"5", "kehuan", "Trinh thám"},
		{"6", "wangyou", "Võng du"},
		{"7", "kehuan", "Khoa huyễn"},
		{"8", "kehuan", "Linh dị"},
		{"9", "wenxue", "Văn học"},
		{"10", "qita", "Khác"},
	}
	// Proven non-duplicate axes on /type/ (excludes monthvote/weekvote/dayvote and st=2 goodnum which yield +0 new books)
	ongoingSorts := []string{"0", "allvisit", "monthvisit", "weekvisit", "dayvisit", "allvote", "goodnum", "size", "postdate"}
	completedSorts := []string{"0", "allvisit", "monthvisit", "weekvisit", "dayvisit", "allvote", "size", "postdate"}

	for _, c := range catDefs {
		for _, so := range ongoingSorts {
			out = append(out, catalogShard{
				Path:    fmt.Sprintf("type/%s_%s_0_1_0", so, c.id),
				Section: c.section,
				Label:   fmt.Sprintf("%s Đang ra (%s)", c.label, so),
			})
		}
		for _, so := range completedSorts {
			out = append(out, catalogShard{
				Path:    fmt.Sprintf("type/%s_%s_0_2_0", so, c.id),
				Section: c.section,
				Label:   fmt.Sprintf("%s Hoàn thành (%s)", c.label, so),
			})
		}
	}
	return out
}

var ttshu8Shards = buildTtshu8Shards()

func parseTtshu8CatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	// 1. Primary layout on /sort/{cat}/{page}/: <div id="alistbox"> (50 books/page)
	doc.Find("#alistbox, .alistbox").Each(func(_ int, box *goquery.Selection) {
		a := box.Find(".title h2 a").First()
		if a.Length() == 0 {
			a = box.Find("h2 a").First()
		}
		if a.Length() == 0 {
			a = box.Find("a[href*='/book/'], a[href*='/info/']").FilterFunction(func(_ int, s *goquery.Selection) bool {
				return strings.TrimSpace(s.Text()) != ""
			}).First()
		}
		if a.Length() == 0 {
			return
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.ttshu8.net/", href))
		if !ok || parsed.Provider != "ttshu8" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := stripAuthorLabel(strings.TrimSpace(box.Find(".title span").First().Text()))
		latestCh := strings.TrimSpace(box.Find(".sys a").First().Text())
		cover := resolveAbsURL("https://www.ttshu8.net/", box.Find(".pic img").First().AttrOr("src", ""))
		intro := strings.TrimSpace(box.Find(".intro").First().Text())
		safetyDesc := strings.TrimSpace(intro + "\n" + latestCh)
		out = append(out, catalogEntry{
			SourceID:       "ttshu8_" + parsed.ExternalID,
			Provider:       "ttshu8",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   "连载",
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
			Description:    safetyDesc,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	if len(out) > 0 {
		return out
	}

	// 2. High-density multi-book layout on /type/{sort}_{cat}_0_{st}_0_{p}.html (30/page) & /quanben/{Cat}/{p}.html (50/page): <ul class="list"><li>
	pageTitle := doc.Find("title").First().Text()
	defaultStatus := "Đang ra"
	defaultSourceStatus := "连载"
	if strings.Contains(pageTitle, "全本") || strings.Contains(pageTitle, "完结") ||
		doc.Find(".pagelist a[href*='_0_2_0_'], .page a[href*='_0_2_0_']").Length() > 0 {
		defaultStatus = "Hoàn thành"
		defaultSourceStatus = "完结"
	}
	doc.Find("ul.list li").Each(func(_ int, li *goquery.Selection) {
		if li.Find("p.bookname").Length() == 0 {
			return
		}
		a := li.Find("p.bookname a[href*='/book/'], p.bookname a[href*='/info/'], a[href*='/info/'], a[href*='/book/']").First()
		if a.Length() == 0 {
			return
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.ttshu8.net/", href))
		if !ok || parsed.Provider != "ttshu8" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(li.Find("p.bookname").First().Text())
		if rawTitle == "" {
			rawTitle = strings.TrimSpace(li.Find("img").First().AttrOr("alt", ""))
		}
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		author := stripAuthorLabel(strings.TrimSpace(li.Find("a[href*='/author/']").First().Text()))
		var sourceDate string
		if author == "" {
			pAuth := li.Find("p.author").First()
			if pAuth.Length() > 0 {
				if dTxt := strings.TrimSpace(pAuth.Find("span.data").First().Text()); dTxt != "" {
					if m := reTTDate.FindString(dTxt); m != "" {
						sourceDate = m
					}
				}
				cl := pAuth.Clone()
				cl.Find("span").Remove()
				author = stripAuthorLabel(strings.TrimSpace(cl.Text()))
			}
		}

		cover := ""
		if rawImg := strings.TrimSpace(li.Find("img").First().AttrOr("src", "")); rawImg != "" &&
			!strings.Contains(strings.ToLower(rawImg), "nocover") {
			cover = resolveAbsURL("https://www.ttshu8.net/", rawImg)
		}

		var wordCount int64
		if wTxt := strings.TrimSpace(li.Find("p.data i").First().Text()); wTxt != "" {
			// Verified live on 440389: /type/ 字数 reports byte length (~2x chars, matching /info/ 全文字数) -> divide by 2
			wordCount = parseChineseCount(wTxt) / 2
		}

		var latestCh string
		li.Find("a[href*='/book/']").Each(func(_ int, ca *goquery.Selection) {
			if latestCh != "" {
				return
			}
			chHref := strings.TrimSpace(ca.AttrOr("href", ""))
			if strings.HasSuffix(chHref, ".html") {
				latestCh = strings.TrimSpace(ca.Text())
			}
		})

		st := defaultStatus
		srcSt := defaultSourceStatus
		if strings.Contains(li.Find("p.data span").Text(), "完") {
			st = "Hoàn thành"
			srcSt = "完结"
		}

		intro := strings.TrimSpace(li.Find("p.intro").First().Text())
		safetyDesc := strings.TrimSpace(intro + "\n" + latestCh)
		out = append(out, catalogEntry{
			SourceID:       "ttshu8_" + parsed.ExternalID,
			Provider:       "ttshu8",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         st,
			SourceStatus:   srcSt,
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    safetyDesc,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
			WordCount:      wordCount,
		})
	})
	if len(out) > 0 {
		return out
	}
	// Fallback layout for table/list pages
	doc.Find("li, tr").Each(func(_ int, row *goquery.Selection) {
		a := row.Find(".s2 a, td a").First()
		if a.Length() == 0 {
			a = row.Find("a").First()
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		if href == "" || strings.Contains(href, "/sort/") || strings.Contains(href, "/lastupdate") || strings.Contains(href, "/postdate") || strings.Contains(href, "/goodnum") {
			return
		}
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.ttshu8.net/", href))
		if !ok || parsed.Provider != "ttshu8" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := stripAuthorLabel(strings.TrimSpace(row.Find(".s4, .s5, td:nth-child(3)").First().Text()))
		latestCh := strings.TrimSpace(row.Find(".s3 a, td:nth-child(2) a").First().Text())
		out = append(out, catalogEntry{
			SourceID:       "ttshu8_" + parsed.ExternalID,
			Provider:       "ttshu8",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   "连载",
			SourceURL:      parsed.CanonicalURL,
			Description:    latestCh,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

// quanben5Shards covers all 16 real categories on www.quanben5.com (1..15 + 18, 18 books/page, ~245,574 completed books).
// 13 (军事 · ~2,844) and 14 (历史 · ~12,708) are archived under junshi and auto-blacklisted in rights_blacklist.
var quanben5Shards = []catalogShard{
	{"1", "xuanhuan", "Huyền huyễn (玄幻)"},
	{"2", "dushi", "Đô thị (都市)"},
	{"3", "wuxia", "Tiên hiệp (仙侠)"},
	{"4", "wuxia", "Võ hiệp (武侠)"},
	{"5", "yanqing", "Ngôn tình (言情)"},
	{"6", "qita", "Xuyên không (穿越)"},
	{"7", "wangyou", "Võng du (网游)"},
	{"8", "xuanhuan", "Kỳ huyễn (奇幻)"},
	{"9", "kehuan", "Khoa huyễn (科幻)"},
	{"10", "kehuan", "Huyền nghi (悬疑)"},
	{"11", "yanqing", "Thanh xuân (青春)"},
	{"12", "yanqing", "Vườn trường (校园)"},
	{"13", "junshi", "Quân sự (军事 · lưu kho chặn)"},
	{"14", "junshi", "Lịch sử (历史 · lưu kho chặn)"},
	{"15", "tongren", "Đồng nhân (同人)"},
	{"18", "qita", "Khác (其它)"},
}

func parseQuanben5CatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	cards := doc.Find(".pic_txt_list")
	if cards.Length() == 0 {
		cards = doc.Find(".list2")
	}
	cards.Each(func(_ int, card *goquery.Selection) {
		a := card.Find("h3 a[href*='/n/'], a[href*='/n/']").First()
		if a.Length() == 0 {
			return
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.quanben5.com/", href))
		if !ok || parsed.Provider != "quanben5" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := strings.TrimSpace(card.Find("span.author, p.info span, span[itemprop='author']").First().Text())
		cover := resolveAbsURL("https://www.quanben5.com/", card.Find("img").First().AttrOr("src", ""))
		desc := strings.TrimSpace(card.Find("p.description").First().Text())
		desc = strings.TrimPrefix(desc, "简")
		out = append(out, catalogEntry{
			SourceID:       "quanben5_" + parsed.ExternalID,
			Provider:       "quanben5",
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: stripAuthorLabel(author),
			Status:         "Hoàn thành",
			SourceStatus:   "完本",
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
			Description:    strings.TrimSpace(desc),
		})
	})
	return out
}

func parseQb5CatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find("a[href*='/xs-']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.qb5.io/", href))
		if !ok || parsed.Provider != "qb5" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		parent := a.Closest("li, .item, .bookbox, tr")
		author := strings.TrimSpace(parent.Find(".author, .s4, span").First().Text())
		out = append(out, catalogEntry{
			SourceID:       "qb5_" + parsed.ExternalID,
			Provider:       "qb5",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: stripAuthorLabel(author),
			Status:         "Hoàn thành",
			SourceStatus:   "完本",
			SourceURL:      parsed.CanonicalURL,
		})
	})
	return out
}

// ywxShards covers all 8 real categories (/list1..8, including list4 junshi archived+blacklisted)
// plus 8 per-category completed tabs (/full/1..8 -> /full/{cat}_{page}.html).
// Excludes broken /full/{page}.html (404) and mixed /top/ ranking.
var ywxShards = []catalogShard{
	{"list1", "xuanhuan", "Huyền huyễn (list1)"},
	{"list2", "wuxia", "Võ hiệp Tu chân (list2)"},
	{"list3", "dushi", "Đô thị (list3)"},
	{"list4", "junshi", "Lịch sử (list4 · lưu kho chặn)"},
	{"list5", "wangyou", "Võng du (list5)"},
	{"list6", "kehuan", "Khoa huyễn (list6)"},
	{"list7", "yanqing", "Ngôn tình (list7)"},
	{"list8", "qita", "Khác (list8)"},
	{"full/1", "xuanhuan", "Huyền huyễn Hoàn thành (full/1)"},
	{"full/2", "wuxia", "Võ hiệp Hoàn thành (full/2)"},
	{"full/3", "dushi", "Đô thị Hoàn thành (full/3)"},
	{"full/4", "junshi", "Lịch sử Hoàn thành (full/4 · lưu kho chặn)"},
	{"full/5", "wangyou", "Võng du Hoàn thành (full/5)"},
	{"full/6", "kehuan", "Khoa huyễn Hoàn thành (full/6)"},
	{"full/7", "yanqing", "Ngôn tình Hoàn thành (full/7)"},
	{"full/8", "qita", "Khác Hoàn thành (full/8)"},
}

func parse3ywxCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	isFullPage := doc.Find("a[href*='/full/']").Length() > 0 &&
		(strings.Contains(doc.Find("title").First().Text(), "完本") ||
			doc.Find(".pages a[href*='/full/'], #pagelink a[href*='/full/']").Length() > 0)
	return parse3ywxCatalogDocWithStatus(doc, section, isFullPage)
}

func parse3ywxCatalogDocWithStatus(doc *goquery.Document, section string, forceCompleted bool) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find("dl").Each(func(_ int, dl *goquery.Selection) {
		a := dl.Find("h3 a").First()
		if a.Length() == 0 {
			return
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.3ywx.com/", href))
		if !ok || parsed.Provider != "3ywx" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := stripAuthorLabel(strings.TrimSpace(dl.Find("a[href*='search.php'], .book_other span").First().Text()))
		latestCh := strings.TrimSpace(dl.Find("a[href$='.html']").First().Text())

		// External cover_url string metadata (skip nocover.jpg placeholder)
		coverURL := ""
		if rawImg := strings.TrimSpace(dl.Find("dt img").First().AttrOr("src", "")); rawImg != "" &&
			!strings.Contains(strings.ToLower(rawImg), "nocover") {
			coverURL = resolveAbsURL("https://www.3ywx.com/", rawImg)
		}

		status := "Đang ra"
		sourceStatus := "连载"
		if forceCompleted {
			status = "Hoàn thành"
			sourceStatus = "完结"
		}
		var sourceDate string
		dl.Find("dd.book_other").Each(func(_ int, dd *goquery.Selection) {
			txt := strings.TrimSpace(dd.Text())
			if strings.Contains(txt, "状态：") {
				if _, after, ok := strings.Cut(txt, "状态："); ok {
					st := strings.TrimSpace(after)
					if st != "" {
						sourceStatus = st
						if strings.Contains(st, "完") {
							status = "Hoàn thành"
						}
					}
				}
			}
			if sourceDate == "" && strings.Contains(txt, "更新时间：") {
				if _, after, ok := strings.Cut(txt, "更新时间："); ok {
					sourceDate = strings.TrimSpace(after)
				}
			}
		})

		out = append(out, catalogEntry{
			SourceID:       "3ywx_" + parsed.ExternalID,
			Provider:       "3ywx",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   sourceStatus,
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    latestCh, // Ephemeral Gate 2 safety scan (stripped before DB save!)
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

// s17kFreeShards covers all 12 real categories (8 Male + 4 Female) on www.17k.com with free=1 (只看免费 ONLY).
// Format of sh.Path: "{ch}_{cat}_0_0_{status}" -> URL "/all/book/{path}_0_1_0_{page}.html" (9-segment style=0 table, 30 books/page).
// 5 under-cap categories use status=0 (all free); 7 capped categories (>334 pages) split status=1 (ongoing) + status=3 (completed).
// 2_22 (历史军事) is archived under junshi and auto-blacklisted in rights_blacklist (HTTP 451).
var s17kFreeShards = []catalogShard{
	// 5 under-cap categories (100% free coverage in 1 shard each)
	{"2_22_0_0_0", "junshi", "Lịch sử Quân sự Miễn phí (lưu kho chặn)"},
	{"2_23_0_0_0", "wangyou", "Võng du Thi đấu Miễn phí"},
	{"2_14_0_0_0", "kehuan", "Khoa huyễn Mạt thế Miễn phí"},
	{"2_29_0_0_0", "kehuan", "Huyền nghi Trinh thám Miễn phí"},
	{"2_30_0_0_0", "tongren", "Khinh tiểu thuyết Miễn phí"},
	// 7 capped categories (>334 pages) split into status=1 (Đang ra) + status=3 (Hoàn thành)
	{"2_21_0_0_1", "xuanhuan", "Huyền huyễn Đang ra Miễn phí"},
	{"2_21_0_0_3", "xuanhuan", "Huyền huyễn Hoàn thành Miễn phí"},
	{"2_24_0_0_1", "wuxia", "Tiên hiệp Võ hiệp Đang ra Miễn phí"},
	{"2_24_0_0_3", "wuxia", "Tiên hiệp Võ hiệp Hoàn thành Miễn phí"},
	{"2_3_0_0_1", "dushi", "Đô thị Đang ra Miễn phí"},
	{"2_3_0_0_3", "dushi", "Đô thị Hoàn thành Miễn phí"},
	{"3_17_0_0_1", "yanqing", "Hiện ngôn Đang ra Miễn phí"},
	{"3_17_0_0_3", "yanqing", "Hiện ngôn Hoàn thành Miễn phí"},
	{"3_5_0_0_1", "yanqing", "Cổ ngôn Đang ra Miễn phí"},
	{"3_5_0_0_3", "yanqing", "Cổ ngôn Hoàn thành Miễn phí"},
	{"3_18_0_0_1", "yanqing", "Huyễn ngôn Đang ra Miễn phí"},
	{"3_18_0_0_3", "yanqing", "Huyễn ngôn Hoàn thành Miễn phí"},
	{"3_20_0_0_1", "yanqing", "Thanh xuân Đang ra Miễn phí"},
	{"3_20_0_0_3", "yanqing", "Thanh xuân Hoàn thành Miễn phí"},
}

func parse17kCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}

	// Primary fast table layout (style=0: 30 books/page with hidden #mydiv cover + td.td4 latest chapter + td.td5 word count + td.td7 date + td.td8 status)
	doc.Find("tr").Each(func(_ int, tr *goquery.Selection) {
		a := tr.Find("td.td3 a[href*='/book/']").First()
		if a.Length() == 0 {
			return
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.17k.com/", href))
		if !ok || parsed.Provider != "17k" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		subGenre := strings.TrimSpace(tr.Find("td.td2 a").First().Text())
		latestCh := strings.TrimSpace(tr.Find("td.td4 a").First().Text())
		wc := parseChineseCount(strings.TrimSpace(tr.Find("td.td5").First().Text()))
		author := strings.TrimSpace(tr.Find("td.td6 a, td.td6").First().Text())
		dateRaw := strings.TrimSpace(tr.Find("td.td7").First().Text())
		sourceDate := dateRaw
		if len(sourceDate) > 10 {
			sourceDate = sourceDate[:10]
		}
		statusZh := strings.TrimSpace(tr.Find("td.td8").First().Text())
		status := "Đang ra"
		if strings.Contains(statusZh, "完") {
			status = "Hoàn thành"
		}

		// Extract cover_url & tags from hidden hover card (#mydivN) referenced by a[rel]
		var coverURL, tagsText string
		if rel := strings.TrimSpace(a.AttrOr("rel", "")); strings.HasPrefix(rel, "#") {
			popup := doc.Find(rel).First()
			if popup.Length() > 0 {
				if rawImg := strings.TrimSpace(popup.Find("img").First().AttrOr("src", "")); rawImg != "" &&
					!strings.Contains(strings.ToLower(rawImg), "default_cover") {
					coverURL = resolveAbsURL("https://www.17k.com/", rawImg)
					coverURL = strings.Replace(coverURL, "http://cdn.static.17k.com/", "https://cdn.static.17k.com/", 1)
				}
				tagsText = strings.TrimSpace(popup.Find("li.bq10").First().Text())
			}
		}

		safetyDesc := strings.TrimSpace(latestCh + "\n" + tagsText)
		out = append(out, catalogEntry{
			SourceID:       "17k_" + parsed.ExternalID,
			Provider:       "17k",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   strings.TrimSpace("免费 " + subGenre),
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    safetyDesc, // Ephemeral Gate 2 safety scan (stripped before DB save!)
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
			WordCount:      wc,
		})
	})
	if len(out) > 0 {
		return out
	}

	// Fallback card layout (style=1: .alltextmiddle)
	doc.Find(".alltextmiddle dt a[href*='/book/'], a.jt[href*='/book/'], tr a[href*='/book/']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.17k.com/", href))
		if !ok || parsed.Provider != "17k" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		card := a.Closest(".alltextmiddle, tr, li")
		author := strings.TrimSpace(card.Find(".bq .ls a, td.td6 a, td:nth-child(6), .author").First().Text())
		wordsText := strings.TrimSpace(card.Find(".bq code, td.td5, td:nth-child(5)").First().Text())
		genre := strings.TrimSpace(card.Find(".bq a[href^='/all/book/']").First().Text())
		latestCh := strings.TrimSpace(card.Find("a[href*='/chapter/']").First().Text())
		wc := parseChineseCount(wordsText)
		out = append(out, catalogEntry{
			SourceID:       "17k_" + parsed.ExternalID,
			Provider:       "17k",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   strings.TrimSpace("免费 " + genre),
			SourceURL:      parsed.CanonicalURL,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
			WordCount:      wc,
		})
	})
	return out
}

// biquge365Shards covers all 8 real categories (/sort/1..8, 10,472 pages x 24 real books/page = ~251,300 books)
// plus 8 per-category completed lists (/full/1..8, 1 page x ~100 completed books each) to upgrade status cleanly.
// sort/7 (历史军事) and full/7 are archived under junshi and auto-blacklisted in rights_blacklist (HTTP 451).
var biquge365Shards = []catalogShard{
	{"sort/1", "xuanhuan", "Huyền huyễn Ma pháp (sort/1 · 1788 trang)"},
	{"sort/2", "wuxia", "Tiên hiệp Tu chân (sort/2 · 603 trang)"},
	{"sort/3", "dushi", "Đô thị Ngôn tình (sort/3 · 4280 trang)"},
	{"sort/4", "wangyou", "Võng du Động mạn (sort/4 · 398 trang)"},
	{"sort/5", "kehuan", "Khoa huyễn (sort/5 · 815 trang)"},
	{"sort/6", "kehuan", "Kinh dị Linh dị (sort/6 · 632 trang)"},
	{"sort/7", "junshi", "Lịch sử Quân sự (sort/7 · lưu kho chặn)"},
	{"sort/8", "qita", "Khác (sort/8 · 1517 trang)"},
	// 8 per-category completed lists (1 page each, ~100 books/cat) -> accurately upgrades status to Hoàn thành
	{"full/1", "xuanhuan", "Huyền huyễn Hoàn thành (full/1)"},
	{"full/2", "wuxia", "Tiên hiệp Hoàn thành (full/2)"},
	{"full/3", "dushi", "Đô thị Hoàn thành (full/3)"},
	{"full/4", "wangyou", "Võng du Hoàn thành (full/4)"},
	{"full/5", "kehuan", "Khoa huyễn Hoàn thành (full/5)"},
	{"full/6", "kehuan", "Linh dị Hoàn thành (full/6)"},
	{"full/7", "junshi", "Lịch sử Quân sự Hoàn thành (full/7 · lưu kho chặn)"},
	{"full/8", "qita", "Khác Hoàn thành (full/8)"},
}

func parseBiquge365CatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}

	// Optionally index featured cover URLs on the same page (ul.wanben) to enrich matching ul.gengxin entries
	// WITHOUT adding sidebar items into the paginated result set.
	coverByID := map[string]string{}
	doc.Find("ul.wanben li").Each(func(_ int, li *goquery.Selection) {
		href := strings.TrimSpace(li.Find("a[href*='/book/'], a[href*='/newbook/']").First().AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.biquge365.net/", href))
		if !ok || parsed.Provider != "biquge365" {
			return
		}
		if rawImg := strings.TrimSpace(li.Find("img").First().AttrOr("src", "")); rawImg != "" &&
			!strings.Contains(strings.ToLower(rawImg), "zanwu") {
			coverByID[parsed.ExternalID] = resolveAbsURL("https://www.biquge365.net/", rawImg)
		}
	})

	status := "Đang ra"
	sourceStatus := "连载"
	if strings.Contains(doc.Find("title").First().Text(), "全本") {
		status = "Hoàn thành"
		sourceStatus = "完结"
	}

	// Parse ONLY main paginated list ul.gengxin li (strictly excludes repeated 31-book sidebars ul.wanben & ul.bangdan)
	doc.Find("ul.gengxin li").Each(func(_ int, li *goquery.Selection) {
		a := li.Find("span.name a").First()
		if a.Length() == 0 {
			return
		}
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.biquge365.net/", href))
		if !ok || parsed.Provider != "biquge365" || seen[parsed.ExternalID] {
			return
		}
		// Extract UNTRUNCATED full title from attr title="《...》文章列表" (visible <a> text is truncated at 12 chars!)
		rawTitle := ""
		if titleAttr := strings.TrimSpace(a.AttrOr("title", "")); titleAttr != "" {
			if idx := strings.Index(titleAttr, "》"); idx > 0 {
				t := strings.TrimSpace(titleAttr[:idx])
				t = strings.TrimPrefix(t, "《")
				rawTitle = strings.TrimSpace(t)
			}
		}
		if rawTitle == "" {
			rawTitle = strings.Trim(strings.TrimSpace(a.Text()), "《》 ")
		}
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		author := stripAuthorLabel(strings.TrimSpace(li.Find("span.zuo").First().Text()))
		latestCh := strings.TrimSpace(li.Find("span.jie a").First().Text())
		sourceDate := strings.TrimSpace(li.Find("span.time").First().Text())
		coverURL := coverByID[parsed.ExternalID]

		out = append(out, catalogEntry{
			SourceID:       "biquge365_" + parsed.ExternalID,
			Provider:       "biquge365",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   sourceStatus,
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    latestCh, // Ephemeral Gate 2 safety scan (stripped before DB save!)
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

// zonghengFreeShards covers 100% FREE official books (v0 = 免费小说) on book.zongheng.com:
// b0 (Male Free: 217 pages x 50 = ~10,850 books) + b1 (Female Huayu Free: 84 pages x 50 = ~4,200 books).
// Sorted by u0 (latest update time) so both Full Crawl and Smart Delta Sync share the same exact shards.
var zonghengFreeShards = []catalogShard{
	{"b0", "xuanhuan", "Nam tần Miễn phí v0 (217 trang)"},
	{"b1", "yanqing", "Hoa Ngữ Nữ tần Miễn phí v0 (84 trang)"},
}

var reZonghengDate = regexp.MustCompile(`\d{2}-\d{2}`)

func parseZonghengCatalogDoc(doc *goquery.Document, defaultSection string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find(".bookbox").Each(func(_ int, box *goquery.Selection) {
		a := box.Find(".bookname a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://book.zongheng.com/", href))
		if !ok || parsed.Provider != "zongheng" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		metaLinks := box.Find(".bookilnk a")
		author := stripAuthorLabel(strings.TrimSpace(metaLinks.Eq(0).Text()))
		genreZh := strings.TrimSpace(metaLinks.Eq(1).Text())

		// Map per-card genre tag so 官场/耽美 are hard-blocked and 历史/军事 are archived+auto-blacklisted as junshi!
		sec := defaultSection
		if genreZh != "" {
			if mapped := mapQimaoCategory(genreZh); mapped != "" {
				sec = mapped
			} else if isSectionBlocked(genreZh, genreZh) {
				sec = "danmei"
			}
		}

		spans := box.Find(".bookilnk span")
		statusZh := strings.TrimSpace(spans.Eq(0).Text())
		status := "Đang ra"
		sourceStatus := statusZh
		if strings.Contains(statusZh, "完") {
			status = "Hoàn thành"
		}
		sourceDate := ""
		if dateText := strings.TrimSpace(spans.Eq(1).Text()); dateText != "" {
			if m := reZonghengDate.FindString(dateText); m != "" {
				sourceDate = m
			}
		}

		coverURL := strings.TrimSpace(box.Find(".bookimg img").First().AttrOr("src", ""))
		if strings.HasPrefix(coverURL, "//") {
			coverURL = "https:" + coverURL
		} else if coverURL != "" {
			coverURL = resolveAbsURL("https://book.zongheng.com/", coverURL)
		}

		intro := strings.TrimSpace(box.Find(".bookintro").First().Text())
		latestCh := strings.TrimSpace(box.Find(".bookupdate a").First().Text())
		latestCh = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(latestCh, "最新章节："), "最新章节:"))

		out = append(out, catalogEntry{
			SourceID:       "zongheng_" + parsed.ExternalID,
			Provider:       "zongheng",
			Number:         parseNum(parsed.ExternalID),
			Section:        sec,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   sourceStatus,
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    strings.TrimSpace(intro + "\n" + latestCh), // Ephemeral Gate 2 scan (stripped before DB save!)
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

// hjwzwShards covers all 12 real categories (~15,636 classic Traditional->Simplified novels, ~99% completed)
// plus /List/全本 to accurately upgrade completed status. 歷史 & 軍事 are archived under junshi + auto-blacklisted.
var hjwzwShards = []catalogShard{
	{"玄幻", "xuanhuan", "Huyền huyễn (210 trang)"},
	{"奇幻", "xuanhuan", "Kỳ huyễn (60 trang)"},
	{"武俠", "wuxia", "Võ hiệp (46 trang)"},
	{"仙俠", "wuxia", "Tiên hiệp (136 trang)"},
	{"都市", "dushi", "Đô thị (283 trang)"},
	{"言情", "yanqing", "Ngôn tình (137 trang)"},
	{"歷史", "junshi", "Lịch sử (117 trang · lưu kho chặn)"},
	{"軍事", "junshi", "Quân sự (27 trang · lưu kho chặn)"},
	{"游戲", "wangyou", "Võng du (107 trang)"},
	{"競技", "wangyou", "Cạnh kỹ (22 trang)"},
	{"科幻", "kehuan", "Khoa huyễn (148 trang)"},
	{"靈異", "kehuan", "Linh dị (10 trang)"},
	{"全本", "xuanhuan", "Toàn bản Hoàn thành (đánh dấu Hoàn thành)"},
}

func parseHjwzwCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	pageTitle := doc.Find("title").First().Text()
	isCompletedTab := strings.Contains(pageTitle, "全本")
	status := "Đang ra"
	sourceStatus := "连载"
	if isCompletedTab {
		status = "Hoàn thành"
		sourceStatus = "全本"
	}

	// Parse ONLY .list-book-name a inside .list-book (strictly excludes .list-book-same related links!)
	doc.Find(".list-book").Each(func(_ int, card *goquery.Selection) {
		a := card.Find(".list-book-name a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://tw.hjwzw.com/", href))
		if !ok || parsed.Provider != "hjwzw" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := TradToSimp(strings.TrimSpace(a.Text()))
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		coverURL := strings.TrimSpace(card.Find(".list-book-cover img").First().AttrOr("src", ""))
		if coverURL != "" {
			coverURL = resolveAbsURL("https://tw.hjwzw.com/", coverURL)
		}
		intro := TradToSimp(strings.TrimSpace(card.Find(".list-book-intro").First().Text()))

		out = append(out, catalogEntry{
			SourceID:      "hjwzw_" + parsed.ExternalID,
			Provider:      "hjwzw",
			Number:        parseNum(parsed.ExternalID),
			Section:       section,
			OriginalTitle: rawTitle,
			Status:        status,
			SourceStatus:  sourceStatus,
			CoverURL:      coverURL,
			CoverClean:    coverURL != "",
			SourceURL:     parsed.CanonicalURL,
			Description:   intro, // Ephemeral Gate 2 safety scan (stripped before DB save!)
		})
	})
	return out
}

// shucangCatDefs lists all 16 real categories on www.shucang.cc (cat 4 历史军事 -> junshi archived + auto-blacklisted).
var shucangCatDefs = []struct {
	ID      string
	Section string
	Label   string
}{
	{"1", "xuanhuan", "Huyền huyễn Kỳ huyễn"},
	{"2", "wuxia", "Võ hiệp Tiên hiệp"},
	{"3", "dushi", "Đô thị Sinh hoạt"},
	{"4", "junshi", "Lịch sử Quân sự (lưu kho chặn)"},
	{"5", "wangyou", "Võng du Cạnh kỹ"},
	{"6", "kehuan", "Khoa huyễn Vị lai"},
	{"7", "kehuan", "Khủng bố Huyền nghi"},
	{"8", "qita", "Khác (Nam)"},
	{"9", "yanqing", "Cổ đại Ngôn tình"},
	{"10", "yanqing", "Hiện đại Ngôn tình"},
	{"11", "yanqing", "Huyễn tưởng Kỳ duyên"},
	{"12", "wangyou", "Du hí Tình duyên"},
	{"13", "yanqing", "Lãng mạn Thanh xuân"},
	{"14", "yanqing", "Ngôn tình Mỹ văn"},
	{"15", "kehuan", "Khoa huyễn Linh dị"},
	{"16", "qita", "Khác (Nữ)"},
}

// buildShucangLibraryShards produces 320 single-page filter slices (10 sorts x 16 cats x 2 statuses)
// since www.shucang.cc ignores page > 1 on /library/ and exposes ~4,500–5,500 unique hot/newest books across slices.
func buildShucangLibraryShards() []catalogShard {
	sorts := []string{"0", "allvisit", "monthvisit", "weekvisit", "allvote", "monthvote", "weekvote", "goodnum", "size", "postdate"}
	statuses := []struct{ code, label string }{{"1", "Đang ra"}, {"2", "Hoàn thành"}}
	out := make([]catalogShard, 0, len(sorts)*len(shucangCatDefs)*len(statuses))
	for _, cat := range shucangCatDefs {
		for _, st := range statuses {
			for _, sortKey := range sorts {
				out = append(out, catalogShard{
					Path:    fmt.Sprintf("%s_%s_%s_1", sortKey, cat.ID, st.code),
					Section: cat.Section,
					Label:   fmt.Sprintf("%s · %s (%s)", cat.Label, st.label, sortKey),
				})
			}
		}
	}
	return out
}

func buildShucangDeltaShards() []catalogShard {
	out := make([]catalogShard, 0, len(shucangCatDefs))
	for _, cat := range shucangCatDefs {
		out = append(out, catalogShard{
			Path:    fmt.Sprintf("0_%s_0_1", cat.ID),
			Section: cat.Section,
			Label:   cat.Label + " (Mới cập nhật)",
		})
	}
	return out
}

func parseShucangCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	// Detect completed filter active on the page (class="on" or "active" with 完本)
	status := "Đang ra"
	sourceStatus := "连载"
	doc.Find(".filter a.on, .filter a.active, .screen a.on, a.cur, a.current").Each(func(_ int, a *goquery.Selection) {
		if strings.Contains(a.Text(), "完本") || strings.Contains(a.Text(), "完结") {
			status = "Hoàn thành"
			sourceStatus = "完本"
		}
	})

	doc.Find(".sitebox dl").Each(func(_ int, dl *goquery.Selection) {
		a := dl.Find("h3 a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.shucang.cc/", href))
		if !ok || parsed.Provider != "shucang" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.AttrOr("title", ""))
		if rawTitle == "" {
			rawTitle = strings.TrimSpace(a.Text())
		}
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		sourceDate := strings.TrimSpace(dl.Find("h3 span.uptime").First().Text())
		author := stripAuthorLabel(strings.TrimSpace(dl.Find("dd.book_other span").First().Text()))
		intro := strings.TrimSpace(dl.Find("dd.book_des").First().Text())
		latestCh := strings.TrimSpace(dl.Find("dd.book_other a[href*='_']").First().Text())
		coverURL := strings.TrimSpace(dl.Find("dt img").First().AttrOr("src", ""))
		if coverURL != "" {
			coverURL = resolveAbsURL("https://www.shucang.cc/", coverURL)
		}

		out = append(out, catalogEntry{
			SourceID:       "shucang_" + parsed.ExternalID,
			Provider:       "shucang",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         status,
			SourceStatus:   sourceStatus,
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			SourceDate:     sourceDate,
			Description:    strings.TrimSpace(intro + "\n" + latestCh), // Ephemeral Gate 2 scan (stripped before DB save!)
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

// sto55Shards covers all 9 real Traditional->Simplified categories on sto55.com (2,193 pages x 30 = ~65,790 books;
// class_4 歷史軍事 archived + auto-blacklisted as junshi) plus /full_{page}.html (694 pages ~20,820 completed books)
// to upgrade status to Hoàn thành without overwriting already-assigned genres.
var sto55Shards = []catalogShard{
	{"1", "xuanhuan", "Huyền huyễn Kỳ huyễn (class_1 · 393 trang)"},
	{"2", "wuxia", "Võ hiệp Tiên hiệp (class_2 · 140 trang)"},
	{"3", "dushi", "Hiện đại Đô thị (class_3 · 590 trang)"},
	{"4", "junshi", "Lịch sử Quân sự (class_4 · 116 trang · lưu kho chặn)"},
	{"5", "kehuan", "Khoa huyễn (class_5 · 79 trang)"},
	{"6", "wangyou", "Game Võng du (class_6 · 212 trang)"},
	{"7", "kehuan", "Kinh dị Linh dị (class_7 · 14 trang)"},
	{"8", "yanqing", "Ngôn tình (class_8 · 297 trang)"},
	{"9", "qita", "Khác (class_9 · 352 trang)"},
	{"full", "qita", "Toàn bản Hoàn thành (/full_ · 694 trang)"},
}

func parseSto55CatalogDocWithStatus(doc *goquery.Document, section, defaultStatus string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	if defaultStatus == "" {
		defaultStatus = "Đang ra"
	}
	sourceStatus := "连载"
	if defaultStatus == "Hoàn thành" {
		sourceStatus = "全本"
	}
	doc.Find(".bookbox").Each(func(_ int, box *goquery.Selection) {
		a := box.Find(".bookname a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://sto55.com/", href))
		if !ok || parsed.Provider != "sto55" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := TradToSimp(strings.TrimSpace(a.Text()))
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		var author string
		var wordCount int64
		box.Find(".author").Each(func(_ int, el *goquery.Selection) {
			t := TradToSimp(strings.TrimSpace(el.Text()))
			if t == "" {
				return
			}
			if strings.Contains(t, "字数") {
				wordCount = parseChineseCount(t)
			} else if author == "" {
				author = stripAuthorLabel(t)
			}
		})

		latestCh := TradToSimp(strings.TrimSpace(box.Find(".cat a").First().Text()))
		intro := TradToSimp(strings.TrimSpace(box.Find(".update").First().Text()))
		coverURL := sto55CoverURL(parsed.ExternalID)

		out = append(out, catalogEntry{
			SourceID:       "sto55_" + parsed.ExternalID,
			Provider:       "sto55",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         defaultStatus,
			SourceStatus:   sourceStatus,
			CoverURL:       coverURL,
			CoverClean:     true,
			SourceURL:      parsed.CanonicalURL,
			Description:    strings.TrimSpace(intro + "\n" + latestCh), // Ephemeral Gate 2 safety scan (stripped before DB save!)
			WordCount:      wordCount,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

// ihuabenCoreShards lists the 12 core top-level channels on www.ihuaben.com (used for both Full Crawl /createtime & Delta Sync).
var ihuabenCoreShards = []catalogShard{
	{"xuanhuan", "xuanhuan", "Huyền huyễn"},
	{"dushi", "dushi", "Đô thị"},
	{"xianxia", "wuxia", "Tiên hiệp"},
	{"kehuan", "kehuan", "Khoa huyễn"},
	{"lishi", "junshi", "Lịch sử (lưu kho chặn)"},
	{"junshi", "junshi", "Quân sự (lưu kho chặn)"},
	{"wangyou", "wangyou", "Võng du"},
	{"xuanyi", "kehuan", "Huyền nghi"},
	{"yanqing", "yanqing", "Ngôn tình"},
	{"gudaiyanqing", "yanqing", "Cổ đại Ngôn tình"},
	{"xiaoyuanyanqing", "yanqing", "Vườn trường Ngôn tình"},
	{"tongren", "tongren", "Đồng nhân"},
}

// ihuabenShards combines 35 clean official categories/sub-categories (bypassing the ~166-page per-tag cap to harvest ~115k+ unique free books)
// plus 12 /createtime newest shards. Strictly excludes BL/danmei categories; lishi & junshi are archived + auto-blacklisted as junshi!
var ihuabenShards = []catalogShard{
	// Core categories (Hot/Default)
	{"xuanhuan", "xuanhuan", "Huyền huyễn (Hot)"},
	{"xiuxian", "xuanhuan", "Tu tiên"},
	{"xuanhuannaodong", "xuanhuan", "Huyền huyễn Não động"},
	{"doupocangqiong", "tongren", "Đấu Phá Thương Khung (Đồng nhân)"},
	{"douluodalu", "tongren", "Đấu La Đại Lục (Đồng nhân)"},
	{"wanmeishijie", "tongren", "Hoàn Mỹ Thế Giới (Đồng nhân)"},
	{"zhetian", "tongren", "Già Thiên (Đồng nhân)"},
	{"xianxia", "wuxia", "Tiên hiệp (Hot)"},
	{"wuxia", "wuxia", "Võ hiệp"},
	{"fanrenxiuxianchuan", "tongren", "Phàm Nhân Tu Tiên (Đồng nhân)"},
	{"xianni", "tongren", "Tiên Nghịch (Đồng nhân)"},
	{"dushi", "dushi", "Đô thị (Hot)"},
	{"xitong", "dushi", "Hệ thống"},
	{"chongsheng", "dushi", "Trọng sinh"},
	{"zongcai", "yanqing", "Tổng tài"},
	{"zhichang", "dushi", "Chức trường"},
	{"lishi", "junshi", "Lịch sử (lưu kho chặn)"},
	{"junshi", "junshi", "Quân sự (lưu kho chặn)"},
	{"wangyou", "wangyou", "Võng du (Hot)"},
	{"dianjing", "wangyou", "Thể thao Điện tử"},
	{"kehuan", "kehuan", "Khoa huyễn (Hot)"},
	{"xuanyi", "kehuan", "Huyền nghi (Hot)"},
	{"lingyiyanqing", "kehuan", "Linh dị"},
	{"moshi", "kehuan", "Mạt thế"},
	{"yanqing", "yanqing", "Ngôn tình (Hot)"},
	{"xiaoyuanyanqing", "yanqing", "Vườn trường Ngôn tình"},
	{"gudaiyanqing", "yanqing", "Cổ đại Ngôn tình"},
	{"chuanyueyanqing", "yanqing", "Xuyên không Ngôn tình"},
	{"qingchun", "yanqing", "Thanh xuân"},
	{"kuaichuan", "yanqing", "Khoái xuyên"},
	{"tongren", "tongren", "Đồng nhân (Hot)"},
	{"dongmantongren", "tongren", "Động mạn Đồng nhân"},
	{"yingshitongren", "tongren", "Ảnh thị Đồng nhân"},
	{"youxitongren", "tongren", "Game Đồng nhân"},
	{"mingxingtongren", "tongren", "Minh tinh Đồng nhân"},
	// 12 Core Newest-Created shards (/createtime) -> captures newest books beyond Hot cap!
	{"xuanhuan/createtime", "xuanhuan", "Huyền huyễn (Mới nhất)"},
	{"dushi/createtime", "dushi", "Đô thị (Mới nhất)"},
	{"xianxia/createtime", "wuxia", "Tiên hiệp (Mới nhất)"},
	{"kehuan/createtime", "kehuan", "Khoa huyễn (Mới nhất)"},
	{"lishi/createtime", "junshi", "Lịch sử Mới nhất (lưu kho chặn)"},
	{"junshi/createtime", "junshi", "Quân sự Mới nhất (lưu kho chặn)"},
	{"wangyou/createtime", "wangyou", "Võng du (Mới nhất)"},
	{"xuanyi/createtime", "kehuan", "Huyền nghi (Mới nhất)"},
	{"yanqing/createtime", "yanqing", "Ngôn tình (Mới nhất)"},
	{"gudaiyanqing/createtime", "yanqing", "Cổ ngôn (Mới nhất)"},
	{"xiaoyuanyanqing/createtime", "yanqing", "Vườn trường (Mới nhất)"},
	{"tongren/createtime", "tongren", "Đồng nhân (Mới nhất)"},
}

var reIhuabenBLTag = regexp.MustCompile(`耽美|纯爱|双男主|百合|双女主|男男|女女|\bBL\b|\bGL\b|腐向|年下攻|受宠`)

func parseIhuabenCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find("ul.booklist > li").Each(func(_ int, li *goquery.Selection) {
		a := li.Find("h3 a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.ihuaben.com/", href))
		if !ok || parsed.Provider != "ihuaben" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(a.Text())
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true

		author := stripAuthorLabel(strings.TrimSpace(li.Find("a[href*='user.ihuaben.com']").First().Text()))
		coverURL := strings.TrimSpace(li.Find("img.suggestCover, img").First().AttrOr("src", ""))
		if coverURL != "" {
			coverURL = resolveAbsURL("https://www.ihuaben.com/", coverURL)
		}

		var views int64
		var tags []string
		li.Find("p").Each(func(_ int, p *goquery.Selection) {
			t := strings.TrimSpace(p.Text())
			if views == 0 && (strings.Contains(t, "人看过") || strings.Contains(t, "人气")) {
				views = parseChineseCount(t)
			}
			if strings.Contains(t, "标签") {
				p.Find("a").Each(func(_ int, ta *goquery.Selection) {
					if tag := strings.TrimSpace(ta.Text()); tag != "" {
						tags = append(tags, tag)
					}
				})
			}
		})
		tagStr := strings.Join(tags, " ")

		// Strict Gate 1 per-card tag inspection:
		// - Hard-block BL/danmei/guanchang even if a book appeared inside a mainstream category!
		// - Auto-route any book tagged 历史/军事 into junshi (archived + auto-blacklisted HTTP 451).
		sec := section
		if reIhuabenBLTag.MatchString(rawTitle) || reIhuabenBLTag.MatchString(tagStr) || isSectionBlocked(tagStr, tagStr) {
			sec = "danmei"
		} else if !isJunshiSection(sec) && (strings.Contains(tagStr, "历史") || strings.Contains(tagStr, "军事")) {
			sec = "junshi"
		}

		out = append(out, catalogEntry{
			SourceID:       "ihuaben_" + parsed.ExternalID,
			Provider:       "ihuaben",
			Number:         parseNum(parsed.ExternalID),
			Section:        sec,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   "连载中",
			CoverURL:       coverURL,
			CoverClean:     coverURL != "",
			SourceURL:      parsed.CanonicalURL,
			Description:    tagStr, // Ephemeral Gate 2 safety scan (stripped before DB save!)
			SourceViews:    views,
		})
	})
	return out
}

// runExtraProviderCrawl executes parallel high-speed paginated catalog crawl for all extra live clean providers.
func runExtraProviderCrawl(ctx context.Context, db *sql.DB, providerID string, totalPages *int, totalAdded *int64, mark func(state, note string)) bool {
	if crawlPublicDomainProvider(ctx, db, providerID, totalPages, totalAdded, mark) {
		return true
	}
	crawl := func(name string, shards []catalogShard, maxPages int, buildURL func(sh catalogShard, page int) string, parse func(*goquery.Document, string) []catalogEntry) {
		crawlShardsParallel(ctx, db, name, shards, maxPages, 10, buildURL, parse, totalPages, totalAdded, mark)
	}

	switch providerID {
	case "shuhaige":
		// Shuhaige's real HTML catalog endpoints: /all/ (1000/page) + 14 clean categories + rankings
		shgRichShards := []catalogShard{
			{"all", "xuanhuan", "Toàn bộ kho (1000/trang)"},
			{"XuanHuan", "xuanhuan", "Huyền huyễn"},
			{"QiHuan", "xuanhuan", "Kỳ huyễn"},
			{"WuXia", "wuxia", "Võ hiệp"},
			{"XianXia", "wuxia", "Tiên hiệp"},
			{"DuShi", "dushi", "Đô thị"},
			{"XuanYi", "kehuan", "Huyền nghi"},
			{"YouXi", "wangyou", "Võng du"},
			{"KeHuan", "kehuan", "Khoa huyễn"},
			{"GuYan", "yanqing", "Cổ ngôn"},
			{"XianYan", "yanqing", "Hiện ngôn"},
			{"HuanYan", "yanqing", "Huyễn ngôn"},
			{"ChuanYue", "qita", "Xuyên không"},
			{"QiTa", "qita", "Khác"},
			{"allvisit", "xuanhuan", "BXH Lượt xem"},
			{"allvote", "xuanhuan", "BXH Đề cử"},
			{"goodnum", "xuanhuan", "BXH Sưu tầm"},
			{"quanben", "xuanhuan", "Hoàn thành"},
			{"lastupdate", "xuanhuan", "Mới cập nhật"},
			{"postdate", "xuanhuan", "Mới đăng"},
		}
		crawlShardsParallel(ctx, db, "Shuhaige", shgRichShards, 500, 6, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://www.shuhaige.net/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.shuhaige.net/%s/%d.html", sh.Path, p)
		}, parseShuhaigeCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "uukanshu":
		// 10 real categories (class_1..10, including class_4 junshi archived+blacklisted & class_9 tongren)
		// followed by /quanben/ to mark completed books as Hoàn thành without overwriting genre. 4 workers.
		crawlShardsParallel(ctx, db, "UUkanshu", uukanshuShards, 300, 4, func(sh catalogShard, p int) string {
			if sh.Path == "quanben" {
				return fmt.Sprintf("https://uukanshu.cc/quanben/%d.html", p)
			}
			return fmt.Sprintf("https://uukanshu.cc/class_%s_%d.html", sh.Path, p)
		}, func(doc *goquery.Document, section string) []catalogEntry {
			// When scraping /quanben/, detect via canonical/pagination link so completed status is set accurately.
			status := "Đang ra"
			if doc.Find("a[href*='/quanben/']").Length() > 0 && doc.Find("a[href*='/class_']").Length() <= 15 {
				// /quanben/ pagination links contain /quanben/{page}.html
				if doc.Find(".pagelink a[href*='/quanben/'], #pagelink a[href*='/quanben/'], a.next[href*='/quanben/']").Length() > 0 ||
					strings.Contains(doc.Find("title").First().Text(), "全本") {
					status = "Hoàn thành"
				}
			}
			return parseUukanshuCatalogDocWithStatus(doc, section, status)
		}, totalPages, totalAdded, mark)
		return true

	case "twkan":
		crawl("TWKan", twkanShards, 1000, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://twkan.com/novels/class/%s_%d.html", sh.Path, p)
		}, parseTwkanCatalogDoc)
		return true

	case "trxs":
		// 295 pages /tongren/ (5,887 fanfics) + 55 pages /tags-150 (1,096 completed -> upgrades status to Hoàn thành).
		// 4 workers avoids triggering Cloudflare challenge on EC2 while finishing in ~45 seconds.
		crawlShardsParallel(ctx, db, "TRXS", trxsShards, 320, 4, func(sh catalogShard, p int) string {
			if sh.Path == "tags-150" {
				return fmt.Sprintf("https://www.trxs.cc/tags-150-%d.html", p-1)
			}
			if p == 1 {
				return "https://www.trxs.cc/tongren/"
			}
			return fmt.Sprintf("https://www.trxs.cc/tongren/index_%d.html", p)
		}, func(doc *goquery.Document, _ string) []catalogEntry {
			status := "Đang ra"
			if strings.Contains(doc.Find("title").First().Text(), "全本") {
				status = "Hoàn thành"
			}
			return parseTrxsCatalogDocWithStatus(doc, status)
		}, totalPages, totalAdded, mark)
		return true

	case "quanben":
		// 16 real categories (excluding guanchang/danmei), maxPages 3500, polite 2 workers (currently IP-blocked on EC2)
		crawlShardsParallel(ctx, db, "Quanben", quanbenShards, 3500, 2, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://quanben.io/c/%s.html", sh.Path)
			}
			return fmt.Sprintf("https://quanben.io/c/%s_%d.html", sh.Path, p)
		}, parseQuanbenCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "czbooks":
		// 15 real categories + 15 per-category /finish tabs (72 books/page, ~431k books + ~104k Hoàn thành).
		// Measured on EC2 SIN Cloudflare edge: 16 workers is peak throughput (~26-27 req/s, 0 errors, saturates at 20).
		crawlShardsParallel(ctx, db, "CZBooks", czbooksShards, 2500, 16, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://czbooks.net/c/%s", sh.Path)
			}
			return fmt.Sprintf("https://czbooks.net/c/%s/%d", sh.Path, p)
		}, parseCzbooksCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "ttshu8":
		// Phase 1 (189 multi-book shards at 30-50 books/req): /sort/1..10 (20p x 50) + /quanben/{Cat} (up to 55p x 50) + /type/ 17 axes x 10 cats (20p x 30).
		// Keep 2 workers (+ 450ms automatic pacing) so we stay well below TTShu8's origin IP firewall while sweeping ~75k+ top books in ~25 min;
		// Phase 2 (reconcileTT) automatically skips all IDs recorded in crawl_seen during Phase 1!
		crawlShardsParallel(ctx, db, "TTShu8", ttshu8Shards, 55, 2, func(sh catalogShard, p int) string {
			if strings.HasPrefix(sh.Path, "quanben/") {
				if p > 55 {
					return ""
				}
				return fmt.Sprintf("https://www.ttshu8.net/%s/%d.html", sh.Path, p)
			}
			if strings.HasPrefix(sh.Path, "type/") {
				if p > 20 {
					return ""
				}
				return fmt.Sprintf("https://www.ttshu8.net/%s_%d.html", sh.Path, p)
			}
			if p > 20 {
				return ""
			}
			if p == 1 {
				return fmt.Sprintf("https://www.ttshu8.net/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.ttshu8.net/%s/%d/", sh.Path, p)
		}, parseTtshu8CatalogDoc, totalPages, totalAdded, mark)
		return true

	case "quanben5":
		// 16 real categories (1..15 + 18), maxPages 5000 (cat=5 言情 has 4,440 pages!), 4 workers polite pacing.
		crawlShardsParallel(ctx, db, "Quanben5", quanben5Shards, 5000, 4, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://www.quanben5.com/category/%s.html", sh.Path)
			}
			return fmt.Sprintf("https://www.quanben5.com/category/%s_%d.html", sh.Path, p)
		}, parseQuanben5CatalogDoc, totalPages, totalAdded, mark)
		return true

	case "qb5":
		// Polite 4-worker pacing prevents qb5.io connection drops (HTTP 000)
		qb5IoShards := []catalogShard{
			{"1", "xuanhuan", "Nhóm 1"}, {"2", "wuxia", "Nhóm 2"}, {"3", "dushi", "Nhóm 3"},
			{"5", "wangyou", "Nhóm 5"}, {"6", "kehuan", "Nhóm 6"}, {"7", "yanqing", "Nhóm 7"},
			{"8", "tongren", "Nhóm 8"}, {"9", "qita", "Nhóm 9"}, {"10", "qita", "Nhóm 10"},
			{"11", "qita", "Nhóm 11"}, {"12", "qita", "Nhóm 12"},
		}
		crawlShardsParallel(ctx, db, "QB5.io", qb5IoShards, 2000, 4, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://www.qb5.io/shuku-%s.html", sh.Path)
			}
			return fmt.Sprintf("https://www.qb5.io/shuku-%s-%d.html", sh.Path, p)
		}, parseQb5CatalogDoc, totalPages, totalAdded, mark)
		return true

	case "3ywx":
		// 8 real categories (/list1..8, including list4 junshi archived+blacklisted) + 8 /full/{cat}_{page}.html completed tabs.
		// Keep polite 2-worker pacing (weak origin prone to 502/timeouts) and stop at 998 before 502 page 999.
		crawlShardsParallel(ctx, db, "3YWX", ywxShards, 998, 2, func(sh catalogShard, p int) string {
			if strings.HasPrefix(sh.Path, "full/") {
				catID := strings.TrimPrefix(sh.Path, "full/")
				return fmt.Sprintf("https://www.3ywx.com/full/%s_%d.html", catID, p)
			}
			if p == 1 {
				return fmt.Sprintf("https://www.3ywx.com/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.3ywx.com/%s/%d.html", sh.Path, p)
		}, parse3ywxCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "17k":
		// 19 clean free-only shards (free=1 只看免费, style=0 30 books/page, max 334 pages/shard, 4 workers).
		// Splits 7 capped categories by status=1 (Đang ra) + status=3 (Hoàn thành); 2_22 (历史军事) archived+auto-blacklisted.
		crawlShardsParallel(ctx, db, "17K (Miễn phí)", s17kFreeShards, 334, 4, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://www.17k.com/all/book/%s_0_1_0_%d.html", sh.Path, p)
		}, parse17kCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "biquge365":
		// 8 real categories (/sort/1..8 -> 10,472 pages x 24 books = ~251k books) + 8 /full/1..8 completed tabs.
		// Cloudflare SIN verified 16/16 200 @ 0.56s -> 12 workers runs ~15 req/s (~21k books/min) with generous safety margin!
		crawlShardsParallel(ctx, db, "Biquge365", biquge365Shards, 5000, 12, func(sh catalogShard, p int) string {
			if strings.HasPrefix(sh.Path, "full/") {
				if p > 1 {
					return ""
				}
				return fmt.Sprintf("https://www.biquge365.net/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.biquge365.net/%s_%d/", sh.Path, p)
		}, parseBiquge365CatalogDoc, totalPages, totalAdded, mark)
		return true

	case "zongheng":
		// 100% FREE official books (v0 = 免费小说) on Male (b0: 217p) + Female Huayu (b1: 84p) x 50 books/page = ~15,050 books.
		// Measured 6/6 200 in 1.28s on EC2 -> 4 workers finishes all 301 pages cleanly in ~90 seconds.
		crawlShardsParallel(ctx, db, "Zongheng (Miễn phí)", zonghengFreeShards, 250, 4, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://book.zongheng.com/store/c0/c0/%s/u0/p%d/v0/s9/t0/u0/i1/ALL.html", sh.Path, p)
		}, parseZonghengCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "hjwzw":
		// 12 real Traditional->Simplified categories (~1,303 pages x 12 = ~15,636 classic books) + /List/全本 completed tab.
		// Origin nginx/Ubuntu ~1.08s/page -> 4 workers completes smoothly without triggering rate limits.
		crawlShardsParallel(ctx, db, "HJWZW", hjwzwShards, 1350, 4, func(sh catalogShard, p int) string {
			esc := url.PathEscape(sh.Path)
			if p == 1 {
				return fmt.Sprintf("https://tw.hjwzw.com/List/%s", esc)
			}
			return fmt.Sprintf("https://tw.hjwzw.com/List/%s_%d", esc, p)
		}, parseHjwzwCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "shucang":
		// 320 single-page slices (10 sorts x 16 cats x 2 statuses). 10 workers tripped temporary 403 after ~20 slices;
		// 2 polite workers stays 100% under shucang.cc's rate limit and finishes cleanly in ~60-90s!
		crawlShardsParallel(ctx, db, "Shucang", buildShucangLibraryShards(), 1, 2, func(sh catalogShard, p int) string {
			if p > 1 {
				return ""
			}
			return fmt.Sprintf("https://www.shucang.cc/library/%s.html", sh.Path)
		}, func(doc *goquery.Document, section string) []catalogEntry {
			entries := parseShucangCatalogDoc(doc, section)
			// Ensure completed status is stamped accurately when crawling status=2 slices (even if filter CSS class differs)
			if canonical := doc.Find("link[rel='canonical']").First().AttrOr("href", ""); strings.Contains(canonical, "_2_1.html") {
				for i := range entries {
					entries[i].Status = "Hoàn thành"
					entries[i].SourceStatus = "完本"
				}
			}
			return entries
		}, totalPages, totalAdded, mark)
		return true

	case "sto55":
		// 9 real categories class_1..9 (2,193p x 30 = ~65,790 books; class_4 junshi archived+blacklisted)
		// + /full_{p}.html (694p ~20,820 completed books). Cloudflare SIN measured 12/12 in 0.13s -> 8 workers finishes in ~2-3 min!
		crawlShardsParallel(ctx, db, "Sto55", sto55Shards, 750, 8, func(sh catalogShard, p int) string {
			if sh.Path == "full" {
				return fmt.Sprintf("https://sto55.com/full_%d.html", p)
			}
			return fmt.Sprintf("https://sto55.com/class_%s_%d.html", sh.Path, p)
		}, func(doc *goquery.Document, section string) []catalogEntry {
			status := "Đang ra"
			t := doc.Find("title").First().Text()
			if strings.Contains(t, "全本") || strings.Contains(t, "完本") || strings.Contains(t, "完結") || strings.Contains(t, "完结") ||
				doc.Find("a[href*='/full_2.html'], a[href*='/full_3.html']").Length() > 0 {
				status = "Hoàn thành"
			}
			return parseSto55CatalogDocWithStatus(doc, section, status)
		}, totalPages, totalAdded, mark)
		return true

	case "ihuaben":
		// 35 clean official categories/sub-categories + 12 /createtime shards (100% free official platform, ~115k+ books).
		// Measured 8/8 HTTP 200 in 0.62s (12.9 req/s) -> 6 workers runs smoothly with zero rate limits; caps at 175 pages/shard.
		crawlShardsParallel(ctx, db, "Ihuaben", ihuabenShards, 175, 6, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://www.ihuaben.com/category/%s/%d.html", sh.Path, p)
		}, parseIhuabenCatalogDoc, totalPages, totalAdded, mark)
		return true
	}
	return false
}
