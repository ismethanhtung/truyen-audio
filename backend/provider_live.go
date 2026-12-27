package main

import (
	"context"
	"encoding/json"
	"errors"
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

var (
	errVIPChapter    = errors.New("chương VIP trên nguồn này")
	rePTChapterHref  = regexp.MustCompile(`^\d+\.html$`)
	rePTBodyExtract  = regexp.MustCompile(`(?is)&nbsp;&nbsp;&nbsp;&nbsp;(.*?)(?:<div\s+class="bottomlink"|<script|</div>|<table)`)
	rePTAdNoise      = regexp.MustCompile(`(?i)(?:飘天文学|piaotia\.com|ptwxz\.com|求月票|求推荐票|一秒记住|手机用户请浏览)[^\n]*`)
	reWhitespaceLine = regexp.MustCompile(`\n{3,}`)
)

func httpGetBytes(ctx context.Context, rawURL, referer string) ([]byte, int, error) {
	client := &http.Client{Transport: sourceTransport, Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return b, resp.StatusCode, err
}

// ===================== 1. PTWXZ (Phiêu Thiên) =====================

type ptwxzProvider struct{}

func (ptwxzProvider) ID() string { return "ptwxz" }

func (ptwxzProvider) resolveDir(extID, rawURL string) string {
	if m := ptwxzPattern.FindStringSubmatch(strings.TrimPrefix(rawURL, "https://www.ptwxz.com")); m != nil {
		return m[1]
	}
	if p, ok := ParseNovelURL(rawURL); ok && p.DirPrefix != "" {
		return p.DirPrefix
	}
	return ptwxzDirFromID(extID)
}

func (p ptwxzProvider) FetchMetadata(ctx context.Context, extID, rawURL string) (*SourceMeta, error) {
	dir := p.resolveDir(extID, rawURL)
	infoURL := fmt.Sprintf("https://www.ptwxz.com/bookinfo/%s/%s.html", dir, extID)
	fetchURL := fmt.Sprintf("https://www.piaotia.com/bookinfo/%s/%s.html", dir, extID)
	doc, err := fetchExternalDoc(ctx, fetchURL)
	if err != nil {
		return nil, err
	}
	rawTitle := strings.TrimSpace(doc.Find("h1").First().Text())
	if rawTitle == "" {
		return nil, validation("PTWXZ: không đọc được tên truyện.")
	}
	var rawAuthor, genreZh, statusZh, desc, coverURL string
	var wordCount, sourceLikes, sourcePop int64
	doc.Find("td").Each(func(_ int, td *goquery.Selection) {
		t := strings.TrimSpace(td.Text())
		if strings.Contains(t, "作") && strings.Contains(t, "者：") && rawAuthor == "" {
			if _, after, ok := strings.Cut(t, "者："); ok {
				rawAuthor = strings.TrimSpace(after)
			}
		}
		if strings.Contains(t, "类") && strings.Contains(t, "别：") && genreZh == "" {
			if _, after, ok := strings.Cut(t, "别："); ok {
				genreZh = strings.TrimSpace(after)
			}
		}
		if (strings.Contains(t, "文章状态：") || strings.Contains(t, "连载状态：")) && statusZh == "" {
			if _, after, ok := strings.Cut(t, "状态："); ok {
				statusZh = strings.TrimSpace(after)
			}
		}
		if strings.Contains(t, "全文长度：") && wordCount == 0 {
			if _, after, ok := strings.Cut(t, "全文长度："); ok {
				wordCount = parseChineseCount(after)
			}
		}
		if strings.Contains(t, "收藏数：") && sourceLikes == 0 {
			if _, after, ok := strings.Cut(t, "收藏数："); ok {
				sourceLikes = parseChineseCount(after)
			}
		}
		if strings.Contains(t, "总推荐数：") && sourcePop == 0 {
			if _, after, ok := strings.Cut(t, "总推荐数："); ok {
				sourcePop = parseChineseCount(after)
			}
		}
	})
	doc.Find("img").Each(func(_ int, img *goquery.Selection) {
		src := strings.TrimSpace(img.AttrOr("src", ""))
		if strings.Contains(src, "/files/article/image/") && coverURL == "" {
			if strings.HasPrefix(src, "/") {
				coverURL = "https://www.piaotia.com" + src
			} else {
				coverURL = strings.Replace(src, "http://", "https://", 1)
			}
		}
	})
	if coverURL == "" {
		coverURL = fmt.Sprintf("https://www.piaotia.com/files/article/image/%s/%s/%ss.jpg", dir, extID, extID)
	}
	// Description is inside the td containing "内容简介："
	doc.Find("td").Each(func(_ int, td *goquery.Selection) {
		t := strings.TrimSpace(td.Text())
		if strings.Contains(t, "内容简介：") && desc == "" {
			if _, after, ok := strings.Cut(t, "内容简介："); ok {
				after = strings.Split(after, "各位书友")[0]
				desc = strings.TrimSpace(after)
			}
		}
	})
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:         "ptwxz",
		ExternalID:       extID,
		SourceURL:        infoURL,
		OriginalTitle:    rawTitle,
		OriginalAuthor:   rawAuthor,
		Genre:            mapZhGenre(genreZh),
		Status:           status,
		Description:      cut(desc, 3000),
		CoverURL:         coverURL,
		WordCount:        wordCount,
		SourceLikes:      sourceLikes,
		SourcePopularity: sourcePop,
		Health:           "active",
	}, nil
}

func (p ptwxzProvider) FetchTOC(ctx context.Context, extID, rawURL string) ([]TOCEntry, error) {
	dir := p.resolveDir(extID, rawURL)
	catURL := fmt.Sprintf("https://www.piaotia.com/html/%s/%s/index.html", dir, extID)
	doc, err := fetchExternalDoc(ctx, catURL)
	if err != nil {
		return nil, fmt.Errorf("PTWXZ mục lục: %w", err)
	}
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find(".centent a[href], li a[href]").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		if !rePTChapterHref.MatchString(href) || seen[href] {
			return
		}
		t := strings.TrimSpace(a.Text())
		if t == "" {
			return
		}
		seen[href] = true
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    href,
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("PTWXZ: không tìm thấy danh sách chương.")
	}
	return out, nil
}

