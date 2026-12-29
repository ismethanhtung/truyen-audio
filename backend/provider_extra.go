package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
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
	rawHeading := strings.TrimSpace(doc.Find(".book_info .infos h1").First().Text())
	if rawHeading == "" {
		return nil, validation("TRXS: không đọc được tên truyện.")
	}
	var chCount int
	if m := reTrxsChapterRange.FindStringSubmatch(rawHeading); m != nil {
		chCount, _ = strconv.Atoi(m[1])
	}
	rawTitle := strings.TrimSpace(reParenCount.ReplaceAllString(rawHeading, ""))
	if rawTitle == "" {
		rawTitle = rawHeading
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
		Genre:          "Đồng nhân",
		Status:         "Đang ra",
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		ChapterCount:   chCount,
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

// ===================== 11b. QUANBEN5 (全本小说网5 - Completed / Full Novels, Simplified) =====================

type quanben5Provider struct{}

func (quanben5Provider) ID() string { return "quanben5" }

func parseQuanben5Metadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.quanben5.com/n/%s/", extID)
	rawTitle := strings.TrimSpace(doc.Find(".pic_txt_list h3 span, .pic_txt_list h3, h1").First().Text())
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	if rawTitle == "" {
		return nil, validation("Quanben5: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(".pic_txt_list span.author, span[itemprop='author']").First().Text())
	coverURL := resolveAbsURL(pageURL, doc.Find(".pic_txt_list .pic img, img[itemprop='image']").First().AttrOr("src", ""))
	desc := strings.TrimSpace(doc.Find(".description p, p.description").First().Text())
	desc = strings.TrimPrefix(desc, "简")
	genreZh := strings.TrimSpace(doc.Find(".pic_txt_list .info span, span[itemprop='category']").Eq(1).Text())
	return &SourceMeta{
		Provider:       "quanben5",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: stripAuthorLabel(rawAuthor),
		Genre:          mapZhGenre(genreZh),
		Status:         "Hoàn thành",
		Description:    cut(strings.TrimSpace(desc), 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseQuanben5TOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	reHref := regexp.MustCompile(`/n/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	doc.Find("a[href*='/n/']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reHref.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Quanben5: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseQuanben5Chapter(doc *goquery.Document) (string, error) {
	body := cleanAudioChapterText(extractSelectionBody(doc.Find("#content")))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Quanben5: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (quanben5Provider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.quanben5.com/n/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseQuanben5Metadata(doc, extID)
}

func (quanben5Provider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.quanben5.com/n/%s/xiaoshuo.html", extID))
	if err != nil {
		return nil, fmt.Errorf("Quanben5 mục lục: %w", err)
	}
	return parseQuanben5TOC(doc, extID)
}

func (quanben5Provider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.quanben5.com/n/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseQuanben5Chapter(doc)
}

// ===================== 11c. TTSHU8 (天天书吧 - Pull-on-Read, Simplified) =====================

type ttshu8Provider struct{}

func (ttshu8Provider) ID() string { return "ttshu8" }

func parseTtshu8Metadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	entry, err := parseTTInfo(doc, extID)
	if err != nil {
		return nil, validation("TTShu8: không đọc được thông tin truyện.")
	}
	genreLabel := sections[entry.Section]
	if genreLabel == "" {
		genreLabel = "Khác"
	}
	// Strip appended latestCh from ephemeral description
	desc := entry.Description
	if entry.LatestChapter != "" {
		desc = strings.TrimSpace(strings.TrimSuffix(desc, entry.LatestChapter))
	}
	return &SourceMeta{
		Provider:       "ttshu8",
		ExternalID:     extID,
		SourceURL:      entry.SourceURL,
		OriginalTitle:  entry.OriginalTitle,
		OriginalAuthor: entry.OriginalAuthor,
		Genre:          genreLabel,
		Status:         entry.Status,
		Description:    cut(desc, 3000),
		CoverURL:       entry.CoverURL,
		ChapterCount:   entry.ChapterCount,
		WordCount:      entry.WordCount,
		SourceViews:    entry.SourceViews,
		SourceLikes:    entry.SourceLikes,
		LatestChapter:  entry.LatestChapter,
		Health:         "active",
	}, nil
}

func parseTtshu8TOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	dl := doc.Find("#list dl").First()
	dtCount := dl.Find("dt").Length()
	// TTShu8 #list dl has 2 <dt> headers: first is "最新章节" (reverse preview), second is "正文" (Chapter 1..N)
	skipUntilDT := 0
	if dtCount >= 2 {
		skipUntilDT = 2
	}
	seenDT := 0
	seen := map[string]bool{}
	prefix := "/book/" + extID + "/"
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
		href := strings.TrimSpace(a.AttrOr("href", ""))
		if !strings.HasPrefix(href, prefix) {
			return
		}
		chID := extractChapterIDFromHref(href)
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
		doc.Find("#list dl dd a").Each(func(_ int, a *goquery.Selection) {
			href := strings.TrimSpace(a.AttrOr("href", ""))
			if !strings.HasPrefix(href, prefix) {
				return
			}
			chID := extractChapterIDFromHref(href)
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
		return nil, validation("TTShu8: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseTtshu8Chapter(doc *goquery.Document) (string, error) {
	body := cleanAudioChapterText(extractSelectionBody(doc.Find("#content")))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("TTShu8: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (ttshu8Provider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.ttshu8.net/info/%s.html", extID))
	if err != nil {
		return nil, err
	}
	return parseTtshu8Metadata(doc, extID)
}

func (ttshu8Provider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.ttshu8.net/book/%s/", extID))
	if err != nil {
		return nil, fmt.Errorf("TTShu8 mục lục: %w", err)
	}
	return parseTtshu8TOC(doc, extID)
}

func (ttshu8Provider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.ttshu8.net/book/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseTtshu8Chapter(doc)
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

// ===================== 14. 17K (17K小说网 - Free Books & Free Chapters ONLY, Strictly Refuses VIP) =====================

type k17Provider struct{}

func (k17Provider) ID() string { return "17k" }

func parse17kMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.17k.com/book/%s.html", extID)
	rawTitle := strings.TrimSpace(doc.Find("meta[property='og:novel:book_name']").First().AttrOr("content", ""))
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find(".Info h1 a, h1").First().Text())
	}
	if rawTitle == "" {
		return nil, validation("17K: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find("meta[property='og:novel:author']").First().AttrOr("content", ""))
	if rawAuthor == "" {
		rawAuthor = strings.TrimSpace(doc.Find(".AuthorInfo .author a.name, .Info .author a").First().Text())
	}
	coverURL := resolveAbsURL(pageURL, doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	if coverURL == "" {
		coverURL = resolveAbsURL(pageURL, doc.Find(".BookLeft img.book, #bookCover img").First().AttrOr("src", ""))
	}
	coverURL = strings.Replace(coverURL, "http://cdn.static.17k.com/", "https://cdn.static.17k.com/", 1)
	desc := strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	if desc == "" {
		desc = strings.TrimSpace(doc.Find("p.intro a, p.intro").First().Text())
	}
	genreZh := strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	statusZh := strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "17k",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: stripAuthorLabel(rawAuthor),
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parse17kTOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	reCh := regexp.MustCompile(`/chapter/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	doc.Find("dl.Volume dd a[href*='/chapter/'], a[href*='/chapter/']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		span := a.Find("span.ellipsis").First()
		t := strings.TrimSpace(span.Text())
		if t == "" {
			t = strings.TrimSpace(a.Text())
		}
		if t == "" {
			return
		}
		cls := strings.ToLower(span.AttrOr("class", "") + " " + a.AttrOr("class", ""))
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
			IsVIP:         strings.Contains(cls, "vip"),
		})
	})
	if len(out) == 0 {
		return nil, validation("17K: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parse17kChapter(doc *goquery.Document) (string, error) {
	// Strictly refuse VIP / paywalled chapters (never bypass VIP/DRM)
	if doc.Find(".vipChapter, #vipChapter, .buyChapter, .vip-box").Length() > 0 {
		return "", errVIPChapter
	}
	sel := doc.Find(".readAreaBox .p").First()
	if sel.Length() == 0 {
		sel = doc.Find("div.p").First()
	}
	clone := sel.Clone()
	clone.Find("p.copy, .qrcode, .author-say, script, style").Remove()
	body := cleanAudioChapterText(extractSelectionBody(clone))
	if strings.Contains(body, "本章节为VIP") || strings.Contains(body, "请订阅后阅读") || strings.Contains(body, "需要购买本章节") {
		return "", errVIPChapter
	}
	if utf8.RuneCountInString(body) < 10 {
		return "", errVIPChapter
	}
	return body, nil
}

func (k17Provider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.17k.com/book/%s.html", extID))
	if err != nil {
		return nil, err
	}
	return parse17kMetadata(doc, extID)
}

func (k17Provider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.17k.com/list/%s.html", extID))
	if err != nil {
		return nil, fmt.Errorf("17K mục lục: %w", err)
	}
	return parse17kTOC(doc, extID)
}

func (k17Provider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.17k.com/chapter/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parse17kChapter(doc)
}

// ===================== 15. 3YWX (三月文学 - Pull-on-Read, Simplified) =====================

type ywx3Provider struct{}

func (ywx3Provider) ID() string { return "3ywx" }

func ywx3BookURL(extID, sourceURL string) string {
	if strings.Contains(sourceURL, "3ywx.com/") {
		return strings.TrimRight(sourceURL, "/") + "/"
	}
	n := parseNum(extID)
	return fmt.Sprintf("https://www.3ywx.com/%d/%s/", n/1000, extID)
}

func parse3ywxMetadata(doc *goquery.Document, extID, bookURL string) (*SourceMeta, error) {
	rawTitle := strings.TrimSpace(doc.Find("meta[property='og:novel:book_name']").First().AttrOr("content", ""))
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("h1").First().Text())
	}
	if rawTitle == "" {
		return nil, validation("3YWX: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find("meta[property='og:novel:author']").First().AttrOr("content", ""))
	coverURL := resolveAbsURL(bookURL, doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	desc := strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	genreZh := strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	statusZh := strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "3ywx",
		ExternalID:     extID,
		SourceURL:      bookURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: stripAuthorLabel(rawAuthor),
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parse3ywxTOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	reCh := regexp.MustCompile(`/\d+/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	// Prefer chapter list container; skip header latest-chapter preview link if duplicated
	sel := doc.Find("#list dd a, .book_list li a, .chapterlist dd a")
	if sel.Length() == 0 {
		sel = doc.Find("a[href$='.html']")
	}
	var raw []TOCEntry
	sel.Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		raw = append(raw, TOCEntry{ExternalID: m[1], OriginalTitle: cut(t, 250)})
	})
	// If the first item equals the last item (latest-chapter preview at top of page), drop leading preview
	if len(raw) >= 2 && raw[0].ExternalID == raw[len(raw)-1].ExternalID {
		raw = raw[1:]
	}
	for _, it := range raw {
		if seen[it.ExternalID] {
			continue
		}
		seen[it.ExternalID] = true
		it.Seq = len(out) + 1
		out = append(out, it)
	}
	if len(out) == 0 {
		return nil, validation("3YWX: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parse3ywxChapter(doc *goquery.Document) (string, error) {
	sel := doc.Find("#content, #htmlContent, #chaptercontent, .content, .showtxt").First()
	body := cleanAudioChapterText(extractSelectionBody(sel))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("3YWX: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (ywx3Provider) FetchMetadata(ctx context.Context, extID, sourceURL string) (*SourceMeta, error) {
	u := ywx3BookURL(extID, sourceURL)
	doc, err := fetchExternalDoc(ctx, u)
	if err != nil {
		return nil, err
	}
	return parse3ywxMetadata(doc, extID, u)
}

func (ywx3Provider) FetchTOC(ctx context.Context, extID, sourceURL string) ([]TOCEntry, error) {
	u := ywx3BookURL(extID, sourceURL)
	doc, err := fetchExternalDoc(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("3YWX mục lục: %w", err)
	}
	return parse3ywxTOC(doc, extID)
}

func (ywx3Provider) FetchChapter(ctx context.Context, extID, sourceURL, chExtID string) (string, error) {
	base := ywx3BookURL(extID, sourceURL)
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("%s%s.html", base, strings.TrimSuffix(chExtID, ".html")))
	if err != nil {
		return "", err
	}
	return parse3ywxChapter(doc)
}

// ===================== 16. BIQUGE365 (笔趣阁365 - Cloudflare SIN, Simplified) =====================

type biquge365Provider struct{}

func (biquge365Provider) ID() string { return "biquge365" }

var reBiquge365Ad = regexp.MustCompile(`(?m)^\s*一秒记住【笔趣阁】biquge365\.net[^\n]*\n?`)

func parseBiquge365Metadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.biquge365.net/newbook/%s/", extID)
	rawTitle := strings.TrimSpace(doc.Find(".xinxi h1, h1").First().Text())
	rawTitle = strings.Trim(rawTitle, "《》 ")
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:novel:book_name']").First().AttrOr("content", ""))
	}
	if rawTitle == "" {
		return nil, validation("Biquge365: không đọc được tên truyện.")
	}

	var author, genreZh, statusZh string
	doc.Find(".xinxi span").Each(func(_ int, s *goquery.Selection) {
		t := strings.TrimSpace(s.Text())
		if author == "" && strings.Contains(t, "作者：") {
			if _, after, ok := strings.Cut(t, "作者："); ok {
				author = strings.TrimSpace(after)
			}
		}
		if genreZh == "" && strings.Contains(t, "类型：") {
			if _, after, ok := strings.Cut(t, "类型："); ok {
				genreZh = strings.TrimSpace(after)
			}
		}
		if statusZh == "" && strings.Contains(t, "状态：") {
			if _, after, ok := strings.Cut(t, "状态："); ok {
				statusZh = strings.TrimSpace(after)
			}
		}
	})

	coverURL := ""
	if rawImg := strings.TrimSpace(doc.Find(".xinxi img, .book img, .tu img").First().AttrOr("src", "")); rawImg != "" &&
		!strings.Contains(strings.ToLower(rawImg), "zanwu") {
		coverURL = resolveAbsURL("https://www.biquge365.net/", rawImg)
	}

	desc := strings.TrimSpace(doc.Find(".xinxi .x3, div.x3").First().Text())
	desc = strings.TrimSpace(strings.TrimPrefix(desc, "简介："))

	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "biquge365",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: stripAuthorLabel(author),
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "active",
	}, nil
}

func parseBiquge365TOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	reCh := regexp.MustCompile(`/chapter/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	// ul.info holds all real chapters in exact ascending 1..N order (skips header latest preview)
	sel := doc.Find("ul.info li a[href*='/chapter/']")
	if sel.Length() == 0 {
		sel = doc.Find("a[href*='/chapter/" + extID + "/']")
	}
	sel.Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" || t == "开始阅读" {
			return
		}
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Biquge365: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseBiquge365Chapter(doc *goquery.Document) (string, error) {
	sel := doc.Find("#txt").First()
	if sel.Length() == 0 {
		sel = doc.Find("#content, .content").First()
	}
	raw := extractSelectionBody(sel)
	raw = reBiquge365Ad.ReplaceAllString(raw, "")
	body := cleanAudioChapterText(raw)
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Biquge365: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (biquge365Provider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.biquge365.net/newbook/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseBiquge365Metadata(doc, extID)
}

func (biquge365Provider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.biquge365.net/newbook/%s/", extID))
	if err != nil {
		return nil, fmt.Errorf("Biquge365 mục lục: %w", err)
	}
	return parseBiquge365TOC(doc, extID)
}

func (biquge365Provider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.biquge365.net/chapter/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseBiquge365Chapter(doc)
}

// ===================== 17. HJWZW (黃金屋 - Traditional -> Simplified, Classic Completed) =====================

type hjwzwProvider struct{}

func (hjwzwProvider) ID() string { return "hjwzw" }

var reHjwzwAd = regexp.MustCompile(`(?m)^\s*请记住本站域名[:：].*$`)
var reHjwzwAuthorText = regexp.MustCompile(`【作\s*者】\s*([^\s【\r\n]+)`)

func parseHjwzwMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://tw.hjwzw.com/Book/%s", extID)
	rawTitle := strings.TrimSpace(doc.Find("h1").First().Text())
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	rawTitle = TradToSimp(strings.TrimSpace(rawTitle))
	if rawTitle == "" {
		return nil, validation("HJWZW: không đọc được tên truyện.")
	}

	rawAuthor := strings.TrimSpace(doc.Find("a[title^='作者標簽:'], a[title^='作者标签:']").First().Text())
	if rawAuthor == "" {
		if m := reHjwzwAuthorText.FindStringSubmatch(doc.Text()); m != nil {
			rawAuthor = strings.TrimSpace(m[1])
		}
	}
	rawAuthor = TradToSimp(stripAuthorLabel(rawAuthor))

	genreZh := strings.TrimSpace(doc.Find("a[href*='/Channel/']").First().Text())
	if genreZh == "" {
		genreZh = strings.TrimSpace(doc.Find("a[href*='/List/']").First().Text())
	}

	coverURL := strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	if coverURL == "" {
		coverURL = strings.TrimSpace(doc.Find("img[src*='/images/id/']").First().AttrOr("src", ""))
	}
	if coverURL != "" {
		coverURL = resolveAbsURL("https://tw.hjwzw.com/", coverURL)
	}

	desc := strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	if desc == "" {
		if idx := strings.Index(doc.Text(), "【內容簡介】"); idx >= 0 {
			desc = strings.TrimSpace(doc.Text()[idx+len("【內容簡介】"):])
			if cutIdx := strings.Index(desc, "【"); cutIdx > 0 {
				desc = strings.TrimSpace(desc[:cutIdx])
			}
		}
	}
	desc = TradToSimp(desc)

	status := "Đang ra"
	pageText := doc.Text()
	if strings.Contains(pageText, "全本") || strings.Contains(pageText, "完結") || strings.Contains(pageText, "完结") {
		status = "Hoàn thành"
	}

	return &SourceMeta{
		Provider:       "hjwzw",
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

func parseHjwzwTOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	var out []TOCEntry
	seen := map[string]bool{}
	reCh := regexp.MustCompile(`/Book/Read/` + regexp.QuoteMeta(extID) + `,(\d+)`)
	doc.Find("a[href*='/Book/Read/']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		t := TradToSimp(strings.TrimSpace(a.Text()))
		if t == "" {
			return
		}
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("HJWZW: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseHjwzwChapter(doc *goquery.Document) (string, error) {
	var target *goquery.Selection
	doc.Find("div[style*='750px']").Each(func(_ int, d *goquery.Selection) {
		if target == nil && d.Find("p").Length() > 0 {
			target = d
		}
	})
	if target == nil {
		doc.Find("div[style*='font-size']").Each(func(_ int, d *goquery.Selection) {
			if target == nil && utf8.RuneCountInString(strings.TrimSpace(d.Text())) > 150 {
				target = d
			}
		})
	}
	if target == nil {
		return "", validation("HJWZW: không tìm thấy nội dung chương.")
	}
	// Clone / extract paragraph lines, skipping the site domain banner & top book-link line
	clone := target.Clone()
	clone.Find("a[href^='/Book/'], b, script, style").Remove()
	raw := TradToSimp(extractSelectionBody(clone))
	raw = reHjwzwAd.ReplaceAllString(raw, "")
	body := cleanAudioChapterText(raw)
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("HJWZW: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (hjwzwProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://tw.hjwzw.com/Book/%s", extID))
	if err != nil {
		return nil, err
	}
	return parseHjwzwMetadata(doc, extID)
}

func (hjwzwProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://tw.hjwzw.com/Book/Chapter/%s", extID))
	if err != nil {
		return nil, fmt.Errorf("HJWZW mục lục: %w", err)
	}
	return parseHjwzwTOC(doc, extID)
}

func (hjwzwProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://tw.hjwzw.com/Book/Read/%s,%s", extID, strings.TrimSpace(chExtID))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseHjwzwChapter(doc)
}

// ===================== 18. SHUCANG (书仓网 - Cloudflare SIN, Multi-page Chapter Stitch) =====================

type shucangProvider struct{}

func (shucangProvider) ID() string { return "shucang" }

var (
	reShucangAdTop  = regexp.MustCompile(`(?m)^\s*看书不迷路[：:]请记住本站备用域名[^\n]*\n?`)
	reShucangAdNext = regexp.MustCompile(`(?m)^\s*本章节未完[，,]请点击下一页继续阅读[。.]?\s*$`)
	reShucangAdTail = regexp.MustCompile(`(?m)^\s*喜欢[^\n]*请大家收藏[：:]\s*[\(（]?shucang\.cc[\)）]?[^\n]*$`)
)

func parseShucangMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.shucang.cc/shucang/%s/", extID)
	rawTitle := strings.TrimSpace(doc.Find("meta[property='og:novel:book_name']").First().AttrOr("content", ""))
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("#info h1, h1").First().Text())
	}
	if rawTitle == "" {
		return nil, validation("Shucang: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find("meta[property='og:novel:author']").First().AttrOr("content", ""))
	genreZh := strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	statusZh := strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	coverURL := strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	if coverURL != "" {
		coverURL = resolveAbsURL("https://www.shucang.cc/", coverURL)
	}
	desc := strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	if desc == "" {
		desc = strings.TrimSpace(doc.Find("#intro").First().Text())
	}
	latestCh := strings.TrimSpace(doc.Find("meta[property='og:novel:latest_chapter_name']").First().AttrOr("content", ""))
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "shucang",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: stripAuthorLabel(rawAuthor),
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		LatestChapter:  latestCh,
		ChapterCount:   extractChapterCountFromTitle(latestCh),
		Health:         "active",
	}, nil
}

func parseShucangTOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	reCh := regexp.MustCompile(`/shucang/` + regexp.QuoteMeta(extID) + `_(\d+)\.html`)
	dl := doc.Find("#list dl").First()
	dtCount := dl.Find("dt").Length()
	// #list dl has 2 <dt> headers: 1st is "的结局" (reversed latest 12 preview), 2nd is "章节列表" (ascending 1..N).
	skipUntilDT := 0
	if dtCount >= 2 {
		skipUntilDT = 2
	}
	var out []TOCEntry
	seen := map[string]bool{}
	dtSeen := 0
	dl.Children().Each(func(_ int, el *goquery.Selection) {
		if el.Is("dt") {
			dtSeen++
			return
		}
		if skipUntilDT > 0 && dtSeen < skipUntilDT {
			return
		}
		if !el.Is("dd") {
			return
		}
		a := el.Find("a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Shucang: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseShucangChapterPage(doc *goquery.Document, extID, chExtID string) (string, string) {
	raw := extractSelectionBody(doc.Find("#content").First())
	raw = reShucangAdTop.ReplaceAllString(raw, "")
	raw = reShucangAdNext.ReplaceAllString(raw, "")
	raw = reShucangAdTail.ReplaceAllString(raw, "")
	body := cleanAudioChapterText(raw)

	nextURL := ""
	subPrefix := fmt.Sprintf("/shucang/%s_%s_", extID, strings.TrimSuffix(chExtID, ".html"))
	doc.Find("a").Each(func(_ int, a *goquery.Selection) {
		if nextURL != "" {
			return
		}
		txt := strings.TrimSpace(a.Text())
		href := strings.TrimSpace(a.AttrOr("href", ""))
		if strings.Contains(txt, "下一页") && strings.HasPrefix(href, subPrefix) {
			nextURL = resolveAbsURL("https://www.shucang.cc/", href)
		}
	})
	return body, nextURL
}

func (shucangProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.shucang.cc/shucang/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseShucangMetadata(doc, extID)
}

func (shucangProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.shucang.cc/shucang/%s_index.html", extID))
	if err != nil {
		return nil, fmt.Errorf("Shucang mục lục: %w", err)
	}
	return parseShucangTOC(doc, extID)
}

func fetchDocWithReferer(ctx context.Context, rawURL, referer string) (*goquery.Document, error) {
	if referer == "" {
		return fetchExternalDoc(ctx, rawURL)
	}
	client := &http.Client{Transport: sourceTransport, Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("Referer", referer)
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

func (shucangProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	baseID := strings.TrimSuffix(chExtID, ".html")
	referer := fmt.Sprintf("https://www.shucang.cc/shucang/%s_index.html", extID)
	curURL := fmt.Sprintf("https://www.shucang.cc/shucang/%s_%s.html", extID, baseID)
	visited := map[string]bool{}
	var parts []string
	for page := 0; page < 10 && curURL != "" && !visited[curURL]; page++ {
		visited[curURL] = true
		doc, err := fetchDocWithReferer(ctx, curURL, referer)
		if err != nil {
			if page == 0 {
				return "", err
			}
			break
		}
		referer = curURL
		chunk, nextURL := parseShucangChapterPage(doc, extID, baseID)
		if chunk != "" {
			parts = append(parts, chunk)
		}
		curURL = nextURL
	}
	body := strings.TrimSpace(strings.Join(parts, "\n\n"))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Shucang: nội dung chương quá ngắn.")
	}
	return body, nil
}

// ===================== 19. STO55 (思兔閱讀 - Traditional -> Simplified, Cloudflare SIN) =====================

type sto55Provider struct{}

func (sto55Provider) ID() string { return "sto55" }

func sto55CoverURL(extID string) string {
	return fmt.Sprintf("https://sto55.com/files/article/image/%s/%s/%ss.jpg", ptwxzDirFromID(extID), extID, extID)
}

// stripSto55Ads removes both plain and emoji-obfuscated watermarks such as:
// "s🌶️to55.co💫m為您呈現最新的小說章節" regardless of which emojis are inserted.
func stripSto55Ads(text string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.Contains(line, "为您呈现最新的小说章节") ||
			strings.Contains(line, "思兔阅读") ||
			strings.Contains(line, "最新章节请访问") {
			continue
		}
		// Strip all non-ASCII-alphanumeric runes (emojis, symbols, punctuation) to detect obfuscated domain ads
		var asciiBuf strings.Builder
		for _, r := range line {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				if r >= 'A' && r <= 'Z' {
					r += 'a' - 'A'
				}
				asciiBuf.WriteRune(r)
			}
		}
		normASCII := asciiBuf.String()
		if strings.Contains(normASCII, "sto55com") || strings.Contains(normASCII, "sto520com") {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n\n")
}

func parseSto55Metadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://sto55.com/book/%s/", extID)
	rawTitle := strings.TrimSpace(doc.Find("h1.booktitle, h1").First().Text())
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	rawTitle = TradToSimp(rawTitle)
	if rawTitle == "" {
		return nil, validation("Sto55: không đọc được tên truyện.")
	}

	rawAuthor := TradToSimp(stripAuthorLabel(strings.TrimSpace(doc.Find(".booktag a").First().Text())))
	var genreZh string
	var wordCount int64
	doc.Find(".booktag span.blue").Each(func(_ int, s *goquery.Selection) {
		t := TradToSimp(strings.TrimSpace(s.Text()))
		if strings.Contains(t, "字") {
			if wc := parseChineseCount(t); wc > 0 {
				wordCount = wc
			}
		} else if genreZh == "" && t != "" {
			genreZh = t
		}
	})
	statusZh := TradToSimp(strings.TrimSpace(doc.Find(".booktag span.red").First().Text()))
	status := "Đang ra"
	if strings.Contains(statusZh, "完") || strings.Contains(statusZh, "全本") {
		status = "Hoàn thành"
	}

	coverURL := strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	if coverURL == "" {
		coverURL = sto55CoverURL(extID)
	} else {
		coverURL = resolveAbsURL("https://sto55.com/", coverURL)
	}

	descSel := doc.Find(".bookintro").First().Clone()
	descSel.Find("img").Remove()
	desc := TradToSimp(strings.TrimSpace(descSel.Text()))
	if desc == "" {
		desc = TradToSimp(strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", "")))
	}

	return &SourceMeta{
		Provider:       "sto55",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		WordCount:      wordCount,
		Health:         "active",
	}, nil
}

func parseSto55TOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	reCh := regexp.MustCompile(`/book/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	// #allchapter holds real ascending chapters (data-num="1"..N), cleanly excluding the header latest-chapter preview.
	sel := doc.Find("#allchapter dd a")
	if sel.Length() == 0 {
		sel = doc.Find("dl.chapterlist dd a")
	}
	var out []TOCEntry
	seen := map[string]bool{}
	sel.Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		t := TradToSimp(strings.TrimSpace(a.Text()))
		if t == "" {
			return
		}
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Sto55: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseSto55Chapter(doc *goquery.Document) (string, error) {
	sel := doc.Find("div.readcotent").First()
	if sel.Length() == 0 {
		sel = doc.Find("#content, .content").First()
	}
	if sel.Length() == 0 {
		return "", validation("Sto55: không tìm thấy nội dung chương.")
	}
	clone := sel.Clone()
	clone.Find("script, style, div").Remove()
	raw := TradToSimp(extractSelectionBody(clone))
	body := cleanAudioChapterText(stripSto55Ads(raw))
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Sto55: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (sto55Provider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://sto55.com/book/%s/", extID))
	if err != nil {
		return nil, err
	}
	return parseSto55Metadata(doc, extID)
}

func (sto55Provider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://sto55.com/book/%s/", extID))
	if err != nil {
		return nil, fmt.Errorf("Sto55 mục lục: %w", err)
	}
	return parseSto55TOC(doc, extID)
}

func (sto55Provider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://sto55.com/book/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseSto55Chapter(doc)
}

// ===================== 20. IHUABEN (话本小说官网 - 100% Official Free Platform, Simplified) =====================

type ihuabenProvider struct{}

func (ihuabenProvider) ID() string { return "ihuaben" }

var reIhuabenChapCount = regexp.MustCompile(`共\s*(\d+)\s*章`)

func parseIhuabenMetadata(doc *goquery.Document, extID string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.ihuaben.com/book/%s.html", extID)
	rawTitle := strings.TrimSpace(doc.Find("meta[property='og:novel:book_name']").First().AttrOr("content", ""))
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("h1").First().Text())
	}
	if rawTitle == "" {
		return nil, validation("Ihuaben: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find("meta[property='og:novel:author']").First().AttrOr("content", ""))
	genreZh := strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	statusZh := strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	coverURL := strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	if coverURL != "" {
		coverURL = resolveAbsURL("https://www.ihuaben.com/", coverURL)
	}
	desc := strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	latestCh := strings.TrimSpace(doc.Find("meta[property='og:novel:latest_chapter_name']").First().AttrOr("content", ""))

	chCount := 0
	if m := reIhuabenChapCount.FindStringSubmatch(doc.Text()); m != nil {
		chCount, _ = strconv.Atoi(m[1])
	}
	if chCount == 0 {
		chCount = extractChapterCountFromTitle(latestCh)
	}

	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "ihuaben",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: stripAuthorLabel(rawAuthor),
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		ChapterCount:   chCount,
		LatestChapter:  latestCh,
		Health:         "active",
	}, nil
}

func parseIhuabenTOC(doc *goquery.Document, extID string) ([]TOCEntry, error) {
	reCh := regexp.MustCompile(`/book/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find("a[href*='/book/" + extID + "/']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" || t == "开始阅读" || t == "立即阅读" {
			return
		}
		seen[m[1]] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Ihuaben: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func parseIhuabenChapter(doc *goquery.Document) (string, error) {
	sel := doc.Find("#contentsource").First()
	if sel.Length() == 0 {
		sel = doc.Find(".nbcontent, #content").First()
	}
	if sel.Length() == 0 {
		return "", validation("Ihuaben: không tìm thấy nội dung chương.")
	}
	clone := sel.Clone()
	// Strip inline paragraph comment counters (<i class="num">13</i>), scripts, styles, and hidden widgets
	clone.Find("i.num, script, style, .comment, .ad, button").Remove()
	var lines []string
	clone.Find("p").Each(func(_ int, p *goquery.Selection) {
		line := strings.TrimSpace(strings.TrimLeft(p.Text(), "\u3000 "))
		if line != "" {
			lines = append(lines, line)
		}
	})
	raw := strings.Join(lines, "\n\n")
	if utf8.RuneCountInString(raw) < 20 {
		raw = extractSelectionBody(clone)
	}
	body := cleanAudioChapterText(raw)
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("Ihuaben: nội dung chương quá ngắn.")
	}
	return body, nil
}

func (ihuabenProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.ihuaben.com/book/%s.html", extID))
	if err != nil {
		return nil, err
	}
	return parseIhuabenMetadata(doc, extID)
}

func (ihuabenProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	// /list/{extID}.html contains ALL real chapters in ascending 1..N order (unlike /book/ which caps at 49).
	doc, err := fetchExternalDoc(ctx, fmt.Sprintf("https://www.ihuaben.com/list/%s.html", extID))
	if err != nil {
		return nil, fmt.Errorf("Ihuaben mục lục: %w", err)
	}
	return parseIhuabenTOC(doc, extID)
}

func (ihuabenProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.ihuaben.com/book/%s/%s.html", extID, strings.TrimSuffix(chExtID, ".html"))
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	return parseIhuabenChapter(doc)
}
