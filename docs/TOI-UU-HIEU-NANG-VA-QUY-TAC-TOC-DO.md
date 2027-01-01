# QUY TẮC HIỆU NĂNG, BỘ NHỚ ĐỆM, TÌM KIẾM & CHỐNG HỒI QUY (THONG THẢ)

> **Tài liệu kỹ thuật bắt buộc (Performance Guardrails):** Mọi AI Agent & lập trình viên khi thêm tính năng mới, sửa SQL, sửa API, thêm bộ lọc, sửa Worker hoặc giao diện **PHẢI** đọc tài liệu này song song với [RULES-VA-KIEN-TRUC-HE-THONG.md](./RULES-VA-KIEN-TRUC-HE-THONG.md) để **KHÔNG làm tụt tốc độ** hoặc tái diễn các lỗi treo 30 giây / tải 6 MB ảnh trên kho **1,28+ triệu đầu truyện**.

---

## 1. Kiến Trúc Tốc Độ 4 Tầng & Các Ràng Buộc Tuyệt Đối Không Được Phá Vỡ

### Tầng 1 — Cơ sở dữ liệu SQLite (`1,8 GB` · `1,28M+` truyện · EC2 `t4g.small` 2 GB RAM)

| Thành phần | Quy tắc chuẩn đang chạy | Lỗi từng gặp & CẤM tái diễn |
| :--- | :--- | :--- |
| **PRAGMA (`backend/sqlite_db.go`)** | DB đĩa dùng `cache_size(-65536)` (64 MB), `mmap_size(1073741824)` (1 GB shared OS page cache giữ FTS5 trực tiếp trên mmap), `journal_mode(WAL)`, `synchronous(NORMAL)`, `temp_store(MEMORY)`, `MaxOpenConns(16)` / `MaxIdleConns(8)`. Test `:memory:` giữ `cache_size(-8192)`, `mmap_size(0)`. | ❌ Không hạ `cache_size` về 8 MB hay tắt `mmap_size(0)` trên đĩa thật (gây hàng triệu syscall `pread`). |
| **Chỉ mục Composite (`backend/ranking_engine.go`)** | Duy trì đủ 9 B-Tree index: `idx_novel_quality`, `idx_novel_genre_quality`, `idx_novel_status_quality`, `idx_novel_trend`, `idx_novel_classic`, `idx_novel_status_trend`, `idx_novel_status_classic`, `idx_novel_status_ch(status, best_chapter_count, genre)`, `idx_novel_title_asc`. | ❌ Không thêm query `ORDER BY` trên cột mới mà chưa có composite index tương ứng (sẽ gây `USE TEMP B-TREE FOR ORDER BY` 10–30s). |
| **Chống cướp Query Plan (`+n.best_chapter_count`)** | Mọi câu `SELECT ... ORDER BY <score> DESC LIMIT N` trên `/api/home` và `/api/library` (`sort != chapters`, `q == ""`) **BẮT BUỘC** dùng toán tử cộng một ngôi **`+n.best_chapter_count`** (nhưng giữ nguyên `n.best_chapter_count` không có `+` trong câu `SELECT COUNT(*)` để `COUNT(*)` tận dụng covering index `idx_novel_status_ch`). | ❌ Nếu bỏ `+` khỏi `SELECT ... ORDER BY`, SQLite sẽ chọn `idx_novel_status_ch` và sort 320k–924k dòng trong Temp B-Tree (**tụt từ `2 ms` xuống `30.000 ms`!**). |
| **Tìm kiếm FTS5 Toàn Kho & Chống Ngủ Đông (`backend/search_engine.go`, `backend/compliance.go`, `backend/novel_service.go`)** | **KHÔNG cắt kết quả ở 500 truyện — KHÔNG ngủ đông sau thời gian nghỉ — `< 25 ms` ngay từ lần tìm đầu tiên!**<br/>1) **Chặn hoàn toàn lỗi "ngủ đông" (cold-start 2–7s):** `getCachedGenres` tái dùng `statsCache` / SWR 30p (0 ms, không chạy `SELECT DISTINCT genre` 1,28M dòng); `ensureRightsCache` dùng singleflight + SWR 30p + cập nhật tăng dần O(1) `addRightsCacheEntry` + bit `smFlagBlocked` trong `globalSearchMeta` (cấm xóa trắng 73k dòng `rights_blacklist` khi crawler gặp `junshi`!).<br/>2) **Chỉ mục Token nén Delta-Varint trong RAM (`hotTokenCache`, tối đa 28 MB `[]byte` không con trỏ → 0 GC):** Nạp sẵn Top-120 âm tiết tiếng Việt cốt lõi (`thiên`, `địa`, `kiếm`, `tiên`, `đế`, `bá`...) sau khởi động + tự động giao tập hợp trực tiếp trên RAM (`~0,5–2 ms`), kết hợp `ftsCache` 128 mục (5p) + vòng `startSearchKeepWarmLoop` chạm FTS5 mỗi 4p & `merge(250)` mỗi 15p.<br/>3) **Top-K Min-Heap L1-Cache (2 KB):** Với trang 1–8 (`need ≤ 512`), dùng Min-Heap 1 lượt thay vì cấp phát/sort toàn bộ 188k phần tử (giảm `ram_filter_sort` từ `140–2.100 ms` xuống `~2 ms`); trang sâu vẫn sort đủ 100%. | ❌ Cấm giới hạn cứng `LIMIT 450`; ❌ cấm đặt TTL `getCachedGenres` 2p hoặc `ensureRightsCache` 30s không SWR; ❌ cấm gọi `invalidateRightsCache()` / `invalidateFTSSearchCache()` trong vòng lặp crawler thường xuyên; ❌ cấm `sort.Slice` toàn bộ 200k dòng cho trang 1. |
| **Khởi động lại không re-score 1,28M dòng** | Trong `runRankSeedAndScorePass`, kiểm tra `SELECT COUNT(*) FROM (SELECT 1 FROM novels WHERE quality_score > 0 LIMIT 1000)` để quyết định có cần full-pass hay không. | ❌ Cấm kiểm tra `WHERE quality_score = 0 LIMIT 1` vì truyện spam bị phạt điểm về `0` sẽ kích hoạt lại vòng tính điểm 7 phút ở mọi lần restart! |

