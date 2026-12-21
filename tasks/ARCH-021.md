# ARCH-021 — Go production, React TypeScript
AC: Không có Node trong backend runtime. Giao diện dùng React và TypeScript. Giữ API, quyền, dữ liệu và các luồng chính. Push Git và triển khai EC2 có kiểm tra, có bản quay lui.
Test plan: Go unit + MySQL cách ly, TypeScript, build, Chromium, health và smoke test sau deploy.

## Bằng chứng kiểm thử

- npm run check đạt với TT_TEST_MYSQL=1.
- TT_TEST_MYSQL=1 go test -race -count=1 ./... đạt cả cmd/api và internal/httpapi.
- Chromium chạy với Go và MySQL cách ly đã qua navigation, topbar và standalone. Form Studio đăng nhập, mở danh sách truyện và xem trước một chương.
- Bản sao MySQL manual-20261221-050707.sql.gz trên EC2 đã qua gzip -t. Sao lưu bổ sung manual-20261221-051816.sql.gz ngay trước khi thay app.
- EC2 ARM64 chạy /app/api, Docker healthy, HTTPS trả X-Thongtha-Backend bằng go. node tests/production.ts đạt 8 trang với 17 truyện.
- Đã có gián đoạn SSH và HTTPS khi tạo container chạy thử trên máy dùng chung. Máy phản hồi trở lại mà không reboot. Chỉ thay app và sync của Truyen-audio.
- Sync Go đọc checkpoint có sẵn, trang kế tiếp ở mục danmei giảm từ 379 xuống 364 và số mô tả tăng từ 18.529 lên 18.550. Tác vụ nền tiếp tục chạy.
