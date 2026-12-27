# Tài Liệu Căn Cứ Pháp Lý & Kiến Trúc Tuân Thủ 7 Lớp — Hệ Thống Thong Thả

> **Phiên bản:** 2.0 (Đồng bộ 100% với mã nguồn đang vận hành trên Production EC2)  
> **Mục đích tài liệu:** Ghi nhận đầy đủ khung pháp luật Việt Nam (cập nhật đến năm 2026), thiết kế kiến trúc kỹ thuật 7 lớp, bảng phân định vai trò giữa Máy chủ và Thiết bị người dùng, cơ chế lọc nội dung 3 tầng khi lập chỉ mục dữ kiện, quy trình gỡ bỏ bản quyền (Takedown SOP < 24 giờ) và hướng dẫn kích hoạt công tắc thoát hiểm `ALLOW_SERVER_STREAM=false`.

---

## 1. Khung Pháp Luật Việt Nam Được Đối Chiếu (Cập nhật 2026)

| Nhóm pháp luật | Văn bản pháp lý cụ thể | Cách hệ thống tuân thủ & giảm thiểu rủi ro |
| :--- | :--- | :--- |
| **Quyền tác giả & quyền liên quan** | **Công ước Berne**; **Luật Sở hữu trí tuệ** (2005, sửa đổi 2009, 2019, 2022 và **Luật số 131/2025/QH15**, hiệu lực `01/04/2026`) | Không lưu kho nội dung chương hay bản dịch trên DB/R2; không lưu ảnh bìa hay văn án sao chép; không cung cấp Audio; không vượt paywall VIP/DRM (Điều 28); dịch VietPhrase chạy 100% cục bộ trên trình duyệt khi người dùng chủ động nhấn nút. |
| **Dịch vụ trung gian & Xử phạt bản quyền** | **Điều 198b Luật SHTT**; **Nghị định 17/2023/NĐ-CP** (Điều 110–114); **Nghị định 341/2025/NĐ-CP** (hiệu lực `15/02/2026`) | Thiết lập trang `/ban-quyen` công khai đầu mối pháp lý, biểu mẫu `POST /api/takedown` tự động tạm ẩn tức thời (`quarantined` < 24h) và bảng chặn trước `rights_blacklist` đối với tác phẩm đã mua bản quyền tại Việt Nam. |
| **Trách nhiệm Hình sự** | **Bộ luật Hình sự 2015** (sửa đổi 2017): **Điều 225** (Xâm phạm quyền tác giả), **Điều 326** (Truyền bá văn hóa phẩm đồi trụy), **Điều 344** (Xuất bản trái phép) | Vận hành **phi thương mại** (không bán Linh thạch, không thu phí mở khóa chương — tránh ngưỡng 50 triệu đồng Điều 225); lọc chặn cứng nội dung 18+/đồi trụy ở cả 2 lớp: lúc lập chỉ mục dữ kiện và lúc truyền qua RAM (tránh Điều 326). |
| **An ninh mạng & Chủ quyền** | **Luật An ninh mạng 2018**; **Nghị định 53/2022/NĐ-CP**; **Nghị định 15/2020/NĐ-CP** (sửa đổi bởi NĐ 14/2022/NĐ-CP) | Bộ lọc `checkContentSafety()` chặn cứng từ khóa vi phạm chủ quyền lãnh thổ Việt Nam (*đường lưỡi bò / 九段线 / 十段线 / 西沙-南沙 / 三沙市 / xuyên tạc lịch sử Việt Nam*) trả `HTTP 451`; chặn thể loại Quân sự/Chính trị ngay từ khâu lập chỉ mục. |
| **Mạng xã hội & TTĐT** | **Nghị định 147/2024/NĐ-CP** (hiệu lực `25/12/2024`, thay thế NĐ 72/2013/NĐ-CP) | **Không vận hành tính năng Mạng xã hội:** tắt hoàn toàn bình luận, đánh giá, diễn đàn và chặn `POST /api/embed` công khai (`403 Forbidden`), đảm bảo không phát sinh nội dung UGC công khai không kiểm duyệt. |
| **Xuất bản phẩm điện tử** | **Luật Xuất bản 2012**; **Nghị định 195/2013/NĐ-CP**; **Nghị định 119/2020/NĐ-CP** | Không lưu trữ phát hành kho ebook/audiobook; đã gỡ bỏ hoàn toàn tính năng Audio (`410 Gone`); tích hợp sẵn Trình đọc tệp `.TXT` cục bộ trên trình duyệt và công tắc `ALLOW_SERVER_STREAM=false`. |
| **Bảo vệ dữ liệu cá nhân** | **Luật Bảo vệ dữ liệu cá nhân số 91/2025/QH15** & **Nghị định 356/2025/NĐ-CP** (hiệu lực `01/01/2026`) | Cung cấp API `POST /api/me/delete` cho phép người dùng tự xóa vĩnh viễn toàn bộ tài khoản và dữ liệu cá nhân (`users`, `sessions`, `shelf`, `reading_history`). |