---

### Tầng 2 — Go Backend & Caddy (`backend/server.go`, `backend/novel_service.go`, `Caddyfile`)

1. **Nén phản hồi HTTP (Gzip + Zstd):**
   - `Server.ServeHTTP` dùng **`gzipWriterPool` (`sync.Pool` + `gzip.BestSpeed`)** nén toàn bộ `/api/*` JSON/text (bỏ qua `/api/dict/*` vốn đã nén sẵn, bỏ qua body với `HEAD`). `Caddyfile` bật `encode zstd gzip`.
   - Hiệu quả đo được: `/api/home` giảm từ `178 KB → 37,7 KB` (`-78,8%`), `/api/library` chỉ còn `2,8 KB`.
2. **Mở trang truyện 2 pha tức thì (`?fast=1` + `?meta=1`) + Đua nguồn song song (Hedged TOC):**
   - `GET /api/books/{id}?fast=1` **TUYỆT ĐỐI KHÔNG gọi HTTP ra mạng ngoài** — chỉ đọc SQLite + cache RAM tiêu đề mục lục (`loadTranslatedSourceTOC`, tối đa 64 nguồn, chỉ chứa `seq` + `title` thuần chữ, 0 byte nội dung chương) để trả về trong **`3–26 ms`**.
   - Nếu `?fast=1` đã có sẵn mục lục, Frontend gọi tiếp `?meta=1` (chỉ lấy văn án tạm RAM ~200 byte, không gửi lại 3.000 chương lần 2).
   - Nếu truyện chưa từng mở bao giờ (`toc_fetched_at == 0`), `ensureNovelTOCWithHedge` tự đua song song sang nguồn gương nhanh (`ptwxz`, `uukanshu`, `czbooks`, `biquge365`, `sto55`…) sau **`1,8 giây`** nếu nguồn 1 phản hồi chậm.
   - `pickNovelSource` ưu tiên chọn nguồn đang hoạt động **đã có sẵn `toc_fetched_at > 0`** (đạt ≥ 85% số chương tối đa) khi người dùng chưa chọn tay `?source=`.
3. **Phân biệt rõ Xóa Cache Bảo mật vs. Làm mới Ngầm (Atomic Prewarm):**
   - **`invalidateCatalogCaches()`:** Xóa trắng cache RAM ngay lập tức (`0 ms`) — **CHỈ dùng** cho sự kiện pháp lý/bảo mật (`handleTakedown`, sửa `rights_blacklist`, quét lại từ khóa an toàn, `wipeCatalog`, unit test).
   - **`markCatalogCachesStale(db)`:** Đánh dấu cũ mà **giữ nguyên bản cũ phục vụ tức thì `< 1 ms`** rồi tự chạy `prewarmPublicCatalogCaches(db)` làm mới ngầm nguyên tử — **BẮT BUỘC dùng** cho các tác vụ nền định kỳ (`DeltaSync`, `RankSeeder`, `recomputeTargetedNovelScores`).
   - Lúc khởi động server (`backend/main.go`), `prewarmPublicCatalogCaches` nạp sẵn `dictionary()`, `getSearchSynonymMap()`, `/api/stats`, `/api/books`, `/api/home` vào RAM để loại bỏ cold-start.
