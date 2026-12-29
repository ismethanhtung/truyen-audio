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
	ChapterCount     int
	WordCount        int64
	SourceViews      int64
	SourceLikes      int64
	SourcePopularity int64
	Rating           float64
	LatestChapter    string
	Health           string // active | vip_only | blocked | dead | mismatch
	HealthNote       string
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
	Done           bool   // Verified complete catalog harvest (skipped in bulk Crawl All, still manually runnable)
	DefaultHealth  string // active | vip_only | blocked | dead | mismatch
	CoverRank      int    // Higher = cleaner/higher-res HD cover priority
	EstimatedTotal int64  // Verified catalog size estimate for coverage tracking
}

// Unified registry of 30+ Chinese novel sources (live open + VIP metadata-only + archived/blocked/dead).
var providerRegistry = []providerDef{
	// --- Live Open Sources (HTTP 200) ---
	{ID: "ptwxz", Name: "Phiêu Thiên (PTWXZ)", Host: "www.ptwxz.com", Kind: "Pull-on-Read", Note: "301 sang piaotia.com · 9 chuyên mục thật booksort1..9 (~14.352 công khai + ~1.740 quân sự lưu kho chặn, đủ tác giả/thể loại/số chữ/URL ảnh bìa).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 60, EstimatedTotal: 16092},
	{ID: "qimao", Name: "Thất Miêu (Qimao)", Host: "www.qimao.com", Kind: "Chính chủ miễn phí", Note: "37 chuyên mục gốc Nam + Nữ (tách mục con vượt trần 9.990, bỏ cứng 315 官场, đủ URL ảnh bìa HD, ngày cập nhật, số chữ).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 90, EstimatedTotal: 65000},
	{ID: "tadu", Name: "Tháp Độc (Tadu)", Host: "www.tadu.com", Kind: "Chính chủ miễn phí", Note: "28 shard sạch (Nam 98 + Nữ 122 + ACG 270; tách đúng trạng thái t/f ở ô 2 cho 6 nhóm chạm trần 500 trang; lưu cover_url & tách số chương thật; 108/113 lưu kho chặn junshi).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 85, EstimatedTotal: 125000},
	{ID: "shuhaige", Name: "Thư Hải Các (Shuhaige)", Host: "www.shuhaige.net", Kind: "Tạm mất kết nối", Note: "Tạm hoãn (quan trọng ~326k ID): IP 107.148.95.35 đang timeout cả cổng 80/443 từ 25/12/2026; chờ server sống lại hoặc miền mới.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 55, EstimatedTotal: 326776},
	{ID: "uukanshu", Name: "UU Khán Thư (uukanshu.cc)", Host: "uukanshu.cc", Kind: "Pull-on-Read (Phồn→Giản)", Note: "10 chuyên mục thật class_1..10 (~25.113 công khai + 1.903 class_4 lưu kho chặn junshi) + /quanben/ (Hoàn thành), đủ số chữ/lượt đọc/chương cuối/URL ảnh bìa.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 65, EstimatedTotal: 27016},
	{ID: "twkan", Name: "Đài Loan Khán Thư (TWKan)", Host: "twkan.com", Kind: "Bị chặn Cloudflare (403)", Note: "Bị chặn cứng Cloudflare anti-bot (HTTP 403) ở danh mục & trang truyện (không vượt WAF theo quy tắc tuân thủ).", Enabled: true, PullSupported: true, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 72, EstimatedTotal: 104995},
	{ID: "trxs", Name: "Đồng Nhân Tiểu Thuyết (TRXS)", Host: "www.trxs.cc", Kind: "Pull-on-Read (Đồng nhân)", Note: "295 trang /tongren/ (5.887 bộ) + 55 trang /tags-150 (1.096 hoàn thành), 4 luồng an toàn Cloudflare, đủ tác giả/số chữ/số chương/ngày/URL ảnh bìa.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 60, EstimatedTotal: 5887},
	{ID: "quanben", Name: "Toàn Bản (Quanben.io)", Host: "quanben.io", Kind: "Tạm chặn IP EC2", Note: "IP EC2 đang bị quanben.io drop TCP timeout (đã thay thế bằng Quanben5 cùng kho ~245k bộ chạy rất nhanh trên EC2).", Enabled: true, PullSupported: true, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 62, EstimatedTotal: 225732},
	{ID: "czbooks", Name: "Tiểu Thuyết Cuồng Nhân (CZBooks)", Host: "czbooks.net", Kind: "Pull-on-Read (Phồn→Giản)", Note: "15 chuyên mục thật + 15 tab /finish Hoàn thành (72 bộ/trang · ~431k bộ + ~104k Hoàn thành; lishi lưu kho chặn junshi; sửa wangyou=Khoa huyễn, bỏ normal BXH; 16 luồng đỉnh Cloudflare; đủ cover_url/ngày/số chương/lượt xem/sưu tầm).", Enabled: true, PullSupported: true, CrawlSupported: true, Done: false, DefaultHealth: "active", CoverRank: 70, EstimatedTotal: 431000},
	{ID: "biquge365", Name: "Bút Thú Các 365 (Biquge365)", Host: "www.biquge365.net", Kind: "Pull-on-Read", Note: "8 chuyên mục thật (/sort/1..8 · 10.472 trang × 24 bộ thật ≈ ~251k bộ; sort/7 lưu kho chặn junshi) + 8 mục Hoàn thành /full/1..8 (12 luồng Cloudflare SIN; lấy tên đầy đủ từ attr title, đủ số chương & ngày; hỗ trợ đọc trực tiếp & Smart Delta Sync).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 64, EstimatedTotal: 251300},
	{ID: "sto55", Name: "Tư Thỏ Duyệt Độc (Sto55)", Host: "sto55.com", Kind: "Pull-on-Read (Phồn→Giản)", Note: "9 chuyên mục thật class_1..9 (2.193 trang × 30 ≈ ~65.790 bộ Phồn→Giản; class_4 lưu kho chặn junshi) + /full_ (694 trang ~20,8k Hoàn thành); 8 luồng Cloudflare SIN; đủ tác giả/số chữ/số chương/cover_url; đọc trực tiếp lọc sạch watermark & Smart Delta Sync.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 68, EstimatedTotal: 65790},
	{ID: "ihuaben", Name: "Thoại Bản Tiểu Thuyết (Ihuaben)", Host: "www.ihuaben.com", Kind: "Chính chủ miễn phí", Note: "35 chuyên mục/thẻ chính chủ + 12 trục Mới nhất /createtime (100% miễn phí ~115k+ bộ; lishi/junshi lưu kho chặn junshi, chặn cứng thẻ đam mỹ/BL/quan trường; 6 luồng; đủ tác giả/lượt xem/cover_url HD; đọc mục lục /list/ & chương #contentsource lọc sạch số bình luận).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 86, EstimatedTotal: 115000},
	{ID: "hjwzw", Name: "Hoàng Kim Ốc (HJWZW)", Host: "tw.hjwzw.com", Kind: "Pull-on-Read (Phồn→Giản)", Note: "12 chuyên mục kinh điển (~15.636 bộ Phồn→Giản, 99% hoàn thành; 歷史/軍事 lưu kho chặn junshi) + /List/全本 đánh dấu Hoàn thành (4 luồng; đọc trực tiếp & Smart Delta Sync).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 68, EstimatedTotal: 15636},
	{ID: "shucang", Name: "Thư Thương Võng (Shucang)", Host: "www.shucang.cc", Kind: "Pull-on-Read (Cloudflare)", Note: "16 chuyên mục × 10 bảng xếp hạng × 2 trạng thái (320 lát cắt Cloudflare SIN ~12s quét trọn ~4.500–5.500 bộ hot/mới; mục 4 历史军事 lưu kho chặn junshi; tự động ghép chương nhiều trang & lọc quảng cáo).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 66, EstimatedTotal: 4800},
	{ID: "ttshu8", Name: "Thiên Thiên Thư Ba (TTShu8)", Host: "www.ttshu8.net", Kind: "Pull-on-Read", Note: "Pha 1: 10 mục thật /sort/1..10 (20 trang/mục, bỏ 5 BXH lẫn 18+) · Pha 2: 120 sitemap (~357k ID) lấy đủ 9 trường metadata + số chương + URL ảnh bìa; hỗ trợ đọc trực tiếp.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 58, EstimatedTotal: 357117},
	{ID: "quanben5", Name: "Toàn Bản 5 (Quanben5)", Host: "www.quanben5.com", Kind: "Pull-on-Read (Hoàn thành)", Note: "16 nhóm thật (1..15 + 18) × 18 truyện/trang (~245.574 bộ hoàn thành; 13/14 lưu kho chặn junshi; nâng maxPages=5000 đủ 4.440 trang Ngôn tình; hỗ trợ đọc trực tiếp).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 60, EstimatedTotal: 245574},
	{ID: "qb5", Name: "Toàn Bản Tiểu Thuyết (QB5.io)", Host: "www.qb5.io", Kind: "Trùng cụm Toàn Bản (Chặn EC2)", Note: "Cùng cụm máy chủ 45.79.x.x với Quanben.io/Quanben5 và đang timeout từ EC2 (đã có trọn bộ trên Quanben5).", Enabled: true, PullSupported: true, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 58, EstimatedTotal: 225019},
	{ID: "3ywx", Name: "Tam Nguyệt Văn Học (3YWX)", Host: "www.3ywx.com", Kind: "Pull-on-Read (Server yếu)", Note: "8 chuyên mục (/list1..8 gồm list4 lưu kho chặn junshi) + 8 mục Hoàn thành /full/1..8 (2 luồng an toàn cho origin yếu; đủ cover_url/trạng thái/ngày/số chương; hỗ trợ đọc trực tiếp).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 52, EstimatedTotal: 90000},
	// --- Public Domain / 100% Copyright-Free Classic Literature ---
	{ID: "gutenberg", Name: "Project Gutenberg (Kinh điển TQ)", Host: "www.gutenberg.org", Kind: "Miễn bản quyền (Public Domain)", Note: "100% Public Domain — 444+ tác phẩm kinh điển tiếng Trung (Tam Quốc, Thủy Hử, Tây Du Ký, Hồng Lâu Mộng…) qua API Gutendex.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 80, EstimatedTotal: 444},
	{ID: "zhwikisource", Name: "Wikisource Trung (Văn học cổ)", Host: "zh.wikisource.org", Kind: "Miễn bản quyền (Public Domain)", Note: "100% Public Domain / CC-BY-SA — hàng nghìn tiểu thuyết chương hồi Minh–Thanh–Dân Quốc qua MediaWiki API chính thức.", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 80, EstimatedTotal: 5000},
	{ID: "viwikisource", Name: "Wikisource Việt (Văn học VN)", Host: "vi.wikisource.org", Kind: "Miễn bản quyền (Public Domain)", Note: "100% Public Domain — tác phẩm văn học Việt Nam đã hết hạn bản quyền (Nam Cao, Vũ Trọng Phụng, Hồ Biểu Chánh, Truyện Kiều…).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 85, EstimatedTotal: 1500},
	{ID: "ctext", Name: "Chinese Text Project (CText)", Host: "ctext.org", Kind: "Miễn bản quyền (Public Domain)", Note: "Kho cổ văn & tiểu thuyết kinh điển Trung Hoa lớn nhất (Public Domain, tham chiếu API chính thức).", Enabled: true, PullSupported: false, CrawlSupported: false, DefaultHealth: "active", CoverRank: 75, EstimatedTotal: 30000},
	// --- VIP Metadata-Only Sources (Index catalog metadata only, do NOT fetch VIP chapters) ---
	{ID: "17k", Name: "17K Tiểu Thuyết (17K · Miễn phí)", Host: "www.17k.com", Kind: "Chính chủ miễn phí", Note: "19 shard chỉ lấy truyện MIỄN PHÍ (free=1 只看免费, style=0 bảng 30 bộ/trang, tách Đang ra/Hoàn thành cho 7 mục lớn, 2_22 lưu kho chặn junshi; đủ cover_url/số chữ/số chương/ngày/trạng thái; đọc chương miễn phí, chặn cứng VIP).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 90, EstimatedTotal: 100000},
	{ID: "jjwxc", Name: "Tấn Giang (JJWXC)", Host: "www.jjwxc.net", Kind: "Chính chủ VIP (Chỉ mục)", Note: "Chỉ lập chỉ mục metadata hiển thị (không vượt VIP).", Enabled: true, PullSupported: false, CrawlSupported: false, DefaultHealth: "vip_only", CoverRank: 92, EstimatedTotal: 4657500},
	{ID: "zongheng", Name: "Tung Hoành Miễn phí (Zongheng)", Host: "book.zongheng.com", Kind: "Chính chủ miễn phí", Note: "2 kênh chính chủ MIỄN PHÍ 100% v0 (Nam b0 · 217 trang + Hoa Ngữ Nữ b1 · 84 trang × 50 bộ = ~15.050 bộ; lọc chặn junshi/guanchang/danmei theo thẻ thể loại; đọc chương miễn phí, chặn cứng VIP).", Enabled: true, PullSupported: true, CrawlSupported: true, DefaultHealth: "active", CoverRank: 100, EstimatedTotal: 15050},
	{ID: "xbanxia", Name: "Bán Hạ (XBanxia)", Host: "www.xbanxia.cc", Kind: "Đã tắt (Lọc nội dung)", Note: "Đã tắt theo bộ lọc tuân thủ nội dung.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 65, EstimatedTotal: 432323},
	{ID: "txt80", Name: "TXT80 (八零电子书)", Host: "www.txt80.cc", Kind: "Đã tắt (Zero-Storage)", Note: "Đã tắt tải kho TXT trọn bộ để tuân thủ chính sách không lưu trữ.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 20, EstimatedTotal: 63520},
	{ID: "txt520", Name: "TXT520", Host: "www.txt520.com", Kind: "Đã tắt (Zero-Storage)", Note: "Đã tắt tải kho TXT trọn bộ để tuân thủ chính sách không lưu trữ.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 30, EstimatedTotal: 8315},
	{ID: "zxcs", Name: "Tri Hiên Tàng Thư (ZXCS)", Host: "www.zxcs.click", Kind: "Đã tắt (Zero-Storage)", Note: "Đã tắt tải kho TXT trọn bộ để tuân thủ chính sách không lưu trữ.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 55, EstimatedTotal: 1725},
	{ID: "qishu77", Name: "Qishu77 (TXT lưu trữ)", Host: "www.qishu77.cc", Kind: "Lưu trữ TXT (Tắt tự động)", Note: "Tạm lưu nhận diện nguồn TXT (trùng mã TXT80) cho luồng upload cục bộ sau này.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 20, EstimatedTotal: 61285},
	{ID: "qikoo", Name: "Qikoo (TXT lưu trữ)", Host: "www.qikoo.cc", Kind: "Lưu trữ TXT (Tắt tự động)", Note: "Tạm lưu nhận diện nguồn TXT (302 sang down.qishu99.cc) cho luồng upload cục bộ sau này.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 20, EstimatedTotal: 59424},
	{ID: "yakoo", Name: "Yakoo (TXT lưu trữ)", Host: "www.yakoo.cc", Kind: "Lưu trữ TXT (Tắt tự động)", Note: "Tạm lưu nhận diện nguồn TXT (302 sang d.txt80.la) cho luồng upload cục bộ sau này.", Enabled: false, PullSupported: false, CrawlSupported: false, DefaultHealth: "blocked", CoverRank: 20, EstimatedTotal: 57728},

	// --- Archived / VIP / Anti-Bot / Dead Sources (Preserved with honest health badges) ---
	{ID: "qidian", Name: "Khởi Điểm (Qidian)", Host: "www.qidian.com", Kind: "Chính chủ VIP", Note: "Chặn bot WAF / khóa chương VIP (chỉ lưu metadata đối chiếu).", Enabled: false, DefaultHealth: "blocked", CoverRank: 95},
	{ID: "idejian", Name: "Chưởng Duyệt (iDejian)", Host: "www.idejian.com", Kind: "Chính chủ VIP", Note: "Chặn bot HTTP 202 / yêu cầu app đọc.", Enabled: false, DefaultHealth: "blocked", CoverRank: 80},
	{ID: "fanqie", Name: "Cà Chua (Fanqie)", Host: "fanqienovel.com", Kind: "Chính chủ VIP", Note: "Mã hóa font chống bot (chỉ lưu metadata đối chiếu).", Enabled: false, DefaultHealth: "blocked", CoverRank: 88},
	{ID: "69shu", Name: "69 Thư Ba (69shu)", Host: "www.69shuba.com", Kind: "Chặn Cloudflare", Note: "Đang bật Cloudflare JS Challenge (đã có twkan.com thay thế 1:1).", Enabled: false, DefaultHealth: "blocked", CoverRank: 50},
	{ID: "69shuorg", Name: "69shu.org", Host: "www.69shu.org", Kind: "Lưu trữ", Note: "Nguồn cũ đổi ID truyện hoặc sai khớp mục lục.", Enabled: false, DefaultHealth: "mismatch", CoverRank: 10},
	{ID: "youyoukanshu", Name: "YouYouKanShu", Host: "www.youyoukanshu.com", Kind: "Nguồn chết", Note: "Trang nguồn không phản hồi hoặc đóng cửa.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "38kanshu", Name: "38KanShu (Mijiashe)", Host: "www.mijiashe.com", Kind: "Nguồn chết", Note: "Tên miền đã ngừng hoạt động.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "uuxs", Name: "UUXS", Host: "www.uuxs.tw", Kind: "Nguồn chết", Note: "Hết thời gian kết nối (Timeout).", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "yushubo", Name: "YuShuBo", Host: "www.yushubo.com", Kind: "Nguồn chết", Note: "Lỗi chứng chỉ SSL / ngắt kết nối.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "biqubu", Name: "BiQuBu", Host: "www.biqubu.com", Kind: "Nguồn chết", Note: "Lỗi chứng chỉ SSL / đóng cửa.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "xbiquge", Name: "XBiQuGe", Host: "www.xbiquge.cc", Kind: "Lưu trữ", Note: "ID truyện cũ không còn khớp (đổi chủ tên miền).", Enabled: false, DefaultHealth: "mismatch", CoverRank: 10},
	{ID: "dibaqu123", Name: "DiBaQu123", Host: "www.dibaqu123.com", Kind: "Chặn bot", Note: "Trả HTTP 403 Forbidden.", Enabled: false, DefaultHealth: "blocked", CoverRank: 10},
	{ID: "xinshuhaige", Name: "XinShuHaiGe", Host: "www.xinshuhaige.com", Kind: "Nguồn chết", Note: "Tên miền cũ chết (đã chuyển sang shuhaige.net).", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "shubao45", Name: "ShuBao45", Host: "www.shubao45.com", Kind: "Lưu trữ", Note: "ID truyện đã gán sang bộ khác.", Enabled: false, DefaultHealth: "mismatch", CoverRank: 10},
	{ID: "yikanxiaoshuo", Name: "YiKanXiaoShuo", Host: "www.yikanxiaoshuo.com", Kind: "Nguồn chết", Note: "Lỗi máy chủ HTTP 502 Bad Gateway.", Enabled: false, DefaultHealth: "dead", CoverRank: 10},
	{ID: "ixdzs", Name: "Ái Hạ (ixdzs8)", Host: "www.ixdzs8.com", Kind: "Chặn bot", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false, DefaultHealth: "blocked", CoverRank: 45},
	{ID: "wanbentxt", Name: "WanbenTXT", Host: "www.wanbentxt.com", Kind: "Chặn bot", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false, DefaultHealth: "blocked", CoverRank: 40},
	{ID: "qishuta", Name: "Kỳ Thư Tháp (Qishuta)", Host: "www.qishuta.org", Kind: "Chặn bot", Note: "Tạm khóa: trang đang bật bảo vệ JS challenge.", Enabled: false, DefaultHealth: "blocked", CoverRank: 35},
	{ID: "faloo", Name: "Phi Lư (Faloo)", Host: "b.faloo.com", Kind: "Chính chủ VIP", Note: "Khóa chương VIP / ảnh chống copy.", Enabled: false, DefaultHealth: "vip_only", CoverRank: 75},
	{ID: "ciweimao", Name: "Thứ Nguyên Miêu (Ciweimao)", Host: "www.ciweimao.com", Kind: "Chính chủ VIP", Note: "Khóa chương VIP đồng nhân.", Enabled: false, DefaultHealth: "vip_only", CoverRank: 75},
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
	if provider == "shuqi" {
		return 80
	}
	if p, ok := getProviderDef(provider); ok {
		return p.CoverRank
	}
	return 0
}

var liveProviders = map[string]NovelProvider{
	"ptwxz":    ptwxzProvider{},
	"qimao":    qimaoProvider{},
	"tadu":     taduProvider{},
	"shuhaige": shuhaigeProvider{},
	"uukanshu": uukanshuProvider{},
	"twkan":    twkanProvider{},
	"xbanxia":  xbanxiaProvider{},
	"trxs":     trxsProvider{},
	"quanben":  quanbenProvider{},
	"quanben5": quanben5Provider{},
	"ttshu8":    ttshu8Provider{},
	"3ywx":      ywx3Provider{},
	"17k":       k17Provider{},
	"biquge365": biquge365Provider{},
	"sto55":     sto55Provider{},
	"ihuaben":   ihuabenProvider{},
	"hjwzw":     hjwzwProvider{},
	"shucang":   shucangProvider{},
	"czbooks":   czbooksProvider{},
	"jjwxc":    jjwxcProvider{},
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
	// HJWZW (Hoàng Kim Ốc): tw.hjwzw.com/Book/35815 or /Book/Chapter/35815 or /Book/Read/35815,123
	{
		Provider: "hjwzw",
		Re:       regexp.MustCompile(`(?i)hjwzw\.com/Book/(?:Chapter/|Read/)?(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "hjwzw", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://tw.hjwzw.com/Book/%s", m[1]),
			}
		},
	},
	// Shucang (Thư Thương Võng): www.shucang.cc/shucang/1129749/ or /shucang/1129749_index.html or /shucang/1129749_1061545.html
	{
		Provider: "shucang",
		Re:       regexp.MustCompile(`(?i)shucang\.cc/shucang/(\d+)(?:[/_\.]|$)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "shucang", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.shucang.cc/shucang/%s/", m[1]),
			}
		},
	},
	// Sto55 / Sto520 (思兔閱讀): sto55.com/book/64889/ or sto520.com/book/64889/123.html
	{
		Provider: "sto55",
		Re:       regexp.MustCompile(`(?i)sto(?:55|520)\.com/book/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "sto55", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://sto55.com/book/%s/", m[1]),
			}
		},
	},
	// Ihuaben (话本小说): www.ihuaben.com/book/12581012.html or /list/12581012.html or /book/12581012/76573260.html
	{
		Provider: "ihuaben",
		Re:       regexp.MustCompile(`(?i)ihuaben\.com/(?:book|list)/(\d+)(?:\.html|/|$)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "ihuaben", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.ihuaben.com/book/%s.html", m[1]),
			}
		},
	},
	// TTShu8: www.ttshu8.net/book/12345/ or /info/12345.html or /123_12345/ or /12345/
	{
		Provider: "ttshu8",
		Re:       regexp.MustCompile(`(?i)ttshu8\.net/(?:book/|info/|xs/)?(?:\d+_)?(\d+)(?:\.html|/)?`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "ttshu8", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.ttshu8.net/book/%s/", m[1]),
			}
		},
	},
	// Quanben5: www.quanben5.com/n/{slug}/
	{
		Provider: "quanben5",
		Re:       regexp.MustCompile(`(?i)quanben5\.com/n/([a-z0-9_-]+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "quanben5", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.quanben5.com/n/%s/", m[1]),
			}
		},
	},
	// QB5.io: www.qb5.io/xs-12345.html
	{
		Provider: "qb5",
		Re:       regexp.MustCompile(`(?i)qb5\.io/xs-(\d+)\.html`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "qb5", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.qb5.io/xs-%s.html", m[1]),
			}
		},
	},
	// 3YWX: www.3ywx.com/135/135245/
	{
		Provider: "3ywx",
		Re:       regexp.MustCompile(`(?i)3ywx\.com/(\d+)/(\d+)/?`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "3ywx", ExternalID: m[2], DirPrefix: m[1],
				CanonicalURL: fmt.Sprintf("https://www.3ywx.com/%s/%s/", m[1], m[2]),
			}
		},
	},
	// 17K (VIP metadata-only): www.17k.com/book/3687595.html
	{
		Provider: "17k",
		Re:       regexp.MustCompile(`(?i)17k\.com/book/(\d+)\.html`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{
				Provider: "17k", ExternalID: m[1],
				CanonicalURL: fmt.Sprintf("https://www.17k.com/book/%s.html", m[1]),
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
	// shuhaige.net (replaces dead xinshuhaige.com)
	{
		Provider: "shuhaige",
		Re:       regexp.MustCompile(`(?i)(?:^|//)(?:www\.|m\.)?shuhaige\.net/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "shuhaige", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.shuhaige.net/%s/", m[1])}
		},
	},
	// uukanshu (live uukanshu.cc/book/{id}/ or /book/{id}.html + legacy uukanshu.com/b/{id}/)
	{
		Provider: "uukanshu",
		Re:       regexp.MustCompile(`(?i)uukanshu\.(?:com|net|cc)/(?:book/|b/|book\.aspx\?id=)(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "uukanshu", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://uukanshu.cc/book/%s/", m[1])}
		},
	},
	// twkan (live 1:1 replacement for 69shu / 69shuba)
	{
		Provider: "twkan",
		Re:       regexp.MustCompile(`(?i)twkan\.com/(?:book|txt)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "twkan", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://twkan.com/book/%s.html", m[1])}
		},
	},
	// xbanxia (female-oriented Romance / Danmei)
	{
		Provider: "xbanxia",
		Re:       regexp.MustCompile(`(?i)xbanxia\.(?:cc|com)/books/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "xbanxia", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.xbanxia.cc/books/%s.html", m[1])}
		},
	},
	// trxs (Fanfiction / Đồng nhân)
	{
		Provider: "trxs",
		Re:       regexp.MustCompile(`(?i)trxs\.(?:cc|me)/tongren/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "trxs", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.trxs.cc/tongren/%s.html", m[1])}
		},
	},
	// quanben.io (Completed / Full novels)
	{
		Provider: "quanben",
		Re:       regexp.MustCompile(`(?i)quanben\.io/n/([a-z0-9_-]+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "quanben", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://quanben.io/n/%s/", m[1])}
		},
	},
	// czbooks.net (Mega overseas aggregator)
	{
		Provider: "czbooks",
		Re:       regexp.MustCompile(`(?i)czbooks\.net/n/([a-z0-9_-]+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "czbooks", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://czbooks.net/n/%s", m[1])}
		},
	},
	// biquge365.net (Cloudflare SIN high-volume aggregator; preserve leading zeros in book ID e.g. 070221)
	{
		Provider: "biquge365",
		Re:       regexp.MustCompile(`(?i)biquge365\.net/(?:newbook|book|chapter)/(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "biquge365", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.biquge365.net/newbook/%s/", m[1])}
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
	// jjwxc (web onebook.php, book2/, or Android CDN API)
	{
		Provider: "jjwxc",
		Re:       regexp.MustCompile(`(?i)jjwxc\.net/(?:onebook\.php\?novelid=|book2/|androidapi/[a-z]+\?novelId=)(\d+)`),
		Build: func(m []string, _ string) ParsedNovelURL {
			return ParsedNovelURL{Provider: "jjwxc", ExternalID: m[1], CanonicalURL: fmt.Sprintf("https://www.jjwxc.net/onebook.php?novelid=%s", m[1])}
		},
	},
	// SangTacViet redirect URL: sangtacviet.com/truyen/{provider}/1/{extID}/
	{
		Provider: "stv",
		Re:       regexp.MustCompile(`(?i)sangtacviet\.(?:com|pro|vip)/truyen/([a-z0-9]+)/\d+/([a-z0-9_-]+)`),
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
			case "shuhaige":
				p.CanonicalURL = fmt.Sprintf("https://www.shuhaige.net/%s/", extID)
			case "uukanshu":
				p.CanonicalURL = fmt.Sprintf("https://uukanshu.cc/book/%s/", extID)
			case "twkan":
				p.CanonicalURL = fmt.Sprintf("https://twkan.com/book/%s.html", extID)
			case "xbanxia":
				p.CanonicalURL = fmt.Sprintf("https://www.xbanxia.cc/books/%s.html", extID)
			case "trxs":
				p.CanonicalURL = fmt.Sprintf("https://www.trxs.cc/tongren/%s.html", extID)
			case "quanben":
				p.CanonicalURL = fmt.Sprintf("https://quanben.io/n/%s/", extID)
			case "czbooks":
				p.CanonicalURL = fmt.Sprintf("https://czbooks.net/n/%s", extID)
			case "biquge365":
				p.CanonicalURL = fmt.Sprintf("https://www.biquge365.net/newbook/%s/", extID)
			case "hjwzw":
				p.CanonicalURL = fmt.Sprintf("https://tw.hjwzw.com/Book/%s", extID)
			case "shucang":
				p.CanonicalURL = fmt.Sprintf("https://www.shucang.cc/shucang/%s/", extID)
			case "sto55":
				p.CanonicalURL = fmt.Sprintf("https://sto55.com/book/%s/", extID)
			case "ihuaben":
				p.CanonicalURL = fmt.Sprintf("https://www.ihuaben.com/book/%s.html", extID)
			case "jjwxc":
				p.CanonicalURL = fmt.Sprintf("https://www.jjwxc.net/onebook.php?novelid=%s", extID)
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

// mapZhGenre maps common Chinese genre strings (Simplified or Traditional) to our canonical Vietnamese genres.
func mapZhGenre(zh string) string {
	s := TradToSimp(strings.TrimSpace(zh))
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
	case strings.Contains(s, "耽美"), strings.Contains(s, "纯爱"), strings.Contains(s, "百合"):
		return "Đam mỹ"
	case strings.Contains(s, "同人"), strings.Contains(s, "二次元"), strings.Contains(s, "轻小说"):
		return "Đồng nhân"
	default:
		return "Khác"
	}
}
