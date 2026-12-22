package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// SourceMeta represents lightweight Tier-0 metadata fetched from an upstream novel site.
type SourceMeta struct {
	Provider       string
	ExternalID     string
	SourceURL      string
	OriginalTitle  string
	OriginalAuthor string
	Genre          string
	Status         string
	Description    string
	CoverURL       string
	ChapterCount   int
	LatestChapter  string
	Health         string // active | vip_only | blocked | dead | mismatch
	HealthNote     string
}

// TOCEntry is a single lightweight Tier-1 chapter metadata row.
type TOCEntry struct {
	Seq           int
	ExternalID    string
	OriginalTitle string
	IsVIP         bool
}

// ParsedNovelURL holds the result of matching any supported Chinese novel URL.
type ParsedNovelURL struct {
	Provider     string
	ExternalID   string
	DirPrefix    string // e.g. ptwxz bookinfo/{dir}/{id}.html
	CanonicalURL string
	Section      string
}

// NovelProvider defines the 3-tier interface for live Chinese novel sources.
type NovelProvider interface {
	ID() string
	FetchMetadata(ctx context.Context, extID, rawURL string) (*SourceMeta, error)
	FetchTOC(ctx context.Context, extID, rawURL string) ([]TOCEntry, error)
	FetchChapter(ctx context.Context, extID, rawURL, chExtID string) (string, error)
}

type providerDef struct {
	ID             string
	Name           string
	Host           string
	Kind           string
	Note           string
	Enabled        bool   // Live & directly accessible
	PullSupported  bool   // Supports Tier-2 Pull-on-Read (single chapter ~8KB)
	CrawlSupported bool   // Supports Admin background metadata crawl
	DefaultHealth  string // active | vip_only | blocked | dead | mismatch
	CoverRank      int    // Higher = cleaner/higher-res HD cover priority
}

