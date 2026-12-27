# Đo tốc độ và đối soát dữ kiện từng nguồn trên EC2

> Tài liệu ghi nhận kết quả kiểm chứng thực tế trên EC2 (`t4g.small` Singapore, SQLite WAL + FTS5) để đối chiếu với nhật ký chạy mới sau mỗi lần nguồn đổi cấu trúc hoặc tốc độ phản hồi.

## 1. Mức đồng thời tham chiếu theo nguồn

| Nguồn | Domain | Số luồng | Lý do cấu hình | Ghi chú tình trạng EC2 |
|---|---|---:|---|---|
| **CZBooks** | `czbooks.net` | **10** | Chịu tải tốt, ổn định ở 10 luồng, 16 danh mục sạch × tối đa 2.500 trang | Hoạt động tốt (cần Chrome UA đầy đủ) |
| **UUkanshu** | `uukanshu.cc` | **4** | Sửa đủ **10 mục thật `class_1..10`** (`class_4` lưu kho chặn `junshi`, sửa lỗi đảo `5`/`6` & gán sai `7`/`8`, bổ sung `9`/`10`) + `/quanben/` (nâng trạng thái Hoàn thành) | ~27.016 bộ (`25.113` công khai + `1.903` `class_4` lưu kho chặn, 906 + 282 trang) |
| **TRXS** | `www.trxs.cc` | **10** | Kho nhỏ (295 trang), mở trực tiếp không rate-limit | Hoạt động tốt (100% Đồng nhân) |
| **Tadu** | `www.tadu.com` | **4** | 28 shard thật (Nam `98` + Nữ `122` + ACG `270`, bỏ Xuất bản `79`; tách đúng trạng thái `t`/`f` ở **ô 2** cho 6 mục chạm trần 500 trang; bổ sung `108`/`113` lưu kho chặn `junshi`) | ~120.000–145.000 bộ (`108` + `113` ~4.840 bộ lưu kho chặn) |
| **Shuhaige** | `www.shuhaige.net` | — | **Tạm bỏ qua (nguồn quan trọng ~326k ID):** IP `107.148.95.35` timeout cổng 80/443 từ 25/12/2026 | Chờ server sống lại hoặc tên miền mới |
| **TTShu8** | `www.ttshu8.net` | **6** | `/sort/{cat}/` bị khóa cứng tối đa **20 trang** + 6 BXH | Danh mục HTML lộ ~11k (357k ID nằm ở sitemap URL-only) |
| **Quanben5** | `www.quanben5.com` | **6** | 14 mục sạch thật (`1..12, 15, 18`; bỏ `13` Quân sự & `14` Lịch sử) × tối đa 2.500 trang | Hoạt động tốt |
| **PTWXZ** | `www.ptwxz.com` → `www.piaotia.com` | **1** | Gọi thẳng `https://www.piaotia.com` (bỏ 2 vòng 301) · Piaotia giới hạn ~22 req/10s nên 1 luồng + nghỉ 450ms/trang (~1,6 req/s, ~3.000 bản ghi/phút) chạy liên tục không dính limit | ~16.092 bộ (`14.352` công khai + `1.740` `booksort4` Quân sự/Lịch sử lưu kho chặn) |
| **Quanben.io** | `quanben.io` | **4** | Trước chạy 10 luồng gây rớt kết nối (`HTTP 000`), hạ còn 4 luồng | Đang tạm timeout từ IP EC2 |
| **QB5.io** | `www.qb5.io` | **4** | Trước chạy 10 luồng gây rớt kết nối (`HTTP 000`), hạ còn 4 luồng | Đang tạm timeout từ IP EC2 |
| **3YWX** | `www.3ywx.com` | **2** | Chạy 3–4 luồng bị server ngắt kết nối sớm ở trang 46/855 | `/list1/` có 855 trang, `/full/` 707 trang, `/top/` 707 trang |
| **Qimao** | `www.qimao.com` | **1** | Aliyun WAF gắt — giữ 1 luồng + nghỉ 450ms/trang; dùng **37 chuyên mục gốc Nam + Nữ** (tách mục con 3 nhóm chạm trần 9.990: `1`, `2`, `203`; bỏ cứng `203-315` 官场; dùng sort hợp lệ `click`) | ~60.000–75.000 bộ gốc (`56` Lịch sử + `60` Quân sự ~5.073 bộ lưu kho chặn) |
| **TWKan** | `twkan.com` | — | Cloudflare 403 chặn cứng IP EC2 | Chỉ mở được từ IP cá nhân (không vượt WAF) |

