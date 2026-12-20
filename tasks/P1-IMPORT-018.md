# P1-IMPORT-018 — Studio nhập truyện TXT80
Codex · P1 → P1 · Full stack · P1 · Done
- [x] DoR và phạm vi
- [x] Code, kiểm thử, tài liệu, changelog, review

Nghiệm thu: admin theo HiTrang, nhập từ danh mục hoặc URL với nút khởi chạy, tiếp tục sau gián đoạn, thống kê, tránh trùng, mô tả, kiểm tra chất lượng và cảnh báo dung lượng. Giữ luồng TXT thủ công. Không tự quét cả kho.
Kế hoạch: kiểm tra nguồn công khai, viết bộ phân tích và hàng đợi bền vững, tích hợp hai DB và UI, kiểm thử bản tạm. Xem [README](../README.md).
Test Plan: nguồn thật và mẫu giả lập, lỗi HTTP và trùng, dừng/tiếp tục, kiểm thử admin desktop/mobile, npm test, build và guard. Quan sát trạng thái trong Studio. Rollback bằng phiên bản app trước và giữ dữ liệu.

## Kết quả
- npm test 21/21, npm run build và npm run guard:version đạt. Kiểm thử dừng, tiếp tục, trùng, lỗi, mô tả, chuyển hướng và cảnh báo ổ đĩa.
- Playwright 1360 và 390 px với SQLite tạm. Đăng nhập, tải mẫu txt39908, nhập lại, sửa mô tả và mở form thủ công. Không tràn ngang.
- EC2 kiểm tra bằng bảng MySQL tạm riêng phiên. Nhập mẫu một lần, 1.516 ký tự mô tả, lần sau bỏ qua. Không xác nhận số chương do tệp thiếu tiêu đề đánh số.
- Đã sao lưu trước triển khai và giữ image pre-import-018. Kiểm tra HTTPS đăng nhập, API trả 401 khi thiếu phiên, health ok. DB chính còn 7 truyện, 4.604 mục xuất bản, chưa có lô nào. EBS và XFS 60 GiB.