---

## 2. Bảng Phân Định Vai Trò Kỹ Thuật (Đối Khớp 100% Mã Nguồn)

Bảng này được công bố đồng nhất giữa tài liệu kiểm toán này và trang công khai **`/ban-quyen`**:

| Thành phần / Hành vi | Cơ chế thực thi thực tế trên hệ thống |
| :--- | :--- |
| Người khởi tạo yêu cầu | **Người dùng** |
| Người lựa chọn tác phẩm / tài liệu | **Người dùng** *(chọn từ danh mục dữ kiện hoặc tự mở tệp `.TXT` trên thiết bị)* |
| Người lựa chọn chương | **Người dùng** |
| Người nhận dữ liệu | **Chính người vừa yêu cầu** |
| Server tự động crawl lưu trữ nội dung chương truyện | **Không** *(chỉ lập chỉ mục dữ kiện tên, tác giả, thể loại, mục lục; không lưu nội dung chương hay bản dịch)* |
| Server tự động tải chương tiếp theo (prefetch) | **Không** |
| Server quét lọc nội dung cấm (Chủ quyền / 18+) trên RAM | **Có** *(tự động chặn HTTP 451 để tuân thủ Luật An ninh mạng & Điều 326 BLHS)* |
| Server chỉnh sửa nội dung sáng tạo | **Không** |
| Server thực hiện dịch thuật chương | **Không** *(máy chủ chỉ trả nguyên văn `engine: "raw"`)* |
| Server lưu nội dung chương / bản dịch (DB / R2) | **Không** *(Zero-Storage; đã tắt hoàn toàn Cloudflare R2 chapter cache)* |
| Server hoặc CDN cache nội dung chương | **Không** *(ép buộc `Cache-Control: private, no-store, no-cache, must-revalidate` và `CDN-Cache-Control: no-store`)* |
| Server chia sẻ response chương cho người khác | **Không** |
| Trình duyệt phân tích tệp cục bộ (`.TXT` / văn bản dán) | **Có** *(100% chạy trên thiết bị người dùng qua File API, không upload lên máy chủ)* |
| Trình duyệt thực hiện dịch (VietPhrase / Hán–Việt) | **Có** *(chạy trên Web Worker thiết bị người dùng chỉ khi người dùng chủ động nhấn nút Dịch)* |

---

## 3. Kiến Trúc 7 Lớp Phòng Thủ & Ánh Xạ Mã Nguồn Kiểm Toán

```text
[Khâu 0: Lập chỉ mục dữ kiện thuần chữ (Admin Studio /thanhtung)]
  ├── Chặn cứng Thể loại rủi ro: Quân sự (junshi), Quan trường, Đam mỹ (danmei)
  │   (Giữ lại Đồng nhân bình thường - tongren)
  ├── Quét từ khóa Chủ quyền (đường lưỡi bò, xuyên tạc lịch sử) & 18+ -> Loại ngay
  ├── Đối chiếu rights_blacklist (Bản quyền tại VN) -> Loại ngay
  ├── Xóa sạch cover_url & description -> Chỉ lưu dữ kiện (tên, tác giả, thể loại, ước tính số chương)
  └── Ghi nhận thống kê đã chặn vào bảng `compliance_metrics` (công khai trên /api/policy & Trang chủ)
                        │
                        ▼
[Khâu 1: Danh mục công khai thuần chữ (Không ảnh bìa, không văn án, không Audio)]
  └── Bảng `source_chapters` chỉ lưu chỉ mục mục lục (`seq`, `external_chapter_id`, `original_title`)
      — 0 byte nội dung chương — để ánh xạ đúng đường dẫn chương khi người dùng mở đọc.
                        │
          Người dùng bấm chọn 1 chương
                        ▼
[Khâu 2: Go Backend — RAM Stream & Tường lửa An toàn]
  ├── Kiểm tra công tắc thoát hiểm ALLOW_SERVER_STREAM
  ├── Kiểm tra rights_blacklist -> HTTP 451 nếu thuộc diện bản quyền VN
  ├── Từ chối nguồn vip_only / blocked / DRM (không vượt paywall)
  ├── Tải đơn lẻ 1 chương vào RAM -> Quét checkContentSafety() -> HTTP 451 nếu vi phạm
  └── Trả nguyên văn tiếng Trung (`engine: "raw"`, `Cache-Control: private, no-store`) -> Hủy RAM
                        │
                        ▼
[Khâu 3: Trình duyệt Người dùng — Opt-in Web Worker + Đọc tệp cục bộ]
  ├── Mặc định hiển thị nguyên văn tiếng Trung trong RAM của tab
  ├── Người dùng CHỦ ĐỘNG nhấn nút [Dịch trên thiết bị (VietPhrase)]
  ├── Web Worker (vietphrase.worker.ts) dùng bộ từ điển IndexedDB máy khách (tải 1 lần, nén gzip sẵn)
  ├── Hỗ trợ song song Trình đọc tệp `.TXT` / dán văn bản cục bộ (100% không qua máy chủ)
  └── Đóng tab = Xóa sạch nội dung khỏi RAM
```

