package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/PuerkitoBio/goquery"
)

func docFromHTML(t *testing.T, raw string) *goquery.Document {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("parse html: %v", err)
	}
	return doc
}

func TestTradToSimp(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"劍來", "剑来"},
		{"詭秘之主", "诡秘之主"},
		{"鬥破蒼穹", "斗破苍穹"},
		{"歷史軍事與遊戲競技", "历史军事与游戏竞技"},
		{"Kiếm Lai - ASCII 123", "Kiếm Lai - ASCII 123"},
		{"已经是简体中文", "已经是简体中文"},
	}
	for _, tc := range cases {
		if got := TradToSimp(tc.in); got != tc.want {
			t.Errorf("TradToSimp(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if normalizeOrigTitle("《劍來》") != normalizeOrigTitle("剑来") {
		t.Fatalf("expected Traditional and Simplified titles to normalize identically")
	}
	if mapZhGenre("歷史軍事") != "Quân sự, lịch sử" {
		t.Fatalf("mapZhGenre Traditional failed: got %q", mapZhGenre("歷史軍事"))
	}
	if mapZhGenre("輕小說") != "Đồng nhân" {
		t.Fatalf("mapZhGenre Traditional light novel failed: got %q", mapZhGenre("輕小說"))
	}
	if mapZhGenre("耽美") != "Đam mỹ" {
		t.Fatalf("mapZhGenre danmei failed: got %q", mapZhGenre("耽美"))
	}
	if mapZhGenre("未知分类") != "Khác" {
		t.Fatalf("mapZhGenre unknown fallback failed: got %q", mapZhGenre("未知分类"))
	}
}

func TestCleanAudioChapterText(t *testing.T) {
	if cleanAudioChapterText("") != "" {
		t.Fatalf("expected empty output for empty input")
	}
	raw := "一秒记住【书海阁 www.shuhaige.net】，精彩小说无弹窗免费阅读！\r\n" +
		"\u3000\u3000陈平安背着剑匣走在青石路上。(求月票求推荐票)\r\n" +
		"==========\r\n" +
		"\u200b这一剑可搬山倒海。https://twkan.com/txt/51837/1\r\n" +
		"本章未完，请点击下一页继续阅读！\r\n" +
		"台湾小说网 twkan.com 最新章节\r\n" +
		"老剑条轻轻嗡鸣。\r\n"

	got := cleanAudioChapterText(raw)
	if strings.Contains(got, "shuhaige") || strings.Contains(got, "求月票") || strings.Contains(got, "本章未完") || strings.Contains(got, "twkan") || strings.Contains(got, "====") {
		t.Fatalf("ad/watermark leaked into cleaned text:\n%s", got)
	}
	want := "陈平安背着剑匣走在青石路上。\n\n这一剑可搬山倒海。\n\n老剑条轻轻嗡鸣。"
	if got != want {
		t.Fatalf("cleanAudioChapterText mismatch:\ngot:  %q\nwant: %q", got, want)
	}
}

func TestParseNovelURLNewSources(t *testing.T) {
	cases := []struct {
		raw      string
		provider string
		extID    string
		canon    string
	}{
		{"https://www.shuhaige.net/12345/", "shuhaige", "12345", "https://www.shuhaige.net/12345/"},
		{"https://m.shuhaige.net/12345/999.html", "shuhaige", "12345", "https://www.shuhaige.net/12345/"},
		{"https://uukanshu.cc/book/61647/", "uukanshu", "61647", "https://uukanshu.cc/book/61647/"},
		{"https://uukanshu.cc/book/61647.html", "uukanshu", "61647", "https://uukanshu.cc/book/61647/"},
		{"https://www.uukanshu.com/b/61647/", "uukanshu", "61647", "https://uukanshu.cc/book/61647/"},
		{"https://twkan.com/book/51837.html", "twkan", "51837", "https://twkan.com/book/51837.html"},
		{"https://twkan.com/txt/51837/987654", "twkan", "51837", "https://twkan.com/book/51837.html"},
		{"https://www.xbanxia.cc/books/234567.html", "xbanxia", "234567", "https://www.xbanxia.cc/books/234567.html"},
		{"https://www.trxs.cc/tongren/9876.html", "trxs", "9876", "https://www.trxs.cc/tongren/9876.html"},
		{"https://quanben.io/n/jianlai/", "quanben", "jianlai", "https://quanben.io/n/jianlai/"},
		{"https://quanben.io/n/jianlai/12.html", "quanben", "jianlai", "https://quanben.io/n/jianlai/"},
		{"https://czbooks.net/n/s6p9a1", "czbooks", "s6p9a1", "https://czbooks.net/n/s6p9a1"},
		{"https://www.jjwxc.net/onebook.php?novelid=456789", "jjwxc", "456789", "https://www.jjwxc.net/onebook.php?novelid=456789"},
		{"https://www.jjwxc.net/book2/456789", "jjwxc", "456789", "https://www.jjwxc.net/onebook.php?novelid=456789"},
		{"https://app-cdn.jjwxc.net/androidapi/novelbasicinfo?novelId=456789", "jjwxc", "456789", "https://www.jjwxc.net/onebook.php?novelid=456789"},
		{"https://sangtacviet.com/truyen/twkan/1/51837/", "twkan", "51837", "https://twkan.com/book/51837.html"},
		{"https://sangtacviet.com/truyen/uukanshu/1/61647/", "uukanshu", "61647", "https://uukanshu.cc/book/61647/"},
		{"https://sangtacviet.com/truyen/czbooks/1/s6p9a1/", "czbooks", "s6p9a1", "https://czbooks.net/n/s6p9a1"},
		{"https://sangtacviet.com/truyen/quanben/1/jianlai/", "quanben", "jianlai", "https://quanben.io/n/jianlai/"},
	}
	for _, tc := range cases {
		got, ok := ParseNovelURL(tc.raw)
		if !ok {
			t.Fatalf("ParseNovelURL(%q) returned ok=false", tc.raw)
		}
		if got.Provider != tc.provider || got.ExternalID != tc.extID || got.CanonicalURL != tc.canon {
			t.Fatalf("ParseNovelURL(%q) = (%s, %s, %s), want (%s, %s, %s)",
				tc.raw, got.Provider, got.ExternalID, got.CanonicalURL, tc.provider, tc.extID, tc.canon)
		}
	}
	for _, bad := range []string{"", "   ", "not-a-url", "https://example.com/book/123"} {
		if _, ok := ParseNovelURL(bad); ok {
			t.Errorf("ParseNovelURL(%q) should fail", bad)
		}
	}
}

func TestShuhaigeParsers(t *testing.T) {
	bookHTML := `<html><head><meta property="og:novel:category" content="玄幻魔法"/><meta property="og:novel:status" content="连载中"/></head><body>
		<div id="info"><h1>剑来</h1><p>作 者：<a href="/author/1">烽火戏诸侯</a></p></div>
		<div id="fmimg"><img src="/files/article/image/1/123/123s.jpg"/></div>
		<div id="intro"><p>大千世界，无奇不有。</p></div>
		<div id="list"><dl>
			<dt>最新章节</dt>
			<dd><a href="/123/9999.html">第999章 最新重复</a></dd>
			<dt>正文卷</dt>
			<dd><a href="/123/1001.html">第一章 惊蛰</a></dd>
			<dd><a href="/123/1002.html">第二章 开门</a></dd>
		</dl></div>
	</body></html>`
	doc := docFromHTML(t, bookHTML)
	meta, err := parseShuhaigeMetadata(doc, "123")
	if err != nil {
		t.Fatal(err)
	}
	if meta.OriginalTitle != "剑来" || meta.OriginalAuthor != "烽火戏诸侯" || meta.Genre != "Huyền huyễn" || !strings.HasPrefix(meta.CoverURL, "https://www.shuhaige.net/") {
		t.Fatalf("unexpected shuhaige meta: %+v", meta)
	}
	toc, err := parseShuhaigeTOC(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(toc) != 2 || toc[0].ExternalID != "1001" || toc[1].ExternalID != "1002" {
		t.Fatalf("expected 2 chapters after second <dt>, got %+v", toc)
	}

	chDoc := docFromHTML(t, `<div id="content"><p>一秒记住书海阁 www.shuhaige.net</p><p>陈平安走出泥瓶巷，抬头看天。</p><p>春风拂面而来，柳絮纷飞。</p></div>`)
	body, err := parseShuhaigeChapter(chDoc)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "shuhaige") || !strings.Contains(body, "陈平安走出泥瓶巷") {
		t.Fatalf("unexpected shuhaige chapter body: %q", body)
	}
}

func TestUukanshuParsers(t *testing.T) {
	bookHTML := `<html><body>
		<h1 class="booktitle">劍來</h1>
		<div class="booktag"><a class="red">烽火戲諸侯</a><span class="blue">完結</span></div>
		<div class="bookcover"><img src="/cover/61647.jpg"/></div>
		<p class="bookintro">大千世界，無奇不有。</p>
		<div id="list-chapterAll"><dl><dd><a href="/book/61647/101.html">第一章 驚蟄</a></dd></dl></div>
	</body></html>`
	doc := docFromHTML(t, bookHTML)
	meta, err := parseUukanshuMetadata(doc, "61647")
	if err != nil {
		t.Fatal(err)
	}
	if meta.OriginalTitle != "剑来" || meta.OriginalAuthor != "烽火戏诸侯" || meta.Status != "Hoàn thành" {
		t.Fatalf("unexpected uukanshu meta (Trad->Simp): %+v", meta)
	}
	toc, err := parseUukanshuTOC(doc)
	if err != nil || len(toc) != 1 || toc[0].ExternalID != "101" || toc[0].OriginalTitle != "第一章 惊蛰" {
		t.Fatalf("unexpected uukanshu toc: %+v err=%v", toc, err)
	}
	chDoc := docFromHTML(t, `<div class="readcotent"><p>UU看書 uukanshu.cc</p><p>陳平安說道：這把劍很重，我們走吧。</p></div>`)
	body, err := parseUukanshuChapter(chDoc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "陈平安说道：这把剑很重，我们走吧。") || strings.Contains(body, "uukanshu") {
		t.Fatalf("unexpected uukanshu chapter body: %q", body)
	}

	// Regression: og:novel:status in <meta content="..."> when .booktag span.blue is absent
	metaOnlyDoc := docFromHTML(t, `<html><head><meta property="og:novel:status" content="完結"/></head><body><h1 class="booktitle">劍來</h1></body></html>`)
	metaOnly, err := parseUukanshuMetadata(metaOnlyDoc, "61647")
	if err != nil || metaOnly.Status != "Hoàn thành" {
		t.Fatalf("expected Hoàn thành from meta[og:novel:status], got %+v err=%v", metaOnly, err)
	}
}

func TestTwkanParsers(t *testing.T) {
	bookHTML := `<html><body>
		<div class="booknav2">
			<h1><a href="/book/51837.html">詭秘之主</a></h1>
			<p>作者：<a href="/author/1">愛潛水的烏賊</a></p>
			<p>分類：<a href="/novels/class/3_1.html">玄幻奇幻</a> | 完結</p>
		</div>
		<div class="bookimg2"><div class="bookcover"><img src="//cdn.twkan.com/cover/51837.jpg"/></div></div>
		<div id="tab_info"><div class="navtxt"><p>蒸汽與機械的浪潮中，誰能觸及非凡？</p></div></div>
	</body></html>`
	meta, err := parseTwkanMetadata(docFromHTML(t, bookHTML), "51837")
	if err != nil {
		t.Fatal(err)
	}
	if meta.OriginalTitle != "诡秘之主" || meta.OriginalAuthor != "爱潜水的乌贼" || meta.CoverURL != "https://cdn.twkan.com/cover/51837.jpg" {
		t.Fatalf("unexpected twkan meta: %+v", meta)
	}
	tocDoc := docFromHTML(t, `<div id="allchapter"><ul><li><a href="/txt/51837/8881">第一章 緋紅</a></li></ul></div>`)
	toc, err := parseTwkanTOC(tocDoc, "51837")
	if err != nil || len(toc) != 1 || toc[0].ExternalID != "8881" || toc[0].OriginalTitle != "第一章 绯红" {
		t.Fatalf("unexpected twkan toc: %+v err=%v", toc, err)
	}
	chDoc := docFromHTML(t, `<div id="txtcontent0"><div class="txtad">廣告橫幅</div><p>痛！好痛！周明瑞睜開雙眼。</p></div>`)
	body, err := parseTwkanChapter(chDoc)
	if err != nil || strings.Contains(body, "广告") || !strings.Contains(body, "周明瑞睁开双眼") {
		t.Fatalf("unexpected twkan body: %q err=%v", body, err)
	}

	// Regression: mixed <br> body + single footer <p> must NOT drop the <br>-separated chapter text
	mixedDoc := docFromHTML(t, `<div id="txtcontent0">第一章 緋紅<br/><br/>痛！好痛！周明瑞睜開雙眼，看著陌生房間。<br/><br/>桌上擺著一本筆記。<p class="tip">本章完</p></div>`)
	mixedBody, err := parseTwkanChapter(mixedDoc)
	if err != nil || !strings.Contains(mixedBody, "周明瑞睁开双眼") || !strings.Contains(mixedBody, "桌上摆着一本笔记") {
		t.Fatalf("mixed <br>+<p> chapter text was truncated: %q err=%v", mixedBody, err)
	}

	// Regression: AJAX chapterlist URL extraction
	ajaxHTML := docFromHTML(t, `<script>$.get('/ajax_novels/chapterlist/51837.html', fn);</script>`)
	if u := extractTwkanAJAXTOCURL(ajaxHTML, "51837"); u != "https://twkan.com/ajax_novels/chapterlist/51837.html" {
		t.Fatalf("unexpected twkan ajax url: %s", u)
	}
}

func TestXbanxiaTrxsQuanbenCzbooksParsers(t *testing.T) {
	// XBanxia
	xbDoc := docFromHTML(t, `<div class="book-img"><img src="/img/1.jpg"/></div>
		<div class="book-describe"><h1>難哄</h1><p>作者：<a href="/a">竹已</a></p><p>類型：現代言情</p>
		<div class="describe-html"><div id="bn-0">AD</div>久別重逢的故事。</div></div>
		<div class="book-list"><ul><li><a href="/books/100/2001.html">第1章 重逢</a></li></ul></div>`)
	xbMeta, err := parseXbanxiaMetadata(xbDoc, "100")
	if err != nil || xbMeta.OriginalTitle != "难哄" || strings.Contains(xbMeta.Description, "AD") {
		t.Fatalf("unexpected xbanxia meta: %+v err=%v", xbMeta, err)
	}
	xbTOC, err := parseXbanxiaTOC(xbDoc)
	if err != nil || len(xbTOC) != 1 || xbTOC[0].ExternalID != "2001" {
		t.Fatalf("unexpected xbanxia toc: %+v err=%v", xbTOC, err)
	}
	xbBody, err := parseXbanxiaChapter(docFromHTML(t, `<div id="nr1"><div id="bn-0">AD</div><p>桑延站在門外看著她，沉默許久。</p></div>`))
	if err != nil || strings.Contains(xbBody, "AD") || !strings.Contains(xbBody, "桑延站在门外看着她") {
		t.Fatalf("unexpected xbanxia body: %q err=%v", xbBody, err)
	}

	// TRXS
	trDoc := docFromHTML(t, `<div class="book_info"><div class="pic"><img src="/p/9.jpg"/></div>
		<div class="infos"><h1>木叶之剑豪</h1><div class="date"><a href="/a">作者甲</a></div><p>穿越火影世界的剑客。</p></div></div>
		<div class="book_list"><ul><li><a href="/tongren/9/1.html">第一章 木叶村</a></li></ul></div>`)
	trMeta, err := parseTrxsMetadata(trDoc, "9")
	if err != nil || trMeta.OriginalTitle != "木叶之剑豪" || trMeta.Genre != "Đồng nhân" {
		t.Fatalf("unexpected trxs meta: %+v err=%v", trMeta, err)
	}
	trTOC, err := parseTrxsTOC(trDoc)
	if err != nil || len(trTOC) != 1 || trTOC[0].ExternalID != "1" {
		t.Fatalf("unexpected trxs toc: %+v err=%v", trTOC, err)
	}
	trBody, err := parseTrxsChapter(docFromHTML(t, `<div class="read_chapterDetail"><div id="geniee-mid-article-thumbnails">AD</div><p>木叶历四十一年，樱花飘落满地。</p></div>`))
	if err != nil || strings.Contains(trBody, "AD") || !strings.Contains(trBody, "木叶历四十一年") {
		t.Fatalf("unexpected trxs body: %q err=%v", trBody, err)
	}

	// Quanben
	qbDoc := docFromHTML(t, `<div class="list2"><img itemprop="image" src="/c/jl.jpg"/><h3><span itemprop="name">雪中悍刀行</span></h3>
		<p><span itemprop="author">烽火戏诸侯</span><span itemprop="category">武侠仙侠</span></p></div>
		<div class="description" itemprop="description"><p>江湖是一张珠帘。</p></div>`)
	qbMeta, err := parseQuanbenMetadata(qbDoc, "xuezhong")
	if err != nil || qbMeta.OriginalTitle != "雪中悍刀行" || qbMeta.Status != "Hoàn thành" {
		t.Fatalf("unexpected quanben meta: %+v err=%v", qbMeta, err)
	}
	qbTOC, err := parseQuanbenTOC(docFromHTML(t, `<ul class="list3"><li><a href="/n/xuezhong/1.html">第一章 小二上酒</a></li></ul>`))
	if err != nil || len(qbTOC) != 1 || qbTOC[0].ExternalID != "1" {
		t.Fatalf("unexpected quanben toc: %+v err=%v", qbTOC, err)
	}
	qbBody, err := parseQuanbenChapter(docFromHTML(t, `<div id="content"><div class="ads">广告</div><p>北凉世子徐凤年策马入江湖，风雪漫天。</p></div>`))
	if err != nil || strings.Contains(qbBody, "广告") || !strings.Contains(qbBody, "徐凤年") {
		t.Fatalf("unexpected quanben body: %q err=%v", qbBody, err)
	}

	// CZBooks
	czDoc := docFromHTML(t, `<div class="novel-detail"><div class="thumbnail"><img src="//img.czbooks.net/1.jpg"/></div>
		<div class="info"><h1 class="title">《慶餘年》</h1><div class="author"><a href="/a">貓膩</a></div></div>
		<div class="description">積善之家，必有餘慶。</div></div>
		<ul id="chapter-list"><li class="volume">第一卷</li><li><a href="//czbooks.net/n/abc/c1">第一章 楔子</a></li></ul>`)
	czMeta, err := parseCzbooksMetadata(czDoc, "abc")
	if err != nil || czMeta.OriginalTitle != "庆余年" || czMeta.OriginalAuthor != "猫腻" {
		t.Fatalf("unexpected czbooks meta: %+v err=%v", czMeta, err)
	}
	czTOC, err := parseCzbooksTOC(czDoc)
	if err != nil || len(czTOC) != 1 || czTOC[0].ExternalID != "c1" {
		t.Fatalf("unexpected czbooks toc (must skip li.volume): %+v err=%v", czTOC, err)
	}
	czBody, err := parseCzbooksChapter(docFromHTML(t, `<div class="chapter-detail"><div class="content">范閒醒來時，窗外陽光正好照進屋內。</div></div>`))
	if err != nil || !strings.Contains(czBody, "范闲醒来时") {
		t.Fatalf("unexpected czbooks body: %q err=%v", czBody, err)
	}
}

func TestJJWXCJSONParsers(t *testing.T) {
	metaJSON := []byte(`{
		"novelName": "天官赐福",
		"authorName": "墨香铜臭",
		"novelClass": "原创-纯爱-架空历史-仙侠",
		"novelCover": "https://i9-static.jjwxc.net/novelimage.php?novelid=3200611",
		"novelIntro": "为你战死是我至高无上的荣耀&lt;br/&gt;仙乐太子谢怜。",
		"novelChapterCount": "244",
		"novelStep": "2",
		"isVip": "1"
	}`)
	meta, err := parseJJWXCMetadataJSON(metaJSON, "3200611")
	if err != nil {
		t.Fatal(err)
	}
	if meta.OriginalTitle != "天官赐福" || meta.ChapterCount != 244 || meta.Status != "Hoàn thành" || meta.Health != "vip_only" || meta.Genre != "Võ hiệp, tiên hiệp" {
		t.Fatalf("unexpected jjwxc meta: %+v", meta)
	}

	tocJSON := []byte(`{"chapterlist":[
		{"chapterid":"0","chaptername":"第一卷","chaptertype":"1","isvip":"0"},
		{"chapterid":"1","chaptername":"太子悦神","chaptertype":"0","isvip":"0"},
		{"chapterid":"26","chaptername":"VIP章节","chaptertype":"0","isvip":"1"}
	]}`)
	toc, err := parseJJWXCTOCJSON(tocJSON)
	if err != nil || len(toc) != 2 || toc[0].ExternalID != "1" || toc[0].IsVIP || !toc[1].IsVIP {
		t.Fatalf("unexpected jjwxc toc: %+v err=%v", toc, err)
	}

	freeCh := []byte(`{"content":"八百年前，仙乐国太子谢怜风光无限，一朝飞升。","isvip":"0"}`)
	body, err := parseJJWXCChapterJSON(freeCh)
	if err != nil || !strings.Contains(body, "仙乐国太子谢怜") {
		t.Fatalf("unexpected jjwxc free chapter: %q err=%v", body, err)
	}

	vipCh := []byte(`{"content":"","isvip":"1","message":"请购买VIP章节"}`)
	if _, err := parseJJWXCChapterJSON(vipCh); !errors.Is(err, errVIPChapter) {
		t.Fatalf("expected errVIPChapter for JJWXC VIP chapter, got %v", err)
	}
	errCh := []byte(`{"content":"","isvip":"0","message":"系统繁忙，请稍后再试"}`)
	if _, err := parseJJWXCChapterJSON(errCh); err == nil || errors.Is(err, errVIPChapter) {
		t.Fatalf("expected non-VIP error for JJWXC server error, got %v", err)
	}
}

func TestCatalogCrawlers(t *testing.T) {
	shEntries := parseShuhaigeCatalogDoc(docFromHTML(t, `
		<div id="hotcontent"><div class="item"><img src="/c/1.jpg"/><dt><a href="/111/">剑来</a><span>烽火</span></dt></div></div>
		<div id="newscontent"><div class="l"><ul><li><span class="s2"><a href="/222/">遮天</a></span><span class="s5">辰东</span></li></ul></div></div>
	`), "xuanhuan")
	if len(shEntries) != 2 || shEntries[0].SourceID != "shuhaige_111" || shEntries[1].SourceID != "shuhaige_222" {
		t.Fatalf("unexpected shuhaige catalog entries: %+v", shEntries)
	}

	uuEntries := parseUukanshuCatalogDoc(docFromHTML(t, `<div class="bookbox"><div class="bookname"><a href="/book/333/">劍來</a></div><div class="author">作者：烽火</div></div>`), "xuanhuan")
	if len(uuEntries) != 1 || uuEntries[0].OriginalTitle != "剑来" || uuEntries[0].SourceID != "uukanshu_333" {
		t.Fatalf("unexpected uukanshu catalog entries: %+v", uuEntries)
	}

	twEntries := parseTwkanCatalogDoc(docFromHTML(t, `<ul id="article_list_content"><li><div class="newnav"><h3><a href="/book/444.html">詭秘之主</a></h3></div></li></ul>`), "xuanhuan")
	if len(twEntries) != 1 || twEntries[0].OriginalTitle != "诡秘之主" || twEntries[0].SourceID != "twkan_444" {
		t.Fatalf("unexpected twkan catalog entries: %+v", twEntries)
	}

	xbEntries := parseXbanxiaCatalogDoc(docFromHTML(t, `<div class="pop-books2"><div class="pop-book2"><a href="/books/555.html" title="難哄">難哄</a></div></div>`), "yanqing")
	if len(xbEntries) != 1 || xbEntries[0].OriginalTitle != "难哄" || xbEntries[0].SourceID != "xbanxia_555" {
		t.Fatalf("unexpected xbanxia catalog entries: %+v", xbEntries)
	}

	trEntries := parseTrxsCatalogDoc(docFromHTML(t, `<div class="books"><div class="bk"><a href="/tongren/13037.html"><div class="pic"><img src="/d/file/tongren/20261227/a.jpg"></div><div class="infos"><h3>当强度党来到斗罗(1-163)</h3><div class="booknews">作者:加厚芝士  <label class="size">1.23 MB</label> <label class="date">2026-12-27</label></div><p>简介</p></div></a></div></div>`))
	if len(trEntries) != 1 || trEntries[0].SourceID != "trxs_13037" || trEntries[0].OriginalTitle != "当强度党来到斗罗" || trEntries[0].OriginalAuthor != "加厚芝士" || trEntries[0].ChapterCount != 163 || trEntries[0].WordCount != 615000 || trEntries[0].SourceDate != "2026-12-27" || trEntries[0].CoverURL != "https://www.trxs.cc/d/file/tongren/20261227/a.jpg" {
		t.Fatalf("unexpected trxs catalog entries: %+v", trEntries)
	}

	qbEntries := parseQuanbenCatalogDoc(docFromHTML(t, `<div class="row"><div class="list2"><h3><a href="/n/daomu/">盗墓笔记</a></h3></div></div>`), "kehuan")
	if len(qbEntries) != 1 || qbEntries[0].SourceID != "quanben_daomu" {
		t.Fatalf("unexpected quanben catalog entries: %+v", qbEntries)
	}

	czEntries := parseCzbooksCatalogDoc(docFromHTML(t, `<ul class="novel-list"><li class="novel-item-wrapper"><div class="novel-item-cover-wrapper"><a href="//czbooks.net/n/xyz1"><div class="novel-item-title">慶餘年</div></a></div></li></ul>`), "junshi")
	if len(czEntries) != 1 || czEntries[0].OriginalTitle != "庆余年" || czEntries[0].SourceID != "czbooks_xyz1" {
		t.Fatalf("unexpected czbooks catalog entries: %+v", czEntries)
	}

	// Regression: PTWXZ catalog must extract book ID (8769), NOT directory prefix (8)
	ptEntries := parsePTWXZCatalogDoc(docFromHTML(t, `<table>
		<tr><td><a href="/bookinfo/8/8769.html">剑来</a></td><td>最新</td><td>烽火戏诸侯</td><td>100K</td><td>2026</td><td>连载</td></tr>
		<tr><td><a href="https://www.ptwxz.com/bookinfo/15/15432.html">诡秘之主</a></td><td>最新</td><td>爱潜水的乌贼</td><td>200K</td><td>2026</td><td>全本完结</td></tr>
	</table>`), "xuanhuan")
	if len(ptEntries) != 2 || ptEntries[0].SourceID != "ptwxz_8769" || ptEntries[0].Number != 8769 || ptEntries[0].WordCount != 50000 || ptEntries[0].ChapterCount != 0 {
		t.Fatalf("unexpected ptwxz catalog entry[0]: %+v", ptEntries)
	}
	if ptEntries[1].SourceID != "ptwxz_15432" || ptEntries[1].Status != "Hoàn thành" || ptEntries[1].WordCount != 100000 || ptEntries[1].ChapterCount != 0 || ptEntries[1].CoverURL != "https://www.piaotia.com/files/article/image/15/15432/15432s.jpg" {
		t.Fatalf("unexpected ptwxz catalog entry[1]: %+v", ptEntries[1])
	}
	if ptEntries[0].CoverURL != "https://www.piaotia.com/files/article/image/8/8769/8769s.jpg" || ptEntries[0].SourceDate != "2026" {
		t.Fatalf("unexpected ptwxz catalog cover/date[0]: %+v", ptEntries[0])
	}
	if len(ptwxzShards) != 9 || ptwxzShards[3].Path != "4" || ptwxzShards[3].Section != "junshi" || ptwxzShards[7].Path != "8" || ptwxzShards[7].Section != "tongren" {
		t.Fatalf("unexpected ptwxzShards: %+v", ptwxzShards)
	}

	// Regression: Qimao catalog parser extracts HD cover_url, source_date, NUXT latest_chapter + chapter_count, maps guanchang cleanly
	qmEntries := parseQimaoCatalogDoc(docFromHTML(t, `<html><body><ul>
		<li class="qm-cover-text-item">
			<img class="book-cover-src" src="https://cdn.wtzw.com/bookimg/public/images/cover/a3c6/test_360x480.jpg" alt="皇叔借点功德">
			<span class="s-tit"><a href="https://www.qimao.com/shuku/1803283/">皇叔借点功德</a></span>
			<a class="s-category" href="/shuku/a-2-209-a-a-a-a-click-1/">宫闱宅斗</a>
			<em class="s-status">连载中</em>
			<em class="s-words-num">594.1万字</em>
			<a class="s-author">安卿心</a>
			<em class="s-update-time">2026-12-27更新</em>
		</li>
	</ul><script>window.__NUXT__={book_id:"1803283",latest_chapter_url:"https://www.qimao.com/shuku/1803283-1793468811/",latest_chapter_title:"第2915章  叫我夫君"}</script></body></html>`), "yanqing")
	if len(qmEntries) != 1 || qmEntries[0].SourceID != "qimao_1803283" || qmEntries[0].Section != "yanqing" || qmEntries[0].CoverURL != "https://cdn.wtzw.com/bookimg/public/images/cover/a3c6/test_360x480.jpg" || qmEntries[0].SourceDate != "2026-12-27" || qmEntries[0].WordCount != 5941000 || qmEntries[0].ChapterCount != 2915 || qmEntries[0].LatestChapter != "第2915章  叫我夫君" {
		t.Fatalf("unexpected qimao catalog entry: %+v", qmEntries)
	}
	if mapQimaoCategory("官场") != "guanchang" || mapQimaoCategory("谍战特工") != "junshi" || mapQimaoCategory("衍生同人") != "tongren" {
		t.Fatalf("unexpected mapQimaoCategory results: guanchang=%q junshi=%q tongren=%q", mapQimaoCategory("官场"), mapQimaoCategory("谍战特工"), mapQimaoCategory("衍生同人"))
	}
	if len(qimaoShards) != 37 {
		t.Fatalf("expected 37 qimaoShards, got %d", len(qimaoShards))
	}
	for _, sh := range qimaoShards {
		if sh.Path == "203-315" {
			t.Fatalf("qimaoShards must never include 203-315 (官场)")
		}
	}

	// Regression: Tadu catalog parser extracts data-src cover_url (ignoring coverBg & double slash), chapter_count, word_count, status, and junshi shard
	tdEntries := parseTaduCatalogDoc(docFromHTML(t, `<ul>
		<li>
			<a href="/book/956828/" class="bookImg"><img src="https://media3.tadu.com/web_dubbo_static//assets/images/v300/coverBg.jpg" data-src="https://media3.tadu.com//2022/06/26/17/17/abc_a.jpg" /></a>
			<a href="/book/956828/" class="bookNm">傲世神荒</a>
			<a class="authorNm">待我十年后</a>
			<a class="classifyLt">武侠仙侠</a>
			<a class="updateNew">最新更新：第3385章 血战北望山（2）</a>
			<div class="condition"><span>11分钟前</span><span> 878.0万字</span><a>连载</a></div>
		</li>
	</ul>`), "xuanhuan")
	if len(tdEntries) != 1 || tdEntries[0].SourceID != "tadu_956828" || tdEntries[0].Section != "wuxia" || tdEntries[0].CoverURL != "https://media3.tadu.com/2022/06/26/17/17/abc_a.jpg" || tdEntries[0].ChapterCount != 3385 || tdEntries[0].WordCount != 8780000 || tdEntries[0].Status != "Đang ra" {
		t.Fatalf("unexpected tadu catalog entry: %+v", tdEntries)
	}
	if len(taduShards) != 28 {
		t.Fatalf("expected 28 taduShards, got %d", len(taduShards))
	}
	var hasJunshi108, hasJunshi113 bool
	for _, sh := range taduShards {
		parts := strings.Split(sh.Path, "-")
		if len(parts) != 3 || (parts[1] != "a" && parts[1] != "t" && parts[1] != "f") {
			t.Fatalf("invalid tadu shard status slot: %+v", sh)
		}
		if parts[2] == "79" {
			t.Fatalf("taduShards should exclude Published channel 79: %+v", sh)
		}
		if parts[0] == "108" && sh.Section == "junshi" {
			hasJunshi108 = true
		}
		if parts[0] == "113" && sh.Section == "junshi" {
			hasJunshi113 = true
		}
	}
	if !hasJunshi108 || !hasJunshi113 {
		t.Fatalf("expected taduShards to include 108 and 113 as junshi")
	}

	// Regression: UUkanshu catalog parser extracts .cat a (latestCh + chapterCount), all 3 .author divs (author, wordCount, views), and cover_url pattern
	uuFullEntries := parseUukanshuCatalogDoc(docFromHTML(t, `
		<div class="bookbox"><div class="p10"><div class="bookinfo">
			<h4 class="bookname"><a href="https://uukanshu.cc/book/27325/">開局自曝系統</a></h4>
			<div class="author">作者：關山難越</div>
			<div class="author">字數：2415948</div>
			<div class="author">閱讀量：4104</div>
			<div class="cat"><span>更新到：</span><a href="https://uukanshu.cc/book/27325/18268710.html">第760章 姜天一的禁忌！</a></div>
			<div class="update"><span>簡介：</span>測試簡介</div>
		</div></div></div>`), "xuanhuan")
	if len(uuFullEntries) != 1 || uuFullEntries[0].SourceID != "uukanshu_27325" || uuFullEntries[0].OriginalTitle != "开局自曝系统" || uuFullEntries[0].OriginalAuthor != "关山难越" || uuFullEntries[0].WordCount != 2415948 || uuFullEntries[0].SourceViews != 4104 || uuFullEntries[0].ChapterCount != 760 || uuFullEntries[0].CoverURL != "https://image.uukanshu.cc/27/27325/27325s.jpg" {
		t.Fatalf("unexpected uukanshu catalog entry: %+v", uuFullEntries)
	}
	if len(uukanshuShards) != 11 || uukanshuShards[4].Section != "kehuan" || uukanshuShards[5].Section != "wangyou" || uukanshuShards[7].Section != "yanqing" || uukanshuShards[8].Section != "tongren" || uukanshuShards[10].Path != "quanben" {
		t.Fatalf("unexpected uukanshuShards: %+v", uukanshuShards)
	}
	// Regression: extractChapterCountFromTitle matches "486梵天地狱变" / "273大结局" without matching years like "2026年总结"
	if got := extractChapterCountFromTitle("486梵天地狱变（大结局）"); got != 486 {
		t.Fatalf("expected 486, got %d", got)
	}
	if got := extractChapterCountFromTitle("273大结局（3）"); got != 273 {
		t.Fatalf("expected 273, got %d", got)
	}
	if got := extractChapterCountFromTitle("2026年年度总结"); got != 0 {
		t.Fatalf("expected 0 for year string, got %d", got)
	}

	// Regression: Quanben5 catalog parser + live reader provider (TOC + chapter) + 16 shards including 13/14 junshi
	qb5Entries := parseQuanben5CatalogDoc(docFromHTML(t, `
		<div class="pic_txt_list">
			<div class="pic"><img src="https://img.c0m.io/quanben5.com/upload/book_images/1/5.jpg" alt="异世邪君" /></div>
			<h3><a href="/n/yishixiejun/"><span>异世邪君</span></a></h3>
			<p class="info">作者: <span class="author">风凌天下</span></p>
			<p class="description"><span class="read_ico">简</span>世间毁誉，世人冷眼</p>
		</div>`), "xuanhuan")
	if len(qb5Entries) != 1 || qb5Entries[0].SourceID != "quanben5_yishixiejun" || qb5Entries[0].OriginalTitle != "异世邪君" || qb5Entries[0].OriginalAuthor != "风凌天下" || qb5Entries[0].CoverURL != "https://img.c0m.io/quanben5.com/upload/book_images/1/5.jpg" || qb5Entries[0].Status != "Hoàn thành" {
		t.Fatalf("unexpected quanben5 catalog entry: %+v", qb5Entries)
	}
	if len(quanben5Shards) != 16 || quanben5Shards[12].Path != "13" || quanben5Shards[12].Section != "junshi" || quanben5Shards[13].Path != "14" || quanben5Shards[13].Section != "junshi" {
		t.Fatalf("unexpected quanben5Shards: %+v", quanben5Shards)
	}
	if _, ok := getLiveProvider("quanben5"); !ok {
		t.Fatalf("expected quanben5 to be registered in liveProviders")
	}
	qb5TOC, err := parseQuanben5TOC(docFromHTML(t, `<ul><li><a href="/n/yishixiejun/7517.html"><span>第一章 邪君君邪</span></a></li><li><a href="/n/yishixiejun/7518.html"><span>第二章 君莫邪</span></a></li></ul>`), "yishixiejun")
	if err != nil || len(qb5TOC) != 2 || qb5TOC[0].ExternalID != "7517" || qb5TOC[1].OriginalTitle != "第二章 君莫邪" {
		t.Fatalf("unexpected quanben5 TOC: %+v err=%v", qb5TOC, err)
	}
	qb5Body, err := parseQuanben5Chapter(docFromHTML(t, `<div id="content"><p>君邪突然醒了过来，睁开眼睛打量四周。</p></div>`))
	if err != nil || !strings.Contains(qb5Body, "君邪突然醒了过来") {
		t.Fatalf("unexpected quanben5 body: %q err=%v", qb5Body, err)
	}
}

func TestProviderRegistryRankingAndCovers(t *testing.T) {
	sources := []novelSourceRow{
		{ID: 1, Provider: "69shu", Health: "blocked", ChapterCount: 1200},
		{ID: 2, Provider: "txt80", Health: "active", ChapterCount: 500},
		{ID: 3, Provider: "twkan", Health: "active", ChapterCount: 800},
		{ID: 4, Provider: "zongheng", Health: "vip_only", ChapterCount: 1300},
		{ID: 5, Provider: "qimao", Health: "active", ChapterCount: 800},
	}
	sortNovelSources(sources)
	// Active pullable with higher CoverRank (qimao=90 > twkan=72) comes first on equal ChapterCount
	if sources[0].Provider != "qimao" || sources[1].Provider != "twkan" || sources[2].Provider != "txt80" || sources[3].Provider != "zongheng" || sources[4].Provider != "69shu" {
		t.Fatalf("unexpected source sort order: %+v", sources)
	}

	if providerDisplayName("local") != "Thong Thả" {
		t.Fatalf("unexpected local display name")
	}
	if !strings.Contains(providerDisplayName("twkan"), "TWKan") {
		t.Fatalf("providerDisplayName should use providerRegistry dynamically, got %q", providerDisplayName("twkan"))
	}
	inClause := pullableProvidersSQL()
	for _, id := range []string{"ptwxz", "qimao", "tadu", "shuhaige", "uukanshu", "twkan", "trxs", "quanben", "czbooks", "ttshu8", "quanben5", "qb5", "3ywx"} {
		if !strings.Contains(inClause, "'"+id+"'") {
			t.Errorf("pullableProvidersSQL missing %s: %s", id, inClause)
		}
	}
	if strings.Contains(inClause, "'txt80'") || strings.Contains(inClause, "'69shu'") || strings.Contains(inClause, "'xbanxia'") {
		t.Errorf("pullableProvidersSQL should not contain disabled/blocked providers: %s", inClause)
	}

	// CoverRank: shuqi clean covers must outrank txt80/ptwxz, but allow official publisher HD covers to upgrade
	if !(coverRank("shuqi") > coverRank("ptwxz") && coverRank("shuqi") > coverRank("txt80") && coverRank("qimao") > coverRank("shuqi")) {
		t.Fatalf("unexpected coverRank ordering for shuqi=%d, ptwxz=%d, qimao=%d", coverRank("shuqi"), coverRank("ptwxz"), coverRank("qimao"))
	}

	// Cover whitelist checks (including case-insensitivity & subdomains)
	allowedCovers := []string{
		"https://www.shuhaige.net/files/1.jpg",
		"https://WWW.SHUHAIGE.NET/files/1.jpg",
		"https://uukanshu.cc/cover/1.jpg",
		"https://img.uukanshu.cc/cover/1.jpg",
		"https://cdn.twkan.com/cover/1.jpg",
		"https://www.xbanxia.cc/img/1.jpg",
		"https://www.trxs.cc/img/1.jpg",
		"https://quanben.io/img/1.jpg",
		"https://img.czbooks.net/1.jpg",
		"https://i9-static.jjwxc.net/novelimage.php?novelid=1",
	}
	for _, u := range allowedCovers {
		if safeURL(u, "cover") == "" {
			t.Errorf("safeURL rejected valid cover host: %s", u)
		}
	}
	if safeURL("https://evil.example.com/cover.jpg", "cover") != "" {
		t.Errorf("safeURL should reject untrusted cover host")
	}
}

type mockNovelProvider struct {
	id      string
	chapter func(extID, chExtID string) (string, error)
}

func (m mockNovelProvider) ID() string { return m.id }
func (m mockNovelProvider) FetchMetadata(context.Context, string, string) (*SourceMeta, error) {
	return nil, errors.New("not implemented")
}
func (m mockNovelProvider) FetchTOC(context.Context, string, string) ([]TOCEntry, error) {
	return nil, errors.New("not implemented")
}
func (m mockNovelProvider) FetchChapter(_ context.Context, extID, _, chExtID string) (string, error) {
	return m.chapter(extID, chExtID)
}

func TestGetNovelChapterAutoFailover(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	origJJ := liveProviders["jjwxc"]
	origTW := liveProviders["twkan"]
	defer func() {
		liveProviders["jjwxc"] = origJJ
		liveProviders["twkan"] = origTW
	}()

	liveProviders["jjwxc"] = mockNovelProvider{
		id: "jjwxc",
		chapter: func(string, string) (string, error) {
			return "", errVIPChapter
		},
	}
	liveProviders["twkan"] = mockNovelProvider{
		id: "twkan",
		chapter: func(string, string) (string, error) {
			return "台湾小说网 twkan.com\n\n陈平安拔剑出鞘，剑气纵横三万里。", nil
		},
	}

	mock.ExpectQuery("SELECT legacy_story_id, COALESCE\\(original_title,''\\), COALESCE\\(title,''\\) FROM novels WHERE id=\\?").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"legacy_story_id", "orig", "title"}).AddRow(sql.NullInt64{}, "剑来", "Kiếm Lai"))

	mock.ExpectQuery("SELECT COALESCE\\(rights_holder,''\\), COALESCE\\(official_url,''\\)").
		WillReturnRows(sqlmock.NewRows([]string{"rights_holder", "official_url"}))

	cols := []string{"id", "novel_id", "provider", "external_id", "source_url", "cover_url", "chapter_count", "latest_chapter_title", "health", "health_note", "legacy_story_id", "toc_fetched_at"}
	mock.ExpectQuery("SELECT id, novel_id, provider").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(int64(10), int64(42), "jjwxc", "3200611", "https://www.jjwxc.net/onebook.php?novelid=3200611", "", 200, "", "vip_only", "", sql.NullInt64{}, int64(1000)).
			AddRow(int64(20), int64(42), "twkan", "51837", "https://twkan.com/book/51837.html", "", 200, "", "active", "", sql.NullInt64{}, int64(1000)))

	// Primary (preferredSourceID=10 -> jjwxc vip_only) is refused by Layer 3 -> auto-failover to active mirror (id=20 -> twkan)
	mock.ExpectQuery("SELECT external_chapter_id, original_title FROM source_chapters").
		WithArgs(int64(20), 26).
		WillReturnRows(sqlmock.NewRows([]string{"external_chapter_id", "original_title"}).AddRow("9926", "第二十六章 剑鸣"))

	// withTokens=true avoids async read_count goroutine racing with mock db close
	res, err := GetNovelChapter(context.Background(), db, 42, 26, 10, false, true)
	if err != nil {
		t.Fatalf("GetNovelChapter failover failed: %v", err)
	}
	obj, ok := res.(object)
	if !ok {
		t.Fatalf("expected object result, got %T", res)
	}
	if obj["quality"] != "ok" || obj["provider"] != "twkan" || obj["failoverFrom"] != "jjwxc" {
		t.Fatalf("unexpected failover result: %+v", obj)
	}
	body := str(obj["body"])
	if strings.Contains(body, "twkan.com") || !strings.Contains(body, "陈平安拔剑出鞘") {
		t.Fatalf("expected sanitized failover body, got %q", body)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestTtshu8ParsersAndRegistry(t *testing.T) {
	// 1. Registry & 2-tier multi-book shard sanity: 10 base /sort/1..10 + 9 /quanben/ + 170 /type/ = 189 shards
	if len(ttshu8BaseShards) != 10 {
		t.Fatalf("expected 10 ttshu8BaseShards, got %d", len(ttshu8BaseShards))
	}
	if len(ttshu8Shards) != 189 {
		t.Fatalf("expected 189 ttshu8Shards (10 sort + 9 quanben + 170 type), got %d", len(ttshu8Shards))
	}
	hasSortJunshi, hasQuanbenJunshi, hasTypeJunshi := false, false, false
	for _, sh := range ttshu8Shards {
		if sh.Path == "allvisit" || sh.Path == "/allvisit" || sh.Path == "full" || sh.Path == "/full" {
			t.Fatalf("unexpected dirty/404 top-level shard in ttshu8Shards: %+v", sh)
		}
		if sh.Path == "sort/4" && sh.Section == "junshi" {
			hasSortJunshi = true
		}
		if sh.Path == "quanben/LiShi" && sh.Section == "junshi" {
			hasQuanbenJunshi = true
		}
		if sh.Path == "type/allvisit_4_0_1_0" && sh.Section == "junshi" {
			hasTypeJunshi = true
		}
	}
	if !hasSortJunshi || !hasQuanbenJunshi || !hasTypeJunshi {
		t.Fatalf("expected junshi shards in sort/quanben/type: %v %v %v", hasSortJunshi, hasQuanbenJunshi, hasTypeJunshi)
	}
	if _, ok := getLiveProvider("ttshu8"); !ok {
		t.Fatalf("expected ttshu8 registered in liveProviders")
	}
	qb5Meta, ok := getProviderDef("qb5")
	if !ok || qb5Meta.CrawlSupported || qb5Meta.DefaultHealth != "blocked" {
		t.Fatalf("expected qb5 disabled/blocked, got ok=%v %+v", ok, qb5Meta)
	}

	// 2a. Catalog doc parser (/sort/1/ -> #alistbox layout, 50/page)
	catHTML := `<div id="alistbox">
		<div class="pic"><a href="/book/332220/"><img src="https://img.ttshu8.net/332220/272463.jpg"></a></div>
		<div class="info">
			<div class="title"><h2><a href="/book/332220/">剑道第一仙</a></h2><span>作者：萧瑾瑜</span></div>
			<div class="sys"><a href="/book/332220/999.html">第2747章 万始神宫</a></div>
			<div class="intro">一段关于剑道传奇的简介</div>
		</div>
	</div>`
	catDoc, err := goquery.NewDocumentFromReader(strings.NewReader(catHTML))
	if err != nil {
		t.Fatal(err)
	}
	entries := parseTtshu8CatalogDoc(catDoc, "xuanhuan")
	if len(entries) != 1 {
		t.Fatalf("expected 1 catalog entry, got %d", len(entries))
	}
	ce := entries[0]
	if ce.SourceID != "ttshu8_332220" || ce.OriginalTitle != "剑道第一仙" || ce.OriginalAuthor != "萧瑾瑜" ||
		ce.CoverURL != "https://img.ttshu8.net/332220/272463.jpg" || ce.ChapterCount != 2747 ||
		!strings.Contains(ce.Description, "剑道传奇") {
		t.Fatalf("unexpected ttshu8 catalog entry: %+v", ce)
	}

	// 2b. Multi-book /type/ parser (ul.list li, 30/page, word_count = bytes/2, completed detection)
	typeHTML := `<html><head><title>玄幻魔法小说_总点击_天天书吧</title></head><body>
		<div class="pagelist"><a href="/type/allvisit_1_0_2_0_2.html">下一页</a></div>
		<ul class="list">
			<li><a href="/info/440389.html"><img src="https://img.ttshu8.net/440389/349202.jpg" alt="大周第一武夫"><p class="bookname">大周第一武夫</p><p class="author">醉不致死</p><p class="data">字数：<i>6108356</i></p><p class="intro">穿越大周风云</p></a></li>
		</ul></body></html>`
	typeDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(typeHTML))
	tEntries := parseTtshu8CatalogDoc(typeDoc, "xuanhuan")
	if len(tEntries) != 1 || tEntries[0].SourceID != "ttshu8_440389" || tEntries[0].OriginalAuthor != "醉不致死" ||
		tEntries[0].WordCount != 3054178 || tEntries[0].Status != "Hoàn thành" ||
		tEntries[0].CoverURL != "https://img.ttshu8.net/440389/349202.jpg" {
		t.Fatalf("unexpected ttshu8 /type/ entry: %+v", tEntries)
	}

	// 2c. Multi-book /quanben/ parser (ul.list li, 50/page, completed + latest_chapter -> chapter_count)
	qbHTML := `<html><head><title>都市言情全本小说专题推荐</title></head><body>
		<ul class="list">
			<li>
				<a href="/info/21214.html"><img src="https://img.ttshu8.net/21214/94781.jpg"></a>
				<p class="bookname"><a href="/book/21214/">今天又在修罗场</a></p>
				<p class="data"><a href="/author/符莲.html">符莲</a><span>都市言情</span><span>完结</span></p>
				<p class="intro">穿书日常</p>
				<p class="data">最新：<a href="/book/21214/120616326.html">第五百零七章 结界破开</a></p>
			</li>
		</ul></body></html>`
	qbDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(qbHTML))
	qEntries := parseTtshu8CatalogDoc(qbDoc, "dushi")
	if len(qEntries) != 1 || qEntries[0].SourceID != "ttshu8_21214" || qEntries[0].OriginalAuthor != "符莲" ||
		qEntries[0].Status != "Hoàn thành" || qEntries[0].ChapterCount != 507 {
		t.Fatalf("unexpected ttshu8 /quanben/ entry: %+v", qEntries)
	}

	// 3. Info page parser (/info/{id}.html) -> 9 fields + chapter_count + word_count/2 + junshi
	infoHTML := `<html><body>
		<h1 class="f21h">剑道第一仙<em>作者：<a href="/author/1">萧瑾瑜</a></em></h1>
		<img src="https://img.ttshu8.net/332220/272463.jpg">
		<table>
			<tr class="infotop"><td><b>小说分类：</b>玄幻魔法</td><td><b>小说状态：</b>已完结</td></tr>
			<tr><td><b>点击总数：</b>194</td><td><b>全文字数：</b>1283万字</td></tr>
			<tr><td><b>收藏总数：</b>52</td><td><b>更新时间：</b>(2026-12-27 13:10:08)</td></tr>
			<tr><td>关于剑道第一仙：主角苏奕重活一世。</td></tr>
		</table>
		<div class="latest"><a href="/book/332220/119130633.html">第2747章 万始神宫</a></div>
	</body></html>`
	infoDoc, err := goquery.NewDocumentFromReader(strings.NewReader(infoHTML))
	if err != nil {
		t.Fatal(err)
	}
	ie, err := parseTTInfo(infoDoc, "332220")
	if err != nil {
		t.Fatalf("parseTTInfo error: %v", err)
	}
	if ie.OriginalTitle != "剑道第一仙" || ie.OriginalAuthor != "萧瑾瑜" || ie.Section != "xuanhuan" ||
		ie.Status != "Hoàn thành" || ie.WordCount != 6415000 || ie.SourceViews != 194 || ie.SourceLikes != 52 ||
		ie.SourceDate != "2026-12-27" || ie.CoverURL != "https://img.ttshu8.net/332220/272463.jpg" ||
		ie.ChapterCount != 2747 || ie.LatestChapter != "第2747章 万始神宫" ||
		!strings.Contains(ie.Description, "主角苏奕") {
		t.Fatalf("unexpected parseTTInfo result: %+v", ie)
	}

	// 4. TOC parser skips first <dt> preview ("最新章节") and reads body chapters after second <dt>
	tocHTML := `<div id="list"><dl>
		<dt>《剑道第一仙》最新章节</dt>
		<dd><a href="/book/332220/9999.html">第2747章 万始神宫</a></dd>
		<dt>《剑道第一仙》正文</dt>
		<dd><a href="/book/332220/1001.html">第1章 青河剑府</a></dd>
		<dd><a href="/book/332220/1002.html">第2章 剑气初成</a></dd>
	</dl></div>`
	tocDoc, err := goquery.NewDocumentFromReader(strings.NewReader(tocHTML))
	if err != nil {
		t.Fatal(err)
	}
	toc, err := parseTtshu8TOC(tocDoc, "332220")
	if err != nil {
		t.Fatalf("parseTtshu8TOC error: %v", err)
	}
	if len(toc) != 2 || toc[0].ExternalID != "1001" || toc[0].OriginalTitle != "第1章 青河剑府" || toc[1].ExternalID != "1002" {
		t.Fatalf("unexpected ttshu8 TOC: %+v", toc)
	}

	// 5. Chapter parser extracts clean text from #content
	chHTML := `<div id="content">青河剑府晨雾未散，少年握紧手中木剑，目光平静如水。<br><br>一阵清风吹过庭院，落叶纷飞。</div>`
	chDoc, err := goquery.NewDocumentFromReader(strings.NewReader(chHTML))
	if err != nil {
		t.Fatal(err)
	}
	body, err := parseTtshu8Chapter(chDoc)
	if err != nil || !strings.Contains(body, "青河剑府晨雾未散") || !strings.Contains(body, "落叶纷飞") {
		t.Fatalf("unexpected ttshu8 chapter body: %q err=%v", body, err)
	}
}

