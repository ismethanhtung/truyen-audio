# Sổ Tay Tư Duy & Quy Trình Tối Ưu Nguồn Cào (Crawler Playbook)

> Tài liệu đúc kết quy trình điều tra và tối ưu từng nguồn truyện từ thực tế vận hành trên EC2 (`t4g.small`, SQLite WAL + FTS5), luôn tuân thủ tuyệt đối [RULES-VA-KIEN-TRUC-HE-THONG.md](./RULES-VA-KIEN-TRUC-HE-THONG.md).

---

## 1. Quy Trình 6 Bước Trước Khi Sửa Code Bất Kỳ Nguồn Nào

1. **Đọc DOM thật — không bao giờ đoán theo tài liệu cũ hay code cũ:**
   - Tải trực tiếp trang danh sách (`page=1` và trang cuối) + 1 trang chi tiết bằng HTTP thật.
   - Kiểm tra **chuỗi redirect (`301/302`)**: nếu domain cũ chuyển hướng 1–2 vòng sang domain mới (như `ptwxz.com` → `http://piaotia.com` → `https://piaotia.com`), **gọi thẳng URL đích HTTPS** để giảm 50–66% số request & TLS hop (đỡ dính WAF/Cloudflare).
2. **Soi dữ liệu ẩn trong payload SSR (`window.__NUXT__`, `__NEXT_DATA__`, JSON inline):**
   - Nhiều trang hiện đại (như Qimao) **không render hết trường lên HTML card**, nhưng nhúng sẵn toàn bộ object JSON trong thẻ `<script>` của chính trang danh sách đang tải.
   - **Bài học vàng (Qimao):** Thẻ `li.qm-cover-text-item` không hiển thị chương mới nhất, nhưng `window.__NUXT__` ngay trên cùng trang đó lại có sẵn `book_id` + `latest_chapter_title` cho **15/15 truyện** → tách được `chapter_count` tường minh với **0 request thừa** (tiết kiệm 65.000 request / ~12 tiếng cào!).
   - Luôn kiểm tra trước `window.__NUXT__` / `__INITIAL_STATE__` / API JSON nội bộ trước khi nghĩ đến việc cào từng trang chi tiết.
3. **Bóc tách cây chuyên mục thật & tìm trần phân trang (Pagination Cap):**
   - Không dùng trang tổng hợp lẫn lộn (`booksort0`, `finish`, `short`, `all` thiếu thể loại) nếu nguồn có cây chuyên mục thật.
   - Đo số lượng (`count` / trang cuối) của **từng chuyên mục cha**.
   - Nếu chuyên mục cha **chạm trần hiển thị** (vd Qimao trần `666 trang × 15 = 9.990`, Tadu trần `500 trang × 20 = 10.000`), **tách xuống mục con (`cat2`)** hoặc **tách theo trạng thái (`Đang ra` / `Hoàn thành`) / khoảng độ dài** chỉ riêng cho các nhóm chạm trần → vượt trần mà **không tạo shard trùng lặp vô ích**.
   - Kiểm tra kỹ **tham số hợp lệ** của URL filter (tránh lỗi như Qimao cũ truyền `update`/`new` không tồn tại khiến server trả trùng lại `click`).
4. **Đối chiếu từng trường Metadata & Quy tắc Tuân thủ:**
   - Kiểm tra nhãn thật trên HTML (vd PTWXZ dùng `文章状态：` chứ không phải `连载状态：`; `td[3]` tính theo byte phải chia `/2`).
   - **Lưu `cover_url`** (chuỗi URL ngoài trong `novels.cover_url` & `novel_sources.cover_url`, chưa hiển thị trên UI, không tải tệp ảnh nhị phân).
   - **Bỏ hoàn toàn `description`** (không lưu văn án vào DB).
   - **Phân loại Cửa lọc 1:**
     - `danmei`, `guanchang` (vd `203-315` 官场 trên Qimao) → **bỏ cứng ngay từ cấu hình shard & `mapCategory`**, không lưu DB.
     - `junshi` (Quân sự / Lịch sử) → **vẫn cào và lưu kho DB**, nhưng **tự động đưa vào `rights_blacklist` (`status='blocked'`, `reason='auto_category_junshi'`)** để ẩn hoàn toàn khỏi giao diện công khai & chặn đọc `HTTP 451`.
     - Thể loại lạ chưa nhận diện → rơi về `qita` (**Khác**), không bao giờ gán mặc định `xuanhuan`.
