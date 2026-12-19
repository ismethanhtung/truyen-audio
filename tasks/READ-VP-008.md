# READ-VP-008 — Thống kê chữ Hán còn sót
AC: Trang đọc hiện số liệu toàn truyện, lọc theo chữ và chương, mở đúng đoạn dịch có tô sáng.
Plan: Quét kết quả converter, xuất chỉ mục, nối bảng thống kê với trang đọc.
Test plan: kiểm tra Unicode, số lần lặp, số đoạn, đối chiếu toàn truyện và liên kết đoạn.
Evidence: 2/2 test liên quan PASS; chỉ mục 18.025 đoạn, chương 12 đoạn 37 có hai chữ 了. Tạo lại sau cập nhật truyện/từ điển bằng node scripts/audit-vietphrase.mjs.
