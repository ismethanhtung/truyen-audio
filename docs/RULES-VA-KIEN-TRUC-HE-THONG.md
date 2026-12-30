# QUY TẮC KIẾN TRÚC & TUÂN THỦ PHÁP LÝ HỆ THỐNG THONG THẢ (MASTER RULES & SPEC)

> **Tài liệu chuẩn bắt buộc (Single Source of Truth):** Mọi lập trình viên và AI Agent (Antigravity, Codex, Claude, Cursor...) làm việc trên kho mã nguồn này **BẮT BUỘC** đọc và tuân thủ tuyệt đối tài liệu này trước khi thiết kế, thêm mới hoặc sửa đổi bất kỳ luồng nào liên quan đến Crawler, Database, API, Trình đọc, Bộ dịch hay Giao diện.
>
> Xem thêm phân tích đối chiếu các điều luật Việt Nam (2026) tại: [kien-truc-phap-ly-va-ban-quyen.md](./kien-truc-phap-ly-va-ban-quyen.md).

---

## 1. Triết Lý & Mục Tiêu Thiết Kế

Hệ thống **Thong Thả** được thiết kế để đạt điểm cân bằng tối ưu nhất giữa **trải nghiệm web đọc nhanh, danh mục phong phú** và **giảm thiểu tối đa rủi ro pháp lý tại Việt Nam** (Luật SHTT sửa đổi `131/2025/QH15`, NĐ `17/2023/NĐ-CP`, NĐ `341/2025/NĐ-CP`, BLHS Điều `225`/`326`/`344`, Luật Xuất bản, Luật An ninh mạng, NĐ `147/2024/NĐ-CP`, Luật BVDLCN `91/2025/QH15`):

1. **Zero-Storage Nội dung:** Không bao giờ lưu trữ nội dung chương, bản dịch chương, tệp ảnh bìa nhị phân, văn án sao chép hay tệp âm thanh (Audio) trên MySQL/SQLite, Cloudflare R2, Redis hay CDN. *(Chỉ lưu chuỗi `cover_url` ngoài dưới dạng metadata tham chiếu trong DB, không tải/lưu tệp ảnh trên máy chủ và `/api/books/*/cover` trả `410 Gone`; giao diện có thể hiển thị tạm trực tiếp từ `cover_url` kèm khung bìa chữ dự phòng khi thiếu/lỗi tải.)*
2. **Fetch-on-Click Tuyệt đối:** **Chỉ khi người dùng chủ động nhấn vào 1 chương cụ thể**, máy chủ mới tải đơn lẻ đúng chương đó vào RAM, quét an toàn và trả về nguyên văn tiếng Trung rồi giải phóng RAM ngay.
3. **Client-Side Opt-In Translation (nhớ tùy chọn trên trình duyệt):** Máy chủ không dịch nội dung chương và luôn trả nguyên văn tiếng Trung (`engine: "raw"`). Lần đầu truy cập mặc định hiển thị nguyên văn; khi người dùng chủ động nhấn nút Dịch 1 lần, Web Worker (`src/lib/vietphrase.worker.ts`) dịch 100% trên trình duyệt và ghi nhớ cờ bật dịch trong `localStorage` cho các lần mở sau (kèm nút chuyển về nguyên văn bất cứ lúc nào), không lưu bản dịch trên máy chủ hay DB.
4. **Lọc Cứng Chủ quyền & 18+ ở cả 2 đầu:** Chặn ngay từ khâu lập chỉ mục dữ kiện và chặn tiếp trên RAM khi truyền chương (`HTTP 451`).
5. **Trung thực Tuyệt đối:** Mọi thông tin công bố trên trang `/ban-quyen` phải khớp **100%** với mã nguồn đang chạy.

---

## 2. Đặc Tả Chuẩn Từng Luồng Hoạt Động (Lifecycle Rules)

### Luồng A — Khi Hệ Thống Cào / Lập Chỉ Mục Dữ Kiện (Chỉ dành cho Admin)