### Ánh xạ trực tiếp tới từng tệp mã nguồn

| Lớp phòng thủ | Chức năng cụ thể | Tệp mã nguồn |
| :--- | :--- | :--- |
| **Lớp 1: Bộ lọc Chủ quyền, 18+ & Thể loại** | `checkContentSafety()`, `isSectionBlocked()`, `recordComplianceBlock()`, `loadComplianceMetrics()`. Chặn `junshi`/`danmei`/`guanchang`, giữ `tongren`. Tắt nguồn `xbanxia`, `txt80`, `txt520`, `zxcs`. | `backend/compliance.go`<br/>`backend/providers.go`<br/>`backend/provider_crawlers.go`<br/>`backend/provider_interface.go` |
| **Lớp 2: Rights Blacklist & Takedown < 24h** | Bảng `rights_blacklist`, `takedown_requests`, `compliance_metrics`. `isRightsBlocked()` trả `HTTP 451`. `POST /api/takedown` tự động `quarantined` ngay lập tức. | `backend/compliance.go`<br/>`backend/schema.sql`<br/>`src/components/CopyrightView/CopyrightView.tsx` |
| **Lớp 3: Không vượt VIP / DRM** | `pullChapterFromSource()` chỉ tải nguồn mở công khai (`health == 'active'`), từ chối `vip_only`/`blocked`. | `backend/novel_service.go` |
| **Lớp 4: Danh mục Thuần chữ & Bỏ Audio** | `/api/audio/*` & `/api/books/*/cover` trả `410 Gone`. Mọi API danh mục trả `cover: ""`, `description: ""`, `audioCount: 0`. UI dùng bìa chữ CSS tối giản, gỡ `<audio>` & `AudioTTSBar`. | `backend/server.go`<br/>`backend/novel_service.go`<br/>`src/lib/api.ts`<br/>`src/components/ReaderView/ReaderView.tsx` |
| **Lớp 5: Zero-Storage Tuyệt đối** | Ngừng hoàn toàn Cloudflare R2 chapter cache (`r2 = nil` ở runtime thường), ngừng đọc/ghi `chapters.body`/`translations`, ép `Cache-Control: private, no-store` & `CDN-Cache-Control: no-store`. | `backend/main.go`<br/>`backend/server.go`<br/>`backend/novel_service.go`<br/>`backend/reset_zero_storage.sql` |
| **Lớp 6: Dịch Cục bộ Opt-in & File Local** | Server chỉ trả `engine: "raw"`. `serveDictAsset()` nén gzip sẵn từ điển trong RAM + `Content-Length`. Web Worker lưu từ điển vào `IndexedDB` và chỉ dịch khi người dùng bấm nút. Hỗ trợ mở tệp `.TXT` cục bộ qua `File API`. | `src/lib/vietphrase.worker.ts`<br/>`src/lib/clientTranslator.ts`<br/>`src/lib/localFileParser.ts`<br/>`src/components/ReaderView/useReader.ts` |
| **Lớp 7: Không MXH, Phi thương mại & Quyền Xóa Dữ liệu** | Chặn `POST /api/embed` công khai (`403 Forbidden`); không bình luận/diễn đàn; không bán Linh thạch/VIP; hỗ trợ `POST /api/me/delete` xóa sạch dữ liệu cá nhân. | `backend/server.go`<br/>`backend/account.go`<br/>`backend/compliance.go` |