func TestCzbooksCatalogParserAndShards(t *testing.T) {
	// 1. Verify 30 clean shards (15 main + 15 /finish), wangyou->kehuan, lishi->junshi, no normal/danmei/herotic
	if len(czbooksShards) != 30 {
		t.Fatalf("expected 30 czbooksShards, got %d", len(czbooksShards))
	}
	hasLishi, hasLishiFinish, wangyouOK := false, false, false
	for _, sh := range czbooksShards {
		if sh.Path == "normal" || sh.Path == "danmei" || sh.Path == "herotic" || sh.Path == "finish" {
			t.Fatalf("unexpected excluded shard in czbooksShards: %+v", sh)
		}
		if sh.Path == "lishi" && sh.Section == "junshi" {
			hasLishi = true
		}
		if sh.Path == "lishi/finish" && sh.Section == "junshi" {
			hasLishiFinish = true
		}
		if sh.Path == "wangyou" && sh.Section == "kehuan" {
			wangyouOK = true
		}
	}
	if !hasLishi || !hasLishiFinish || !wangyouOK {
		t.Fatalf("shard check failed: hasLishi=%v hasLishiFinish=%v wangyouOK=%v", hasLishi, hasLishiFinish, wangyouOK)
	}

	// 2. Main category page parsing (cover_url, source_date, clean latestCh, chapter_count, likes, views, skip default_no_thumbnail)
	mainHTML := `<html><head><title>玄幻奇幻小說 | 小說狂人</title></head><body>
	<ul class="novel-list">
		<li class="novel-item-wrapper">
			<div class="novel-item">
				<div class="novel-item-cover-wrapper">
					<a href="//czbooks.net/n/cr539l">
						<div class="novel-item-thumbnail"><img src="https://img.czbooks.net/thumbnail/abc123.jpg?123"></div>
						<div class="novel-item-title">劍道獨尊</div>
					</a>
				</div>
				<div class="novel-item-author">作者: <a href="//czbooks.net/a/青雲">青雲</a></div>
				<div class="novel-item-newest-chapter">最新: <a href="//czbooks.net/n/cr539l/crd6h">第五十五章：劍氣沖霄</a></div>
				<div class="catalog-meta">
					<div class="novel-item-date">2026-12-28</div>
					<div class="novel-item-status"><ul class="nav"><li><i class="fas fa-bookmark"></i> 128</li><li><i class="fas fa-eye"></i> 9.5萬</li></ul></div>
				</div>
			</div>
		</li>
		<li class="novel-item-wrapper">
			<div class="novel-item">
				<div class="novel-item-cover-wrapper">
					<a href="//czbooks.net/n/noimg1">
						<div class="novel-item-thumbnail"><img src="/images/default_no_thumbnail.jpg"></div>
						<div class="novel-item-title">無圖測試</div>
					</a>
				</div>
				<div class="novel-item-author">作者: <a>甲</a></div>
			</div>
		</li>
	</ul></body></html>`
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(mainHTML))
	if err != nil {
		t.Fatal(err)
	}
	entries := parseCzbooksCatalogDoc(doc, "xuanhuan")
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	e0 := entries[0]
	if e0.SourceID != "czbooks_cr539l" || e0.OriginalTitle != "剑道独尊" || e0.OriginalAuthor != "青云" ||
		e0.Status != "Đang ra" || e0.CoverURL != "https://img.czbooks.net/thumbnail/abc123.jpg?123" ||
		e0.SourceDate != "2026-12-28" || e0.LatestChapter != "第五十五章：剑气冲霄" || e0.ChapterCount != 55 ||
		e0.SourceLikes != 128 || e0.SourceViews != 95000 {
		t.Fatalf("unexpected czbooks main entry: %+v", e0)
	}
	if entries[1].CoverURL != "" {
		t.Fatalf("expected default_no_thumbnail skipped, got %q", entries[1].CoverURL)
	}

	// 3. /finish page automatically marks Status = "Hoàn thành"
	finHTML := `<html><head><title>日系、完本小說 | 小說狂人</title></head><body>
	<ul><li class="active"><a href="//czbooks.net/c/japan/finish">只顯示完本</a></li></ul>
	<ul class="novel-list">
		<li class="novel-item-wrapper">
			<div class="novel-item">
				<div class="novel-item-cover-wrapper"><a href="//czbooks.net/n/fin01"><div class="novel-item-title">完結物語</div></a></div>
				<div class="novel-item-author">作者: <a>作者A</a></div>
			</div>
		</li>
	</ul></body></html>`
	finDoc, err := goquery.NewDocumentFromReader(strings.NewReader(finHTML))
	if err != nil {
		t.Fatal(err)
	}
	finEntries := parseCzbooksCatalogDoc(finDoc, "tongren")
	if len(finEntries) != 1 || finEntries[0].Status != "Hoàn thành" || finEntries[0].SourceStatus != "完结" {
		t.Fatalf("expected Hoàn thành status on /finish tab, got %+v", finEntries)
	}
}