## 2. Nguyên tắc dữ liệu chuẩn xác (Cấm tuyệt đối ước tính)

- **KHÔNG ước tính số chương từ số chữ** (`word_count / 2500` đã bị xóa hoàn toàn).
- **Số chương (`chapter_count`)** chỉ lấy từ:
  1. Mục lục thật (`toc_fetched_at > 0`) khi mở truyện / làm mới mục lục — luôn được ưu tiên ghi đè lên `novels.best_chapter_count`.
  2. Số chương ghi tường minh trong tiêu đề chương cuối (`第1234章`, `第一千二百二十二章`). Nếu không có → để `0`.
- **Chỉ số từng nguồn (đã xác minh DOM thực tế, không trộn lẫn)**:
  - **CZBooks**: `fas fa-bookmark` = `收藏數` (lượt sưu tầm → `source_likes`), `fas fa-eye` = `觀看數` (lượt xem → `source_views`). Không phải nguyệt phiếu.
  - **Qimao (`www.qimao.com`, Nuxt SSR)**:
    - **37 shard chuyên mục thật (Nam `0` + Nữ `1`, 15 truyện/trang, trần 666 trang = 9.990/shard, 1 luồng + nghỉ 450ms/trang, sort hợp lệ `click`)**:
      - Tách mục con cho 3 nhóm chạm trần 9.990: `1` 现代言情 (9 mục con), `2` 古代言情 (7 mục con), `203` 都市 (8 mục con sạch — **bỏ cứng `203-315` 官场**).
      - Các nhóm dưới trần: `202` 玄幻奇幻 (8.637), `4` 幻想言情 (4.260), `205` 武侠仙侠 (2.683), `207` N次元 (2.433), `204` 奇闻异事 (1.657), `64` 科幻 (1.548), `75` 游戏 (652), `307` 现实主义 (507), `206` 体育 (396), `306` 现实题材 (380), `277` 衍生言情 (170), và **`56` 历史 (4.959) + `60` 军事 (114) lưu kho chặn `junshi`**.
      - *(Không cào kênh Xuất bản `2` — sách kỹ năng/xã hội/thiếu nhi.)*
    - **Metadata trang danh sách (`/shuku/...`)**: `external_id`, `original_title`, `original_author`, `cover_url` HD `360×480` (`img.book-cover-src`, lưu DB dự phòng chưa hiển thị), `a.s-category` (thể loại chi tiết), `em.s-status`, `em.s-words-num` (`word_count`), `em.s-update-time` (`source_date`), và **`latest_chapter_title` trong `window.__NUXT__` → tách số chương tường minh `chapter_count` (0 request thừa!)**.
    - **Metadata trang chi tiết (`/shuku/{id}/`)**: `作品目录 N章` (`chapter_count` thật), `latest_chapter_title`, `万字` → `word_count`, `次阅读` → `source_views`, `累计人气值` → `source_popularity`, `评分` → `rating`; mục lục thật tải lười qua `/api/book/chapter-list?book_id={id}`.
  - **PTWXZ (`www.ptwxz.com` → 301 `www.piaotia.com`, `GB18030`)**:
    - **9 chuyên mục thật (`booksort1..9`, 30 truyện/trang, 1 luồng + nghỉ 450ms/trang trên `https://www.piaotia.com`, `maxPages=250`)**:
      - `booksort1` 玄幻魔法 (`xuanhuan`, 141 trang · 4.224)
      - `booksort2` 武侠修真 (`wuxia`, 60 trang · 1.790)
      - `booksort3` 都市言情 (`dushi`, 137 trang · 4.107)
      - `booksort4` 历史军事 (`junshi`, 58 trang · 1.740 — **lưu kho DB + tự động đưa vào `rights_blacklist` `status='blocked'`**)
      - `booksort5` 网游竞技 (`wangyou`, 41 trang · 1.205)
      - `booksort6` 科幻小说 (`kehuan`, 59 trang · 1.743)
      - `booksort7` 恐怖灵异 (`qita`, 9 trang · 250)
      - `booksort8` 同人漫画 (`tongren`, 31 trang · 919)
      - `booksort9` 其他类型 (`qita`, 4 trang · 114)
    - **Metadata trang danh sách (`booksort`)**: `external_id`, `dir`, `original_title`, `latest_chapter` (tách `chapter_count` tường minh nếu có), `original_author`, `td[3]` tính theo **byte** → chia `/2` ra `word_count`, `td[4]` ngày cập nhật, `td[5]` trạng thái (`连载中`/`全本`), và chuỗi `cover_url` (`https://www.piaotia.com/files/article/image/{dir}/{id}/{id}s.jpg`, lưu dự phòng chưa hiển thị).
    - **Metadata trang chi tiết (`bookinfo/{dir}/{id}.html`)**: `类 别：`, `作 者：`, `文章状态：` (fallback `连载状态：`), `全文长度：` (`word_count` thật), `收藏数：` (`source_likes`), `总推荐数：` (`source_popularity`), `cover_url`.
  - **UUkanshu (`uukanshu.cc`, Phồn→Giản)**:
    - **10 chuyên mục thật (`class_1..10`, 30 truyện/trang, 4 luồng, `maxPages=300`) + `/quanben/` (282 trang)**:
      - `class_1` 玄幻奇幻 (`xuanhuan`, 128 trang · 3.814), `class_2` 武俠仙俠 (`wuxia`, 72 trang · 2.157), `class_3` 現代都市 (`dushi`, 169 trang · 5.053), `class_4` 歷史軍事 (`junshi`, 64 trang · 1.903 — **lưu kho chặn**), `class_5` 科幻小說 (`kehuan`, 77 trang · 2.297), `class_6` 遊戲競技 (`wangyou`, 49 trang · 1.447), `class_7` 恐怖靈異 (`qita`, 7 trang · 192), `class_8` 言情小說 (`yanqing`, 195 trang · 5.823), `class_9` 動漫同人 (`tongren`, 114 trang · 3.403), `class_10` 其他類型 (`qita`, 31 trang · 927).
      - Shard #11 `/quanben/{page}.html` (282 trang · ~8.460 bộ Hoàn thành) chạy sau cùng để nâng `status` sang `Hoàn thành` mà không ghi đè thể loại đã gắn.
    - **Metadata trang danh sách (`.bookbox`)**: `h4.bookname a` (ID + tên), 3 thẻ `div.author` (`作者：` → tác giả, `字數：` → `word_count` thật không chia 2, `閱讀量：` → `source_views`), `div.cat a` (chương mới nhất → tách `chapter_count`), và quy luật `cover_url` `https://image.uukanshu.cc/{id/1000}/{id}/{id}s.jpg`.
  - **Shuhaige**: cột kích thước/số chữ tính theo **byte** (gấp đôi số chữ thật) → luôn chia `/2`. *(Tạm hoãn chờ server sống lại.)*
  - **Tadu (`www.tadu.com`)**:
    - **Cấu trúc URL chuẩn**: `/store/{cat}-{status}-{words}-{sort}-{free}-20-p-{page}-{channel}` (ô 2 là trạng thái `a`=tất cả, `t`=Đang ra, `f`=Hoàn thành; ô 4 là thứ tự sắp xếp `0`=mới cập nhật; ô 5 là `a`=tất cả, `f`=miễn phí, `t`=VIP).
    - **28 shard thật (Nam `98` + Nữ `122` + ACG `270`, 20 truyện/trang, trần 500 trang = 10.000/shard, 4 luồng)**: tách đúng `t`/`f` cho 6 mục chạm trần (`99`, `103`, `135`, `104`, `129`, `133`), bổ sung `108` (`历史架空`) & `113` (`军事战争`) lưu kho chặn `junshi`, bỏ Xuất bản `79`.
    - **Metadata trang danh sách**: `a.bookNm` (ID + tên), `a.authorNm`, `img[data-src]` (`cover_url`, lọc bỏ `coverBg.jpg`, chuẩn hóa `//`), `a.classifyLt` (thể loại), `a.updateNew` (chương mới nhất → tách `chapter_count` tường minh), `.condition span` (`word_count`), `.condition a` (`status`). **Không có** lượt xem/lượt thích.


