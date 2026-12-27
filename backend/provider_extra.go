package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
)

func resolveAbsURL(base, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "//") {
		return "https:" + raw
	}
	if strings.HasPrefix(raw, "http://") {
		return "https://" + strings.TrimPrefix(raw, "http://")
	}
	if strings.HasPrefix(raw, "https://") {
		return raw
	}
	bu, err := url.Parse(base)
	if err != nil {
		return raw
	}
	u, err := bu.Parse(raw)
	if err != nil {
		return raw
	}
	return u.String()
}

func extractChapterIDFromHref(href string) string {
	href = strings.TrimSpace(href)
	if href == "" {
		return ""
	}
	if idx := strings.IndexAny(href, "?#"); idx >= 0 {
		href = href[:idx]
	}
	href = strings.TrimRight(href, "/")
	if idx := strings.LastIndex(href, "/"); idx >= 0 {
		href = href[idx+1:]
	}
	href = strings.TrimSuffix(href, ".html")
	href = strings.TrimSuffix(href, ".htm")
	return strings.TrimSpace(href)
}

var reBlockBreak = regexp.MustCompile(`(?i)<br\s*/?>|</(?:p|div|li|h[1-6])>`)

func extractSelectionBody(sel *goquery.Selection) string {
	if sel.Length() == 0 {
		return ""
	}
	clone := sel.First().Clone()
	clone.Find("script, style, noscript, iframe, .ads, .txtad, #bn-0, #geniee-mid-article-thumbnails, ins").Remove()
	rawHTML, err := clone.Html()
	if err != nil || strings.TrimSpace(rawHTML) == "" {
		return cleanAudioChapterText(clone.Text())
	}
	text := reBlockBreak.ReplaceAllString(rawHTML, "\n")
	text = reHTMLTags.ReplaceAllString(text, "")
	text = html.UnescapeString(text)
	return cleanAudioChapterText(text)
}

func stripAuthorLabel(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " "))
	s = strings.ReplaceAll(s, "：", ":")
	if idx := strings.Index(s, ":"); idx >= 0 {
		s = s[idx+1:]
	}
	s = strings.TrimSuffix(strings.TrimSpace(s), "著")
	return strings.TrimSpace(s)
}

// ===================== 6. SHUHAIGE (书海阁 - Simplified) =====================

type shuhaigeProvider struct{}

func (shuhaigeProvider) ID() string { return "shuhaige" }

func parseShuhaigeMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.shuhaige.net/%s/", extID)
	rawTitle := strings.TrimSpace(doc.Find("#info h1").First().Text())
	if rawTitle == "" {
		return nil, validation("Shuhaige: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find("#info p:first-of-type a").First().Text())
	if rawAuthor == "" {
		rawAuthor = stripAuthorLabel(doc.Find("#info p:first-of-type").First().Text())
	}
	coverURL := resolveAbsURL(pageURL, doc.Find("#fmimg img").First().AttrOr("src", ""))
	desc := strings.TrimSpace(doc.Find("#intro p:first-of-type").First().Text())
	if desc == "" {
		desc = strings.TrimSpace(doc.Find("#intro").First().Text())
	}
	genreZh := strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	statusZh := strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "shuhaige",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseShuhaigeTOC(doc *goquery.Document) ([]TOCEntry, error) {
	dl := doc.Find("#list dl").First()
	dtCount := dl.Find("dt").Length()
	skipUntilDT := 0
	if dtCount >= 2 {
		skipUntilDT = 2
	}
	seenDT := 0
	seen := map[string]bool{}
	var out []TOCEntry
	dl.Children().Each(func(_ int, child *goquery.Selection) {
		nodeName := goquery.NodeName(child)
		if nodeName == "dt" {
			seenDT++
			return
		}
		if skipUntilDT > 0 && seenDT < skipUntilDT {
			return
		}
		if nodeName != "dd" {
			return
		}
		a := child.Find("a").First()
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		// Fallback if DOM nests dd differently
		doc.Find("#list dl dd a").Each(func(_ int, a *goquery.Selection) {
			chID := extractChapterIDFromHref(a.AttrOr("href", ""))
			if chID == "" || seen[chID] {
				return
			}
			t := strings.TrimSpace(a.Text())
			if t == "" {
				return
			}
			seen[chID] = true
			out = append(out, TOCEntry{
				Seq:           len(out) + 1,
				ExternalID:    chID,
				OriginalTitle: cut(t, 250),
			})
		})
	}
	if len(out) == 0 {
		return nil, validation("Shuhaige: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseShuhaigeChapter(doc *goquery.Document) (string, error) {
	body := extractSelectionBody(doc.Find("#content"))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Shuhaige: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (shuhaigeProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.shuhaige.net/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseShuhaigeMetadata(doc, extID)
}

func (shuhaigeProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.shuhaige.net/%s/", extID))
	if err != nil {
		return nil, fmt.Errorf("Shuhaige mục lục: %w", err)
	}
	return parseShuhaigeTOC(doc)
}

func (shuhaigeProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.shuhaige.net/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseShuhaigeChapter(doc)
}

// ===================== 7. UUKANSHU.CC (UU看书 - Traditional -> Simplified) =====================

type uukanshuProvider struct{}

func (uukanshuProvider) ID() string { return "uukanshu" }

func parseUukanshuMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://uukanshu.cc/book/%s/", extID)
	rawTitle := TradToSimp(strings.TrimSpace(doc.Find("h1.booktitle").First().Text()))
	if rawTitle == "" {
		rawTitle = TradToSimp(strings.TrimSpace(doc.Find("h1").First().Text()))
	}
	if rawTitle == "" {
		return nil, validation("Uukanshu: không đọc được tên truyện.")
	}
	rawAuthor := TradToSimp(strings.TrimSpace(doc.Find(".booktag a.red").First().Text()))
	if rawAuthor == "" {
		rawAuthor = TradToSimp(stripAuthorLabel(doc.Find(".booktag span, .booktag a").First().Text()))
	}
	coverURL := resolveAbsURL(pageURL, doc.Find(".bookcover img").First().AttrOr("src", ""))
	if coverURL == "" {
		coverURL = strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	}
	if coverURL == "" {
		coverURL = uukanshuCoverURL(extID)
	}
	desc := TradToSimp(strings.TrimSpace(doc.Find("p.bookintro").First().Text()))
	genreZh := TradToSimp(strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", "")))
	statusRaw := strings.TrimSpace(doc.Find(".booktag span.blue").First().Text())
	if statusRaw == "" {
		statusRaw = strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	}
	statusZh := TradToSimp(statusRaw)
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "uukanshu",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseUukanshuTOC(doc *goquery.Document) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find("#list-chapterAll dd a").Each(func(_ int, a *goquery.Selection) {
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := TradToSimp(strings.TrimSpace(a.Text()))
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Uukanshu: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseUukanshuChapter(doc *goquery.Document) (string, error) {
	sel := doc.Find(".readcotent")
	if sel.Length() == 0 {
		sel = doc.Find("#content, .contentbox")
	}
	body := cleanAudioChapterText(TradToSimp(extractSelectionBody(sel)))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Uukanshu: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (uukanshuProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://uukanshu.cc/book/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseUukanshuMetadata(doc, extID)
}

func (uukanshuProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://uukanshu.cc/book/%s/", extID))
	if err != nil {
		return nil, fmt.Errorf("Uukanshu mục lục: %w", err)
	}
	return parseUukanshuTOC(doc)
}

func (uukanshuProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://uukanshu.cc/book/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseUukanshuChapter(doc)
}

// ===================== 8. TWKAN (台湾小说网 / 69shu replacement - Traditional -> Simplified) =====================

type twkanProvider struct{}

func (twkanProvider) ID() string { return "twkan" }

func parseTwkanMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://twkan.com/book/%s.html", extID)
	rawTitle := TradToSimp(strings.TrimSpace(doc.Find(".booknav2 h1 a").First().Text()))
	if rawTitle == "" {
		rawTitle = TradToSimp(strings.TrimSpace(doc.Find(".booknav2 h1").First().Text()))
	}
	if rawTitle == "" {
		return nil, validation("TWKan: không đọc được tên truyện.")
	}
	rawAuthor := TradToSimp(strings.TrimSpace(doc.Find(`.booknav2 p a[href*="/author/"]`).First().Text()))
	coverURL := resolveAbsURL(pageURL, doc.Find(".bookimg2 .bookcover img, .bookimg2 img").First().AttrOr("src", ""))
	desc := TradToSimp(strings.TrimSpace(doc.Find("#tab_info .navtxt p").First().Text()))
	if desc == "" {
		desc = TradToSimp(strings.TrimSpace(doc.Find("#tab_info .navtxt").First().Text()))
	}
	genreZh := TradToSimp(strings.TrimSpace(doc.Find(`.booknav2 p a[href*="/novels/class/"]`).First().Text()))
	statusZh := TradToSimp(strings.TrimSpace(doc.Find(".booknav2 p").Text()))
	status := "Đang ra"
	if strings.Contains(statusZh, "完结") || strings.Contains(statusZh, "全本") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "twkan",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseTwkanTOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	sel := doc.Find("#allchapter ul li a")
	if sel.Length() == 0 {
		sel = doc.Find(`.catalog ul li a, a[href*="/txt/` + extID + `/"]`)
	}
	sel.Each(func(_ int, a *goquery.Selection) {
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := TradToSimp(strings.TrimSpace(a.Text()))
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("TWKan: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseTwkanChapter(doc *goquery.Document) (string, error) {
	sel := doc.Find("#txtcontent0")
	if sel.Length() == 0 {
		sel = doc.Find(".txtnav")
	}
	body := cleanAudioChapterText(TradToSimp(extractSelectionBody(sel)))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("TWKan: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (twkanProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://twkan.com/book/%s.html", extID))
	if err != nil {
		return nil, err
	}
	return parseTwkanMetadata(doc, extID)
}

var reTwkanAjaxTOC = regexp.MustCompile(`(?i)(/ajax_novels/chapterlist/[^'"\s<>]+)`)

func extractTwkanAJAXTOCURL(doc *goquery.Document, extID string) string {
	rawHTML, _ := doc.Html()
	if m := reTwkanAjaxTOC.FindStringSubmatch(rawHTML); m != nil {
		return resolveAbsURL("https://twkan.com/", m[1])
	}
	return fmt.Sprintf("https://twkan.com/ajax_novels/chapterlist/%s.html", extID)
}

func (twkanProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://twkan.com/book/%s/index.html", extID))
	if err != nil {
		return nil, fmt.Errorf("TWKan mục lục: %w", err)
	}
	toc, parseErr := parseTwkanTOC(doc, extID)
	// Support AJAX-loaded full chapter lists on twkan (/ajax_novels/chapterlist/{id}.html)
	if parseErr != nil || len(toc) == 0 {
		ajaxURL := extractTwkanAJAXTOCURL(doc, extID)
		if ajaxDoc, aerr := fetchExternalDoc(ctx, ajaxURL); aerr == nil {
			if ajaxTOC, perr := parseTwkanTOC(ajaxDoc, extID); perr == nil && len(ajaxTOC) > len(toc) {
				return ajaxTOC, nil
			}
		}
	}
	if parseErr != nil {
		return nil, parseErr
	}
	return toc, nil
}

func (twkanProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://twkan.com/txt/%s/%s", extID, chExtID)
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseTwkanChapter(doc)
}

// ===================== 9. XBANXIA (半夏小说 - Romance / Danmei, Traditional -> Simplified) =====================

type xbanxiaProvider struct{}

func (xbanxiaProvider) ID() string { return "xbanxia" }

func parseXbanxiaMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.xbanxia.cc/books/%s.html", extID)
	rawTitle := TradToSimp(strings.TrimSpace(doc.Find(".book-describe h1").First().Text()))
	if rawTitle == "" {
		return nil, validation("XBanxia: không đọc được tên truyện.")
	}
	rawAuthor := TradToSimp(strings.TrimSpace(doc.Find(".book-describe p:first-of-type a").First().Text()))
	if rawAuthor == "" {
		rawAuthor = TradToSimp(stripAuthorLabel(doc.Find(".book-describe p:first-of-type").First().Text()))
	}
	coverURL := resolveAbsURL(pageURL, doc.Find(".book-img img").First().AttrOr("src", ""))
	descSel := doc.Find(".book-describe .describe-html").First().Clone()
	descSel.Find("#bn-0, script, style").Remove()
	desc := TradToSimp(strings.TrimSpace(descSel.Text()))

	genreZh := TradToSimp(strings.TrimSpace(doc.Find(".book-describe p").Eq(1).Text()))
	statusZh := TradToSimp(strings.TrimSpace(doc.Find(".book-describe p").Text()))
	status := "Đang ra"
	if strings.Contains(statusZh, "完结") || strings.Contains(statusZh, "已完") {
		status = "Hoàn thành"
	}
	genre := mapZhGenre(genreZh)
	if genre == "Huyền huyễn" && !strings.Contains(genreZh, "玄幻") {
		genre = "Ngôn tình"
	}
	return &SourceMeta{
		Provider:       "xbanxia",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          genre,
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseXbanxiaTOC(doc *goquery.Document) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find(".book-list ul li a").Each(func(_ int, a *goquery.Selection) {
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := TradToSimp(strings.TrimSpace(a.Text()))
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("XBanxia: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseXbanxiaChapter(doc *goquery.Document) (string, error) {
	body := cleanAudioChapterText(TradToSimp(extractSelectionBody(doc.Find("#nr1"))))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("XBanxia: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (xbanxiaProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.xbanxia.cc/books/%s.html", extID))
	if err != nil {
		return nil, err
	}
	return parseXbanxiaMetadata(doc, extID)
}

func (xbanxiaProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.xbanxia.cc/books/%s.html", extID))
	if err != nil {
		return nil, fmt.Errorf("XBanxia mục lục: %w", err)
	}
	return parseXbanxiaTOC(doc)
}

func (xbanxiaProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.xbanxia.cc/books/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseXbanxiaChapter(doc)
}

// ===================== 10. TRXS (同人小说网 - Fanfiction / Đồng nhân, Simplified) =====================

type trxsProvider struct{}

func (trxsProvider) ID() string { return "trxs" }

func parseTrxsMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.trxs.cc/tongren/%s.html", extID)
	rawTitle := strings.TrimSpace(doc.Find(".book_info .infos h1").First().Text())
	if rawTitle == "" {
		return nil, validation("TRXS: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(".book_info .infos .date a").First().Text())
	coverURL := resolveAbsURL(pageURL, doc.Find(".book_info .pic img").First().AttrOr("src", ""))
	desc := strings.TrimSpace(doc.Find(".book_info .infos p").First().Text())
	return &SourceMeta{
		Provider:       "trxs",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          "Đam mỹ, đồng nhân",
		Status:         "Đang ra",
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseTrxsTOC(doc *goquery.Document) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find(".book_list ul li a").Each(func(_ int, a *goquery.Selection) {
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("TRXS: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseTrxsChapter(doc *goquery.Document) (string, error) {
	body := extractSelectionBody(doc.Find(".read_chapterDetail"))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("TRXS: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (trxsProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.trxs.cc/tongren/%s.html", extID))
	if err != nil {
		return nil, err
	}
	return parseTrxsMetadata(doc, extID)
}

func (trxsProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.trxs.cc/tongren/%s.html", extID))
	if err != nil {
		return nil, fmt.Errorf("TRXS mục lục: %w", err)
	}
	return parseTrxsTOC(doc)
}

func (trxsProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.trxs.cc/tongren/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseTrxsChapter(doc)
}

// ===================== 11. QUANBEN.IO (全本小说网 - Completed / Full Novels, Simplified) =====================

type quanbenProvider struct{}

func (quanbenProvider) ID() string { return "quanben" }

func parseQuanbenMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://quanben.io/n/%s/", extID)
	rawTitle := strings.TrimSpace(doc.Find(`.list2 h3 span[itemprop="name"]`).First().Text())
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find(`h1[itemprop="name headline"]`).First().Text())
	}
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find(".list2 h3").First().Text())
	}
	if rawTitle == "" {
		return nil, validation("Quanben: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(`.list2 p span[itemprop="author"]`).First().Text())
	coverURL := resolveAbsURL(pageURL, doc.Find(`.list2 img[itemprop="image"]`).First().AttrOr("src", ""))
	desc := strings.TrimSpace(doc.Find(`.description[itemprop="description"] p`).First().Text())
	if desc == "" {
		desc = strings.TrimSpace(doc.Find(`.description[itemprop="description"]`).First().Text())
	}
	genreZh := strings.TrimSpace(doc.Find(`.list2 p span[itemprop="category"]`).First().Text())
	return &SourceMeta{
		Provider:       "quanben",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         "Hoàn thành",
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseQuanbenTOC(doc *goquery.Document) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find("ul.list3 li a").Each(func(_ int, a *goquery.Selection) {
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Quanben: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseQuanbenChapter(doc *goquery.Document) (string, error) {
	body := extractSelectionBody(doc.Find("#content"))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Quanben: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (quanbenProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://quanben.io/n/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseQuanbenMetadata(doc, extID)
}

func (quanbenProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://quanben.io/n/%s/list.html", extID))
	if err != nil {
		return nil, fmt.Errorf("Quanben mục lục: %w", err)
	}
	return parseQuanbenTOC(doc)
}

func (quanbenProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://quanben.io/n/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseQuanbenChapter(doc)
}

// ===================== 12. CZBOOKS (小说狂人 - Traditional -> Simplified) =====================

type czbooksProvider struct{}

func (czbooksProvider) ID() string { return "czbooks" }

func parseCzbooksMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://czbooks.net/n/%s", extID)
	rawTitle := TradToSimp(strings.TrimSpace(doc.Find(".novel-detail .info h1.title").First().Text()))
	if rawTitle == "" {
		rawTitle = TradToSimp(strings.TrimSpace(doc.Find("h1.title").First().Text()))
	}
	rawTitle = strings.Trim(rawTitle, "《》 ")
	if rawTitle == "" {
		return nil, validation("CZBooks: không đọc được tên truyện.")
	}
	rawAuthor := TradToSimp(strings.TrimSpace(doc.Find(".novel-detail .info .author a").First().Text()))
	coverURL := resolveAbsURL(pageURL, doc.Find(".novel-detail .thumbnail img").First().AttrOr("src", ""))
	desc := TradToSimp(strings.TrimSpace(doc.Find(".novel-detail .description").First().Text()))
	genreZh := TradToSimp(strings.TrimSpace(doc.Find(".novel-detail .state a, .novel-detail .hashtag a").First().Text()))
	statusZh := TradToSimp(strings.TrimSpace(doc.Find(".novel-detail .state").Text()))
	status := "Đang ra"
	if strings.Contains(statusZh, "完结") || strings.Contains(statusZh, "全本") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "czbooks",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseCzbooksTOC(doc *goquery.Document) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find("#chapter-list li:not(.volume) a").Each(func(_ int, a *goquery.Selection) {
		chID := extractChapterIDFromHref(a.AttrOr("href", ""))
		if chID == "" || seen[chID] {
			return
		}
		t := TradToSimp(strings.TrimSpace(a.Text()))
		if t == "" {
			return
		}
		seen[chID] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    chID,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("CZBooks: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseCzbooksChapter(doc *goquery.Document) (string, error) {
	body := cleanAudioChapterText(TradToSimp(extractSelectionBody(doc.Find(".chapter-detail .content"))))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("CZBooks: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (czbooksProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://czbooks.net/n/%s", extID))
	if err != nil {
		return nil, err
	}
	return parseCzbooksMetadata(doc, extID)
}

func (czbooksProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://czbooks.net/n/%s", extID))
	if err != nil {
		return nil, fmt.Errorf("CZBooks mục lục: %w", err)
	}
	return parseCzbooksTOC(doc)
}

func (czbooksProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://czbooks.net/n/%s/%s", extID, chExtID)
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseCzbooksChapter(doc)
}

// ===================== 13. JJWXC (晋江文学城 - Official Android CDN JSON API) =====================

type jjwxcProvider struct{}

func (jjwxcProvider) ID() string { return "jjwxc" }

var reJJWXCEntities = regexp.MustCompile(`&lt;br\s*/?&gt;|<br\s*/?>`)

func parseJJWXCMetadataJSON(raw []byte, extID string) (*SourceMeta, error) {
	var payload struct {
		NovelName         string          `json:"novelName"`
		AuthorName        string          `json:"authorName"`
		NovelClass        string          `json:"novelClass"`
		NovelCover        string          `json:"novelCover"`
		LocalImg          string          `json:"localImg"`
		NovelIntro        string          `json:"novelIntro"`
		NovelChapterCount json.RawMessage `json:"novelChapterCount"`
		NovelStep         json.RawMessage `json:"novelStep"`
		IsVIP             json.RawMessage `json:"isVip"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("JJWXC JSON: %w", err)
	}
	rawTitle := strings.TrimSpace(payload.NovelName)
	if rawTitle == "" {
		return nil, validation("JJWXC: không đọc được tên truyện.")
	}
	coverURL := strings.TrimSpace(payload.NovelCover)
	if coverURL == "" {
		coverURL = strings.TrimSpace(payload.LocalImg)
	}
	coverURL = resolveAbsURL("https://www.jjwxc.net/", coverURL)

	desc := html.UnescapeString(reJJWXCEntities.ReplaceAllString(payload.NovelIntro, "\n"))
	desc = strings.TrimSpace(reHTMLTags.ReplaceAllString(desc, ""))

	chCount, _ := strconv.Atoi(strings.Trim(strings.TrimSpace(string(payload.NovelChapterCount)), `"`))
	step := strings.Trim(strings.TrimSpace(string(payload.NovelStep)), `"`)
	status := "Đang ra"
	if step == "2" {
		status = "Hoàn thành"
	}
	isVIP := strings.Trim(strings.TrimSpace(string(payload.IsVIP)), `"`)
	health := "active"
	healthNote := "API CDN chính chủ JJWXC (miễn phí toàn bộ hoặc các chương đầu)."
	if isVIP == "1" || isVIP == "true" {
		health = "vip_only"
		healthNote = "Nguồn chính chủ JJWXC (miễn phí các chương đầu, chương sau khóa VIP)."
	}
	genre := mapZhGenre(payload.NovelClass)
	if genre == "Huyền huyễn" && !strings.Contains(payload.NovelClass, "玄幻") {
		if strings.Contains(payload.NovelClass, "纯爱") || strings.Contains(payload.NovelClass, "衍生") {
			genre = "Đam mỹ, đồng nhân"
		} else {
			genre = "Ngôn tình"
		}
	}
	return &SourceMeta{
		Provider:       "jjwxc",
		ExternalID:     extID,
		SourceURL:      fmt.Sprintf("https://www.jjwxc.net/onebook.php?novelid=%s", extID),
		OriginalTitle:  rawTitle,
		OriginalAuthor: strings.TrimSpace(payload.AuthorName),
		Genre:          genre,
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		ChapterCount:   chCount,
		Health:         health,
		HealthNote:     healthNote,
	}, nil
}

func parseJJWXCTOCJSON(raw []byte) ([]TOCEntry, error) {
	var payload struct {
		ChapterList []struct {
			ChapterID   json.RawMessage `json:"chapterid"`
			ChapterName string          `json:"chaptername"`
			ChapterType json.RawMessage `json:"chaptertype"`
			IsVIP       json.RawMessage `json:"isvip"`
		} `json:"chapterlist"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("JJWXC TOC JSON: %w", err)
	}
	out := make([]TOCEntry, 0, len(payload.ChapterList))
	for _, c := range payload.ChapterList {
		ctype := strings.Trim(strings.TrimSpace(string(c.ChapterType)), `"`)
		if ctype == "1" {
			// Volume header row, not a chapter
			continue
		}
		cid := strings.Trim(strings.TrimSpace(string(c.ChapterID)), `"`)
		if cid == "" {
			continue
		}
		t := strings.TrimSpace(c.ChapterName)
		if t == "" {
			t = fmt.Sprintf("第%d章", len(out)+1)
		}
		vipFlag := strings.Trim(strings.TrimSpace(string(c.IsVIP)), `"`)
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    cid,
			OriginalTitle: cut(t, 250),
			IsVIP:         vipFlag == "1" || vipFlag == "true",
		})
	}
	if len(out) == 0 {
		return nil, validation("JJWXC: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseJJWXCChapterJSON(raw []byte) (string, error) {
	var payload struct {
		Content string          `json:"content"`
		IsVIP   json.RawMessage `json:"isvip"`
		Message string          `json:"message"`
		Code    json.RawMessage `json:"code"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("JJWXC chapter JSON: %w", err)
	}
	vipFlag := strings.Trim(strings.TrimSpace(string(payload.IsVIP)), `"`)
	if vipFlag == "1" || vipFlag == "true" {
		return "", errVIPChapter
	}
	text := html.UnescapeString(reJJWXCEntities.ReplaceAllString(payload.Content, "\n"))
	text = reHTMLTags.ReplaceAllString(text, "")
	body := cleanAudioChapterText(text)
	if strings.Contains(payload.Message, "VIP") || strings.Contains(payload.Message, "购买") || strings.Contains(payload.Message, "登录") || strings.Contains(payload.Message, "解锁") {
		return "", errVIPChapter
	}
	if utf8.RuneCountInString(body) < 10 {
		if payload.Message != "" {
			return "", validation("JJWXC: " + payload.Message)
		}
		return "", errVIPChapter
	}
	return body, nil
}

func (jjwxcProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	apiURL := fmt.Sprintf("https://app-cdn.jjwxc.net/androidapi/novelbasicinfo?novelId=%s", extID)
	raw, code, err := httpGetBytes(ctx, apiURL, "https://www.jjwxc.net/")
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("JJWXC HTTP %d", code)
	}
	return parseJJWXCMetadataJSON(raw, extID)
}

func (jjwxcProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	apiURL := fmt.Sprintf("https://app-cdn.jjwxc.net/androidapi/chapterList?novelId=%s&more=0&whole=1", extID)
	raw, code, err := httpGetBytes(ctx, apiURL, "https://www.jjwxc.net/")
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("JJWXC TOC HTTP %d", code)
	}
	return parseJJWXCTOCJSON(raw)
}

func (jjwxcProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	apiURL := fmt.Sprintf("https://app-cdn.jjwxc.net/androidapi/chapterContent?novelId=%s&chapterId=%s", extID, chExtID)
	raw, code, err := httpGetBytes(ctx, apiURL, "https://www.jjwxc.net/")
	if err != nil {
		return "", err
	}
	if code != 200 {
		return "", fmt.Errorf("JJWXC chapter HTTP %d", code)
	}
	return parseJJWXCChapterJSON(raw)
}
