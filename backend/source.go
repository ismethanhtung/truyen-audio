package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const sourceHost = "https://www.txt80.cc"

type sourceLink struct {
	Key     string `json:"key"`
	URL     string `json:"url"`
	Section string `json:"section"`
}
type sourceInfo struct {
	sourceLink
	description, date, note string
	expected                int
}

const originSQL = `INSERT INTO source_catalog(source_id,source_number,section,title,original_title,author,original_author,status,source_status,cover_url,source_url,source_date,file_size,story_id,content_hash,original_description,expected_bytes,received_bytes,import_note,updated_at)
VALUES(?,0,'qita','','','','','','','',?,?,'',?,?,?,?,?,?,UNIX_TIMESTAMP()*1000)
ON DUPLICATE KEY UPDATE source_url=VALUES(source_url),story_id=VALUES(story_id),content_hash=VALUES(content_hash),original_description=VALUES(original_description),expected_bytes=VALUES(expected_bytes),received_bytes=VALUES(received_bytes),import_note=VALUES(import_note),updated_at=VALUES(updated_at)`

func (o sourceInfo) args(id int64, hash string, n int) []any {
	return []any{o.Key, o.URL, o.date, id, hash, o.description, o.expected, n, o.note}
}

var hosts = map[string]string{
	"html": " www.txt80.cc txt80.cc ",
	"cover": " img.txt80.cc www.txt80.cc img-tailor.11222.cn www.zxcs.click media3.tadu.com www.ptwxz.com www.piaotia.com static.zongheng.com cdn.qimao.com bookcover.yuewen.com " +
		"www.shuhaige.net shuhaige.net img.shuhaige.net uukanshu.cc www.uukanshu.cc twkan.com www.twkan.com static.twkan.com cdn.twkan.com " +
		"www.xbanxia.cc xbanxia.cc www.trxs.cc trxs.cc quanben.io www.quanben.io czbooks.net www.czbooks.net img.czbooks.net " +
		"www.jjwxc.net static.jjwxc.net i9-static.jjwxc.net s9-static.jjwxc.net ",
	"txt": " d.txt80.la d.txt80.com d.txt80.cc d.txt02.com d.txt02.cc www.txt80.cc ",
}

func hostAllowed(host, kind string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	if strings.Contains(hosts[kind], " "+host+" ") {
		return true
	}
	if kind == "cover" {
		for _, suffix := range []string{".jjwxc.net", ".twkan.com", ".czbooks.net", ".shuhaige.net", ".uukanshu.cc", ".xbanxia.cc", ".trxs.cc", ".quanben.io"} {
			if strings.HasSuffix(host, suffix) {
				return true
			}
		}
	}
	return false
}

func safeURL(raw, kind string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	base, _ := url.Parse(sourceHost)
	u, e := base.Parse(strings.TrimSpace(raw))
	if e != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || !hostAllowed(u.Hostname(), kind) {
		return ""
	}
	u.Scheme = "https"
	u.Fragment = ""
	return u.String()
}

var sourcePattern = regexp.MustCompile(`^/([a-z]+)/(?:\d{4}/\d{2}/)?(txt\d{1,10})\.html?$`)
var txt520Pattern = regexp.MustCompile(`^/([a-z]+)/(\d+)\.html?$`)
var taduPattern = regexp.MustCompile(`^/book/(\d+)/?$`)
var ptwxzPattern = regexp.MustCompile(`^/bookinfo/(\d+)/(\d+)\.html?$`)

func link(raw string) (sourceLink, bool) {
	trimmed := strings.TrimSpace(raw)
	if u, e := url.Parse(trimmed); e == nil {
		switch u.Host {
		case "www.txt520.com", "txt520.com":
			if m := txt520Pattern.FindStringSubmatch(u.Path); m != nil {
				sec := map[string]string{
					"ds": "dushi", "xuanhuan": "xuanhuan", "xiuzhen": "wuxia", "wuxia": "wuxia",
					"yanqing": "yanqing", "yq": "yanqing", "wangyou": "wangyou", "junshi": "junshi",
					"lishi": "junshi", "kehuan": "kehuan", "danmei": "danmei",
				}[m[1]]
				if sec == "" {
					sec = "qita"
				}
				return sourceLink{Key: "t520_" + m[2], URL: "https://www.txt520.com" + u.Path, Section: sec}, true
			}
		case "www.tadu.com", "tadu.com":
			if m := taduPattern.FindStringSubmatch(u.Path); m != nil {
				return sourceLink{Key: "tadu_" + m[1], URL: "https://www.tadu.com/book/" + m[1], Section: "xuanhuan"}, true
			}
		case "www.ptwxz.com", "ptwxz.com", "www.piaotia.com", "piaotia.com":
			if m := ptwxzPattern.FindStringSubmatch(u.Path); m != nil {
				return sourceLink{Key: "ptwxz_" + m[2], URL: "https://www.ptwxz.com/bookinfo/" + m[1] + "/" + m[2] + ".html", Section: "xuanhuan"}, true
			}
		case "www.zxcs.click", "zxcs.click":
			if m := txt520Pattern.FindStringSubmatch(u.Path); m != nil {
				return sourceLink{Key: "zxcs_" + m[2], URL: "https://www.zxcs.click" + u.Path, Section: "xuanhuan"}, true
			}
		}
	}
	u, e := url.Parse(safeURL(trimmed, "html"))
	if e != nil {
		return sourceLink{}, false
	}
	m := sourcePattern.FindStringSubmatch(u.Path)
	if m == nil || sections[m[1]] == "" {
		return sourceLink{}, false
	}
	return sourceLink{m[2], sourceHost + u.Path, m[1]}, true
}