5. **Đo ngưỡng Rate-Limit thật trên EC2 thay vì đoán số luồng:**
   - Nếu thấy mẫu hình *chạy được N trang rồi đồng loạt rớt 1 đợt, nghỉ vài giây lại chạy được N trang* → đó là **WAF/Cloudflare sliding-window rate-limit** (vd Piaotia chặn ở ~22–24 req/10s).
   - **Nghịch lý tốc độ:** Giảm từ 2–4 luồng (hay bị khựng retry 4,5s + hoãn shard) xuống **1 luồng + nghỉ đều 450ms** (~1,6 req/s) thường cho **tốc độ thực tế cao hơn** (~3.000–4.000 bản ghi/phút vs ~2.100 bản ghi/phút) và **0 mục chờ / 0 lỗi**.
6. **Kiểm chứng 4 điểm sau khi deploy lên EC2:**
   - Tốc độ thực tế & `0 mục chờ` (`sync_jobs` + `crawl_progress`).
   - Tỷ lệ điền `cover_url` (`100%`), `description` (`0%`), `chapter_count` / `word_count` / `genre` chuẩn xác.
   - `junshi` đã vào `rights_blacklist` (`auto_category_junshi`), ẩn trên `/api/library` (cả `total` lẫn danh sách `genres`), và trả **`HTTP 451`** khi gọi `/api/books/{id}/1`.
   - Ghi nhận kết quả thật vào [NGUON-CAO-VA-CAU-HINH-LUONG.md](./NGUON-CAO-VA-CAU-HINH-LUONG.md) và thêm unit test chống hồi quy.

---

## 2. Nhật Ký Kỹ Thuật Từng Nguồn Đã Tối Ưu

