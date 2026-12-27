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
| **TWKan** (`twkan.com`) | **Tạm bỏ qua (bị chặn Cloudflare anti-bot):** Cả EC2 lẫn các trang danh mục `/novels/class/*` & `/book/*` từ máy local đều trả `HTTP 403` (`Just a moment...`). | Giữ `DefaultHealth: "blocked"`, không vượt WAF/anti-bot theo quy tắc tuân thủ. Nếu sau này mở lại: sửa `parseTwkanCatalogDoc` chọn link có text + lưu `cover_url`. | Bị Cloudflare 403 chặn cứng. |
