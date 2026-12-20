# ADMIN-TXT-014 — Nhập TXT nhiều bảng mã
AC: tự chọn UTF-8/GB18030/Big5, đổi thủ công, xem và lưu cùng văn bản.
Plan: đọc bytes, so mẫu, kiểm tra tệp thực và tiêu đề lặp số.
Test: UTF-8, GBK, Big5, tệp lỗi, chương 534, TXT Kiếm Lai.
Evidence: 2 test TXT PASS. HTTP preview/save SQLite memory 1097 mục GB18030, xác minh chuỗi mở đầu sau ghi.