| Nguồn | Phát hiện then chốt | Tối ưu áp dụng | Kết quả thực tế trên EC2 |
|---|---|---|---|
| **PTWXZ** (`piaotia.com`) | `booksort0` gán nhầm toàn bộ sang `xuanhuan`; 2 vòng 301 mỗi request; Piaotia chặn >22 req/10s; `FetchMetadata` sai nhãn `文章状态：`. | Tách 9 mục thật `booksort1..9` (`booksort4` lưu kho chặn `junshi`); gọi thẳng `https://www.piaotia.com`; 1 luồng + 450ms; lưu `cover_url`. | **540/540 trang**, **16.060/16.090 ID hợp lệ**, 100% `cover_url`, `1.738` `junshi` tự chặn `HTTP 451`. |
| **Qimao** (`qimao.com`) | Tham số `update`/`new` không hợp lệ (trùng `click`); 3 mục lớn chạm trần 9.990; **`latest_chapter_title` ẩn sẵn trong `window.__NUXT__`** của trang danh sách (15/15 truyện). | 37 shard Nam+Nữ không trùng (tách mục con `1`, `2`, `203`, bỏ cứng `203-315` 官场); đọc `latest_chapter_title` từ `window.__NUXT__` (0 request thừa); lấy `cover_url` HD & `source_date`; 1 luồng + 450ms. | ~198ms/trang, **~1.250 bản ghi/phút**, 0 lỗi WAF, 100% `cover_url`, ~89% có ngay `chapter_count` thật từ trang list. |
| **Tadu** (`tadu.com`) | Code cũ nhầm ô 4 (`sort`) là trạng thái → tách 4 mục chạm trần vô tác dụng; thiếu 2 mục chạm trần (`135`, `133`) & 2 mục `junshi` (`108`, `113`); thiếu `cover_url` (`img[data-src]`). | 28 shard Nam+Nữ+ACG (bỏ Xuất bản `79`); tách đúng ô 2 (`t`/`f`) cho cả 6 mục chạm trần; lấy `img[data-src]` (bỏ `coverBg.jpg`, chuẩn hóa `//`); tách `chapter_count` từ `a.updateNew`; 4 luồng. | ~309ms/đợt 4 luồng, **~13.212 bản ghi/phút**, 0 mục chờ, **100%** `cover_url`, **90,5%** có ngay `chapter_count` thật (CPU 19%, RAM 204 MiB khi chạy song song Qimao). |
| **Shuhaige** (`shuhaige.net`) | **Tạm bỏ qua (nguồn quan trọng ~326k ID trong sitemap):** IP `107.148.95.35` timeout cả cổng 80/443 từ EC2 & VN từ 25/12/2026; chưa có tên miền chuyển tiếp chính thức (`shuhaige8.com` là giả mạo 18+, `shg.tw` rao bán). | Giữ nguyên code; theo dõi định kỳ nếu IP sống lại hoặc có miền mới thì ưu tiên tối ưu lại (bỏ `/all/` gán cứng `xuanhuan`, tách đủ 16 mục thật + `LiShi`/`JunShi` lưu kho chặn + lưu `cover_url`). | Tạm hoãn chờ server sống lại / miền mới. |
| **UUkanshu** (`uukanshu.cc`) | Code cũ đảo ngược `class_5`/`class_6`, gán sai `class_7`/`class_8`, bỏ sót `class_9`/`class_10`; tìm nhầm `.update a` thay vì `.cat a` (100% bị 0 chương); bỏ sót `字數`, `閱讀量` và `cover_url` (`image.uukanshu.cc/{dir}/{id}/{id}s.jpg`). | Sửa đủ 10 mục thật `class_1..10` (`class_4` lưu kho chặn `junshi`) + `/quanben/` nâng trạng thái Hoàn thành; đọc đủ 3 thẻ `.author` + `.cat a` + tự dựng `cover_url`; 4 luồng. | ~671ms/đợt 4 luồng, **~10.582 bản ghi/phút**, 0 mục chờ, **100%** `cover_url` / `word_count` / `source_views` / `latest_chapter`, **~81%** có ngay `chapter_count` thật (từ 0% cũ). |
| **TWKan** (`twkan.com`) | **Tạm bỏ qua (bị chặn Cloudflare anti-bot):** Cả EC2 lẫn các trang danh mục `/novels/class/*` & `/book/*` từ máy local đều trả `HTTP 403` (`Just a moment...`). | Đánh dấu `DefaultHealth: "blocked"`, `CrawlSupported: false`, không vượt WAF/anti-bot theo quy tắc tuân thủ. Nếu sau này mở lại: sửa `parseTwkanCatalogDoc` chọn link có text + lưu `cover_url`. | Bị Cloudflare 403 chặn cứng. |
| **TRXS** (`trxs.cc`) | Code cũ đọc `.booknews label:first` nên **100% lưu nhầm `"1.23 MB"` làm tác giả**; giữ nguyên đuôi `(1-163)` trong tên gốc (hỏng gộp đa nguồn & mất số chương); bỏ sót `size`/`date`/`/tags-150` Hoàn thành; `parseTrxsMetadata` gán nhầm `"Đam mỹ, đồng nhân"`. | Tách text `作者:` trước `<label>`; cắt `(1-163)`/`(连载至N章)`/`(全本)` lấy tên sạch + `chapter_count` + `Hoàn thành`; `label.size / 2` → `word_count`; `label.date` → `source_date`; thêm shard `/tags-150` Hoàn thành; sửa `Genre: "Đồng nhân"`; hạ 10 → 4 luồng an toàn Cloudflare. | **Xong 100% trong <55 giây** (349 trang · **5.367/5.440 ID hợp lệ** · **0 lỗi tác giả MB/KB** · **100%** `cover_url` & `word_count` · `1.067` Hoàn thành · `3.051` có ngay `chapter_count`). |
| **Quanben.io** (`quanben.io`) | **Tạm chặn IP EC2:** IP EC2 bị drop TCP (`HTTP=000`) do đợt cũ chạy 10 luồng; code cũ có 4 mục ảo (`qihuan`, `wuxia`, `tongren`, `guyan`), thiếu `zhichang`/`xianyan`, và trần `maxPages=2500` cắt cụt 3 mục lớn. | Dọn sạch 16 mục thật + `maxPages=3500` + 2 luồng; tạm tắt `CrawlSupported: false` và thay thế bằng **Quanben5** (cùng kho Toàn Bản ~245k bộ mở nhanh trên EC2). | Tạm tắt trên EC2, thay bằng Quanben5. |
| **Quanben5** (`quanben5.com`) | Code cũ đặt `maxPages=2500` **cắt cụt 34.920 truyện Ngôn tình** (`cat=5` có 4.440 trang!); thiếu `cover_url` & lọc mô tả ở parser; thiếu `13`/`14` lưu kho chặn `junshi`; **chưa đăng ký `quanben5Provider` trong `liveProviders`**; trang sau trang cuối lặp lại trang cuối (`5/5`) làm lộ bug `lastData` trong `crawlShardsParallel`; trang list là HTML tĩnh 15KB không có JSON/số chương ẩn (chỉ có trên `/xiaoshuo.html` khi mở). | Sửa đủ 16 mục thật (`1..15`, `18`), nâng `maxPages=5000`, 4 luồng; lấy `cover_url`; bổ sung `quanben5Provider`; sửa bug `lastData` bỏ qua trang lặp đuôi trong `fast_crawl.go` (lợi cho mọi nguồn lặp trang cuối!); đổi mẫu thống kê Admin sang `ORDER BY external_id LIMIT 250` (thay vì `ORDER BY updated_at DESC` lệch theo shard cuối `Khác`, chạy ~1,7s cả 6 nguồn). | **13.643/13.643 trang · 244.135 ID hợp lệ (99,4%)**, **100%** `cover_url`, **99,99%** tác giả, **86,3%** thể loại cụ thể (`14.819` `junshi` tự chặn), đọc chương sống mượt mà. |
| **QB5.io** (`qb5.io`) | **Cùng cụm Toàn Bản bị chặn IP EC2:** DNS chung cụm Linode `45.79.x.x` với `quanben5.com`/`quanben.io`, bị drop TCP (`HTTP=000`) từ IP EC2. | Đánh dấu `CrawlSupported: false`, `DefaultHealth: "blocked"`; dùng **Quanben5** thay thế. | Tạm tắt trên EC2 (trùng kho Quanben5). |
| **TTShu8** (`ttshu8.net`) | `/sort/1..10/` khóa trần 20 trang; **dò sâu từ `m.ttshu8.net` sang `www` phát hiện 2 cửa hậu đa truyện/req:** `/quanben/{Cat}/{p}.html` (**50 bộ/trang, không khóa 20 trang, có `chapter_count`**) và `/type/{sort}_{cat}_0_{st}_0_{p}.html` (**30 bộ/trang, có `word_count = 字数/2`, 17 trục không trùng**); 6 luồng chạm tường lửa TCP sau ~930 req/2 phút. | **Pha 1 nâng cấp 189 shard** (`/sort/1..10` + `/quanben/` 9 mục + `/type/` 17 trục × 10 mục, 2 luồng + 450ms) hút ~70k–85k bộ tinh hoa trong ~25 phút; **Pha 2** (120 sitemap = `357.334` ID, **3 luồng + 450ms + tự động phanh**) tự bỏ qua mọi ID đã có trong `crawl_seen`; bổ sung `ttshu8Provider` + Delta Sync đọc Sitemap đuôi & `update_1.xml`. | Đã chạy êm qua >44.652 ID liên tiếp **0 lỗi tường lửa**, đọc chương sống `HTTP 200`, `junshi` chặn `HTTP 451`. |
| **CZBooks** (`czbooks.net`) | Code cũ gán sai `wangyou` (`科幻未來`) thành Võng du và `normal` (`精選排行` BXH hỗn hợp) thành Đô thị; bỏ sót `lishi` (`軍事歷史`) lưu kho chặn `junshi`; thiếu `cover_url` & `source_date`; cắt dính tiền tố `"最新: "` trong `latest_chapter`; cứng 100% `"Đang ra"` vì bỏ qua tab Hoàn thành từng mục `/c/{cat}/finish`; `parseChineseCount` cũ bỏ sót chữ Phồn thể `萬`/`億`; dùng mặc định 10 luồng chưa đạt đỉnh Cloudflare SIN. | 30 shard (**15 chuyên mục thật + 15 tab `/c/{cat}/finish` Hoàn thành**, 72 bộ/trang, bỏ cứng `danmei`/`baihe`/`herotic`/`blerotic`/`hot`/BXH hỗn hợp); lấy đủ `cover_url` (bỏ `default_no_thumbnail.jpg`), `source_date`, `latest_chapter` sạch → `chapter_count`, `likes`/`views`; vá `parseChineseCount` nhận `萬`/`億`; đẩy lên **16 luồng** (đỉnh `26–27 req/s`, bão hòa ở 20, 0 lỗi Cloudflare). | **Hoàn tất 100% kho sạch (7.442 trang · `419.710` ID hợp lệ / `423.511` ID · `3.801` bị Cửa lọc 2 chặn · `141.000` Hoàn thành · `22.863` `junshi` tự chặn · `308.070` có sẵn số chương)** — đối soát 98 sitemap (`473.961` ID) khớp 100%, `50.914` ID bỏ qua là 4 mục cấm `danmei`/`baihe`/`herotic`/`blerotic` (~31.660 bộ/phút, 0 mục chờ, đọc chương `HTTP 200` sạch). |
| **17K** (`17k.com`) | Code cũ thiếu 1 ô URL (8 ô thay vì 9 ô thật); đảo ngược `2_24` (`仙侠`) & `2_3` (`都市`), dùng ID ma `2_8` thay vì `2_23`, bỏ sót `2_22`/`2_29`/`2_30`, gom Nữ tần vào 1 shard `3_0` bị trần 10k; bỏ sót giao diện bảng `style=0` (30 bộ/trang nhanh gấp 3 lần + ẩn `#mydiv` chứa `cover_url`), gán cứng `chapter_count=0` dù `td.td4` có sẵn chương cuối; chưa có `17kProvider`. | **Chỉ lấy truyện miễn phí (`free=1 只看免费`)** theo yêu cầu; 19 shard chuẩn 9 ô (`style=0`, 30 bộ/trang, tách `status=1/3` cho 7 mục chạm trần 334 trang, `2_22` lưu kho chặn `junshi`, **4 luồng**); trích đủ 8 trường (`cover_url`, `word_count`, `chapter_count`, `status`, `date`); bổ sung `17kProvider` đọc sạch chương miễn phí và chặn cứng VIP (`errVIPChapter`). | **Hoàn tất sạch 100%: `3.406 trang · 95.758 ID hợp lệ / 101.840 ID` (0 mục chờ)**, **100%** `cover_url` & `word_count`, **~85%** `chapter_count` (từ 0% cũ), `0` `description`, `2_22` `junshi` chặn `HTTP 451`. |
| **3YWX** (`3ywx.com`) | Code cũ gọi `/full/{p}.html` bị **404** (URL thật là `/full/{cat}_{p}.html`); trộn BXH `/top/` gán cứng `xuanhuan`; bỏ sót `list4` lưu kho chặn `junshi`, `cover_url`, `status`, `source_date`; chưa có `3ywxProvider`; máy chủ gốc yếu hay 502/timeout ở trang sâu (`999`). | 16 shard (**8 chuyên mục `/list1..8/` + 8 mục Hoàn thành `/full/1..8`**, bỏ `/top/` & dừng trước trang 999); lấy đủ `cover_url`, `status`, `source_date`, `chapter_count`; giữ **2 luồng** an toàn cho origin yếu; bổ sung `3ywxProvider`. | Metadata chuẩn (**100%** `cover_url`, **95%** `chapter_count`, `0` `description`), nhưng **server gốc 3YWX rất chậm & hay 502** (~54–140 bộ/phút, đọc chương chập chờn). |