---

## 4. Cấu Trúc Cơ Sở Dữ Liệu Chuẩn (Zero-Storage Schema)

- **Các bảng đang sử dụng (Thuần dữ kiện & Tuân thủ):**
  - `novels`, `novel_sources`: Metadata dữ kiện tối giản (tên gốc, tên Hán–Việt, tác giả, thể loại, trạng thái, ước tính số chương, liên kết nguồn — `cover_url = ''`, `description = ''`).
  - `source_chapters`: Bản đồ chỉ mục mục lục (`seq`, `external_chapter_id`, `original_title`) — **không chứa nội dung chương**.
  - `dict_overrides`: Từ điển tên riêng (Name) phục vụ Web Worker dịch cục bộ trên máy người dùng.
  - `rights_blacklist`, `takedown_requests`, `compliance_metrics`: Quản trị bản quyền, nhật ký gỡ bỏ và thống kê tường lửa an toàn công khai.
  - `users`, `sessions`, `shelf`, `reading_history`: Tài khoản và vị trí đọc cá nhân (có quyền xóa hoàn toàn qua `POST /api/me/delete`).
- **Dữ liệu đã dọn sạch khỏi Production (theo `backend/reset_zero_storage.sql`):**
  - Toàn bộ nội dung chương (`chapters`), bản dịch (`translations`), âm thanh (`chapter_audio`), binary ảnh/audio (`assets`) và dữ liệu crawl cũ đã được làm trống về `0` dòng (bản sao lưu an toàn trước khi dọn: `/backups/mysql/manual-20261223-100017.sql.gz`).

---

## 5. Quy Trình Xử Lý Khiếu Nại (Takedown SOP < 24h) & Công Tắc Thoát Hiểm

### Quy trình Gỡ bỏ Bản quyền
1. Mọi người có thể gửi yêu cầu qua biểu mẫu tại **`/lien-he#bao-cao`** hoặc email pháp lý (`COPYRIGHT_CONTACT_EMAIL`, mặc định `ismethanhtung1@gmail.com`).
2. `POST /api/takedown` ghi nhận hồ sơ vào `takedown_requests` và **tự động chèn `status = 'quarantined'` vào `rights_blacklist`** ngay tại thời điểm tiếp nhận (T+0 phút).
3. Mọi yêu cầu đọc chương của tác phẩm đó lập tức nhận `HTTP 451 Unavailable For Legal Reasons` kèm đường dẫn phát hành chính thức của đơn vị nắm bản quyền.

### Công tắc Thoát hiểm Khẩn cấp (`ALLOW_SERVER_STREAM`)
- **Mặc định (`ALLOW_SERVER_STREAM=true`):** Cho phép tải tạm nguyên văn tiếng Trung qua RAM (có tường lửa 7 lớp) song song với Trình đọc tệp `.TXT` cục bộ.
- **Chế độ An toàn Tuyệt đối (`ALLOW_SERVER_STREAM=false`):** Đặt biến môi trường `ALLOW_SERVER_STREAM=false` và khởi động lại container `app` (~1 giây) → **100% tính năng tải chương qua máy chủ tắt ngay lập tức**, hệ thống chuyển hoàn toàn sang mô hình **Danh mục dữ kiện thuần chữ + Bộ từ điển Name + Trình đọc tệp `.TXT` cục bộ trên máy người dùng**. Trạng thái được công bố tự động theo thời gian thực tại `GET /api/policy` và mục 1 trang `/ban-quyen`.

---

## 6. Kỷ Luật Vận Hành Bắt Buộc
1. **Không bật thu phí mở khóa chương / không bán Linh thạch / không gắn quảng cáo nhạy cảm** trên các nguồn chưa có hợp đồng bản quyền.
2. **Không mở tính năng bình luận, đánh giá hay nhúng link công khai** khi chưa có pháp nhân và giấy phép/thông báo Mạng xã hội + xác thực SĐT theo Nghị định `147/2024/NĐ-CP`.
3. **Thường xuyên cập nhật `rights_blacklist`** đối với các tác phẩm đã được Nhà xuất bản hoặc nền tảng Việt Nam mua bản quyền phát hành.
4. **Đảm bảo Cloudflare R2 bucket cũ đã được dọn sạch** các thư mục `books/`, `lazy/`, `chapters/`.