| Hạng mục | Quy tắc bắt buộc |
| :--- | :--- |
| **Dữ liệu ĐƯỢC PHÉP lấy & lưu** | Chỉ dữ kiện thuần túy (Factual Metadata): `original_title` (tên gốc), `title` (tên Hán–Việt), `original_author`, `author`, `genre` (thể loại đã chuẩn hóa), `status` (Đang ra / Hoàn thành), `provider`, `external_id`, `source_url`, `cover_url` (chuỗi URL ảnh ngoài dự phòng, **không** tải tệp ảnh và **chưa** hiển thị trên giao diện công khai), `chapter_count` (số chương thật hoặc tách từ tiêu đề chương cuối), `word_count`, `source_views`, `source_likes`, `source_popularity`. |
| **Dữ liệu TUYỆT ĐỐI CẤM lưu** | **KHÔNG** tải hay lưu ảnh bìa dạng binary (`cover LONGBLOB` / R2). **KHÔNG** lưu `description` / `original_description` (văn án sao chép). **KHÔNG** tải hay lưu nội dung chương (`chapters.body`). **KHÔNG** tải gói `.TXT` trọn bộ về server (`txt80`, `txt520`, `zxcs` phải tắt). |
| **Cửa lọc 1 — Thể loại (Category Gate)** | **Chặn cứng không lưu:** `guanchang` (Quan trường), `danmei` (Đam mỹ / BL), và các nguồn chuyên 18+/sắc (`xbanxia`).<br/>**Lưu kho chặn (Auto-Blacklist):** `junshi` (Quân sự / Lịch sử) vẫn được lưu metadata vào DB (sau khi đã qua Cửa lọc 2 Chủ quyền & 18+) và **tự động đưa vào `rights_blacklist` (`status='blocked'`, `reason='auto_category_junshi'`)** để ẩn hoàn toàn khỏi Trang chủ / Thư viện / Tìm kiếm và chặn đọc (`HTTP 451`).<br/>**Được phép giữ công khai:** Huyền huyễn (`xuanhuan`), Tiên hiệp / Võ hiệp (`wuxia`), Đô thị sạch (`dushi`), Khoa huyễn (`kehuan`), Võng du (`wangyou`), Ngôn tình sạch (`yanqing`), Văn học (`wenxue`), Khác (`qita`), và **Đồng nhân bình thường (`tongren`)**. |
| **Cửa lọc 2 — Từ khóa Chủ quyền & 18+** | Quét `checkContentSafety()` (kết hợp danh sách mặc định + từ khóa động quản trị viên thêm trong bảng `safety_keywords`) trên tên gốc, tác giả và mô tả tạm thời. Dính bất kỳ từ khóa vi phạm chủ quyền lãnh thổ Việt Nam (*đường lưỡi bò, 九段线, 十段线, 西沙/南沙, 三沙市, xuyên tạc lịch sử VN...*) hoặc 18+/cao H/loạn luân → **tự động đưa vào `rights_blacklist` (ẩn ngay khỏi trang chủ)**. Đồng thời Admin có Tab **An toàn & Bản quyền** trong `/thanhtung` để cập nhật từ khóa động và bấm **`[Quét lại toàn bộ kho truyện]`** bất cứ lúc nào. |
| **Cửa lọc 3 — Bản quyền tại Việt Nam** | Đối chiếu `rights_blacklist` theo cả `original_title` và `title`. Nếu trùng tác phẩm đã mua bản quyền tại VN → **ẩn khỏi danh mục công khai & chặn mở đọc (`HTTP 451`)**. Quản trị viên có thể thêm trực tiếp tác phẩm bản quyền VN trong Tab **An toàn & Bản quyền** và bấm **`[Quét lại toàn bộ kho]`**. |
| **Thống kê minh bạch** | Mọi mục bị chặn ở 3 cửa lọc trên đều phải cộng dồn vào bảng `compliance_metrics` (`blocked_category`, `blocked_sovereignty`, `blocked_adult`, `blocked_rights`) để hiển thị công khai qua `GET /api/policy` lên Trang chủ và `/ban-quyen`. |

---

### Luồng B — Khi Người Dùng Vào Trang Chủ, Thư Viện, Tìm Kiếm, Bảng Xếp Hạng

