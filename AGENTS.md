# AGENTS.md — Quy Tắc Bắt Buộc Cho Mọi AI Agent & Developer (Thong Thả)

Tài liệu đặc tả chuẩn (Single Source of Truth) nằm tại:
- **[docs/RULES-VA-KIEN-TRUC-HE-THONG.md](./docs/RULES-VA-KIEN-TRUC-HE-THONG.md)** — Quy tắc luồng hoạt động chi tiết (Cào metadata → Trang chủ → Trang truyện → Mở chương → Dịch cục bộ → Đọc tệp local → Takedown).
- **[docs/TOI-UU-HIEU-NANG-VA-QUY-TAC-TOC-DO.md](./docs/TOI-UU-HIEU-NANG-VA-QUY-TAC-TOC-DO.md)** — Quy tắc kỹ thuật & bảng chống hồi quy hiệu năng (SQLite Query Plan 1,28M truyện, FTS5 Search `< 20ms`, Mở truyện 2 pha `?fast=1`, Cache RAM/Edge, Rate Limit & Lịch đồng bộ).
- **[docs/kien-truc-phap-ly-va-ban-quyen.md](./docs/kien-truc-phap-ly-va-ban-quyen.md)** — Cơ sở đối chiếu pháp luật Việt Nam (cập nhật 2026) & kiểm toán 7 lớp.

Mọi AI Agent (Antigravity, Codex, Claude Code, Cursor...) và lập trình viên **BẮT BUỘC** đọc `docs/RULES-VA-KIEN-TRUC-HE-THONG.md` và `docs/TOI-UU-HIEU-NANG-VA-QUY-TAC-TOC-DO.md` trước khi sửa code và tuân thủ tuyệt đối 7 nguyên tắc cứng sau:

1. **Zero-Storage:** Không lưu nội dung chương, bản dịch, tệp ảnh bìa nhị phân, văn án sao chép hay Audio trên MySQL/SQLite, Cloudflare R2, CDN hay Logs. *(Được phép lưu `cover_url` dạng chuỗi liên kết ngoài trong DB để dự phòng, nhưng không tải/lưu tệp ảnh và chưa sử dụng hiển thị trên giao diện công khai.)*
2. **Chỉ lấy chương khi người dùng nhấn vào đúng chương đó (Fetch-on-Click):** Không prefetch chương tiếp theo; chỉ tải đơn lẻ 1 chương vào RAM kèm `Cache-Control: private, no-store, no-cache, must-revalidate` và `CDN-Cache-Control: no-store`.
3. **Dịch 100% trên trình duyệt người dùng (Opt-in):** Go backend chỉ trả nguyên văn (`engine: "raw"`); Web Worker (`src/lib/vietphrase.worker.ts`) chỉ dịch khi người dùng chủ động nhấn nút Dịch.
4. **Lọc an toàn 3 tầng bắt buộc:** Chặn cứng `danmei`, `guanchang` (không lưu); riêng `junshi` (Quân sự / Lịch sử) được lưu kho metadata nhưng **tự động đưa vào `rights_blacklist` (`status='blocked'`)** để ẩn hoàn toàn khỏi giao diện công khai & chặn đọc `HTTP 451`; giữ Đồng nhân bình thường `tongren`; chặn từ khóa vi phạm chủ quyền lãnh thổ Việt Nam (*đường lưỡi bò / 九段线...*) & 18+ trên cả metadata lẫn RAM (`HTTP 451`); chặn tác phẩm trong `rights_blacklist`; không vượt VIP/DRM.
5. **Tắt Audio, Hiển thị Ảnh bìa & Mạng xã hội tự do (Văn án chỉ tải tạm RAM):** `/api/audio/*` và `/api/books/*/cover` trả `410 Gone`; chỉ lưu chuỗi `cover_url` dự phòng trong DB (chưa hiển thị ảnh trên UI); không lưu `description` vào DB (chỉ tải tạm văn án nguyên văn qua RAM kèm `no-store` và lọc an toàn khi mở `/truyen/{id}` để dịch cục bộ); không mở bình luận/review/nhúng link công khai (`POST /api/embed` trả `403`, tuân thủ NĐ `147/2024/NĐ-CP`).
6. **Giữ nguyên Công tắc thoát hiểm & Đọc tệp Local:** Bảo toàn `ALLOW_SERVER_STREAM=false`, `POST /api/takedown` (< 24h), `POST /api/me/delete` (Luật `91/2025/QH15`) và trình đọc tệp `.TXT` cục bộ.
7. **Trung thực 100%:** Mọi thay đổi kiến trúc phải được cập nhật đồng bộ với `/ban-quyen` (`CopyrightView.tsx`) và `docs/RULES-VA-KIEN-TRUC-HE-THONG.md`.
