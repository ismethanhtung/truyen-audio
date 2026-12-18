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