func Test17KFreeAnd3YWXParsersAndProviders(t *testing.T) {
	// 1. 17K registry, 19 free-only shards, junshi 2_22, fixed 2_24=wuxia & 2_3=dushi, registered in liveProviders
	if len(s17kFreeShards) != 19 {
		t.Fatalf("expected 19 s17kFreeShards, got %d", len(s17kFreeShards))
	}
	hasJunshi, fixedWuxia, fixedDushi := false, false, false
	for _, sh := range s17kFreeShards {
		if sh.Path == "2_22_0_0_0" && sh.Section == "junshi" {
			hasJunshi = true
		}
		if sh.Path == "2_24_0_0_1" && sh.Section == "wuxia" {
			fixedWuxia = true
		}
		if sh.Path == "2_3_0_0_1" && sh.Section == "dushi" {
			fixedDushi = true
		}
	}
	if !hasJunshi || !fixedWuxia || !fixedDushi {
		t.Fatalf("17k shard check failed: junshi=%v wuxia=%v dushi=%v", hasJunshi, fixedWuxia, fixedDushi)
	}
	if _, ok := getLiveProvider("17k"); !ok {
		t.Fatalf("expected 17k registered in liveProviders")
	}
	if _, ok := getLiveProvider("3ywx"); !ok {
		t.Fatalf("expected 3ywx registered in liveProviders")
	}

	// 2. 17K style=0 table parser (cover from #mydiv, chapter_count from td.td4, word_count, date, status)
	html17k := `<html><body><table>
		<tr class="bg1">
			<td class="td1">1</td>
			<td class="td2">[<a href="/all/book/2_21_8_0_0_0_1_0_1.html">东方玄幻</a>]</td>
			<td class="td3"><span><a class="jt" rel="#mydiv1" href="//www.17k.com/book/3435425.html">天魔之引</a></span></td>
			<td class="td4"><a href="//www.17k.com/chapter/3435425/50797626.html">第一千一百八十二章 是龙墓</a></td>
			<td class="td5">2584982</td>
			<td class="td6"><a href="//user.17k.com/see/www/96324111.html">丁朿</a></td>
			<td class="td7">2026-12-28 15:26</td>
			<td class="td8"><em class="fc2">完本</em></td>
		</tr>
	</table>
	<div style="display:none;" id="mydiv1"><img src="http://cdn.static.17k.com/book/189x272/25/54/3435425.jpg-189x272"><li class="bq10">凡人修仙</li></div>
	</body></html>`
	doc17k, err := goquery.NewDocumentFromReader(strings.NewReader(html17k))
	if err != nil {
		t.Fatal(err)
	}
	got17k := parse17kCatalogDoc(doc17k, "xuanhuan")
	if len(got17k) != 1 {
		t.Fatalf("expected 1 17k entry, got %d", len(got17k))
	}
	e17 := got17k[0]
	if e17.SourceID != "17k_3435425" || e17.OriginalTitle != "天魔之引" || e17.OriginalAuthor != "丁朿" ||
		e17.Status != "Hoàn thành" || e17.WordCount != 2584982 || e17.ChapterCount != 1182 ||
		e17.SourceDate != "2026-12-28" || e17.CoverURL != "https://cdn.static.17k.com/book/189x272/25/54/3435425.jpg-189x272" {
		t.Fatalf("unexpected 17k table entry: %+v", e17)
	}

	// 3. 17K TOC marks VIP chapters and Chapter parser strictly refuses VIP
	toc17kHTML := `<dl class="Volume">
		<dd><a href="/chapter/3689131/1001.html"><span class="ellipsis">第1章 免费开篇</span></a></dd>
		<dd><a href="/chapter/3689131/1002.html"><span class="ellipsis vip">第2章 付费章节</span></a></dd>
	</dl>`
	toc17kDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(toc17kHTML))
	toc17k, err := parse17kTOC(toc17kDoc, "3689131")
	if err != nil || len(toc17k) != 2 || toc17k[0].IsVIP || !toc17k[1].IsVIP {
		t.Fatalf("unexpected 17k TOC: %+v err=%v", toc17k, err)
	}
	freeChDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(`<div class="readAreaBox"><div class="p"><p>龙吟从骨头缝里钻出来，少年握紧断剑仰望天穹。</p><p class="copy">版权声明</p></div></div>`))
	chBody, err := parse17kChapter(freeChDoc)
	if err != nil || !strings.Contains(chBody, "龙吟从骨头缝里钻出来") || strings.Contains(chBody, "版权声明") {
		t.Fatalf("unexpected 17k free chapter: %q err=%v", chBody, err)
	}
	vipChDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(`<div class="vipChapter">本章节为VIP章节，请订阅后阅读</div>`))
	if _, err := parse17kChapter(vipChDoc); !errors.Is(err, errVIPChapter) {
		t.Fatalf("expected errVIPChapter for 17k VIP chapter, got %v", err)
	}

	// 4. 3YWX shards (16 shards: list1..8 incl list4 junshi + full/1..8) & catalog parser
	if len(ywxShards) != 16 {
		t.Fatalf("expected 16 ywxShards, got %d", len(ywxShards))
	}
	hasYwxJunshi, hasYwxFull := false, false
	for _, sh := range ywxShards {
		if sh.Path == "top" || sh.Path == "full" {
			t.Fatalf("unexpected broken/mixed shard in ywxShards: %+v", sh)
		}
		if sh.Path == "list4" && sh.Section == "junshi" {
			hasYwxJunshi = true
		}
		if sh.Path == "full/1" && sh.Section == "xuanhuan" {
			hasYwxFull = true
		}
	}
	if !hasYwxJunshi || !hasYwxFull {
		t.Fatalf("3ywx shard check failed: junshi=%v full=%v", hasYwxJunshi, hasYwxFull)
	}

	ywxHTML := `<dl>
		<dt><a href="/135/135238/"><img src="/images/135/135238/135238s.jpg"></a></dt>
		<dd><h3><a href="/135/135238/">签到就变强，宗主她很狂</a></h3></dd>
		<dd class="book_other">作者：<span><a href="/search.php?q=x">眉东</a></span></dd>
		<dd class="book_other">状态：完结</dd>
		<dd class="book_other">更新时间：07-10 01:41:49</dd>
		<dd class="book_other">最新章节：<a href="/135/135238/217199.html">第46章 你才是被追杀的那个</a></dd>
	</dl>`
	ywxDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(ywxHTML))
	ywxGot := parse3ywxCatalogDoc(ywxDoc, "xuanhuan")
	if len(ywxGot) != 1 {
		t.Fatalf("expected 1 3ywx entry, got %d", len(ywxGot))
	}
	ey := ywxGot[0]
	if ey.SourceID != "3ywx_135238" || ey.OriginalAuthor != "眉东" || ey.Status != "Hoàn thành" ||
		ey.CoverURL != "https://www.3ywx.com/images/135/135238/135238s.jpg" || ey.SourceDate != "07-10 01:41:49" ||
		ey.ChapterCount != 46 {
		t.Fatalf("unexpected 3ywx entry: %+v", ey)
	}

	// 5. 3YWX TOC strips leading duplicate latest-chapter preview
	ywxTOCHtml := `<div>
		<a href="/135/135238/217199.html">第46章 最新</a>
		<a href="/135/135238/217154.html">第1章 穷啊</a>
		<a href="/135/135238/217199.html">第46章 最新</a>
	</div>`
	ywxTOCDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(ywxTOCHtml))
	ywxTOC, err := parse3ywxTOC(ywxTOCDoc, "135238")
	if err != nil || len(ywxTOC) != 2 || ywxTOC[0].ExternalID != "217154" || ywxTOC[1].ExternalID != "217199" {
		t.Fatalf("unexpected 3ywx TOC: %+v err=%v", ywxTOC, err)
	}
}