// Unified registry of 25+ Chinese novel sources (live open + archived/VIP/blocked/dead).
var providerRegistry = []providerDef{
	// --- Live Open Sources (HTTP 200) ---
	{ID: "ptwxz", Name: "Phiêu Thiên (PTWXZ)", Host: "www.ptwxz.com", Kind: "Pull-on-Read", Note: "Nguồn đọc theo chương HTML siêu nhanh, cập nhật sát bản gốc, đầy đủ dấu câu.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 60},
	{ID: "qimao", Name: "Thất Miêu (Qimao)", Host: "www.qimao.com", Kind: "Chính chủ miễn phí", Note: "Nền tảng chính chủ miễn phí, API mục lục sạch, văn bản Unicode chuẩn & bìa HD 360×480.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 90},
	{ID: "tadu", Name: "Tháp Độc (Tadu)", Host: "www.tadu.com", Kind: "Chính chủ miễn phí", Note: "Nền tảng chính chủ miễn phí, kéo từng chương qua JSON API + bìa HD media3.tadu.com.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 85},
	{ID: "zongheng", Name: "Tung Hoành (Zongheng)", Host: "book.zongheng.com", Kind: "Chính chủ (VIP)", Note: "Nhà xuất bản chính chủ (Kiếm Lai...), bìa HD gốc & đọc miễn phí các chương đầu.", Enabled: true, PullSupported: true, CrawlSupported: false, DefaultHealth: "vip_only", CoverRank: 100},
	{ID: "txt80", Name: "TXT80 (八零电子书)", Host: "www.txt80.cc", Kind: "TXT trọn bộ", Note: "Kho TXT lớn >63k bộ, hỗ trợ đóng gói R2 100 ch./tệp.", Enabled: true, PullSupported: false, CrawlSupported: true, DefaultHealth: "active", CoverRank: 20},
	{ID: "txt520", Name: "TXT520", Host: "www.txt520.com", Kind: "TXT trọn bộ", Note: "Kho TXT >52k bộ có sẵn mô tả chi tiết & dung lượng.", Enabled: true, PullSupported: false, CrawlSupported: true, DefaultHealth: "active", CoverRank: 30},
	{ID: "zxcs", Name: "Tri Hiên Tàng Thư (ZXCS)", Host: "www.zxcs.click", Kind: "TXT tinh hiệu", Note: "Bản 精校版 đã hiệu đính sạch, ảnh bìa gốc không watermark.", Enabled: true, PullSupported: false, CrawlSupported: true, DefaultHealth: "active", CoverRank: 55},

	// --- Archived / VIP / Anti-Bot / Dead Sources (Preserved with honest health badges) ---
	{ID: "qidian", Name: "Khởi Điểm (Qidian)", Host: "www.qidian.com", Kind: "Chính chủ VIP", Note: "Chặn bot WAF / khóa chương VIP (chỉ lưu metadata đối chiếu).", Enabled: false, DefaultHealth: "blocked", CoverRank: 95},
	{ID: "idejian", Name: "Chưởng Duyệt (iDejian)", Host: "www.idejian.com", Kind: "Chính chủ VIP", Note: "Chặn bot HTTP 202 / yêu cầu app đọc.", Enabled: false, DefaultHealth: "blocked", CoverRank: 80},
	{ID: "fanqie", Name: "Cà Chua (Fanqie)", Host: "fanqienovel.com", Kind: "Chính chủ VIP", Note: "Mã hóa font chống bot (chỉ lưu metadata đối chiếu).", Enabled: false, DefaultHealth: "blocked", CoverRank: 88},
	{ID: "69shu", Name: "69 Thư Ba (69shu)", Host: "www.69shuba.com", Kind: "Chặn Cloudflare", Note: "Đang bật Cloudflare JS Challenge (chỉ lưu metadata đối chiếu).", Enabled: false, DefaultHealth: "blocked", CoverRank: 50},
	{ID: "69shuorg", Name: "69shu.org", Host: "www.69shu.org", Kind: "Lưu trữ", Note: "Nguồn cũ đổi ID truyện hoặc sai khớp mục lục.", Enabled: false, DefaultHealth: "mismatch", CoverRank: 10},
	{ID: "uukanshu", Name: "UU Khán Thư (uukanshu)", Host: "www.uukanshu.com", Kind: "Nguồn chết", Note: "Tên miền gốc đã ngừng hoạt động (DNS không phân giải).", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "youyoukanshu", Name: "YouYouKanShu", Host: "www.youyoukanshu.com", Kind: "Nguồn chết", Note: "Trang nguồn không phản hồi hoặc đóng cửa.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "38kanshu", Name: "38KanShu (Mijiashe)", Host: "www.mijiashe.com", Kind: "Nguồn chết", Note: "Tên miền đã ngừng hoạt động.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "uuxs", Name: "UUXS", Host: "www.uuxs.tw", Kind: "Nguồn chết", Note: "Hết thời gian kết nối (Timeout).", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "yushubo", Name: "YuShuBo", Host: "www.yushubo.com", Kind: "Nguồn chết", Note: "Lỗi chứng chỉ SSL / ngắt kết nối.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "biqubu", Name: "BiQuBu", Host: "www.biqubu.com", Kind: "Nguồn chết", Note: "Lỗi chứng chỉ SSL / đóng cửa.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "xbiquge", Name: "XBiQuGe", Host: "www.xbiquge.cc", Kind: "Lưu trữ", Note: "ID truyện cũ không còn khớp (đổi chủ tên miền).", Enabled: false, DefaultHealth: "mismatch", CoverRank: 10},
	{ID: "dibaqu123", Name: "DiBaQu123", Host: "www.dibaqu123.com", Kind: "Chặn bot", Note: "Trả HTTP 403 Forbidden.", Enabled: false, DefaultHealth: "blocked", CoverRank: 10},
	{ID: "xinshuhaige", Name: "XinShuHaiGe", Host: "www.xinshuhaige.com", Kind: "Nguồn chết", Note: "Trang nguồn trả nội dung rỗng.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "shubao45", Name: "ShuBao45", Host: "www.shubao45.com", Kind: "Lưu trữ", Note: "ID truyện đã gán sang bộ khác.", Enabled: false, DefaultHealth: "mismatch", CoverRank: 10},
	{ID: "yikanxiaoshuo", Name: "YiKanXiaoShuo", Host: "www.yikanxiaoshuo.com", Kind: "Nguồn chết", Note: "Lỗi máy chủ HTTP 502 Bad Gateway.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "ixdzs", Name: "Ái Hạ (ixdzs8)", Host: "www.ixdzs8.com", Kind: "Chặn bot", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false, DefaultHealth: "blocked", CoverRank: 45},
	{ID: "wanbentxt", Name: "WanbenTXT", Host: "www.wanbentxt.com", Kind: "Chặn bot", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false, DefaultHealth: "blocked", CoverRank: 40},
	{ID: "qishuta", Name: "Kỳ Thư Tháp (Qishuta)", Host: "www.qishuta.org", Kind: "Chặn bot", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false, DefaultHealth: "blocked", CoverRank: 35},
	{ID: "faloo", Name: "Phi Lư (Faloo)", Host: "b.faloo.com", Kind: "Chính chủ VIP", Note: "Khóa chương VIP / ảnh chống copy.", Enabled: false, DefaultHealth: "vip_only", CoverRank: 75},
	{ID: "ciweimao", Name: "Thứ Nguyên Miêu (Ciweimao)", Host: "www.ciweimao.com", Kind: "Chính chủ VIP", Note: "Khóa chương VIP đồng nhân.", Enabled: false, DefaultHealth: "vip_only", CoverRank: 75},
	{ID: "jjwxc", Name: "Tấn Giang (JJWXC)", Host: "www.jjwxc.net", Kind: "Chính chủ VIP", Note: "Chuyên ngôn tình / đam mỹ (khóa VIP).", Enabled: false, DefaultHealth: "vip_only", CoverRank: 75},
}

func getProviderDef(id string) (providerDef, bool) {
	for _, p := range providerRegistry {
		if p.ID == id {
			return p, true
		}
	}
	return providerDef{}, false
}

func coverRank(provider string) int {
	if p, ok := getProviderDef(provider); ok {
		return p.CoverRank
	}
	return 0
}

var liveProviders = map[string]NovelProvider{
	"ptwxz":    ptwxzProvider{},
	"qimao":    qimaoProvider{},
	"tadu":     taduProvider{},
	"zongheng": zonghengProvider{},
	"txt80":    txt80Provider{},
	"txt520":   txt520Provider{},
	"zxcs":     zxcsProvider{},
}

func getLiveProvider(id string) (NovelProvider, bool) {
	p, ok := liveProviders[id]
	return p, ok
}

type urlPatternRule struct {
	Provider string
	Re       *regexp.Regexp
	Build    func(m []string, rawURL string) ParsedNovelURL
}

func ptwxzDirFromID(id string) string {
	n, _ := strconv.Atoi(id)
	return strconv.Itoa(n / 1000)
}

var urlMatcherRules = []urlPatternRule{
	// PTWXZ / Piaotia (bookinfo or html TOC or chapter URL)
	{
		Provider: "ptwxz",
		Re:       regexp.MustCompile(`(?i)(?:ptwxz|piaotia)\.com/(?:bookinfo|html)/(\d+)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "ptwxz", ExternalID: m[2], DirPrefix: m[1],
				CanonicalURL: fmt.Sprintf("https://www.ptwxz.com/bookinfo/%s/%s.html", m[1], m[2]),
			}
		},
	},
	// Qimao (7Miao): /shuku/143170/ or /shuku/143170-12345/
	{
		Provider: "qimao",
		Re:       regexp.MustCompile(`(?i)qimao\.com/shuku/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "qimao", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.qimao.com/shuku/%s/", m[1]),
			}
		},
	},
	// Tadu: /book/1053026 or /book/catalogue/1053026
	{
		Provider: "tadu",
		Re:       regexp.MustCompile(`(?i)tadu\.com/book/(?:catalogue/)?(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "tadu", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.tadu.com/book/%s", m[1]),
			}
		},
	},
	// Zongheng: book.zongheng.com/book/672340.html or /showchapter/672340.html or /chapter/672340/123.html
	{
		Provider: "zongheng",
		Re:       regexp.MustCompile(`(?i)zongheng\.com/(?:book|showchapter|chapter)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "zongheng", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://book.zongheng.com/book/%s.html", m[1]),
			}
		},
	},
	// TXT80
	{
		Provider: "txt80",
		Re:       regexp.MustCompile(`(?i)txt80\.cc/([a-z]+)/(?:\d{4}/\d{2}/)?(txt\d+)\.html?`),
		Build: func(m []string, raw string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "txt80", ExternalID: m[2], CanonicalURL: raw, Section: m[1]}
		},
	},
	// TXT520
	{
		Provider: "txt520",
		Re:       regexp.MustCompile(`(?i)txt520\.com/([a-z]+)/(\d+)\.html?`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "txt520", ExternalID: m[2],
				CanonicalURL: fmt.Sprintf("https://www.txt520.com/%s/%s.html", m[1], m[2]),
				Section:      m[1],
			}
		},
	},
	// ZXCS
	{
		Provider: "zxcs",
		Re:       regexp.MustCompile(`(?i)zxcs\.(?:click|info)/([a-z]+|post)/(\d+)`),
		Build: func(m []string, raw string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "zxcs", ExternalID: m[2], CanonicalURL: raw}
		},
	},
	// Qidian
	{
		Provider: "qidian",
		Re:       regexp.MustCompile(`(?i)qidian\.com/(?:book|info)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "qidian", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.qidian.com/book/%s/", m[1])}
		},
	},
	// iDejian
	{
		Provider: "idejian",
		Re:       regexp.MustCompile(`(?i)idejian\.com/book/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "idejian", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.idejian.com/book/%s", m[1])}
		},
	},
	// Fanqie
	{
		Provider: "fanqie",
		Re:       regexp.MustCompile(`(?i)fanqienovel\.com/page/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "fanqie", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://fanqienovel.com/page/%s", m[1])}
		},
	},
	// 69shu / 69shuba
	{
		Provider: "69shu",
		Re:       regexp.MustCompile(`(?i)69shu(?:ba)?\.(?:com|pro|top)/(?:book|txt)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "69shu", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.69shuba.com/book/%s.htm", m[1])}
		},
	},
	// 69shuorg
	{
		Provider: "69shuorg",
		Re:       regexp.MustCompile(`(?i)69shu\.org/book[_/](\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "69shuorg", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.69shu.org/book_%s/", m[1])}
		},
	},
	// uukanshu
	{
		Provider: "uukanshu",
		Re:       regexp.MustCompile(`(?i)uukanshu\.(?:com|net|cc)/(?:b/|book\.aspx\?id=)(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "uukanshu", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.uukanshu.com/b/%s/", m[1])}
		},
	},
	// youyoukanshu
	{
		Provider: "youyoukanshu",
		Re:       regexp.MustCompile(`(?i)youyoukanshu\.com/(?:book/)?(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "youyoukanshu", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.youyoukanshu.com/book/%s/", m[1])}
		},
	},
	// 38kanshu / mijiashe
	{
		Provider: "38kanshu",
		Re:       regexp.MustCompile(`(?i)(?:38kanshu|mijiashe)\.com/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "38kanshu", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.mijiashe.com/%s/", m[1])}
		},
	},
	// uuxs
	{
		Provider: "uuxs",
		Re:       regexp.MustCompile(`(?i)uuxs\.tw/ls/\d+_(\d+)`),
		Build: func(m []string, raw string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "uuxs", ExternalID: m[1], CanonicalURL: raw}
		},
	},
	// yushubo
	{
		Provider: "yushubo",
		Re:       regexp.MustCompile(`(?i)yushubo\.com/book_(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "yushubo", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.yushubo.com/book_%s.html", m[1])}
		},
	},
	// biqubu
	{
		Provider: "biqubu",
		Re:       regexp.MustCompile(`(?i)biqubu\.com/book_(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "biqubu", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.biqubu.com/book_%s/", m[1])}
		},
	},
	// xbiquge
	{
		Provider: "xbiquge",
		Re:       regexp.MustCompile(`(?i)xbiquge\.(?:cc|la|so)/book/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "xbiquge", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.xbiquge.cc/book/%s/", m[1])}
		},
	},
	// dibaqu123
	{
		Provider: "dibaqu123",
		Re:       regexp.MustCompile(`(?i)dibaqu123\.com/\d+/(\d+)`),
		Build: func(m []string, raw string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "dibaqu123", ExternalID: m[1], CanonicalURL: raw}
		},
	},
	// xinshuhaige
	{
		Provider: "xinshuhaige",
		Re:       regexp.MustCompile(`(?i)xinshuhaige\.(?:com|net)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "xinshuhaige", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.xinshuhaige.com/%s/", m[1])}
		},
	},
	// shubao45
	{
		Provider: "shubao45",
		Re:       regexp.MustCompile(`(?i)shubao45\.com/(?:book/)?(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "shubao45", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.shubao45.com/%s/", m[1])}
		},
	},
	// yikanxiaoshuo
	{
		Provider: "yikanxiaoshuo",
		Re:       regexp.MustCompile(`(?i)yikanxiaoshuo\.com/\d+[_/](\d+)`),
		Build: func(m []string, raw string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "yikanxiaoshuo", ExternalID: m[1], CanonicalURL: raw}
		},
	},
	// ixdzs
	{
		Provider: "ixdzs",
		Re:       regexp.MustCompile(`(?i)ixdzs8?\.com/read/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "ixdzs", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.ixdzs8.com/read/%s/", m[1])}
		},
	},
	// wanbentxt
	{
		Provider: "wanbentxt",
		Re:       regexp.MustCompile(`(?i)wanbentxt\.com/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "wanbentxt", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.wanbentxt.com/%s/", m[1])}
		},
	},
	// qishuta
	{
		Provider: "qishuta",
		Re:       regexp.MustCompile(`(?i)qishuta\.org/Shtml(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "qishuta", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.qishuta.org/Shtml%s.html", m[1])}
		},
	},
	// faloo
	{
		Provider: "faloo",
		Re:       regexp.MustCompile(`(?i)faloo\.com/[a-z]+/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "faloo", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://b.faloo.com/%s.html", m[1])}
		},
	},
	// ciweimao
	{
		Provider: "ciweimao",
		Re:       regexp.MustCompile(`(?i)ciweimao\.com/book/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "ciweimao", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.ciweimao.com/book/%s", m[1])}
		},
	},
	// jjwxc
	{
		Provider: "jjwxc",
		Re:       regexp.MustCompile(`(?i)jjwxc\.net/onebook\.php\?novelid=(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "jjwxc", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.jjwxc.net/onebook.php?novelid=%s", m[1])}
		},
	},
	// SangTacViet redirect URL: sangtacviet.com/truyen/{provider}/1/{extID}/
	{
		Provider: "stv",
		Re:       regexp.MustCompile(`(?i)sangtacviet\.(?:com|pro|vip)/truyen/([a-z0-9]+)/\d+/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			prov := strings.ToLower(m[1])
			extID := m[2]
			p := ParsedNovelURL{Provider: prov, ExternalID: extID}
			switch prov {
			case "ptwxz":
				dir := ptwxzDirFromID(extID)
				p.DirPrefix = dir
				p.CanonicalURL = fmt.Sprintf("https://www.ptwxz.com/bookinfo/%s/%s.html", dir, extID)
			case "qimao":
				p.CanonicalURL = fmt.Sprintf("https://www.qimao.com/shuku/%s/", extID)
			case "tadu":
				p.CanonicalURL = fmt.Sprintf("https://www.tadu.com/book/%s", extID)
			case "zongheng":
				p.CanonicalURL = fmt.Sprintf("https://book.zongheng.com/book/%s.html", extID)
			case "qidian":
				p.CanonicalURL = fmt.Sprintf("https://www.qidian.com/book/%s/", extID)
			case "idejian":
				p.CanonicalURL = fmt.Sprintf("https://www.idejian.com/book/%s", extID)
			case "fanqie":
				p.CanonicalURL = fmt.Sprintf("https://fanqienovel.com/page/%s", extID)
			case "69shu":
				p.CanonicalURL = fmt.Sprintf("https://www.69shuba.com/book/%s.htm", extID)
			default:
				if def, ok := getProviderDef(prov); ok {
					p.CanonicalURL = fmt.Sprintf("https://%s/%s/", def.Host, extID)
				}
			}
			return p
		},
	},
}

// ParseNovelURL matches any supported Chinese novel URL (including SangTacViet share links).
func ParseNovelURL(raw string) (ParsedNovelURL, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ParsedNovelURL{}, false
	}
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		if strings.Contains(trimmed, ".") && strings.Contains(trimmed, "/") {
			trimmed = "https://" + trimmed
		} else {
			return ParsedNovelURL{}, false
		}
	}
	if _, err := url.Parse(trimmed); err != nil {
		return ParsedNovelURL{}, false
	}
	for _, rule := range urlMatcherRules {
		if m := rule.Re.FindStringSubmatch(trimmed); m != nil {
			res := rule.Build(m, trimmed)
			if res.Provider != "" && res.ExternalID != "" {
				return res, true
			}
		}
	}
	return ParsedNovelURL{}, false
}

