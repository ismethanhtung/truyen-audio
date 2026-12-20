# P1-ARCH-016 — Tổ chức ứng dụng và dữ liệu truyện
Codex · MVP → P1 · Kiến trúc · P1 · Done
- [x] DoR và phạm vi
- [x] Triển khai, kiểm thử, tài liệu, changelog và review

Mục tiêu: dễ tìm backend, frontend, admin và dữ liệu. Giữ URL và dữ liệu cũ.
Nghiệm thu: chuyển đổi DB v1 lặp an toàn, thống nhất mục lục, lưu nguồn và bản dịch, kiểm tra chương lỗi, hỗ trợ tiến độ, media ngoài DB, danh sách gọn. Không triển khai dịch vụ cloud.
Kế hoạch: tách ứng dụng, migration có backup, nối API và UI, cập nhật đóng gói và [README](../README.md).
Test Plan: Node tests, build, guard, thử trên bản sao, đối chiếu số liệu, kiểm tra web. Quan sát integrity_check và HTTP. Rollback bằng bản sao trước migration và mã nguồn cũ.

Áp dụng quy ước tổ chức của HiTrang. Giữ Node.js và SQLite. File thay đổi chính ở src/App.mjs, src/components, src/lib, backend, scripts, seed, public, tests, Dockerfile, .dockerignore, package*.json, server.mjs và README. [Changelog 0.5.0](../changelog/changelog.md).

Bằng chứng: tests/app.test.mjs và tests/storage.test.mjs đạt 17/17, gồm migration rollback, thử chạy lại, đọc và xuất nguyên bản, bản dịch, tiến độ, tải audio và khôi phục. npm run build, npm run guard:version và bash -n scripts/deploy.sh đạt. Chromium tests/navigation.cjs đạt 9 URL và tests/topbar.cjs đạt 4 trang × 14 chiều rộng × 2 trạng thái với phiên giả lập. Local 3090 trả ok.
Đối chiếu EXCEPT với backups/manual-1797749010254.sqlite không thiếu dòng cũ ở stories, pages (4.699), users, shelf, chapters. Integrity OK, không lỗi khóa ngoại. 5.921 dòng pages gồm 4.604 mục công khai, 1.317 mục nguồn. Mục 607, 1059, 1070 của truyện 7 cần bổ sung từ bản gốc. Backup mã nguồn P1-ARCH-016-code-v1.tar.gz và database sau chuyển đổi manual-1797749137112.sqlite trong backups/.
Chưa triển khai lên máy chủ ngoài. Máy không có Docker. Backup thủ công đóng gói các tệp, backup tự động cần backups/storage. Kho tệp ngoài DB có thể cần dọn tệp không còn tham chiếu khi thay bản ghi hoặc rollback.