func TestBiquge365ParsersAndProvider(t *testing.T) {
	// 1. Registry, 16 shards (sort/7 & full/7 -> junshi), liveProvider, leading-zero URL parsing
	if len(biquge365Shards) != 16 {
		t.Fatalf("expected 16 biquge365Shards, got %d", len(biquge365Shards))
	}
	hasSortJunshi, hasFullJunshi := false, false
	for _, sh := range biquge365Shards {
		if sh.Path == "sort/7" && sh.Section == "junshi" {
			hasSortJunshi = true
		}
		if sh.Path == "full/7" && sh.Section == "junshi" {
			hasFullJunshi = true
		}
	}
	if !hasSortJunshi || !hasFullJunshi {
		t.Fatalf("expected sort/7 & full/7 junshi shards: %v %v", hasSortJunshi, hasFullJunshi)
	}
	if _, ok := getLiveProvider("biquge365"); !ok {
		t.Fatalf("expected biquge365 registered in liveProviders")
	}
	parsed, ok := ParseNovelURL("https://www.biquge365.net/book/070221/")
	if !ok || parsed.Provider != "biquge365" || parsed.ExternalID != "070221" || parsed.CanonicalURL != "https://www.biquge365.net/newbook/070221/" {
		t.Fatalf("unexpected leading-zero URL parse: ok=%v %+v", ok, parsed)
	}

	// 2. Catalog doc parser: ignores sidebar ul.wanben/ul.bangdan, restores untruncated title from attr title, keeps leading zero ID
	catHTML := `<html><head><title>玄幻魔法小说_笔趣阁</title></head><body>
		<ul class="wanben">
			<li><a href="/book/999999/"><img src="/files/article/image/9/999/999s.jpg"></a><h3><a href="/book/999999/">侧边栏重复书</a></h3></li>
			<li><a href="/book/070221/"><img src="/files/article/image/7/702/702s.jpg"></a><h3><a href="/book/070221/">九转星辰诀</a></h3></li>
		</ul>
		<ul class="gengxin">
			<li><span class="name">《<a href="/book/391362/" title="《小人鱼软又横，被顶级雄兽们娇养》文章列表">小人鱼软又横，被顶级雄兽</a>》</span><span class="jie"><a href="/chapter/391362/308510621.html">第210章 遵命，公主</a></span><span class="zuo">林惊月</span><span class="time">12-28</span></li>
			<li><span class="name">《<a href="/book/070221/" title="《九转星辰诀》文章列表">九转星辰诀</a>》</span><span class="jie"><a href="/chapter/070221/143510621.html">第四千二百零三章，灵儿的成长！</a></span><span class="zuo">我的狗皮膏药</span><span class="time">12-28</span></li>
		</ul>
		<ul class="bangdan"><li><a href="/book/888888/">榜单侧边栏</a></li></ul>
	</body></html>`
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(catHTML))
	entries := parseBiquge365CatalogDoc(doc, "xuanhuan")
	if len(entries) != 2 {
		t.Fatalf("expected exactly 2 ul.gengxin entries (no sidebar leak), got %d: %+v", len(entries), entries)
	}
	if entries[0].OriginalTitle != "小人鱼软又横，被顶级雄兽们娇养" || entries[0].ChapterCount != 210 || entries[0].OriginalAuthor != "林惊月" || entries[0].SourceDate != "12-28" {
		t.Fatalf("unexpected entry[0]: %+v", entries[0])
	}
	if entries[1].SourceID != "biquge365_070221" || entries[1].ChapterCount != 4203 || entries[1].CoverURL != "https://www.biquge365.net/files/article/image/7/702/702s.jpg" {
		t.Fatalf("unexpected entry[1]: %+v", entries[1])
	}

	// 3. TOC & Chapter parser (strips biquge365 ad header cleanly)
	tocHTML := `<div class="xinxi"><a href="/chapter/76911/999.html">最新预览</a><a href="/chapter/76911/101.html">开始阅读</a></div>
		<ul class="info">
			<li><a href="/chapter/76911/101.html">第一章 青楼</a></li>
			<li><a href="/chapter/76911/102.html">第二章 剑鸣</a></li>
		</ul>`
	tocDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(tocHTML))
	toc, err := parseBiquge365TOC(tocDoc, "76911")
	if err != nil || len(toc) != 2 || toc[0].ExternalID != "101" || toc[1].ExternalID != "102" {
		t.Fatalf("unexpected biquge365 TOC: %+v err=%v", toc, err)
	}

	chHTML := `<div id="txt">一秒记住【笔趣阁】biquge365.net，更新快，无弹窗！<br/>&nbsp;&nbsp;&nbsp;&nbsp;天地皆灵，少年握紧古剑，踏出青河城。<br/>&nbsp;&nbsp;&nbsp;&nbsp;风雨欲来。</div>`
	chDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(chHTML))
	body, err := parseBiquge365Chapter(chDoc)
	if err != nil || strings.Contains(body, "biquge365.net") || !strings.Contains(body, "天地皆灵") {
		t.Fatalf("unexpected biquge365 chapter body: %q err=%v", body, err)
	}
}