func (p ptwxzProvider) FetchChapter(ctx context.Context, extID, rawURL, chExtID string) (string, error) {
	dir := p.resolveDir(extID, rawURL)
	catURL := fmt.Sprintf("https://www.piaotia.com/html/%s/%s/index.html", dir, extID)
	chURL := fmt.Sprintf("https://www.piaotia.com/html/%s/%s/%s", dir, extID, chExtID)
	rawBytes, code, err := httpGetBytes(ctx, chURL, catURL)
	if err != nil {
		return "", err
	}
	if code != 200 {
		return "", fmt.Errorf("PTWXZ HTTP %d", code)
	}
	decoded, _, derr := decode(rawBytes, "gb18030")
	if derr != nil {
		decoded = string(rawBytes)
	}
	var rawHTML string
	if bm := rePTBodyExtract.FindStringSubmatch(decoded); bm != nil {
		rawHTML = bm[1]
	} else {
		// Fallback: extract text inside #content or body
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(decoded))
		if err == nil {
			if sel := doc.Find("#content, .content"); sel.Length() > 0 {
				rawHTML, _ = sel.First().Html()
			}
		}
	}
	if rawHTML == "" {
		return "", validation("PTWXZ: không trích xuất được nội dung chương.")
	}
	body := stripTaduHTML(rawHTML)
	body = strings.TrimSpace(rePTAdNoise.ReplaceAllString(body, ""))
	body = reWhitespaceLine.ReplaceAllString(body, "\n\n")
	if utf8.RuneCountInString(body) < 10 {
		return "", validation("PTWXZ: nội dung chương quá ngắn.")
	}
	return body, nil
}

// ===================== 2. QIMAO (Thất Miêu - Official Free) =====================

type qimaoProvider struct{}

func (qimaoProvider) ID() string { return "qimao" }