var pace sync.Mutex
var nextRequest time.Time

var sourceTransport = &http.Transport{
	MaxIdleConns:        256,
	MaxIdleConnsPerHost: 32,
	IdleConnTimeout:     90 * time.Second,
}

type upstreamError int

func (e upstreamError) Error() string { return fmt.Sprintf("Nguồn trả HTTP %d", e) }
func fetch(ctx context.Context, raw, kind, referer string, strict bool) ([]byte, error) {
	target := safeURL(raw, kind)
	if target == "" {
		return nil, validation("Địa chỉ ngoài nguồn TXT80.")
	}
	pace.Lock()
	wait := time.Until(nextRequest)
	if wait < 0 {
		wait = 0
	}
	nextRequest = time.Now().Add(wait + 200*time.Millisecond)
	pace.Unlock()
	if wait > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(wait):
		}
	}
	client := http.Client{Transport: sourceTransport, Timeout: 90 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 3 || safeURL(r.URL.String(), kind) == "" || r.URL.Scheme != "https" || strict && (r.URL.Path != via[0].URL.Path || r.URL.RawQuery != "") {
			return errors.New("Chuyển hướng không hợp lệ")
		}
		return nil
	}}
	req, e := http.NewRequestWithContext(ctx, "GET", target, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Referer", referer)
	req.Header.Set("User-Agent", "ThongThaLibrary/1.0")
	resp, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, upstreamError(resp.StatusCode)
	}
	maxBytes := map[string]int64{"html": 2 << 20, "cover": 3 << 20, "txt": 56 << 20}[kind]
	data, e := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if int64(len(data)) > maxBytes {
		return nil, validation("Tệp vượt giới hạn.")
	}
	return data, e
}
func document(ctx context.Context, raw, referer string, strict bool) (*goquery.Document, error) {
	b, e := fetch(ctx, raw, "html", referer, strict)
	if e != nil {
		return nil, e
	}
	if !utf8.Valid(b) {
		text, _, err := decode(b, "auto")
		if err != nil {
			return nil, err
		}
		b = []byte(text)
	}
	doc, e := goquery.NewDocumentFromReader(bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	doc.Find("script,style,noscript,[id^=ad_]").Remove()
	doc.Find("br").ReplaceWithHtml("\n")
	return doc, nil
}
func capture(pattern, text string) string {
	m := regexp.MustCompile(pattern).FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[1])
}
func number(s string) int { n, _ := strconv.Atoi(s); return n }
func sourceStatus(s string) string {
	switch {
	case strings.Contains(s, "连载"):
		return "Đang ra"
	case strings.Contains(s, "完结") || strings.Contains(s, "完本"):
		return "Hoàn thành"
	case strings.Contains(s, "全集") || strings.Contains(s, "全本"):
		return "Nguồn ghi: trọn bộ"
	}
	return "Chưa rõ"
}
func listing(doc *goquery.Document, section string, page int) (object, error) {
	seen := map[string]bool{}
	items := []object{}
	doc.Find(".slist").Each(func(_ int, card *goquery.Selection) {
		a := card.Find("h4 a").First()
		book, ok := link(a.AttrOr("href", ""))
		if !ok || seen[book.Key] || section != "all" && book.Section != section {
			return
		}
		seen[book.Key] = true
		name := strings.TrimSpace(a.Text())
		if v := capture("^《([^》]+)》", name); v != "" {
			name = v
		}
		author := capture(`小说作者\s*[:：]\s*(.+)`, card.Find(".xm").First().Text())
		facts := card.Find(".l").First().Text()
		status := capture(`小说状态\s*[:：]\s*([^|]+)`, facts)
		img := card.Find(".pic img").First()
		items = append(items, object{"key": book.Key, "url": book.URL, "section": book.Section, "genre": sections[book.Section], "title": clean(capitalize(convert(name)), 750), "author": clean(convert(author), 480), "originalTitle": clean(name, 250), "originalAuthor": clean(author, 160), "status": sourceStatus(status), "originalStatus": clean(status, 80), "fileSize": capture(`(?i)小说大小\s*[:：]\s*([\d.]+\s*[KMG]?B)`, facts), "date": capture(`发布时间\s*[:：]\s*(\d{4}-\d\d-\d\d)`, facts), "cover": safeURL(img.AttrOr("data-src", img.AttrOr("src", "")), "cover")})
	})
	if len(items) == 0 {
		return nil, validation("Không thấy danh sách truyện.")
	}
	pager := doc.Find("#splitpage").Text()
	return object{"page": page, "section": section, "items": items, "pages": number(capture(`共\s*(\d+)\s*页`, pager)), "total": number(capture(`总数\s*(\d+)`, pager))}, nil
}
func browse(ctx context.Context, db *sql.DB, section string, page int) (object, error) {
	if section == "" {
		section = "all"
	}
	if page == 0 {
		page = 1
	}
	if sections[section] == "" || page < 1 || page > 10000 {
		return nil, validation("Trang không hợp lệ.")
	}
	target := sourceHost + "/" + section + "/"
	if page > 1 {
		target += fmt.Sprintf("index_%d.html", page)
	}
	doc, e := document(ctx, target, sourceHost+"/", true)
	if e != nil {
		return nil, e
	}
	result, e := listing(doc, section, page)
	if e != nil || db == nil {
		return result, e
	}
	for _, b := range result["items"].([]object) {
		var id int
		var note sql.NullString
		err := db.QueryRowContext(ctx, "SELECT c.story_id,COALESCE(c.import_note,'') FROM source_catalog c JOIN stories s ON s.id=c.story_id WHERE c.source_id=?", b["key"]).Scan(&id, &note)
		if err == nil {
			b["savedStory"] = id
			b["needsReview"] = note.String != ""
		} else if err != sql.ErrNoRows {
			return nil, err
		}
	}
	return result, nil
}
func details(doc *goquery.Document) (string, map[string]string, string) {
	fields := map[string]string{}
	doc.Find("dd").Each(func(_ int, x *goquery.Selection) {
		k, v, ok := strings.Cut(strings.ReplaceAll(x.Text(), "：", ":"), ":")
		if ok {
			fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	})
	box := doc.Find(".softsayxq").First()
	if body := box.Find(".cont").First(); body.Length() > 0 {
		box = body
	}
	desc := regexp.MustCompile(`声明\s*[:：]|本站声明|免责声明|(?:^|\s)(?:第\s*[0-9零〇一二三四五六七八九十百千万]+\s*[章回节卷](?:\s|[:：])|正文\s*[:：])`).Split(box.Text(), 2)[0]
	return strings.TrimSpace(doc.Find("h2").First().Text()), fields, strings.TrimSpace(desc)
}
func fetchBook(ctx context.Context, b sourceLink) (input, []part, *sourceInfo, error) {
	switch {
	case strings.HasPrefix(b.Key, "t520_"):
		return fetchTXT520Book(ctx, b)
	case strings.HasPrefix(b.Key, "tadu_"):
		return fetchTaduBook(ctx, b)
	case strings.HasPrefix(b.Key, "ptwxz_"):
		return fetchPTWXZBook(ctx, b)
	case strings.HasPrefix(b.Key, "zxcs_"):
		return input{}, nil, nil, validation("ZXCS hiện chỉ cấp link tải qua trang trung gian (116pan), chưa hỗ trợ nhập tự động trực tiếp.")
	}
	var in input
	fail := func(e error) (input, []part, *sourceInfo, error) { return in, nil, nil, e }
	doc, e := document(ctx, b.URL, sourceHost+"/", true)
	if e != nil {
		return fail(e)
	}
	title, f, desc := details(doc)
	in.OriginalTitle = title
	in.OriginalAuthor = f["小说作者"]
	in.Title = capitalize(convert(title))
	in.Author = convertAuthor(in.OriginalAuthor, 0)
	in.Genre = sections[b.Section]
	in.Description = convert(cut(desc, 10000))
	in.Status = sourceStatus(f["小说状态"])
	in.Language = "zh"
	in.Filename = b.Key + ".txt"
	download := doc.Find("a[href*='/down/txt']").First().AttrOr("href", "")
	if title == "" || in.Author == "" || download == "" {
		return fail(validation("Thiếu thông tin truyện."))
	}
	meta := &sourceInfo{sourceLink: b, description: desc, date: f["发布时间"]}
	size := strings.ToUpper(f["小说大小"])
	v, _ := strconv.ParseFloat(capture(`([\d.]+)`, size), 64)
	meta.expected = int(v * map[string]float64{"B": 1, "KB": 1024, "MB": 1048576, "GB": 1073741824}[capture(`([KMG]?B)`, size)])
	// Download cover image concurrently while fetching mirrors + TXT
	type coverRes struct {
		data []byte
		err  error
	}
	coverURL := doc.Find("img.pics3").AttrOr("src", "")
	coverCh := make(chan coverRes, 1)
	if coverURL != "" {
		go func() {
			data, err := fetch(ctx, coverURL, "cover", b.URL, false)
			coverCh <- coverRes{data, err}
		}()
	} else {
		coverCh <- coverRes{}
	}
	mirrors, e := document(ctx, download, b.URL, false)
	if e != nil {
		return fail(e)
	}
	var list []part
	var reasons []string
	for _, a := range mirrors.Find("a[href]").EachIter() {
		raw := safeURL(a.AttrOr("href", ""), "txt")
		if !strings.HasSuffix(strings.ToLower(strings.Split(raw, "?")[0]), ".txt") {
			continue
		}
		data, err := fetch(ctx, raw, "txt", safeURL(download, "html"), false)
		if err == upstreamError(429) || err == upstreamError(403) {
			return fail(err)
		}
		if err != nil {
			reasons = append(reasons, err.Error())
			continue
		}
		if len(data)*100 < meta.expected*65 {
			reasons = append(reasons, fmt.Sprintf("tệp nhỏ (%d/%d B)", len(data), meta.expected))
			continue
		}
		text, enc, err := decode(data, "auto")
		if err != nil {
			reasons = append(reasons, "decode: "+err.Error())
			continue
		}
		if utf8.RuneCountInString(text) < 100 || regexp.MustCompile(`(?i)<html|<!doctype|<script|^\s*[\[{]\s*"`).MatchString(text[:min(1024, len(text))]) {
			reasons = append(reasons, "nội dung không phải TXT")
			continue
		}
		list, err = split(text)
		if err != nil {
			return fail(err)
		}
		in.Source = data
		in.Encoding = enc
		break
	}
	if len(list) == 0 {
		msg := "Không lấy được TXT hợp lệ."
		if len(reasons) > 0 {
			msg += " (" + strings.Join(reasons, "; ") + ")"
		}
		return fail(validation(msg))
	}
	warnings := []string{}
	if desc == "" {
		warnings = append(warnings, "Thiếu mô tả")
	}
	if meta.expected == 0 || len(in.Source)*100 < meta.expected*92 || len(in.Source)*100 > meta.expected*108 {
		warnings = append(warnings, "Kiểm tra dung lượng")
	}
	previous := 0
	placeholderCount := 0
	for _, c := range list {
		if placeholder.MatchString(c.body) {
			placeholderCount++
		}
		m := heading.FindStringSubmatch(c.title)
		n := 0
		if m != nil {
			n = number(m[1] + m[2])
		}
		if (n != previous+1 || utf8.RuneCountInString(c.body) < 80) && len(warnings) < 5 {
			warnings = append(warnings, "Kiểm tra "+cut(c.title, 50))
		}
		previous = n
	}
	if placeholderCount > 0 && placeholderCount*10 > len(list) {
		return fail(validation(fmt.Sprintf("Quá nhiều chương chưa có nội dung (%d/%d).", placeholderCount, len(list))))
	}
	if placeholderCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d chương đang giữ chỗ", placeholderCount))
	}
	if coverURL != "" {
		cr := <-coverCh
		if cr.err == upstreamError(429) {
			return fail(cr.err)
		}
		if cr.err == nil && imageOK(cr.data) {
			if strings.Contains(coverURL, "txt80.cc") {
				in.Cover = cropBottomWatermark(cr.data)
			} else {
				in.Cover = cr.data
			}
		} else {
			warnings = append(warnings, "Không tải được bìa")
		}
	}
	meta.note = strings.Join(warnings, " · ")
	return in, list, meta, nil
}

// cropBottomWatermark removes the bottom ~14% watermark strip ("WWW.TXT02.COM")
// from legacy txt80 fallback covers when a clean official cover is not available.
func cropBottomWatermark(raw []byte) []byte {
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return raw
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 60 || h < 80 {
		return raw
	}
	cropH := h - (h * 14 / 100)
	dst := image.NewRGBA(image.Rect(0, 0, w, cropH))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 88}); err != nil {
		return raw
	}
	return out.Bytes()
}