1. **Hiển thị danh mục & Bìa dự phòng (Zero-Storage):**
   - Hiển thị dữ kiện (Tên truyện, Tác giả, Thể loại, Trạng thái, Số chương) cùng ảnh bìa từ chuỗi `cover_url` ngoài (tải trực tiếp trên trình duyệt với `referrerPolicy="no-referrer"`, tự động chuyển sang khung bìa chữ Typography nếu thiếu/lỗi tải — máy chủ **không** lưu trữ tệp ảnh bìa).
   - **0 đoạn văn án sao chép lưu DB**, **0 mục/bộ lọc Truyện Audio**.
2. **Không vận hành tính năng Mạng xã hội (tuân thủ Nghị định `147/2024/NĐ-CP`):**
   - Không mở bình luận, không mở đánh giá/review công khai, không mở diễn đàn.
   - Không cho người dùng vãng lai tự nhúng link đẩy truyện lên danh mục công khai (`POST /api/embed` trả `403 Forbidden`).
3. **Minh bạch pháp lý ngay từ màn hình đầu tiên:**
   - Topbar và Footer luôn có liên kết **`Bản quyền`** (`/ban-quyen`) thay thế vị trí `Truyện Audio`.
   - Trang chủ hiển thị số lượng mục vi phạm đã được Bộ lọc An toàn tự động chặn (lấy trực tiếp từ `/api/policy`).

---

### Luồng C — Khi Người Dùng Nhấn Vào Trang Chi Tiết Truyện (`/truyen/{id}`)

1. **Kiểm tra `rights_blacklist` đầu tiên:**
   - Nếu tác phẩm thuộc diện hạn chế bản quyền (`rightsBlocked == true`): **ẩn hoàn toàn nút đọc**, hiển thị rõ tên đơn vị nắm bản quyền và liên kết tới kênh phát hành chính thức (nếu có).
2. **Chỉ tải lười Mục lục (Lazy TOC Index) & Văn án tạm thời qua RAM — TUYỆT ĐỐI KHÔNG lưu văn án vào DB và KHÔNG tải nội dung chương:**
   - Chỉ khi người dùng vào `/truyen/{id}` và nguồn đang chọn chưa có mục lục (hoặc đã quá TTL), hệ thống mới tải danh sách mục lục và lưu đúng 3 cột dữ kiện vào `source_chapters` (`seq`, `external_chapter_id`, `original_title`) để ánh xạ đường dẫn chương.
   - **Văn án (`ephemeralDescription`):** Không lưu vào MySQL. Khi người dùng mở `/truyen/{id}` (và `ALLOW_SERVER_STREAM=true`), máy chủ có thể tải tạm nguyên văn giới thiệu tiếng Trung vào RAM → chạy `checkContentSafety()` trên RAM → trả về kèm `Cache-Control: private, no-store` để trình duyệt tự động dịch cục bộ trên thiết bị (có nút chuyển về nguyên văn gốc).
   - **Cấm tuyệt đối:** Không được tự động tải trước chương 1 hay bất kỳ nội dung chương nào khi người dùng mới ở trang chi tiết truyện.
3. **Các nút thao tác chuẩn bắt buộc có:**
   - `[Mở trình đọc (Nguyên văn & Dịch cục bộ)]` (khi không bị chặn bản quyền).
   - `[Mở tệp .TXT trên máy]` (dẫn vào trình đọc local `/truyen/{id}/chuong/1?local=1`).
   - `[Báo cáo bản quyền]` (dẫn tới `/ban-quyen?novel={id}&title=...` tự điền sẵn thông tin truyện).

---

### Luồng D — Khi Người Dùng Nhấn Vào 1 Chương Cụ Thể (`/truyen/{id}/chuong/{seq}`)

> **QUY TẮC VÀNG:** Máy chủ **CHỈ ĐƯỢC PHÉP** tải nội dung 1 chương khi và chỉ khi người dùng **chủ động nhấn mở đúng chương đó**.

Mọi request tới `GET /api/books/{id}/{seq}` bắt buộc đi qua chuỗi 6 chốt chặn theo đúng thứ tự:

1. **Chốt 1 — Header Zero-Cache bắt buộc:** Gắn ngay `Cache-Control: private, no-store, no-cache, must-revalidate` và `CDN-Cache-Control: no-store`.
2. **Chốt 2 — Công tắc thoát hiểm (`ALLOW_SERVER_STREAM`):** Nếu `ALLOW_SERVER_STREAM=false` → dừng ngay, không gửi HTTP ra ngoài, trả `quality: "stream_disabled"` hướng dẫn dùng Trình đọc tệp `.TXT` cục bộ.
3. **Chốt 3 — Kiểm tra `rights_blacklist`:** Nếu bị chặn bản quyền → trả **`HTTP 451 Unavailable For Legal Reasons`**.
4. **Chốt 4 — Cấm vượt rào VIP / DRM (Điều 28 Luật SHTT):** Chỉ cho phép tải từ nguồn mở công khai (`health == 'active'`). Từ chối mọi nguồn `vip_only`, `blocked`, `dead`; không giải mã font, không dùng cookie VIP dùng chung, không vượt paywall.
5. **Chốt 5 — Tải đơn lẻ vào RAM & Tường lửa Nội dung (`checkContentSafety`):**
   - Tải đúng 1 chương vào bộ nhớ RAM (**không prefetch chương kế tiếp**, **không đọc/ghi DB**, **không đọc/ghi R2**, **không ghi nội dung vào application log**).
   - Làm sạch rác kỹ thuật (URL quảng cáo chèn trong trang nguồn) → chạy `checkContentSafety()` ngay trên RAM.
   - Nếu phát hiện từ khóa vi phạm chủ quyền lãnh thổ Việt Nam hoặc 18+/đồi trụy → hủy buffer RAM ngay, cộng dồn vào `compliance_metrics`, trả **`HTTP 451`**.
6. **Chốt 6 — Trả nguyên văn tiếng Trung (`engine: "raw"`):**
   - Máy chủ **KHÔNG** dịch chương. Trả nguyên văn tiếng Trung cho đúng phiên yêu cầu đó và giải phóng RAM ngay khi kết thúc HTTP response.

---

### Luồng E — Dịch Cục Bộ Trên Trình Duyệt (Client-Side Opt-In, Ghi Nhớ Cục Bộ)

1. **Máy chủ chỉ trả nguyên văn:** API chương và văn án tạm luôn trả nguyên văn tiếng Trung (`engine: "raw"`).
2. **Mặc định nguyên văn lần đầu — nhớ tùy chọn khi người dùng bật Dịch:** Lần đầu mở văn án (`/truyen/{id}`) hoặc chương (`/truyen/{id}/chuong/{seq}`), trình duyệt hiển thị nguyên văn tiếng Trung kèm nút **`[Dịch]`** nổi bật. Khi người dùng chủ động nhấn nút Dịch 1 lần, Web Worker (`src/lib/vietphrase.worker.ts`) trên CPU máy người dùng dịch sang tiếng Việt và lưu cờ tùy chọn vào `localStorage` (`thongtha-client-translate-optin`) để các chương/văn án mở sau tự dịch sẵn (luôn có nút **`[Nguyên văn]`** để tắt bất cứ lúc nào):
   - Nạp bộ từ điển `dict/HanViet.txt`, `dict/Blacklist.txt`, `dict/bundle.tsv` (tải 1 lần duy nhất từ `/api/dict/*` dạng nén gzip sẵn và lưu cache bộ từ điển trong `IndexedDB` của trình duyệt) + Name riêng của truyện (`/api/dict/overrides`).
   - Chuyển ngữ toàn bộ chương sang tiếng Việt ngay trên RAM của tab trình duyệt.
3. **Không lưu trữ bản dịch & Không gửi về Server:**
   - Bản dịch chỉ tồn tại trong RAM của tab đang mở; đóng tab hoặc chuyển chương là tự xóa.
   - Tuyệt đối không lưu nội dung chương/bản dịch vào `localStorage`, `IndexedDB` hay gửi ngược lên máy chủ.

---

### Luồng F — Trình Đọc Tệp Cục Bộ (`.TXT` / Dán Văn Bản)