4. **Truy vấn lô Tủ truyện (`GET /api/books?ids=...`):**
   - `/tu-truyen` dùng `ListBooksByIDs` (tối đa 100 ID, lookup khóa chính `< 2 ms`, vẫn lọc `isRightsBlocked()`), **KHÔNG** gọi từng `/api/books/{id}` (gây cào mục lục hàng loạt).
5. **Giới hạn tần suất (Rate Limiting) theo IP thật (`clientIP(r)` trong `backend/account.go`):**
   - Đọc IP theo thứ tự: `CF-Connecting-IP` → `X-Real-IP` → IP đầu trong `X-Forwarded-For` → `r.RemoteAddr` (tránh gộp toàn bộ người dùng vào IP bridge của Caddy Docker).
   - Bảng ngưỡng chống bot (thoải mái cho người đọc thật, chặn scraper spam):
     - `GET /api/books/{id}/{seq}` (đọc chương live): **60 req / phút / IP**
     - `GET /api/books/{id}?refresh=1` (ép làm mới mục lục): **10 req / phút / IP**
     - `GET /api/library?q=...` (tìm kiếm FTS5): **90 req / phút / IP**
     - `GET /api/dict/lookup`: **120 req / phút / IP**
     - `/api/login`, `/api/register`, `/api/google`: **20 req / phút / IP**
     - `/api/takedown`, `/api/feedback`: **10 req / phút / IP**

---

### Tầng 3 — Edge Proxy: Cloudflare Worker & Vercel (`cloudflare/worker.mjs`, `vercel.json`, `public/_headers`)

1. **Nguyên tắc Cache Edge Zero-Storage:**
   - **ĐƯỢC PHÉP cache ngắn (60s–300s):** Đúng 4 endpoint `GET` danh mục công khai khi **KHÔNG có header `Authorization`** và **KHÔNG có `?ids=`**: `/api/home`, `/api/books`, `/api/stats`, `/api/library` (cùng tài nguyên tĩnh `/assets/*`, `/banners/*`, `/covers/*`, `/avatars/*`, `/icons/*`, `/fonts/*`, `/robots.txt` và gói từ điển `/api/dict/bundle|hanviet|blacklist`).
   - **TUYỆT ĐỐI `no-store` (Cấm cache ở mọi tầng):** `/api/books/{id}` (có văn án RAM), `/api/books/{id}/{seq}` (nội dung chương RAM), `/api/books?ids=...`, `/api/policy`, `/api/me*`, `/api/shelf`, `/api/takedown`, và mọi request có `Authorization` hoặc khác `GET`.
2. **Cloudflare Worker L1 + L2 SWR Cache (`cloudflare/worker.mjs`):**
   - Vì Cloudflare tắt `cf.cacheEverything` trên tên miền `*.workers.dev`, Worker duy trì **L1 In-Isolate Memory LRU Cache** (tối đa 72 mục, 512 KB/mục, `60s` fresh + `300s` stale-while-revalidate + fallback khi origin lỗi) kết hợp **L2 `caches.default`**, chuẩn hóa thứ tự query params, và **BẮT BUỘC xóa `content-encoding` / `content-length` khi lưu buffer đã giải nén** (tránh lỗi `ERR_CONTENT_DECODING_FAILED`).
   - Chuyển tiếp header `CF-Connecting-IP` về Go backend để rate limit đúng từng người dùng.
3. **Cache tài nguyên tĩnh bất biến:**
   - Cả `vercel.json` và `public/_headers` đặt `Cache-Control: public, max-age=31536000, immutable` cho `/assets/*` và `max-age=604800, stale-while-revalidate=2592000` cho ảnh tĩnh (`/banners/*`, `/covers/*`, `/avatars/*`, `/icons/*`).

---

### Tầng 4 — Giao diện Frontend (`index.html`, `src/lib/api.ts`, `src/components/BookCover/BookCover.tsx`, `vite.config.ts`)