func TestZonghengHjwzwShucangParsersAndProviders(t *testing.T) {
	// --- 1. Zongheng Free (v0) ---
	zhDef, ok := getProviderDef("zongheng")
	if !ok || !zhDef.CrawlSupported || !zhDef.PullSupported || zhDef.DefaultHealth != "active" {
		t.Fatalf("unexpected zongheng registry def: %+v", zhDef)
	}
	zhHTML := `<div class="bookbox">
		<div class="bookimg"><a href="https://book.zongheng.com/book/123456.html"><img src="//static.zongheng.com/upload/cover/123.jpeg"></a></div>
		<div class="bookinfo">
			<div class="bookname"><a href="https://book.zongheng.com/book/123456.html">大明军工</a></div>
			<div class="bookilnk"><a href="/u/1">青衣客</a> | <a href="/c/4">历史军事</a> | <span>已完结</span> | <span>更新时间 12-28 21:26</span></div>
			<div class="bookintro">大明万历年间军工崛起。</div>
			<div class="bookupdate"><a href="/c/1">最新章节：第512章 大结局</a></div>
		</div>
	</div>`
	zhDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(zhHTML))
	zhEntries := parseZonghengCatalogDoc(zhDoc, "xuanhuan")
	if len(zhEntries) != 1 || zhEntries[0].SourceID != "zongheng_123456" || zhEntries[0].Section != "junshi" ||
		zhEntries[0].Status != "Hoàn thành" || zhEntries[0].ChapterCount != 512 || zhEntries[0].SourceDate != "12-28" ||
		zhEntries[0].CoverURL != "https://static.zongheng.com/upload/cover/123.jpeg" {
		t.Fatalf("unexpected zongheng entry: %+v", zhEntries)
	}

	// --- 2. HJWZW (Traditional -> Simplified) ---
	if _, ok := getLiveProvider("hjwzw"); !ok {
		t.Fatalf("expected hjwzw registered in liveProviders")
	}
	if p, ok := ParseNovelURL("https://tw.hjwzw.com/Book/35815"); !ok || p.Provider != "hjwzw" || p.ExternalID != "35815" {
		t.Fatalf("unexpected hjwzw URL parse: ok=%v %+v", ok, p)
	}
	hjCatHTML := `<html><head><title>全本小說</title></head><body>
		<div class="list-book">
			<div class="list-book-cover"><img src="/images/id/35815.jpg"></div>
			<div class="list-book-name"><a href="/Book/35815">凡人修仙傳</a></div>
			<div class="list-book-intro">一個普通山村窮小子，偶然進入江湖小門派。</div>
			<div class="list-book-same"><a href="/Book/99999">相關推薦不應抓取</a></div>
		</div>
	</body></html>`
	hjDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(hjCatHTML))
	hjEntries := parseHjwzwCatalogDoc(hjDoc, "wuxia")
	if len(hjEntries) != 1 || hjEntries[0].SourceID != "hjwzw_35815" || hjEntries[0].OriginalTitle != "凡人修仙传" ||
		hjEntries[0].Status != "Hoàn thành" || hjEntries[0].CoverURL != "https://tw.hjwzw.com/images/id/35815.jpg" {
		t.Fatalf("unexpected hjwzw catalog entries: %+v", hjEntries)
	}
	hjTOCHtml := `<table><tr><td><a href="/Book/Read/35815,7923450">第一章 山邊小村</a></td><td><a href="/Book/Read/35815,7923451">第二章 青牛鎮</a></td></tr></table>`
	hjTOCDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(hjTOCHtml))
	hjTOC, err := parseHjwzwTOC(hjTOCDoc, "35815")
	if err != nil || len(hjTOC) != 2 || hjTOC[0].ExternalID != "7923450" || hjTOC[0].OriginalTitle != "第一章 山边小村" {
		t.Fatalf("unexpected hjwzw TOC: %+v err=%v", hjTOC, err)
	}
	hjChHtml := `<div style="font-size: 20px; width: 750px; margin: 0 auto;"><a href="/Book/35815">凡人修仙傳</a><p><b>請記住本站域名: 黃金屋</b></p><p>二愣子睜開雙眼，望向遠方青牛鎮。</p></div>`
	hjChDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(hjChHtml))
	hjBody, err := parseHjwzwChapter(hjChDoc)
	if err != nil || strings.Contains(hjBody, "黄金屋") || !strings.Contains(hjBody, "青牛镇") {
		t.Fatalf("unexpected hjwzw chapter body: %q err=%v", hjBody, err)
	}

	// --- 3. Shucang (Cloudflare SIN + Multi-page Chapter Stitch + Ad Strip) ---
	if _, ok := getLiveProvider("shucang"); !ok {
		t.Fatalf("expected shucang registered in liveProviders")
	}
	if p, ok := ParseNovelURL("https://www.shucang.cc/shucang/1129749/"); !ok || p.Provider != "shucang" || p.ExternalID != "1129749" {
		t.Fatalf("unexpected shucang URL parse: ok=%v %+v", ok, p)
	}
	scCatHTML := `<div class="sitebox"><dl>
		<dt><a href="/shucang/1129551/" title="没人比我更懂武道"><img src="https://img.shucang.cc/files/article/image/1812/1812362/1812362s.jpg"></a></dt>
		<dd><h3><span class="uptime">2026-07-10</span><a href="/shucang/1129551/" title="没人比我更懂武道">没人比我更懂武道</a></h3></dd>
		<dd class="book_other">作者：<span>炸鸡吃熊猫</span></dd>
		<dd class="book_des">秦玄穿越妖魔肆掠的武道王朝。</dd>
		<dd class="book_other">最新章节: <a href="/shucang/1129551_1418917.html">第三百一十一章 妖人</a></dd>
	</dl></div>`
	scDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(scCatHTML))
	scEntries := parseShucangCatalogDoc(scDoc, "xuanhuan")
	if len(scEntries) != 1 || scEntries[0].SourceID != "shucang_1129551" || scEntries[0].OriginalAuthor != "炸鸡吃熊猫" ||
		scEntries[0].ChapterCount != 311 || scEntries[0].SourceDate != "2026-07-10" {
		t.Fatalf("unexpected shucang catalog entries: %+v", scEntries)
	}
	scTOCHtml := `<div id="list"><dl>
		<dt>《测试》的结局</dt>
		<dd><a href="/shucang/1129749_1274317.html">第八十九章 最新</a></dd>
		<dt><b>《测试》章节列表</b></dt>
		<dd><a href="/shucang/1129749_1061545.html">第一章 我把叶天帝炖了！</a></dd>
		<dd><a href="/shucang/1129749_1061546.html">第二章 同时穿越？</a></dd>
	</dl></div>`
	scTOCDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(scTOCHtml))
	scTOC, err := parseShucangTOC(scTOCDoc, "1129749")
	if err != nil || len(scTOC) != 2 || scTOC[0].ExternalID != "1061545" || scTOC[1].ExternalID != "1061546" {
		t.Fatalf("unexpected shucang TOC (must skip 1st reversed dt): %+v err=%v", scTOC, err)
	}
	scChHTML := `<div id="content">看书不迷路：请记住本站备用域名 shucangzw.com，若遇突发无法打开。<br/><p>天地为炉兮，万物为铜。</p><p>本章节未完，请点击下一页继续阅读。</p><p>喜欢测试请大家收藏：(shucang.cc)测试书仓网更新速度全网最快。</p></div><a href="/shucang/1129749_1061545_2.html">下一页</a>`
	scChDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(scChHTML))
	scBody, nextURL := parseShucangChapterPage(scChDoc, "1129749", "1061545")
	if strings.Contains(scBody, "shucangzw.com") || strings.Contains(scBody, "shucang.cc") || strings.Contains(scBody, "点击下一页") ||
		!strings.Contains(scBody, "天地为炉兮") || nextURL != "https://www.shucang.cc/shucang/1129749_1061545_2.html" {
		t.Fatalf("unexpected shucang chapter page parse: body=%q nextURL=%q", scBody, nextURL)
	}
}