- Luôn sẵn sàng ngay trong `ReaderView` (`?local=1`) và trên `BookView`.
- Đọc tệp `.txt` (hỗ trợ tự động UTF-8 / GB18030) hoặc văn bản người dùng dán trực tiếp hoàn toàn bằng **File API trên trình duyệt** (`0` byte gửi lên máy chủ).
- Sử dụng chung Web Worker VietPhrase + bộ Name riêng của đầu truyện để dịch cục bộ.
- Đóng vai trò **đường lùi an toàn 100%** khi kích hoạt `ALLOW_SERVER_STREAM=false`.

---

### Luồng G — Quản Trị Bản Quyền, Dữ Liệu Cá Nhân & Kỷ Luật Thương Mại

- **Khiếu nại bản quyền (`POST /api/takedown`):** Tự động ghi nhận hồ sơ vào `takedown_requests` và đưa tác phẩm vào `rights_blacklist` ở trạng thái `quarantined` (tạm ẩn tức thời < 24h → trả `HTTP 451`).
- **Quyền xóa dữ liệu cá nhân (`POST /api/me/delete`):** Xóa vĩnh viễn toàn bộ `users`, `sessions`, `shelf`, `reading_history` theo Luật số `91/2025/QH15`.
- **Phi thương mại tuyệt đối với kho chưa có bản quyền:** Cấm bán Linh thạch, cấm thu phí VIP mở khóa chương, cấm gắn quảng cáo cờ bạc/18+ (tránh ngưỡng hình sự 50 triệu đồng tại Điều 225 BLHS).
- **Audio & Ảnh bìa:** `/api/audio/*` và `/api/books/*/cover` luôn trả **`410 Gone`**.

---

## 3. Ma Trận Lưu Trữ Dữ Liệu (Được Phép vs. Cấm Tuyệt Đối)

| Nơi lưu trữ | ĐƯỢC PHÉP lưu | TUYỆT ĐỐI CẤM lưu |
| :--- | :--- | :--- |
| **MySQL / SQLite (`novels`, `novel_sources`, `source_chapters`)** | Tên truyện, tác giả, thể loại, trạng thái, số chương, số chữ, URL nguồn, `cover_url` (chuỗi URL ngoài dự phòng, chưa hiển thị), chỉ mục mục lục (`seq`, `external_chapter_id`, `original_title`). | Nội dung chương (`body`), bản dịch (`translations`), văn án dài (`description`), tệp ảnh bìa binary (`cover`), âm thanh (`audio`). |
| **MySQL (`dict_overrides`, `rights_blacklist`, `takedown_requests`, `compliance_metrics`, `users`, `sessions`, `shelf`, `reading_history`)** | Từ điển Name, danh sách chặn bản quyền, log khiếu nại, bộ đếm an toàn, tài khoản & vị trí đọc (số chương/đoạn). | Bất kỳ đoạn văn bản truyện nào. |
| **Cloudflare R2 / Object Storage** | *(Không sử dụng cho truyện)* | Mọi bundle chương (`books/`, `lazy/`, `chapters/`), ảnh bìa, file audio. |
| **CDN / Reverse Proxy / Nginx / Logs** | File tĩnh JS/CSS, gói từ điển `/api/dict/*`. | Phản hồi chứa nội dung chương (`/api/books/{id}/{seq}` phải có `no-store`). |
| **Trình duyệt người dùng (`IndexedDB` / `localStorage`)** | Bộ từ điển `dict/*`, cài đặt giao diện (theme, cỡ chữ), tủ truyện cá nhân. | Nội dung chương đã tải từ server hay bản dịch chương. |

---

## 4. Checklist Cấm Hồi Quy (Hard Constraints Cho Mọi AI & Developer)

Trước khi hoàn tất bất kỳ thay đổi code nào, **BẮT BUỘC** tự kiểm tra 10 điều sau — vi phạm bất kỳ điều nào là **REJECT**:

1. ❌ **KHÔNG** lưu nội dung chương vào MySQL, R2, Redis, file tạm hay log.
2. ❌ **KHÔNG** prefetch / tải trước nội dung chương khi người dùng chưa bấm vào đúng chương đó.
3. ❌ **KHÔNG** thực hiện dịch nội dung chương trên Go Backend; luôn trả `engine: "raw"` và dịch bằng Web Worker trên trình duyệt khi người dùng bấm nút.
4. ❌ **KHÔNG** gỡ bỏ `Cache-Control: private, no-store, no-cache, must-revalidate` và `CDN-Cache-Control: no-store` trên endpoint chương.
5. ❌ **KHÔNG** tắt hoặc lách qua `checkContentSafety()`, `isSectionBlocked()` hay `isRightsBlocked()`.
6. ❌ **KHÔNG** mở lại nguồn `xbanxia`, `txt80`, `txt520`, `zxcs` hoặc cho phép hiển thị công khai `junshi`, `danmei`, `guanchang` (`junshi` chỉ được lưu ở trạng thái chặn trong `rights_blacklist`; vẫn giữ `tongren` — Đồng nhân bình thường).
7. ❌ **KHÔNG** bật lại Audio (`/api/audio/*`, `AudioTTSBar`), không tải/lưu tệp ảnh bìa gốc hay mở lại `/api/books/*/cover` (chỉ lưu chuỗi `cover_url` dự phòng trong DB, chưa hiển thị trên UI), và không lưu văn án sao chép (`description`).
8. ❌ **KHÔNG** mở lại bình luận, đánh giá cộng đồng hay `POST /api/embed` công khai (tránh vi phạm NĐ `147/2024/NĐ-CP`).
9. ❌ **KHÔNG** viết code vượt VIP paywall, crack font mã hóa hay vượt biện pháp bảo vệ công nghệ (Điều 28 Luật SHTT).
10. ✅ **LUÔN** giữ đồng bộ 100% giữa mã nguồn thực tế, trang **`/ban-quyen`** (`CopyrightView.tsx`) và bộ tài liệu trong **`docs/`**.

---

## 5. Quy Chuẩn Cào Dữ Liệu Sạch & Ánh Xạ Thể Loại (Áp Dụng Khi Cào Lại Từ Đầu)

Để đảm bảo kho truyện sạch 18+ ngay từ đầu vào và không bị sai lệch thể loại khi cào mới:

1. **Các nhánh cấm cào trên CZBooks (`czbooksShards`):**
   - Cấm tuyệt đối các nhánh rủi ro/18+/BL: `danmei`, `baihe`, `blerotic`, `herotic`, `po18`, `lishi`.
   - Cấm tuyệt đối các nhánh **tổng hợp lẫn lộn**:
     - `finish` *(Toàn bản — trộn lẫn mọi thể loại kể cả `herotic`/`blerotic`/`danmei` và trước đây gán nhầm thành `Huyền huyễn`)*.
     - `short` *(Đoản thiên — ngập tràn truyện ngắn PO18 / Cao H)*.
     - `girl` *(Nữ sinh — trùng với `yanqing` nhưng trộn thêm `danmei`/`herotic`)*.
2. **Quy tắc ánh xạ thể loại (`mapGenreToSection`):**
   - Mọi thể loại không nhận diện được **BẮT BUỘC** rơi về `qita` (**Khác**), tuyệt đối **KHÔNG** gán mặc định sang `xuanhuan` (*Huyền huyễn*).
   - Các nhãn `耽美`, `纯爱`, `百合`, `BL`, `PO18`, `肉文`, `情色` ánh xạ về `danmei` để bị chặn cứng ngay tại `isSectionBlocked()`.
3. **Quy tắc hiển thị Trang chủ (`queryFeaturedBooks`):**
   - Ưu tiên truyện **đa nguồn chính thống** (`source_count >= 2` và `best_chapter_count >= 50`), kết hợp lọc `isRightsBlocked()` và `isHomepageClean()` để mặt tiền Trang chủ luôn sạch, không lọt truyện 18+ đơn nguồn.
4. **Quy tắc kiểm thử bắt buộc trước khi deploy:**
   - Chạy `cd backend && go test -run "TestCheckContentSafety|TestSuite_" -v` (kiểm chứng chặn đúng 18+, **0 bắt nhầm** truyện sạch như `1v1`, `曹操逼婚`, kiểm chứng `czbooksShards`, `mapGenreToSection`, `rights_blacklist`, `shelf`, `feedback`).
