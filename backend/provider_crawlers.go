package main

import (
	"context"
	"database/sql"
	"fmt"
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

func parseTrxsCatalogDoc(doc *goquery.Document) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find(".books .bk").Each(func(_ int, bk *goquery.Selection) {
		a := bk.Find("a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		parsed, ok := ParseNovelURL(resolveAbsURL("https://www.trxs.cc/", href))
		if !ok || parsed.Provider != "trxs" || seen[parsed.ExternalID] {
			return
		}
		rawTitle := strings.TrimSpace(bk.Find("h3").First().Text())
		if rawTitle == "" {
			rawTitle = strings.TrimSpace(a.AttrOr("title", a.Text()))
		}
		if rawTitle == "" {
			return
		}
		seen[parsed.ExternalID] = true
		author := strings.TrimSpace(bk.Find(".booknews label").First().Text())
		desc := strings.TrimSpace(bk.Find("p").First().Text())
		cover := resolveAbsURL("https://www.trxs.cc/", bk.Find("img").First().AttrOr("src", ""))
		out = append(out, catalogEntry{
			SourceID:       "trxs_" + parsed.ExternalID,
			Provider:       "trxs",
			Number:         parseNum(parsed.ExternalID),
			Section:        "tongren",
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   "同人",
			CoverURL:       cover,
			CoverClean:     cover != "",
			SourceURL:      parsed.CanonicalURL,
			Description:    desc,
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
	{"chuanyue", "qita", "Xuyên không"},
	{"qingchun", "yanqing", "Thanh xuân"},
	{"xianxia", "wuxia", "Tiên hiệp"},
	{"lingyi", "kehuan", "Linh dị"},
	{"xuanyi", "kehuan", "Huyền nghi"},
	{"lishi", "junshi", "Lịch sử"},
	{"junshi", "junshi", "Quân sự"},
	{"youxi", "wangyou", "Võng du"},
	{"kehuan", "kehuan", "Khoa huyễn"},
	{"qihuan", "xuanhuan", "Kỳ huyễn"},
	{"wuxia", "wuxia", "Võ hiệp"},
	{"jingji", "wangyou", "Cạnh kỹ"},
	{"tongren", "tongren", "Đồng nhân"},
	{"guyan", "yanqing", "Cổ ngôn"},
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

// Verified real clean categories on czbooks.net.
// EXCLUDED mixed/high-risk shards:
// - danmei, baihe, blerotic, herotic, po18, lishi (blocked categories / 18+ / BL)
// - finish (mixes ALL categories including herotic/blerotic/danmei and corrupts genre into xuanhuan)
// - short (heavily flooded with short PO18/H stories on czbooks)
// - girl (duplicates yanqing while mixing in danmei/herotic)
var czbooksShards = []catalogShard{
	{"xuanhuan", "xuanhuan", "Huyền huyễn (玄幻)"},
	{"yanqing", "yanqing", "Ngôn tình (言情)"},
	{"xianxia", "wuxia", "Tiên hiệp (仙俠)"},
	{"wangyou", "wangyou", "Võng du (網遊)"},
	{"lingyi", "kehuan", "Linh dị (靈異)"},
	{"tongren", "tongren", "Đồng nhân (同人)"},
	{"fanatsy", "xuanhuan", "Kỳ huyễn (奇幻 fanatsy)"},
	{"suspense", "kehuan", "Huyền nghi (懸疑)"},
	{"erciyuan", "tongren", "Nhị thứ nguyên (二次元)"},
	{"japan", "tongren", "Khinh tiểu thuyết Nhật (日輕)"},
	{"normal", "dushi", "Đô thị / Tổng hợp (normal)"},
	{"classicbook", "wenxue", "Kinh điển (經典)"},
	{"drama", "dushi", "Kịch bản / Giải trí (影視)"},
}

func parseCzbooksCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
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
		latestCh := TradToSimp(strings.TrimSpace(item.Find(".novel-item-newest-chapter").First().Text()))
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
			Status:         "Đang ra",
			SourceStatus:   "连载",
			SourceURL:      parsed.CanonicalURL,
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

func parseTtshu8CatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	// Primary layout on /sort/{cat}/{page}/: <div id="alistbox">
	doc.Find("#alistbox, .alistbox").Each(func(_ int, box *goquery.Selection) {
		a := box.Find(".title h2 a, h2 a, a[href*='/book/']").First()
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
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	if len(out) > 0 {
		return out
	}
	// Fallback layout for ranking pages (/goodnum/, /lastupdate/)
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
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

func parseQuanben5CatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
	doc.Find(".pic_txt_list, .list2, li").Each(func(_ int, card *goquery.Selection) {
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
		out = append(out, catalogEntry{
			SourceID:       "quanben5_" + parsed.ExternalID,
			Provider:       "quanben5",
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

func parse3ywxCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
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
		author := strings.TrimSpace(dl.Find("a[href*='search.php'], .book_other span").First().Text())
		latestCh := strings.TrimSpace(dl.Find("a[href$='.html']").First().Text())
		out = append(out, catalogEntry{
			SourceID:       "3ywx_" + parsed.ExternalID,
			Provider:       "3ywx",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   "连载",
			SourceURL:      parsed.CanonicalURL,
			LatestChapter:  latestCh,
			ChapterCount:   extractChapterCountFromTitle(latestCh),
		})
	})
	return out
}

func parse17kCatalogDoc(doc *goquery.Document, section string) []catalogEntry {
	var out []catalogEntry
	seen := map[string]bool{}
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
		wc := parseChineseCount(wordsText)
		out = append(out, catalogEntry{
			SourceID:       "17k_" + parsed.ExternalID,
			Provider:       "17k",
			Number:         parseNum(parsed.ExternalID),
			Section:        section,
			OriginalTitle:  rawTitle,
			OriginalAuthor: author,
			Status:         "Đang ra",
			SourceStatus:   strings.TrimSpace("VIP " + genre),
			SourceURL:      parsed.CanonicalURL,
			WordCount:      wc,
			ChapterCount:   0,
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
		crawl("TRXS", []catalogShard{{"tongren", "tongren", "Đồng nhân"}}, 300, func(_ catalogShard, p int) string {
			if p == 1 {
				return "https://www.trxs.cc/tongren/"
			}
			return fmt.Sprintf("https://www.trxs.cc/tongren/index_%d.html", p)
		}, func(doc *goquery.Document, _ string) []catalogEntry {
			return parseTrxsCatalogDoc(doc)
		})
		return true

	case "quanben":
		// Polite 4-worker pacing prevents quanben.io from dropping connections (HTTP 000)
		crawlShardsParallel(ctx, db, "Quanben", quanbenShards, 2500, 4, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://quanben.io/c/%s.html", sh.Path)
			}
			return fmt.Sprintf("https://quanben.io/c/%s_%d.html", sh.Path, p)
		}, parseQuanbenCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "czbooks":
		crawl("CZBooks", czbooksShards, 2500, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://czbooks.net/c/%s", sh.Path)
			}
			return fmt.Sprintf("https://czbooks.net/c/%s/%d", sh.Path, p)
		}, parseCzbooksCatalogDoc)
		return true

	case "ttshu8":
		// Verified live: /sort/{cat}/ has max 20 pages per category; add all 6 ranking endpoints for maximum coverage!
		ttShards := []catalogShard{
			{"sort/1", "xuanhuan", "Huyền huyễn"},
			{"sort/2", "wuxia", "Võ hiệp · Tiên hiệp"},
			{"sort/3", "dushi", "Đô thị · Ngôn tình"},
			{"sort/5", "kehuan", "Trinh thám"},
			{"sort/6", "wangyou", "Võng du · Đồng nhân"},
			{"sort/7", "kehuan", "Khoa huyễn"},
			{"sort/8", "kehuan", "Linh dị"},
			{"sort/9", "wenxue", "Văn học"},
			{"sort/10", "qita", "Khác"},
			{"allvisit", "xuanhuan", "BXH Lượt xem"},
			{"allvote", "xuanhuan", "BXH Đề cử"},
			{"goodnum", "xuanhuan", "BXH Sưu tầm"},
			{"lastupdate", "xuanhuan", "Mới cập nhật"},
			{"postdate", "xuanhuan", "Mới đăng"},
			{"full", "xuanhuan", "Hoàn thành"},
		}
		crawlShardsParallel(ctx, db, "TTShu8", ttShards, 100, 6, func(sh catalogShard, p int) string {
			if strings.HasPrefix(sh.Path, "sort/") {
				if p > 20 {
					return ""
				}
				if p == 1 {
					return fmt.Sprintf("https://www.ttshu8.net/%s/", sh.Path)
				}
				return fmt.Sprintf("https://www.ttshu8.net/%s/%d/", sh.Path, p)
			}
			if p == 1 {
				return fmt.Sprintf("https://www.ttshu8.net/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.ttshu8.net/%s/%d/", sh.Path, p)
		}, parseTtshu8CatalogDoc, totalPages, totalAdded, mark)
		return true

	case "quanben5":
		// Verified live homepage categories on quanben5.com (exact Chinese genre mapping; 13 军事 & 14 历史 excluded per Safety Gate!)
		qb5ComShards := []catalogShard{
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
			{"15", "tongren", "Đồng nhân (同人)"},
			{"18", "qita", "Khác (其它)"},
		}
		crawlShardsParallel(ctx, db, "Quanben5", qb5ComShards, 2500, 6, func(sh catalogShard, p int) string {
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
		// Verified live: /list1/ has 855 pages, /top/ 707 pages, /full/ 707 pages.
		// Use polite 2-worker pacing so 3ywx doesn't drop connections mid-sweep!
		ywxShards := []catalogShard{
			{"list1", "xuanhuan", "Huyền huyễn (855 trang)"},
			{"list2", "wuxia", "Tiên hiệp"},
			{"list3", "dushi", "Đô thị"},
			{"list5", "wangyou", "Võng du"},
			{"list6", "kehuan", "Khoa huyễn"},
			{"list7", "yanqing", "Ngôn tình"},
			{"list8", "qita", "Khác"},
			{"full", "xuanhuan", "Hoàn thành (707 trang)"},
			{"top", "xuanhuan", "BXH (707 trang)"},
		}
		crawlShardsParallel(ctx, db, "3YWX", ywxShards, 900, 2, func(sh catalogShard, p int) string {
			if p == 1 {
				return fmt.Sprintf("https://www.3ywx.com/%s/", sh.Path)
			}
			return fmt.Sprintf("https://www.3ywx.com/%s/%d.html", sh.Path, p)
		}, parse3ywxCatalogDoc, totalPages, totalAdded, mark)
		return true

	case "17k":
		// VIP metadata-only catalog indexing (does NOT fetch VIP chapters)
		s17k := []catalogShard{
			{"2_21", "xuanhuan", "Huyền huyễn"},
			{"2_24", "dushi", "Đô thị"},
			{"2_3", "wuxia", "Tiên hiệp"},
			{"2_14", "kehuan", "Khoa huyễn"},
			{"2_8", "wangyou", "Võng du"},
			{"3_0", "yanqing", "Nữ tần"},
		}
		crawlShardsParallel(ctx, db, "17K (VIP)", s17k, 334, 3, func(sh catalogShard, p int) string {
			return fmt.Sprintf("https://www.17k.com/all/book/%s_0_0_0_0_0_1_%d.html", sh.Path, p)
		}, parse17kCatalogDoc, totalPages, totalAdded, mark)
		return true
	}
	return false
}