func (qimaoProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://www.qimao.com/shuku/%s/", extID)
	doc, err := fetchExternalDoc(ctx, pageURL)
	if err != nil {
		return nil, err
	}
	rawTitle := strings.TrimSpace(doc.Find(".title .txt, h1.title, h1").First().Text())
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	if rawTitle == "" {
		if t := strings.TrimSpace(doc.Find("title").First().Text()); t != "" {
			rawTitle = strings.TrimSpace(strings.Split(t, "_")[0])
			rawTitle = strings.TrimSuffix(rawTitle, "全文免费阅读")
		}
	}
	if rawTitle == "" {
		return nil, validation("Qimao: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(".sub-title a, .author a, meta[property='og:novel:author']").First().Text())
	if rawAuthor == "" {
		rawAuthor = strings.TrimSpace(doc.Find("meta[property='og:novel:author']").First().AttrOr("content", ""))
	}
	rawAuthor = strings.TrimSuffix(strings.TrimSpace(rawAuthor), "著")

	genreZh := strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	if genreZh == "" {
		genreZh = strings.TrimSpace(doc.Find(".tags-wrap a").First().Text())
	}
	statusZh := strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
	if statusZh == "" {
		statusZh = strings.TrimSpace(doc.Find(".tags-wrap em, .tags-wrap span").First().Text())
	}
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	desc := strings.TrimSpace(doc.Find("p.intro, .intro-box p, .book-intro").First().Text())
	if desc == "" {
		desc = strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	}
	coverURL := strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	if coverURL == "" {
		coverURL = strings.TrimSpace(doc.Find(".wrap-pic img, .pic img").First().AttrOr("src", ""))
	}
	if strings.HasPrefix(coverURL, "//") {
		coverURL = "https:" + coverURL
	}
	// Parse Qimao factual stats cleanly without mixing metrics:
	// "409.98万字" -> WordCount, "0.1万次阅读" -> SourceViews, "2.5万累计人气值" -> SourcePopularity, "9.4分" -> Rating
	var wordCount, sourceViews, sourcePopularity int64
	var rating float64
	var chapterCount int
	var latestChapter string
	doc.Find(".statistics-wrap span, .book-data span, .data-txt span, .statistics span, .score-box, .score").Each(func(_ int, el *goquery.Selection) {
		t := strings.TrimSpace(el.Text())
		if t == "" {
			return
		}
		if wordCount == 0 && strings.Contains(t, "字") && !strings.Contains(t, "阅读") && !strings.Contains(t, "人气") {
			wordCount = parseChineseCount(t)
		}
		if sourceViews == 0 && strings.Contains(t, "次阅读") {
			sourceViews = parseChineseCount(t)
		}
		if sourcePopularity == 0 && strings.Contains(t, "人气") {
			sourcePopularity = parseChineseCount(t)
		}
		if rating == 0 && strings.Contains(t, "分") {
			rating = extractRating(t)
		}
	})
	if m := regexp.MustCompile(`作品目录\s*(\d+)\s*章`).FindStringSubmatch(doc.Text()); m != nil {
		chapterCount, _ = strconv.Atoi(m[1])
	}
	doc.Find("script").Each(func(_ int, s *goquery.Selection) {
		if latestChapter != "" {
			return
		}
		txt := s.Text()
		if m := regexp.MustCompile(`latest_chapter_title:"((?:[^"\\]|\\.)*)"`).FindStringSubmatch(txt); m != nil {
			if unq, err := strconv.Unquote(`"` + m[1] + `"`); err == nil {
				latestChapter = strings.TrimSpace(unq)
			} else {
				latestChapter = strings.TrimSpace(m[1])
			}
		}
	})
	if chapterCount == 0 && latestChapter != "" {
		chapterCount = extractChapterCountFromTitle(latestChapter)
	}
	return &SourceMeta{
		Provider:         "qimao",
		ExternalID:       extID,
		SourceURL:        pageURL,
		OriginalTitle:    rawTitle,
		OriginalAuthor:   rawAuthor,
		Genre:            mapZhGenre(genreZh),
		Status:           status,
		Description:      cut(desc, 3000),
		CoverURL:         coverURL,
		ChapterCount:     chapterCount,
		LatestChapter:    latestChapter,
		WordCount:        wordCount,
		SourceViews:      sourceViews,
		SourcePopularity: sourcePopularity,
		Rating:           rating,
		Health:           "active",
	}, nil
}

func (qimaoProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	apiURL := fmt.Sprintf("https://www.qimao.com/api/book/chapter-list?book_id=%s", extID)
	raw, code, err := httpGetBytes(ctx, apiURL, fmt.Sprintf("https://www.qimao.com/shuku/%s/", extID))
	if err == nil && code == 200 {
		var payload struct {
			Code int `json:"code"`
			Data struct {
				Chapters []struct {
					ID    json.RawMessage `json:"id"`
					Title string          `json:"title"`
					IsVIP any             `json:"is_vip"`
				} `json:"chapters"`
			} `json:"data"`
		}
		if json.Unmarshal(raw, &payload) == nil && len(payload.Data.Chapters) > 0 {
			out := make([]TOCEntry, 0, len(payload.Data.Chapters))
			for _, c := range payload.Data.Chapters {
				cid := strings.Trim(strings.TrimSpace(string(c.ID)), `"`)
				if cid == "" {
					continue
				}
				t := strings.TrimSpace(c.Title)
				if t == "" {
					t = fmt.Sprintf("第%d章", len(out)+1)
				}
				out = append(out, TOCEntry{
					Seq:           len(out) + 1,
					ExternalID:    cid,
					OriginalTitle: cut(t, 250),
				})
			}
			if len(out) > 0 {
				return out, nil
			}
		}
	}
	// Fallback: parse TOC links from HTML page
	pageURL := fmt.Sprintf("https://www.qimao.com/shuku/%s/", extID)
	doc, err := fetchExternalDoc(ctx, pageURL)
	if err != nil {
		return nil, fmt.Errorf("Qimao mục lục: %w", err)
	}
	reQimaoCh := regexp.MustCompile(`/shuku/` + regexp.QuoteMeta(extID) + `-(\d+)/?`)
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find("a[href*='/shuku/" + extID + "-']").Each(func(_ int, a *goquery.Selection) {
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reQimaoCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		seen[m[1]] = true
		t := strings.TrimSpace(a.Text())
		if t == "" {
			t = fmt.Sprintf("第%d章", len(out)+1)
		}
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
		})
	})
	if len(out) == 0 {
		return nil, validation("Qimao: không lấy được danh sách chương.")
	}
	return out, nil
}