func TestSto55ParsersAndProvider(t *testing.T) {
	// 1. Registry, 10 shards (class_4 -> junshi, full -> completed), liveProvider, URL rules (sto55 + sto520)
	if len(sto55Shards) != 10 {
		t.Fatalf("expected 10 sto55Shards, got %d", len(sto55Shards))
	}
	if sto55Shards[3].Path != "4" || sto55Shards[3].Section != "junshi" {
		t.Fatalf("expected sto55 class_4 mapped to junshi, got %+v", sto55Shards[3])
	}
	if _, ok := getLiveProvider("sto55"); !ok {
		t.Fatalf("expected sto55 registered in liveProviders")
	}
	for _, u := range []string{"https://sto55.com/book/64889/", "https://www.sto520.com/book/64889/30940145.html"} {
		if p, ok := ParseNovelURL(u); !ok || p.Provider != "sto55" || p.ExternalID != "64889" || p.CanonicalURL != "https://sto55.com/book/64889/" {
			t.Fatalf("unexpected sto55 URL parse for %s: ok=%v %+v", u, ok, p)
		}
	}

	// 2. Catalog card parser (.bookbox -> TradToSimp, real word_count, chapter_count, deterministic cover_url)
	catHTML := `<div class="bookbox"><div class="p10"><div class="bookinfo">
		<h4 class="bookname"><a href="https://sto55.com/book/56939/">驚鴻</a></h4>
		<div class="author">作者：一夕煙雨</div>
		<div class="author">字數：12565937</div>
		<div class="cat"><span>更新到：</span><a href="https://sto55.com/book/56939/31504954.html">第4498章 殺紅拂</a></div>
		<div class="update"><span>簡介：</span>傳統玄幻，煙雨樓主李慶之。</div>
	</div></div></div>`
	catDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(catHTML))
	entries := parseSto55CatalogDocWithStatus(catDoc, "xuanhuan", "Hoàn thành")
	if len(entries) != 1 || entries[0].SourceID != "sto55_56939" || entries[0].OriginalTitle != "惊鸿" ||
		entries[0].OriginalAuthor != "一夕烟雨" || entries[0].WordCount != 12565937 || entries[0].ChapterCount != 4498 ||
		entries[0].Status != "Hoàn thành" || entries[0].CoverURL != "https://sto55.com/files/article/image/56/56939/56939s.jpg" {
		t.Fatalf("unexpected sto55 catalog entry: %+v", entries)
	}

	// 3. TOC parser reads #allchapter ascending 1..N (skips top latest preview)
	tocHTML := `<div class="bookinfo"><a href="https://sto55.com/book/64889/31503051.html">第182章 御劍飛行？</a></div>
		<dl class="book chapterlist"><div id="allchapter">
			<dd data-num="1"><a href="https://sto55.com/book/64889/30940145.html">第1章 季恆</a></dd>
			<dd data-num="2"><a href="https://sto55.com/book/64889/30940146.html">第2章 職業的選擇</a></dd>
		</div></dl>`
	tocDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(tocHTML))
	toc, err := parseSto55TOC(tocDoc, "64889")
	if err != nil || len(toc) != 2 || toc[0].ExternalID != "30940145" || toc[1].ExternalID != "30940146" || toc[1].OriginalTitle != "第2章 职业的选择" {
		t.Fatalf("unexpected sto55 TOC: %+v err=%v", toc, err)
	}

	// 4. Chapter parser strips rotator div, loadAdv script, and emoji-obfuscated sto55.com watermark!
	chHTML := `<div class="readcotent bbb font-normal">
		<div style="text-align:center;"><script src="/style/rotator.js"></script></div>
		&emsp;&emsp;神煌聯邦。<br /><br />
		&emsp;&emsp;s🌶️to55.co💫m為您呈現最新的小說章節<br /><br />
		&emsp;&emsp;青府三中，晨光剛漫過教學樓頂。<script>loadAdv(5,0);</script>
	</div>`
	chDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(chHTML))
	body, err := parseSto55Chapter(chDoc)
	if err != nil || strings.Contains(body, "sto55") || strings.Contains(body, "loadAdv") || strings.Contains(body, "呈现最新") ||
		!strings.Contains(body, "神煌联邦") || !strings.Contains(body, "青府三中") {
		t.Fatalf("unexpected sto55 chapter body: %q err=%v", body, err)
	}
}