## Đo lại trên EC2 và cách đọc kết quả

Đợt đo đọc danh mục công khai trên EC2 ARM64, mỗi nguồn dùng trang đầu rồi một lô ở trần cấu hình. Đếm ID khác nhau trong lô, trước bộ lọc. Thời gian dưới đây chỉ gồm tải và phân tích HTML, chưa gồm ghi DB.

| Nguồn | Luồng thử | ID khác nhau | Thời gian lô (ms) |
|---|---:|---:|---:|
| PTWXZ | 4 | 120 | 360 |
| Tadu | 6 | 120 | 575 |
| UUkanshu /class_ | 10 | 270 | 528 |
| TRXS | 10 | 200 | 546 |
| CZBooks | 10 | 720 | 444 |
| TTShu8 | 6 | 286 | 567 |
| Quanben5 | 6 | 108 | 547 |
| 3YWX | 2 | 40 | 496 |
| Qimao | 1 | 15 | 746 |
| 17K | 3 | 90 | 1.347 |

Shuhaige, Quanben và QB5.io timeout 20 giây ở cả hai lượt đo đầu. Gutenberg và hai Wikisource dùng phân trang API tuần tự. Tôn trọng trạng thái chặn TWKan. Catalogue thay đổi theo thời gian, các lô thử ngắn chưa xác định được trần tối ưu dài hạn.