func (qimaoProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://www.qimao.com/shuku/%s-%s/", extID, chExtID)
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", fmt.Errorf("Qimao chương: %w", err)
	}
	var lines []string
	sel := doc.Find(".article p, #chapter-content p, article p")
	if sel.Length() == 0 {
		sel = doc.Find(".chapter-detail p, .read-content p")
	}
	sel.Each(func(_ int, p *goquery.Selection) {
		line := strings.TrimSpace(strings.TrimLeft(p.Text(), "\u3000 "))
		if line != "" && !strings.Contains(line, "七猫免费小说") {
			lines = append(lines, line)
		}
	})
	body := strings.Join(lines, "\n\n")
	if utf8.RuneCountInString(body) < 10 {
		return "", errVIPChapter
	}
	return body, nil
}

// ===================== 3. TADU (Tháp Độc - Official Free) =====================

type taduProvider struct{}

func (taduProvider) ID() string { return "tadu" }

func (taduProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	pageURL := "https://www.tadu.com/book/" + extID
	var rawTitle, rawAuthor, desc, coverURL, genreZh, statusZh string
	var wordCount int64
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if wait(ctx, time.Duration(attempt)*700*time.Millisecond) != nil {
				return nil, ctx.Err()
			}
		}
		doc, err := fetchExternalDoc(ctx, pageURL)
		if err != nil {
			if attempt == 2 {
				return nil, err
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
		coverURL = cleanTaduCoverURL(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
		genreZh = strings.TrimSpace(doc.Find(".sortList a").First().Text())
		statusZh = strings.TrimSpace(doc.Find("meta[property='og:novel:status']").First().AttrOr("content", ""))
		if statusZh == "" {
			statusZh = strings.TrimSpace(doc.Find(".datum, .bookInfo, .condition").First().Text())
		}
		doc.Find(".datum span, .datum em, .bookInfo span").Each(func(_ int, el *goquery.Selection) {
			t := strings.TrimSpace(el.Text())
			if wordCount == 0 && strings.Contains(t, "字") {
				wordCount = parseChineseCount(t)
			}
		})
		if rawTitle != "" {
			break
		}
	}
	if rawTitle == "" {
		return nil, validation("Tadu: tạm bị giới hạn tải trang truyện, thử lại sau vài giây.")
	}
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	return &SourceMeta{
		Provider:       "tadu",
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

func (taduProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	reTaduCh := regexp.MustCompile(`^/book/` + regexp.QuoteMeta(extID) + `/\d+/?$`)
	var out []TOCEntry
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			if wait(ctx, time.Duration(attempt)*700*time.Millisecond) != nil {
				return nil, ctx.Err()
			}
		}
		catDoc, err := fetchExternalDoc(ctx, "https://www.tadu.com/book/catalogue/"+extID)
		if err != nil {
			if attempt == 2 {
				return nil, fmt.Errorf("Tadu mục lục: %w", err)
			}
			continue
		}
		out = out[:0]
		seen := map[string]bool{}
		catDoc.Find("a[href*='/book/" + extID + "/']").Each(func(_ int, a *goquery.Selection) {
			href := strings.TrimSpace(a.AttrOr("href", ""))
			if href == "" || seen[href] || !reTaduCh.MatchString(href) {
				return
			}
			seen[href] = true
			t := strings.TrimSpace(a.Text())
			if t == "" {
				t = fmt.Sprintf("第%d章", len(out)+1)
			}
			seq := len(out) + 1
			out = append(out, TOCEntry{
				Seq:           seq,
				ExternalID:    fmt.Sprintf("%d", seq),
				OriginalTitle: cut(t, 250),
			})
		})
		if len(out) > 0 {
			return out, nil
		}
	}
	return nil, validation("Tadu: không tìm thấy danh sách chương.")
}

func (taduProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	apiURL := fmt.Sprintf("https://www.tadu.com/getPartContentByCodeTable/%s/%s", extID, chExtID)
	rawBody, code, err := httpGetBytes(ctx, apiURL, fmt.Sprintf("https://www.tadu.com/book/%s", extID))
	if err != nil {
		return "", err
	}
	if code != 200 {
		return "", fmt.Errorf("Tadu HTTP %d", code)
	}
	var payload struct {
		Status int `json:"status"`
		Data   struct {
			Content string `json:"content"`
		} `json:"data"`
	}
	if json.Unmarshal(rawBody, &payload) != nil || payload.Status != 200 || payload.Data.Content == "" {
		return "", errVIPChapter
	}
	body := stripTaduHTML(payload.Data.Content)
	if utf8.RuneCountInString(body) < 10 {
		return "", errVIPChapter
	}
	return body, nil
}

// ===================== 4. ZONGHENG (Tung Hoành - Official Publisher) =====================

type zonghengProvider struct{}

func (zonghengProvider) ID() string { return "zongheng" }

func (zonghengProvider) FetchMetadata(ctx context.Context, extID, _ string) (*SourceMeta, error) {
	pageURL := fmt.Sprintf("https://book.zongheng.com/book/%s.html", extID)
	doc, err := fetchExternalDoc(ctx, pageURL)
	if err != nil {
		return nil, err
	}
	rawTitle := strings.TrimSpace(doc.Find(".book-name, h1").First().Text())
	if rawTitle == "" {
		rawTitle = strings.TrimSpace(doc.Find("meta[property='og:title']").First().AttrOr("content", ""))
	}
	if rawTitle == "" {
		return nil, validation("Zongheng: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(".au-name a, .author-name, meta[property='og:novel:author']").First().Text())
	if rawAuthor == "" {
		rawAuthor = strings.TrimSpace(doc.Find("meta[property='og:novel:author']").First().AttrOr("content", ""))
	}
	genreZh := strings.TrimSpace(doc.Find(".book-label a.label, meta[property='og:novel:category']").First().Text())
	if genreZh == "" {
		genreZh = strings.TrimSpace(doc.Find("meta[property='og:novel:category']").First().AttrOr("content", ""))
	}
	statusZh := strings.TrimSpace(doc.Find(".book-label a.state, meta[property='og:novel:status']").First().Text())
	status := "Đang ra"
	if strings.Contains(statusZh, "完") {
		status = "Hoàn thành"
	}
	desc := strings.TrimSpace(doc.Find(".book-dec p, .book-info--dec").First().Text())
	if desc == "" {
		desc = strings.TrimSpace(doc.Find("meta[property='og:description']").First().AttrOr("content", ""))
	}
	coverURL := strings.TrimSpace(doc.Find(".book-img img, meta[property='og:image']").First().AttrOr("src", ""))
	if coverURL == "" {
		coverURL = strings.TrimSpace(doc.Find("meta[property='og:image']").First().AttrOr("content", ""))
	}
	if strings.HasPrefix(coverURL, "//") {
		coverURL = "https:" + coverURL
	}
	return &SourceMeta{
		Provider:       "zongheng",
		ExternalID:     extID,
		SourceURL:      pageURL,
		OriginalTitle:  rawTitle,
		OriginalAuthor: rawAuthor,
		Genre:          mapZhGenre(genreZh),
		Status:         status,
		Description:    cut(desc, 3000),
		CoverURL:       coverURL,
		Health:         "vip_only",
		HealthNote:     "Nguồn chính chủ Zongheng (miễn phí chương đầu, các chương sau khóa VIP).",
	}, nil
}

func (zonghengProvider) FetchTOC(ctx context.Context, extID, _ string) ([]TOCEntry, error) {
	catURL := fmt.Sprintf("https://book.zongheng.com/showchapter/%s.html", extID)
	doc, err := fetchExternalDoc(ctx, catURL)
	if err != nil {
		return nil, fmt.Errorf("Zongheng mục lục: %w", err)
	}
	reZHCh := regexp.MustCompile(`/chapter/` + regexp.QuoteMeta(extID) + `/(\d+)\.html`)
	var out []TOCEntry
	seen := map[string]bool{}
	doc.Find(".chapter-list li").Each(func(_ int, li *goquery.Selection) {
		a := li.Find("a").First()
		href := strings.TrimSpace(a.AttrOr("href", ""))
		m := reZHCh.FindStringSubmatch(href)
		if m == nil || seen[m[1]] {
			return
		}
		seen[m[1]] = true
		t := strings.TrimSpace(a.Text())
		if t == "" {
			t = fmt.Sprintf("第%d章", len(out)+1)
		}
		isVIP := li.HasClass("vip") || strings.Contains(li.AttrOr("class", ""), "vip")
		out = append(out, TOCEntry{
			Seq:           len(out) + 1,
			ExternalID:    m[1],
			OriginalTitle: cut(t, 250),
			IsVIP:         isVIP,
		})
	})
	if len(out) == 0 {
		return nil, validation("Zongheng: không đọc được mục lục.")
	}
	return out, nil
}

func (zonghengProvider) FetchChapter(ctx context.Context, extID, _, chExtID string) (string, error) {
	chURL := fmt.Sprintf("https://book.zongheng.com/chapter/%s/%s.html", extID, chExtID)
	doc, err := fetchExternalDoc(ctx, chURL)
	if err != nil {
		return "", err
	}
	if doc.Find(".vip_order, .book-vip-box, .order-box").Length() > 0 {
		return "", errVIPChapter
	}
	var lines []string
	doc.Find(".content p").Each(func(_ int, p *goquery.Selection) {
		line := strings.TrimSpace(strings.TrimLeft(p.Text(), "\u3000 "))
		if line != "" {
			lines = append(lines, line)
		}
	})
	body := strings.Join(lines, "\n\n")
	if utf8.RuneCountInString(body) < 20 {
		return "", errVIPChapter
	}
	return body, nil
}

// ===================== 5. Metadata Embed Providers (TXT80 / TXT520 / ZXCS) =====================

type txt80Provider struct{}

func (txt80Provider) ID() string { return "txt80" }
func (txt80Provider) FetchMetadata(ctx context.Context, extID, rawURL string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	rawTitle := strings.TrimSpace(doc.Find("h1").First().Text())
	rawTitle = strings.TrimSpace(strings.TrimSuffix(rawTitle, "TXT下载"))
	if rawTitle == "" {
		return nil, validation("TXT80: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(".book_info a[href*='author'], .book_info li").First().Text())
	rawAuthor = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawAuthor, "作者："), "作者:"))
	desc := strings.TrimSpace(doc.Find(".book_jj, .intro").First().Text())
	cover := strings.TrimSpace(doc.Find(".book_pic img, .pic img").First().AttrOr("src", ""))
	if strings.HasPrefix(cover, "/") {
		cover = "https://www.txt80.cc" + cover
	}
	return &SourceMeta{
		Provider: "txt80", ExternalID: extID, SourceURL: rawURL,
		OriginalTitle: rawTitle, OriginalAuthor: rawAuthor, Genre: "Huyền huyễn",
		Status: "Hoàn thành", Description: cut(desc, 3000), CoverURL: cover, Health: "active",
	}, nil
}
func (txt80Provider) FetchTOC(context.Context, string, string) ([]TOCEntry, error) {
	return nil, validation("Nguồn TXT80 đọc từ gói R2 đã nhập hoặc chuyển sang nguồn PTWXZ / Qimao.")
}
func (txt80Provider) FetchChapter(context.Context, string, string, string) (string, error) {
	return "", validation("Nguồn TXT80 đọc từ gói R2 đã nhập.")
}

type txt520Provider struct{}

func (txt520Provider) ID() string { return "txt520" }
func (txt520Provider) FetchMetadata(ctx context.Context, extID, rawURL string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	rawTitle := strings.TrimSpace(doc.Find("h1").First().Text())
	rawTitle = strings.TrimSpace(reParenCount.ReplaceAllString(rawTitle, ""))
	if rawTitle == "" {
		return nil, validation("TXT520: không đọc được tên truyện.")
	}
	rawAuthor := strings.TrimSpace(doc.Find(".bookWriter span, .info span").First().Text())
	rawAuthor = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(rawAuthor, "作者："), "作者:"))
	desc := strings.TrimSpace(doc.Find("p.desc, .intro").First().Text())
	return &SourceMeta{
		Provider: "txt520", ExternalID: extID, SourceURL: rawURL,
		OriginalTitle: rawTitle, OriginalAuthor: rawAuthor, Genre: "Huyền huyễn",
		Status: "Hoàn thành", Description: cut(desc, 3000), Health: "active",
	}, nil
}
func (txt520Provider) FetchTOC(context.Context, string, string) ([]TOCEntry, error) {
	return nil, validation("Nguồn TXT520 là kho TXT trọn bộ — hãy nhập TXT hoặc chuyển sang nguồn đọc trực tiếp.")
}
func (txt520Provider) FetchChapter(context.Context, string, string, string) (string, error) {
	return "", validation("Nguồn TXT520 là kho TXT trọn bộ.")
}

