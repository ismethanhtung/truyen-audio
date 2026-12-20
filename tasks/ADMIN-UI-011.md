# ADMIN-UI-011 — Thư viện quản trị
AC: danh sách SQLite có tìm kiếm, quy trình nhập riêng, gợi ý VietPhrase sửa được.
Plan: truy vấn bảo vệ bằng phiên, dịch tên file, cập nhật giao diện.
Test: truy cập ẩn danh, tên Việt/Trung, số chương sau khi lưu.
Evidence: admin integration PASS, GET Studio và POST books/title localhost PASS (4 truyện, Kiếm Lai).

Bổ sung AC: Viết hoa đầu từng từ khi gợi ý tên. Test tên Việt viết thường, tên sau dịch và tên nhập tay.
Evidence: admin authenticates PASS với 仙道尽头.txt và tiên đạo phần cuối.txt → Tiên Đạo Phần Cuối, tên nhập tay Truyện thử được lưu nguyên văn. guard:version PASS.

AC: Lưu trực tiếp, báo trường thiếu, mở lại nút sau lỗi. Test: kiểm tra HTML và POST save trước preview.
Evidence: admin authenticates PASS, HTML nút lưu bật, thiếu tác giả 400, lưu trước preview 201. guard:version PASS.