// mapZhGenre maps common Chinese genre strings to our canonical Vietnamese genres.
func mapZhGenre(zh string) string {
	s := strings.TrimSpace(zh)
	switch {
	case strings.Contains(s, "玄幻"), strings.Contains(s, "奇幻"), strings.Contains(s, "异界"):
		return "Huyền huyễn"
	case strings.Contains(s, "仙侠"), strings.Contains(s, "武侠"), strings.Contains(s, "修真"):
		return "Võ hiệp, tiên hiệp"
	case strings.Contains(s, "都市"), strings.Contains(s, "现实"), strings.Contains(s, "职场"):
		return "Đô thị"
	case strings.Contains(s, "历史"), strings.Contains(s, "军事"):
		return "Quân sự, lịch sử"
	case strings.Contains(s, "科幻"), strings.Contains(s, "灵异"), strings.Contains(s, "悬疑"), strings.Contains(s, "末世"):
		return "Khoa học viễn tưởng"
	case strings.Contains(s, "游戏"), strings.Contains(s, "网游"), strings.Contains(s, "竞技"), strings.Contains(s, "体育"):
		return "Võng du"
	case strings.Contains(s, "言情"), strings.Contains(s, "女频"), strings.Contains(s, "古言"), strings.Contains(s, "现言"):
		return "Ngôn tình"
	case strings.Contains(s, "耽美"), strings.Contains(s, "同人"), strings.Contains(s, "二次元"), strings.Contains(s, "轻小说"):
		return "Đam mỹ, đồng nhân"
	default:
		return "Huyền huyễn"
	}
}