- Theo dõi tốc độ bản ghi hợp lệ, tính cả cập nhật. Đối chiếu số truyện duy nhất bằng COUNT(*) trên novels. Trường next_page của bảng điều khiển là số trang đã ghi. Con trỏ tiếp tục thực nằm trong crawl_progress.
- Bản mới quét lại từ đầu các tác vụ cũ chưa có checkpoint an toàn. Sau đó lưu chuyên mục, trang, danh sách trang đã ghi trong lô lỗi và các chuyên mục hoãn. Tiến trình chỉ nhận lại job running khi server khởi động. Job paused cần người vận hành bấm tiếp tục.
- Đối soát crawl_seen theo cặp nhà cung cấp và external_id với novel_sources. accepted=1 nếu ID từng được chấp nhận từ khi bật theo dõi. Với accepted=0, đối chiếu nhật ký lọc. Chi tiết đã từng bị chặn có thể thay đổi giữa các lượt.
- Trạng thái partial áp dụng khi chạm giới hạn trang, lặp danh mục hoặc không còn kết quả theo quy tắc HTML. finished trên API chỉ mô tả danh mục API đã cấu hình. Tỷ lệ trên giao diện dùng ước tính do nguồn cung cấp.
- TTShu8 trên SQLite đối chiếu thêm sitemap/info_*.xml, chỉ nhận đường dẫn giới thiệu cùng host. tt_manifest chứa ID công khai. Các ID thiếu trong crawl_seen cần lấy metadata và qua bộ lọc. Chạy lại kho để kiểm tra sitemap mới sau khi lượt cũ kết thúc.
- Kiểm thử mất kết nối và thoát bất ngờ dùng SQLite tạm. Chạy go test -race ./... từ backend. TestWaveRestart, TestNetworkLossRestart dùng lô 761–770 với trang 764 lỗi. TestAuditRejectsUncommittedID kiểm tra thiếu dòng sau khi ghi. TestDeferredShards kiểm tra phục hồi nhiều chuyên mục. Test17KPublicList và TestTTManifestMetadataOnly kiểm tra HTML.

