# [x] MVP-AUDIO-001 — Nền tảng nghe truyện
Done local · Codex · MVP · M

Mục tiêu và tiêu chí nghiệm thu: FE chọn chương và nghe qua API, DB lưu cả audio, code và một bản sao đủ để phục hồi dữ liệu. Compose chạy một lệnh, FE có thể tách sang Vercel. Chưa sản xuất giọng VieNeu hay thuê máy.
Kế hoạch: tạo DB và seed, nối player với API, đóng gói và viết sao lưu.
Kiểm thử: API danh sách, lỗi, Range, backup xoay vòng, phục hồi và từ chối file hỏng. Xem [hướng dẫn](../README.md).

Evidence trên Node 25.9.0: npm test PASS (HTTP, Range, lỗi, 16 bản, phục hồi tự động và thủ công, từ chối file hỏng, đối chiếu WAV). Trình duyệt chuyển chương 2 và phát. bash -n và parse YAML đạt. Chưa chạy Docker, AWS hay Vercel.

# [x] MVP-OPS-002 — GitHub, Vercel và EC2
Verified locally · Tiêu chí: Vercel chạy mẫu độc lập hoặc gọi HTTPS EC2, Compose dùng đúng image build thủ công, push main. Kế hoạch: build FE, nối API, cập nhật Compose và README. Test cả hai cấu hình, lỗi URL và API.
npm test 2\/2 PASS, npm run build và guard:version PASS. Chưa chạy trên Docker hay cloud.

# [x] MVP-OPS-003 — HTTPS và trạng thái API
Done · Caddy phục vụ API qua TLS, FE phân biệt demo, kết nối và lỗi. Kiểm tra DNS, nạp Caddy, thêm chỉ báo. Test HTTP Range, API, build và trạng thái.
HTTPS stories 200, Range RIFF, 3 tests PASS, build et guard:version PASS.

# [x] MVP-READ-004 — Thư viện và tài khoản
Done local · Codex · Trang chủ, tìm, đọc chữ, nghe, lưu tiến độ, tài khoản email và Google. VIP mới giới thiệu.
Kế hoạch: nhập mục lục và văn bản SQLite, API xác thực, giao diện và kiểm thử. AC: DB cũ vẫn phát WAV, người dùng tách biệt, chương nguồn mở đúng URL, không sao chép chương trả phí. Kiểm tra migration, đăng nhập, lỗi token, tủ, đọc và build.
5 tests PASS (DB, WAV, đăng nhập email, JWT Google bằng khóa thử, chế độ khóa tài khoản, nhập chương và tủ tách biệt), build và guard:version PASS. Kiểm tra trình duyệt trang chủ, mục lục 1.317 mục, reader, player. Google thật chờ Client ID. Chỉ phát hành chế độ khách.

# [ ] MVP-INGEST-005 — Thu thập toàn văn
In Progress · Kiểm tra nguồn Kiếm Lai, nhập chương công khai theo lô nhiều sách, báo số chương đầy đủ và thiếu. Kiểm thử phân tích trang, nhận diện bản xem trước, chống trùng, chạy tiếp. Chưa dịch hoặc xuất bản.

Điều chỉnh theo yêu cầu: ngừng toàn bộ nguồn Việt Nam. Chỉ lấy truyện từ Trung Quốc, thử Fanqie bằng URL, cache chương và bản dịch cục bộ. Kiểm tra số chữ, thứ tự, phục hồi, dịch nhanh, từ chối URL ngoài nguồn. Không đưa nội dung lên web công khai.

# [x] HOME-VI-005 — Trang chủ Fanqie tiếng Việt
AC: dùng bố cục clone, giữ SVG thuyền tự vẽ, liên kết truyện thật, responsive. Test: npm test, build, kiểm tra desktop và mobile.
Done local · npm test 6/6, npm run build PASS, Chromium 1440 và 390 px. Không dùng ảnh Fanqie.

# [x] HOME-VI-006 — Áp dụng cấu trúc trang clone
AC: trang chủ dùng khối đề cử, tin chương, tác giả và tuyển tập từ bản clone, tranh SVG Thong Thả. Test: kiểm tra HTML render, chạy npm test và build.
Evidence: npm run build và 6/6 tests đạt.

# READ-VP-007 — Căn chỉnh bản đọc VietPhrase — đã kiểm tra chương 12, suite chung còn lỗi API and recovery

# READ-VP-008 — Thống kê chữ Hán còn sót (Done)

# READ-BOOK-009 — Trang truyện Kiếm Lai (Done)

# ADMIN-DB-010 — Nhập truyện (Done)

# ADMIN-UI-011 — Thư viện quản trị (Done)
ADMIN-TXT-012 — Tiêu đề lặp (Done)
HOME-DB-013 — Bảng truyện từ SQLite (Done)
ADMIN-TXT-014 — Nhập TXT nhiều bảng mã (Done)
FAST-NAV-015 — Khoảng cách topbar (Done)
P1-ARCH-016 — Tổ chức ứng dụng và dữ liệu truyện (Done)
P1-DB-017 — MySQL riêng cho Thong Thả trên EC2 (Done)
P1-IMPORT-018 — Studio nhập truyện hàng loạt từ TXT80 (Done)
P1-EC2-019 — Một kho truyện trên EC2 (Done)

# [x] [ARCH-020](ARCH-020.md) · Go và TSX — Verified locally, giai đoạn 1

# [x] [ARCH-021](ARCH-021.md) · Go và React TypeScript — EC2 đã xác minh