---

## 3. Kiến Trúc Smart Delta Sync — Cập Nhật Truyện Mới & Chương Mới Trong Vài Giây (`backend/delta_sync.go`)

Để cập nhật truyện mới đăng và số chương mới hằng ngày trên kho **> 1.000.000 liên kết nguồn** mà **không bao giờ phải cào lại hàng trăm nghìn trang**, hệ thống vận hành 3 cơ chế kết hợp trong `backend/delta_sync.go`:

1. **Quét biên tự dừng (`Early-Stop on Unchanged Frontier`) + Trí nhớ ID bị từ chối (`crawl_seen`):**
   - Quét từng chuyên mục từ `trang 1 → 2 → 3...` theo đúng trục **Mới cập nhật nhất**:
     - **CZBooks:** `/c/{cat}/new` & `/c/{cat}/new/{p}` (`最新`, 8 luồng)
     - **Qimao:** 2 kênh gốc Nam `0` + Nữ `1` với tham số thật trong `__NUXT__` là **`update_time`** (`/shuku/{0|1}-a-a-a-a-a-a-update_time-{p}/`, 1 luồng + 450ms — bỏ Xuất bản `2`)
     - **Tadu:** 3 kênh gốc Nam `98` + Nữ `122` + ACG `270` với `sort=0` (3 luồng)
     - **17K (Miễn phí):** 12 chuyên mục `free=1`, `style=0`, `sort=0` (4 luồng)
     - **PTWXZ / UUkanshu / TRXS / Quanben5 / 3YWX:** trang 1..K mặc định đã xếp theo thời gian cập nhật mới nhất.
   - `checkDeltaPageChanges()` đối chiếu từng trang với `novel_sources` **VÀ `crawl_seen(accepted=0)`** trong `< 1ms`:
     - Chỉ ghi DB những truyện **mới tinh** hoặc **tăng `chapter_count` / đổi `latest_chapter_title` / chuyển sang `Hoàn thành`** (giảm 95% lượt ghi SQLite & FTS5!).
     - Nhớ cả các ID từng bị Cửa lọc 1/2 từ chối (`accepted=0`) để chúng không bao giờ giả dạng "truyện mới" làm hỏng điểm dừng.
     - Chạm trang `0 mới & 0 đổi` (hoặc từ trang 2 trở đi `0 mới & ≤ 5% đổi nhẹ`) → **dừng ngay chuyên mục đó**.