1. **Khởi chạy API song song ngay trong `<head>` (`index.html` → `window.__THONGTHA_BOOT__`):**
   - Trước khi JS tải xong, `<head>` tự khởi chạy sẵn `fetch` cho `/api/home` (trên `/` và `/bang-xep-hang`), `/api/library?...` (trên `/thu-vien` và `/tim-kiem`), và `/api/books/{id}?fast=1` (trên `/truyen/{id}`). `useData()` tự nhận lại promise này (`consumeBootPromise`), xóa ~800–950 ms độ trễ waterfall.
2. **Bộ nhớ đệm SWR + Chống gọi trùng trong `src/lib/api.ts` (`useData`):**
   - Cache RAM 60s fresh / 5p SWR + gom `inflightDataMap` cho các URL danh mục công khai → chuyển trang qua lại **0 ms không nháy skeleton**.
   - **KHÔNG** retry lặp trên mã lỗi `4xx` / `500` (chỉ retry tối đa 1 lần cho lỗi mạng / `502`/`503`/`504`).
3. **Chặn tràn băng thông ảnh ngoài (`BookCover.tsx`):**
   - Mọi `<BookCover>` không có `priority` dùng chung **1 `IntersectionObserver` (`rootMargin: "340px 0px"`)** để ảnh bìa ngoài dưới màn hình **KHÔNG** tranh băng thông 4G với ảnh Hero LCP.
   - Khi có `coverUrl` hợp lệ, **KHÔNG** gán CSS `background: url("/covers/...")` ẩn phía sau.
   - Timeout **6,5 giây** + kiểm tra kích thước tối thiểu `32×40 px`: nếu host ảnh Trung Quốc bị treo/hỏng sẽ tự rơi về bìa giấy chữ Typography.
4. **Cắt gọn gói JS & loại bỏ gọi API thừa:**
   - `vite.config.ts` tách `vendor-react` thành chunk immutable riêng (`index.js` chỉ còn ~`13,7 KB` gzip).
   - Trang chủ chỉ gọi **`1` API danh mục duy nhất (`/api/home` đã nhúng sẵn `stats`)** và hoãn `fetchPolicy()` sang `requestIdleCallback`.
   - Desktop Hero giữ đúng **5 tab** (`hero.slice(0, 5)`) để thanh tab không xuống dòng.

---

## 2. Lịch Cập Nhật Dữ Liệu Tự Động & Vòng Đời Làm Mới Trang Chủ

| Luồng dữ liệu | Chu kỳ hiện tại | Thời gian chạy thực tế | Ảnh hưởng lên Trang chủ & Kho truyện |
| :--- | :--- | :--- | :--- |
| **DeltaSync Tầng nhanh (12 nguồn cập nhật nóng)** | **15 phút / lần** (`AUTO_DELTA_SYNC_MINUTES=15`, sàn bảo vệ IP ≥ 5p) | ~18–26 giây (có Early-Stop, tối đa 3 nguồn song song) | Thêm truyện mới, cập nhật số chương mới, tăng `chapter_velocity`, tính lại điểm 3 trục inline và kích hoạt `markCatalogCachesStale(db)` làm mới ngầm `/api/home`. |
| **DeltaSync Tầng đầy đủ (15 nguồn gồm cả `ttshu8`, `quanben5`, `hjwzw`)** | **60 phút / lần** (mỗi vòng thứ 4 của chu kỳ 15p) | ~20–35 giây | Bổ sung các nguồn hoàn thành / nguồn lớn quét chậm hơn. |
| **RankSeeder 4 Bảng Xếp Hạng (Zongheng + Qimao + UUKanshu + PTWXZ)** | **2 tiếng / lần** (và 6 giây sau khi server khởi động) | ~3,1 giây (khớp ~892 bộ độc nhất) | Cập nhật bảng `external_ranks`, chạy `recomputeTargetedNovelScores` cho các truyện lọt top hoặc vừa có chương mới trong 7 ngày, rồi làm mới ngầm `/api/home`. |
| **Cache RAM `/api/home` trên Go Backend** | **5 phút** SWR (hoặc ngay sau mỗi lần DeltaSync / RankSeeder) | `< 15 ms` nền, `< 1 ms` khi phục vụ | Người dùng không bao giờ gặp cache rỗng (atomic swap). |
| **Edge Cache (Vercel / Cloudflare) & Trình duyệt** | Vercel `s-maxage=300` (5p) · Cloudflare L1 `60s` + SWR `300s` · Trình duyệt `60s` | `< 1 ms` tại POP | Người đọc thấy truyện/chương mới xuất hiện trên trang chủ sau tối đa **1–5 phút** kể từ khi EC2 cập nhật. |

---