type zxcsProvider struct{}

func (zxcsProvider) ID() string { return "zxcs" }
func (zxcsProvider) FetchMetadata(ctx context.Context, extID, rawURL string) (*SourceMeta, error) {
	doc, err := fetchExternalDoc(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	rawTitle := strings.TrimSpace(doc.Find("h1").First().Text())
	if rawTitle == "" {
		return nil, validation("ZXCS: không đọc được tên truyện.")
	}
	cover := strings.TrimSpace(doc.Find(".pic img, .book-img img").First().AttrOr("src", ""))
	if strings.HasPrefix(cover, "/") {
		cover = "https://www.zxcs.click" + cover
	}
	desc := strings.TrimSpace(doc.Find(".intro, .desc").First().Text())
	return &SourceMeta{
		Provider: "zxcs", ExternalID: extID, SourceURL: rawURL,
		OriginalTitle: rawTitle, Genre: "Huyền huyễn", Status: "Hoàn thành",
		Description: cut(desc, 3000), CoverURL: cover, Health: "active",
	}, nil
}
func (zxcsProvider) FetchTOC(context.Context, string, string) ([]TOCEntry, error) {
	return nil, validation("Nguồn ZXCS là kho TXT tinh hiệu — hãy nhập TXT hoặc chuyển sang nguồn đọc trực tiếp.")
}
func (zxcsProvider) FetchChapter(context.Context, string, string, string) (string, error) {
	return "", validation("Nguồn ZXCS là kho TXT tinh hiệu.")
}
