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
	if err != nil || trMeta.OriginalTitle != "木叶之剑豪" || trMeta.Genre != "Đam mỹ, đồng nhân" {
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

	trEntries := parseTrxsCatalogDoc(docFromHTML(t, `<div class="books"><div class="bk"><a href="/tongren/666.html"><h3>木叶剑豪</h3></a></div></div>`))
	if len(trEntries) != 1 || trEntries[0].SourceID != "trxs_666" {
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
