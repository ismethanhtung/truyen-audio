# ARCH-020 · Go và TSX
AC: Go phục vụ web và API, tách phần nghiệp vụ chưa port, giữ URL và phân quyền. Giao diện biên dịch TSX, bỏ bản mẫu, giữ dữ liệu cần thiết cho test và phục hồi.
Test plan: Go HTTP, kiểm tra kiểu, build tĩnh, Node integration, kiểm tra trang và version.

## Kết quả cục bộ · 0.8.0

Go làm máy chủ HTTP và xử lý các API đọc sách, chương, truyện, ảnh bìa, audio, pages và health. Worker Node nhận phần còn lại qua Unix socket. Tất cả trang nguồn dùng React TSX. Các controller ES module ở reader, danh mục, nhập liệu và một số màn hình khác còn được giữ để chuyển tiếp từng phần.

- npm run check đạt. TypeScript strict, 6 test Go, 31 test Node, tích hợp Go với Node, build tĩnh và guard phiên bản.
- npm run test:ui đạt. Playwright kiểm tra đăng ký, chuyển hướng, đăng xuất, tìm và phân trang sách, mở mô tả và xem trước bản thảo bằng dữ liệu giả.
- npm run dev và tests/topbar.cjs đạt trên 14 độ rộng, 4 trang và 2 trạng thái phiên.
- go vet ./... và build CGO_ENABLED=0 GOOS=linux GOARCH=amd64 đạt.
- src có 21 tệp TSX và không còn HTML. dist có 10 trang công khai, không có tài liệu quản trị.
- Chưa chạy Docker Compose và chưa kiểm chứng driver Go trên MySQL thật. Không triển khai lên EC2.

## Phạm vi chuyển tiếp

Tiếp theo cần chuyển danh mục hợp nhất và tài khoản, tủ truyện sang Go với kiểm thử trên MySQL cách ly. Giữ một worker nhập duy nhất cho đến khi thay thế được hàng đợi, dịch, kiểm tra quyền và khôi phục lô. Không tắt worker ở phiên bản này.
