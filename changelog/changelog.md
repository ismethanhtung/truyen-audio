# 1.0.0 — Go, React và TypeScript
- API, tài khoản, phiên đăng nhập, tủ truyện, Studio, hàng đợi nhập, chuyển ngữ và đồng bộ danh mục chạy bằng Go trên MySQL 8.
- React TypeScript dựng trang, xử lý tương tác và tạo bản tĩnh cho Vercel. Gỡ các trang HTML và script JS viết tay, dữ liệu seed và bản thiết kế cũ.
- Thay worker Node bằng binary Go. Docker runtime chạy bằng tài khoản không đặc quyền và tự kiểm tra kết nối MySQL.
- Ngừng hỗ trợ SQLite và các lệnh bảo trì Node cũ. Dùng bản sao MySQL để phục hồi.

# 0.8.0 — Go và React TSX
- Go tiếp nhận HTTP, phục vụ trang cố định, tài nguyên, chuyển tiếp API khi phát triển và đọc MySQL cho truyện, sách, chương, ảnh, audio và trạng thái.
- Node xử lý tài khoản, tủ, tra cứu thư viện, dịch, Studio và nhập truyện qua Unix socket riêng.
- React TSX dựng trang, thanh điều hướng, tài khoản và Studio. Tách form nhập thủ công khỏi form chuyển trang và tách thông báo gợi ý tiêu đề.
- Dọn bản thiết kế và giao diện thử nghiệm cũ. Chuyển dữ liệu phục vụ nâng cấp SQLite và demo vào backend/migrations. Báo lỗi khi tiêu đề chương đầu không có nội dung.

# 0.7.9 — Trình bày giới thiệu
- Changed — Bỏ link nguồn bên dưới Giới thiệu trên trang truyện.
- Added — Giới thiệu tiếng Việt biên tập riêng cho hai bản gốc Đấu La Đại Lục và Đấu Phá Thương Khung.

# 0.7.8 — Giới thiệu truyện và danh mục cũ
- Added — Trang công khai hiện giới thiệu ngắn kèm đường dẫn nguồn; phân biệt chưa kiểm tra, không có, và nguồn không còn mở.
- Added — Đồng bộ bổ sung metadata theo thể loại với tiến độ riêng. Không tải TXT.

# 0.7.7 — Thư viện công khai
- Added — Thư viện đọc danh mục EC2 theo trang, gộp với truyện đã có chương.
- Fixed — Đăng nhập thành công trở về trang chủ nếu không có điểm đến hợp lệ khác.

# 0.7.6 — Nút đăng nhập Google
- Changed — Dùng hộp chọn tài khoản tích hợp trên phiên bản Chrome hỗ trợ thay vì phụ thuộc vào popup. Không tự chọn tài khoản.

# 0.7.5 — Tài khoản Vercel
- Added — Bản Production nối đăng nhập, đăng ký và tủ truyện sang EC2; bản demo và Preview vẫn không nhận đăng nhập.

# 0.7.4 — Thư viện và giới thiệu truyện
- Changed — URL thư viện, xếp hạng và tìm kiếm bỏ đuôi .html; URL cũ tự chuyển hướng.
- Added — Thư viện localhost dùng chung một lưới cho truyện đã có chương và truyện chỉ có metadata từ EC2.
- Added — Studio hiển thị tổng dung lượng TXT ghi ở nguồn và tiến độ bổ sung giới thiệu. Tác vụ giới thiệu không lấy toàn văn.

# 0.7.3 — Nhập truyện 2
- Added — Bảng kiểu HiTrang cho kho metadata trên EC2, có tìm toàn kho, bộ lọc và 25/50/100 hàng.
- Added — Đồng bộ theo trang, chống trùng mã nguồn, tiếp tục từ mốc đã lưu. Chỉ lưu metadata và URL bìa, không tải TXT.

# 0.7.2 — Danh mục nguồn trong Studio
- Added — Xem bìa, tựa và tác giả VietPhrase, tình trạng theo nguồn; chọn truyện qua nhiều trang trước khi nhập.
- Changed — Studio mở ngay ở localhost, nhưng đăng nhập và lệnh nhập chạy trên EC2. Không mở SQLite cục bộ.

