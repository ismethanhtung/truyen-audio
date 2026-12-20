# FAST-NAV-015 — Khoảng cách topbar
Codex · MVP → MVP · UI · Bug · P2 · Done
- [x] DoR và phạm vi
- [x] Triển khai, test, changelog, review và Done

Chỉ sửa thanh điều hướng chung, giữ nguyên luồng đăng nhập [README](../README.md).
Nghiệm thu: logo và menu tách rõ, các liên kết cách đều và không va vào tìm kiếm hay tài khoản khi đổi phiên.
Kế hoạch: đo bố cục, điều chỉnh CSS, kiểm tra lại hai phiên.
Test Plan: kiểm thử hồi quy chiều rộng hẹp và rộng, npm test và guard:version.
Quan sát qua hình học DOM. Nếu tràn ở breakpoint, hoàn tác phần CSS mới.

Đã sửa public/shared/topbar.css và thêm scripts/test-topbar.cjs. Trước sửa, ở 1131px trang thư viện có vùng khách kết thúc tại x=1187. Sau sửa, Playwright Chromium PASS 4 trang × 14 chiều rộng (320–1440px) × 2 phiên, menu không dịch, vùng avatar tối đa 50px. Dùng phản hồi /api/me mô phỏng, chưa thử đăng nhập thực hay thiết bị vật lý. Chạy với Playwright và server localhost:3090 qua node scripts/test-topbar.cjs.
npm test 15/15 và npm run guard:version PASS. [Changelog FAST-NAV-015](../changelog/changelog.md).