2. **Đọc Sitemap đuôi + `update_1.xml` cho nguồn Sitemap tăng dần (`deltaSyncTTShu8`):**
   - Quét trang 1–2 của `/sort/1..10/`, sau đó đọc `sitemap.xml` lấy **2 file `info_*.xml` cuối cùng** (chứa toàn bộ ID truyện mới nhất) + **`sitemap/update_1.xml`** → trừ đi `novel_sources` & `crawl_seen` rồi chỉ tải đúng các trang `/info/{id}.html` mới chưa từng gặp!
3. **Vận hành trên Admin & Tự động ngầm:**
   - Nút **`🔄 Mới`** trên từng dòng nguồn (`sources/fetch-new`) và nút **`🔄 Cập nhật mới tất cả`** (`sources/delta-all`, chạy nền tối đa 3 nguồn song song, tự bỏ qua nguồn đang chạy Full Crawl).
   - Bộ lập lịch ngầm `startAutoDeltaSyncScheduler` tự động chạy mỗi **`AUTO_DELTA_SYNC_HOURS`** (mặc định `6` tiếng/lần; đặt `0` để tắt).
   - **Kết quả kiểm chứng thực tế trên EC2 (> 1.000.000 liên kết nguồn):**
     - **Đơn lẻ từng nguồn:** `CZBooks` (420k bộ) xong trong **`3,1s`** (`24` trang, `15/15` mục tự dừng sớm → `+5` mới, `122` cập nhật chương); `TRXS` xong trong **`0,7s`** (`3` trang, `2/2` tự dừng sớm).
     - **Cập nhật đồng loạt 8 nguồn (`sources/delta-all`):** hoàn tất trọn bộ `czbooks`, `17k`, `tadu`, `uukanshu`, `trxs`, `quanben5`, `ptwxz`, `qimao` trong **`25,7s`** (chỉ quét **`145` trang** thay vì > 40.000 trang → thu ngay **`+148` truyện mới** & **`1.452` cập nhật chương/trạng thái**, RAM `314,5 MiB / 768 MiB`, CPU `5,7%`).
     - **TTShu8 Pha 1 nâng cấp (189 shard đa truyện/req):** tốc độ nhảy từ `~235 bộ/phút` lên **`3.467 bản ghi hợp lệ/phút`** (gấp **~15 lần**) ở mức an toàn 2 luồng (`593ms/đợt`).