# 0.7.1 — P1-EC2-019
- Changed — EC2/MySQL là kho duy nhất. Localhost chỉ phục vụ giao diện, chuyển API sang EC2 và đưa quản trị đến Studio EC2.
- Fixed — Chặn ghi SQLite từ các lệnh nhập chương, dịch, audio và bản biên tập. Không ghi cục bộ nếu mất kết nối.
- Verified — 11 truyện đã chuyển. Khớp tệp TXT, bìa, mô tả và 3.027 chương qua MySQL chỉ đọc. Giữ bản dữ liệu cũ trên Mac để đối chiếu.

# 0.7.0 — P1-IMPORT-018
- Added — Studio nhập TXT80 theo danh mục hoặc liên kết, lưu mô tả, trạng thái lô và kết quả kiểm tra vào DB.
- Changed — Quản trị theo bố cục HiTrang, chỉnh mô tả và giữ luồng nhập TXT thủ công.
- Notes — Dừng sau mục hiện tại. Sau khi khởi động lại máy chủ, nhấn Tiếp tục để chạy tiếp.

# 0.6.0 — P1-DB-017
- Added — MySQL 8 riêng trên EC2, nhập truyện theo danh sách bảng, đối chiếu SHA-256, backup SQL nén.
- Changed — Docker dùng MySQL, local có dev:ec2 và SQLite ngoại tuyến.
- Fixed — Tách cổng Dataflare 3307 với HiTrang và giữ riêng tài khoản của EC2.
- Notes — Không đưa .env hoặc .env.dataflare vào Git.

# 0.5.0 — P1-ARCH-016
- Added — Kho file gốc, metadata, bản dịch có phiên bản, audio theo giọng, lịch sử đọc và đếm chương theo tài khoản.
- Changed — Tách src/components, src/lib, backend, public và tests. Dùng chung tuyến trang và API danh mục gọn. Tự chuyển SQLite lên v2 có backup.
- Fixed — Thống nhất mục lục Kiếm Lai và đánh dấu chương thiếu. Chặn nhập bản nguồn có nội dung thay thế đã biết.
- Notes — Backup thủ công đóng gói tệp. Khi di chuyển backup tự động cần mang theo backups/storage. Xem README.

# 0.4.0 — MVP-READ-004
FAST-NAV-015 — Cố định khoảng cách logo và menu, thu gọn vùng tài khoản theo phiên và tránh tràn thanh điều hướng.
ADMIN-TXT-014 — Nhận diện bảng mã TXT, xem đầu tệp và chọn lại bảng mã trước khi nhập.
HOME-DB-013 — Bảng Đỉnh Phong lấy truyện từ DB, mở mục lục và đọc theo từng truyện.
ADMIN-TXT-012 — Gộp tiêu đề chương lặp liên tiếp khi nhập TXT.
ADMIN-UI-011 — Cho phép lưu trực tiếp khi thêm truyện và báo trường còn thiếu.
ADMIN-UI-011 — Thư viện quản trị tìm theo tên và tác giả, gợi ý tên TXT bằng VietPhrase và viết hoa chữ đầu từng từ.
ADMIN-DB-010 — Studio nhập TXT tại /thanhtung, xác thực máy chủ, lưu chương và bìa vào SQLite.
READ-BOOK-009 — Bố cục bìa dọc, thông tin sách và lối tắt tới chương cuối. Mục 01 Kiếm Lai mở trang truyện với mục lục 1.222 chương nối vào bản đọc VietPhrase.
READ-VP-008 — Thống kê chữ Hán theo chương, ký tự và đoạn trên trang đọc.
READ-VP-007 — Viết hoa đầu câu và lời thoại, chuẩn hóa tiêu đề chương và bổ sung tên riêng Kiếm Lai.
Tài khoản email, xác thực Google có cấu hình, tủ và lịch sử, đọc chữ và nghe, danh mục Kiếm Lai.

# 0.3.0 — MVP-OPS-003
HTTPS trên EC2, trạng thái kết nối và thử lại.

# 0.2.0 — MVP-OPS-002
Vercel demo hoặc API_ORIGIN, hỗ trợ image truyen-audio-app:latest.

# 0.1.0 — MVP-AUDIO-001
Trang nghe hai chương, API Range, SQLite chứa WAV, backup 3 giờ và phục hồi, cấu hình Compose/Caddy và Vercel.

## HOME-VI-005 — Trang chủ tiếng Việt
Giữ tranh thuyền SVG tự vẽ. Tách module trang chủ, phân trang tuyển chọn, liên kết tác giả, thể loại và chương cuối từng truyện.
HOME-VI-006 — Chuyển vùng nội dung trang chủ sang bố cục clone với đề cử, tin chương, hàng tác giả và hai kệ đọc/nghe.