## 3. Mốc Benchmark Chuẩn (Ngày 31/12/2026 — Dùng Để Đối Chiếu Sau Này)

> Nếu sau một đợt sửa code mà các chỉ số tụt sâu hơn mốc dưới đây, cần kiểm tra lại ngay trước khi deploy:

- **Lighthouse Desktop (Trang chủ & Thư viện):** Hiệu năng **99–100 / 100**, SEO **100 / 100**, LCP **≤ 0,75s**, CLS **≤ 0,02**, dung lượng trang **≤ 1,1 MB**.
- **Lighthouse Mobile 4G (Trang chủ):** Hiệu năng **98–99 / 100**, LCP **≤ 2,3s**, CLS **≤ 0,01**, dung lượng trang **≤ 1,05 MB** (ảnh tải đầu ≤ 0,5 MB).
- **Backend EC2 nội bộ:**
  - `/api/home` ấm: **`< 15 ms`** (`~37,7 KB` gzip)
  - `/api/library` (mọi sort `pick`, `trending`, `new`, `classic`, `az`): **`< 30 ms`** (`~2,8–4 KB` gzip)
  - Tìm kiếm FTS5 (`đế bá`, `kiếm lai`, `kiếm`, `xích tâm tuần thiên`): **`15–100 ms`** (TUYỆT ĐỐI không vượt 1s / timeout 30s)
  - Mở trang truyện `/api/books/{id}?fast=1`: **`3–30 ms`** (truyện chưa từng mở **`< 10 ms`**, đồng bộ mục lục ngầm ~0,7–2s).

---

## 4. Checklist Bắt Buộc Trước Khi Thêm Tính Năng Mới

1. ✅ Có thêm điều kiện lọc / sắp xếp mới trên `novels`? → **Bắt buộc chạy `EXPLAIN QUERY PLAN`** trên SQLite thật để chắc chắn **0 có `USE TEMP B-TREE FOR ORDER BY`** và **0 có `SCAN novels`** (full table scan 1,28M dòng).
2. ✅ Có chạm vào tìm kiếm `q`? → Test thực tế các từ khóa ngắn dễ bùng nổ (`đế bá`, `kiếm`, `ta`, `tiên`) và kiểm tra cả đa âm Hán-Việt (`kiếm lai` → `Kiếm Tới`, `xích tâm tuần thiên` → `Lòng Son Tuần Tra`).
3. ✅ Có chạm vào trang `/truyen/{id}`? → Giữ nguyên tải 2 pha `?fast=1` (0 HTTP ngoài) + `?meta=1` / Hedged TOC; tuyệt đối không chặn render trang truyện chờ cào web ngoài.
4. ✅ Có thêm ảnh mới trên trang chủ / danh mục? → Dùng ảnh nén WebP/JPEG kích thước phù hợp (không để ảnh > 150 KB cho thẻ nhỏ), giữ `IntersectionObserver` trong `BookCover.tsx` cho ảnh ngoài dưới màn hình.
5. ✅ Có thêm endpoint API mới? → Gắn đúng `Cache-Control` / `CDN-Cache-Control` theo ma trận Zero-Storage, gắn `allowed()` rate limit nếu gọi nguồn ngoài hoặc truy vấn nặng, và chạy `cd backend && go test -run "TestObservability|TestCheckContentSafety|TestSuite_|TestRankingEngine|TestMultiReading|TestFullCorpusSearchNo500Cap" -v` + `node --test cloudflare/worker.test.mjs` trước khi push.
6. ✅ **Quy tắc Observability Siêu Nhẹ (`backend/observability.go`, `src/lib/telemetry.ts`, `/thanhtung#observability`):**
   - Toàn bộ Metrics (HDR Histogram 24 bucket), Online Presence, Trace Waterfall (vòng 300 mục), Structured Logs (vòng 500 mục) và Web Vitals RUM chạy trong RAM cố định **`< 2,5 MB`**, chi phí **`< 0,5 µs/req`**, **0 lượt ghi SQLite trên request nóng** (chỉ gom `obs_hourly_stats` 1 dòng/giờ mỗi 5 phút & lúc shutdown).
   - **Cấm tuyệt đối:** Không ghi nội dung chương, bản dịch, mật khẩu, Bearer token hay IP gốc chưa che (`maskIP` che 2 octet cuối) vào log/trace/DB; không chạy beacon `/api/t` trên `/thanhtung`; giữ `POST /api/t` luôn `no-store` và tải trễ qua `requestIdleCallback` + `sendBeacon` để **0 ms ảnh hưởng LCP/FCP**.