### Đối soát SQLite trong lúc chạy

Từ thư mục gốc của bản triển khai, chạy `python3 scripts/audit-crawl.py data/thongtha.db > /tmp/crawl-check.csv`. Tập lệnh mở DB chỉ đọc, dùng một giao dịch nhất quán và in tổng novels ra stderr. `missing_accepted` đếm ID đã qua bộ lọc nhưng thiếu liên kết nguồn. `source_rows` có thể nhỉnh hơn `accepted_ids` trong khoảng giữa hai giao dịch ghi và kiểm tra. Nếu chênh lệch kéo dài, cần kiểm tra lại. `sitemap_not_checked` so sánh với phần sitemap đã tải đến lúc đọc. `excluded_ids` là số ID chưa từng vượt qua bộ lọc. Bảng này chưa đo ID nằm ngoài mọi liên kết được khám phá hoặc ID mà parser bỏ qua trước khi chuyển vào bộ lọc.

Bản ghi kiểm thử EC2 có trong [CSV đối soát](doi-soat-ec2.csv). Không cộng số hàng nguồn thành số truyện vì một truyện có thể xuất hiện ở nhiều nguồn. Trên EC2 đã kiểm tra trang 20, 21, 22 cùng trả tiêu đề trang 20 tại TTShu8 /sort/1/. Nguồn 17K sử dụng /all/book/{nhóm}_0_0_0_0_0_1_{trang}.html và .alltextmiddle dt a. Trang giới thiệu TTShu8 chỉ lấy tên, tác giả, chuyên mục rồi áp dụng cùng bộ lọc với trang danh mục.

### Kết quả vận hành thực tế

- Đã sao lưu trước khi chạy trên SQLite trống. Bắt đầu với PTWXZ và 17K. Sau khi restart ứng dụng, quan sát PTWXZ tiếp tục từ trang 21 và 17K tiếp tục sau trang 30. Thử tải đồng thời phát hiện SQLite bận khi ghi đối soát. Đã dùng chung khóa ghi và kiểm tra con trỏ sau khi restart lần nữa.
- go test -race ./... qua toàn bộ backend. Bộ kiểm thử riêng trên ARM64 EC2 qua cả 6 trường hợp trên. Khi trang 764 bị ngắt HTTP, 9 ID khác được ghi và tiến trình thoát với SQLite còn mở. Tiến trình kế tiếp chỉ tải lại 764 và xác minh đủ 10 ID. Đây là test ngắt mạng trên HTTP server thử nghiệm.
- Chỉ mục TTShu8 ghi nhận 357.117 ID duy nhất trong 120 sitemap công khai tại lúc lấy. Hàng đợi xử lý metadata có thể chạy nhiều giờ. Bản ghi lỗi vẫn ở danh sách thiếu. Giới hạn 6 kết nối và giảm tốc khi gặp lỗi.
- TRXS và UUkanshu đã quét lần lượt 295 và 695 trang, trạng thái partial do chưa có chỉ mục độc lập để xác minh rằng không có trang bị bỏ sót. Trên UUkanshu bỏ /shuku/ do trả về 0 mục, dùng /class_/.
- Shuhaige, Quanben, QB5.io chưa đo được tốc độ ghi khi EC2 không hoàn thành kết nối. Dùng bộ đếm tiến độ và trạng thái chờ, tránh đánh dấu xong khi 0 trang.