func TestIhuabenParsersAndProvider(t *testing.T) {
	// 1. Registry, 47 shards (lishi/junshi -> junshi), liveProvider, URL rules
	if len(ihuabenShards) != 47 {
		t.Fatalf("expected 47 ihuabenShards, got %d", len(ihuabenShards))
	}
	if _, ok := getLiveProvider("ihuaben"); !ok {
		t.Fatalf("expected ihuaben registered in liveProviders")
	}
	for _, u := range []string{"https://www.ihuaben.com/book/12581012.html", "https://www.ihuaben.com/list/12581012.html", "https://www.ihuaben.com/book/12581012/76573260.html"} {
		if p, ok := ParseNovelURL(u); !ok || p.Provider != "ihuaben" || p.ExternalID != "12581012" || p.CanonicalURL != "https://www.ihuaben.com/book/12581012.html" {
			t.Fatalf("unexpected ihuaben URL parse for %s: ok=%v %+v", u, ok, p)
		}
	}

	// 2. Catalog parser: author, HD cover_url, views, per-card BL hard-block & history->junshi auto-routing!
	catHTML := `<ul class="list-inline booklist">
		<li>
			<p class="text-center"><a href="//www.ihuaben.com/book/12581012.html"><img src="//piccn.ihuaben.com/pic/book/202504/123.png" class="suggestCover"></a></p>
			<div class="hsuggestsLeft">
				<h3><a href="//www.ihuaben.com/book/12581012.html">玄幻：我救美就升级</a></h3>
				<p><a href="//user.ihuaben.com/20556727">风波之上</a></p>
				<p class="hidden-lg hidden-md">26万人看过</p>
				<p class="hidden-lg hidden-md">标签：<a href="/category/kesulu/">克苏鲁</a><a href="/category/xuanhuannaodong/">玄幻脑洞</a></p>
			</div>
		</li>
		<li>
			<h3><a href="//www.ihuaben.com/book/999001.html">校园日常</a></h3>
			<p><a href="//user.ihuaben.com/1">甲</a></p>
			<p>标签：<a href="/category/shuangnanzhu/">双男主</a></p>
		</li>
		<li>
			<h3><a href="//www.ihuaben.com/book/999002.html">大明风云</a></h3>
			<p><a href="//user.ihuaben.com/2">乙</a></p>
			<p>标签：<a href="/category/lishi/">历史</a></p>
		</li>
	</ul>`
	catDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(catHTML))
	entries := parseIhuabenCatalogDoc(catDoc, "xuanhuan")
	if len(entries) != 3 {
		t.Fatalf("expected 3 ihuaben entries, got %d", len(entries))
	}
	if entries[0].SourceID != "ihuaben_12581012" || entries[0].OriginalAuthor != "风波之上" ||
		entries[0].SourceViews != 260000 || entries[0].CoverURL != "https://piccn.ihuaben.com/pic/book/202504/123.png" || entries[0].Section != "xuanhuan" {
		t.Fatalf("unexpected ihuaben entry[0]: %+v", entries[0])
	}
	if entries[1].Section != "danmei" {
		t.Fatalf("expected BL-tagged card routed to danmei hard-block, got %q", entries[1].Section)
	}
	if entries[2].Section != "junshi" {
		t.Fatalf("expected history-tagged card routed to junshi quarantine, got %q", entries[2].Section)
	}

	// 3. TOC parser skips 开始阅读/立即阅读 and parses ascending chapters from /list/{id}.html
	tocHTML := `<a href="//www.ihuaben.com/book/12581012/76573260.html">开始阅读</a>
		<a href="//www.ihuaben.com/book/12581012/76573260.html">穿越成欠债废物</a>
		<a href="//www.ihuaben.com/book/12581012/76592200.html">贵妃楼追逃</a>`
	tocDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(tocHTML))
	toc, err := parseIhuabenTOC(tocDoc, "12581012")
	if err != nil || len(toc) != 2 || toc[0].ExternalID != "76573260" || toc[0].OriginalTitle != "穿越成欠债废物" || toc[1].ExternalID != "76592200" {
		t.Fatalf("unexpected ihuaben TOC: %+v err=%v", toc, err)
	}

	// 4. Chapter parser strips <i class="num"> comment counts cleanly!
	chHTML := `<div id="contentsource" class="nbcontent"><div class="discription">
		<p class="dp">敲门声和谩骂声在耳边回荡，白翼猛地从床上坐起。<i class="num num-active">13</i></p>
		<p class="dp">还没等他消化完，一个女子尖锐的叫骂声便从门外传来。<i class="num num-active">36</i></p>
	</div></div>`
	chDoc, _ := goquery.NewDocumentFromReader(strings.NewReader(chHTML))
	body, err := parseIhuabenChapter(chDoc)
	if err != nil || strings.Contains(body, "13") || strings.Contains(body, "36") || !strings.Contains(body, "敲门声和谩骂声") {
		t.Fatalf("unexpected ihuaben chapter body: %q err=%v", body, err)
	}
}

func TestDeltaSyncCoverageAnd3YWXBlocked(t *testing.T) {
	// 3ywx must stay disabled/blocked due to JS 0x1a2b3c4d.js poisoned-text anti-bot
	def, ok := getProviderDef("3ywx")
	if !ok || def.CrawlSupported || def.PullSupported || def.DefaultHealth != "blocked" {
		t.Fatalf("expected 3ywx disabled/blocked, got %+v", def)
	}
	if _, live := getLiveProvider("3ywx"); live {
		t.Fatalf("3ywx must not be registered in liveProviders")
	}
	if len(deltaAllTargets) != 15 || len(deltaFastTargets) != 12 {
		t.Fatalf("unexpected delta target counts: all=%d fast=%d", len(deltaAllTargets), len(deltaFastTargets))
	}
	inAll := map[string]bool{}
	for _, id := range deltaAllTargets {
		if id == "3ywx" {
			t.Fatalf("3ywx must not be in deltaAllTargets")
		}
		inAll[id] = true
	}
	for _, id := range deltaFastTargets {
		if !inAll[id] {
			t.Fatalf("deltaFastTargets contains %q not in deltaAllTargets", id)
		}
	}
}
