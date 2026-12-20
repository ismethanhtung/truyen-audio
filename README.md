# Thong Thả

## Nhập TXT80 · v0.7.0

Vào `/thanhtung` trên máy chủ, đăng nhập bằng ADMIN_PASSWORD. Chọn **Nhập truyện** → **Duyệt danh mục** để xem bìa, tên VietPhrase và tình trạng theo nguồn. Tick các truyện cần nhập, hoặc dán liên kết ở tab **Nhập liên kết**, xác nhận quyền sử dụng rồi nhấn **Nhập**. Studio không tải toàn văn khi chỉ duyệt danh mục. Chạy tuần tự, mỗi yêu cầu cách nhau tối thiểu 1,4 giây. Đóng trình duyệt vẫn tiếp tục tải.

- **Dừng** chờ xong mục đang chạy. **Tiếp tục** đọc tiếp lô mới nhất, kể cả sau khi app khởi động lại. Bắt đầu lô mới sẽ thay lô đang xem. **Thử lại** tạo lô từ tối đa 200 lỗi của lô hiện tại. Xem nhật ký theo bộ lọc, tối đa 100 dòng mới nhất. Dùng một app xử lý hàng đợi cho mỗi DB.
- Backend tạo bảng khi gọi API nhập lần đầu. `import_runs` lưu cấu hình, số liệu và tiến độ. `import_items` giữ từng kết quả. `txt80_sources` lưu mã, URL, ngày, mô tả gốc và kích thước. Mã đã lưu được bỏ qua trước khi tải. Với mã mới, backend so sánh SHA-256 của TXT và cặp tên/tác giả trước khi thêm. Mô tả VietPhrase trong `book_metadata.description` có thể sửa ở **Thư viện**.
- Truyện đã nhập có thể xuất hiện ngay trong thư viện, kể cả khi cần kiểm tra. Xem ghi chú về số chương, tệp và bìa. Kiểm tra tự động không xác nhận đủ toàn bộ nguyên tác.
- Tổng dung lượng bao gồm TXT, nội dung, hình và các bản sao MySQL. Hàng đợi tạm dừng nếu trống dưới 3 GiB cộng dự phòng 32 lần dung lượng TXT đã nhập trên MySQL. Đây là ước lượng khi lưu backup trên cùng máy. Theo dõi ổ đĩa và tốc độ tăng bản sao trước khi mở rộng quy mô.

## Nhập truyện 2 · kho danh mục trên EC2

Mở [Nhập truyện 2](http://localhost:3090/thanhtung?tab=catalog2) trong Studio. Tab đọc MySQL EC2 qua đường hầm 3307 đã dùng cho Dataflare; Studio kiểm tra phiên EC2 trước khi đọc. Tìm trên toàn bộ kho đã lưu bằng tiếng Việt, chữ Hán hoặc mã TXT. Có lọc thể loại, tình trạng và xem 25/50/100 hàng.

- Bảng `studio_source_catalog` chỉ giữ metadata công khai và URL bìa. Không nhúng tệp ảnh, không tải TXT, không tạo truyện công khai. Nhãn trọn bộ đến từ nguồn.
- `studio_source_sync` lưu trang kế tiếp. Tác vụ xử lý nối tiếp, chống trùng theo mã nguồn và lưu từng trang trong một giao dịch; dừng nếu nguồn từ chối hoặc giới hạn.
- Khi ảnh Docker đã có script: trên EC2, chạy `docker compose run --rm --no-deps app node scripts/catalog-sync.mjs --sample` để đọc 50 trang liên tiếp, hoặc `--all` để tiếp tục đến trang cuối. Không cần khởi động lại dịch vụ web. Số mục nguồn có thể thay đổi trong quá trình duyệt.

## MySQL trên EC2

Ứng dụng Docker chạy với DB_DRIVER=mysql. Container app kết nối db:3306 qua mạng Compose. Dữ liệu nằm ở volume mysql_data của dự án truyen-audio. SQL khai báo trong backend/mysql.sql, kết nối ở backend/mysql.mjs. Server chỉ chuyển tiếp MySQL tới 127.0.0.1:3307. Cổng 3306 trên host thuộc HiTrang. Cổng web trên máy chủ hiện tại là 1455 theo compose.override.yaml.

### Dataflare trên máy Mac

Mở một terminal và giữ lệnh SSH chạy. Thay đường dẫn khóa và địa chỉ EC2 bằng thông tin của máy triển khai.

```sh
ssh -i /path/to/key.pem -o ExitOnForwardFailure=yes -o ServerAliveInterval=45 -N -L 127.0.0.1:3307:127.0.0.1:3307 ec2-user@EC2_HOST
```

Chọn MySQL, host 127.0.0.1, port 3307, database thongtha, user thongtha_dataflare. Dùng DB_PASSWORD trong .env.dataflare. Tắt SSH tích hợp nếu đã mở tunnel. File này chỉ lưu trên máy vận hành, không commit. Chạy `node --env-file=.env.dataflare scripts/check-mysql.mjs` để xác minh. Tài khoản này có quyền đọc và ghi trên database thật. Không dùng nó chạy thử nghiệm ghi.

`npm run dev` (hoặc `npm run dev:ec2`) chạy giao diện trên Mac, chuyển API sang EC2 qua HTTPS và không mở SQLite. Mở http://localhost:3090/thanhtung để xem giao diện Studio mới mà không cần deploy. Dùng mật khẩu Studio EC2; đăng nhập, tiến độ và việc nhập đều do EC2 xử lý. Danh mục trên localhost đối chiếu sách đã có theo cặp tên gốc/tác giả; nhập vẫn kiểm tra trùng trên máy chủ. Khi mất kết nối EC2, API báo lỗi thay vì ghi vào máy. Khóa công khai của MySQL lưu tại data/mysql-server-public.pem được lấy qua SSH từ /var/lib/mysql/public_key.pem của container db. Khi tạo lại volume, lấy lại khóa từ đúng máy chủ.

### Backup và triển khai

- Trên EC2 dùng `docker compose run --rm --no-deps backup manual`. Service backup chạy mysqldump mỗi 3 giờ, giữ 16 bản auto trong backups/mysql. Ảnh, nguồn và audio trên MySQL nằm trong assets.packed và có trong bản dump. Không đưa .env, bản dump hay tài khoản vào Git.
- Phục hồi thử vào database trống riêng, kiểm tra trước khi chuyển ứng dụng. Không chạy dump trực tiếp vào DB đang phục vụ. Không chạy docker compose down -v.
- `npm run deploy` dành cho máy đã nạp MySQL, yêu cầu MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD và ADMIN_PASSWORD trong .env. Tài khoản web bật theo ACCOUNTS_ENABLED. Riêng tài khoản Dataflare do quản trị DB cấp.
- Khi tạo server mới, khởi tạo .env, chạy `docker compose up -d --wait db` rồi build ảnh app. Nạp bản MySQL backup hoặc chuyển một lần từ SQLite bằng lệnh dưới đây. Thư mục data trên EC2 phải có file library.sqlite của **EC2** và catalog.sqlite xuất từ máy nguồn qua `node scripts/export-library.mjs data/catalog.sqlite`. Chỉ chuyển file catalog.sqlite từ Mac. Script từ chối ghi đè MySQL có truyện hoặc người dùng. Kiểm tra số lượng và mã nội dung trước khi chuyển lưu lượng.

```sh
docker compose build app
docker compose run --rm --no-deps -v "$PWD/data:/input:ro" app node scripts/migrate-mysql.mjs /input/catalog.sqlite /input/library.sqlite
docker compose up -d --wait
```

## Chạy cục bộ

Chạy từ thư mục gốc bằng Node 24.12+. Dùng `npm ci`, `npm run dev` rồi mở http://localhost:3090. `npm start` mặc định dùng cổng 3080. `npm run build` xuất trang tĩnh tại dist/. Không sửa file trong dist/.

## Tìm mã nguồn theo màn hình

Ứng dụng nhiều trang dùng HTML, CSS, ES modules và Node.js. Cách chia src/components, src/lib, src/constants và backend theo HiTrang. [src/App.mjs](src/App.mjs) ánh xạ URL sang file nguồn cho cả Node và bản build. Mỗi thư mục giao diện chứa HTML, CSS và JS liên quan.

| Màn hình | URL | Mã giao diện |
|---|---|---|
| Trang chủ | / | [LandingPage](src/components/LandingPage/) |
| Đăng nhập, đăng ký, tài khoản | /dang-nhap, /dang-ky, /tai-khoan | [Auth](src/components/Auth/) |
| Tủ truyện | /tu-truyen | [ShelfView](src/components/ShelfView/) |
| Thư viện | /thu-vien | [LibraryView](src/components/LibraryView/) |
| Xếp hạng | /bang-xep-hang | [LeaderboardView](src/components/LeaderboardView/) |
| Tìm kiếm | /tim-kiem | [SearchView](src/components/SearchView/) |
| Chi tiết và mục lục | /truyen/:id | [BookView](src/components/BookView/) |
| Trình đọc | /truyen/:id/chuong/:seq | [ReaderView](src/components/ReaderView/) |
| Thanh điều hướng | Dùng chung | [Topbar](src/components/Topbar/) |
| Quản trị | /thanhtung | [AdminPanel](src/components/AdminPanel/) qua backend/admin.mjs |

- [src/lib](src/lib/) chứa API, phiên, danh mục và giải mã TXT. [src/constants](src/constants/) chứa dữ liệu trình bày trang chủ. src/legacy giữ trang cũ và mã tương thích. public/ dành cho tài nguyên tĩnh.
- [backend/main.mjs](backend/main.mjs) khởi động HTTP qua server.mjs. views.mjs xử lý trang, template.mjs ghép topbar. auth.mjs, shelf.mjs, books.mjs, audio.mjs và admin.mjs xử lý từng nghiệp vụ.
- [backend/db.mjs](backend/db.mjs) quản lý SQLite và backup. models.mjs chứa khởi tạo và truy vấn, migration.mjs chuyển đổi v1 → v2. storage.mjs quản lý tệp. editions.mjs và vietphrase.mjs xử lý các phiên bản nội dung.
- [tests](tests/) chứa kiểm thử Node và Chromium. Chạy `npm test` với DB tạm. Khi có Playwright và server đang chạy, dùng `node tests/navigation.cjs` và `node tests/topbar.cjs`. Có thể đặt TEST_ORIGIN và CHROMIUM_PATH.

## Dữ liệu SQLite v2 trên Mac

Khi mở DB v1 hiện có, server tạo backup thủ công trước khi chạy migration trong transaction. Giữ nguyên stories, users, sessions, shelf, chapters và ID cũ. Mỗi cặp story và seq chỉ có một mục công khai. seq là vị trí mục lục, source_number ghi số nhận diện ở tiêu đề gốc.

- API danh sách /api/books chỉ trả thông tin tóm tắt. /api/books/:id trả mục lục, /api/books/:id/:seq trả chương. /api/stories và /api/pages/:id phục vụ tương thích.
- Truyện 2 dùng seed/kiem-lai khi tạo DB hoặc nâng cấp. Sau đó website đọc từ SQLite. Các mã z cũ có published=0 để giữ nguồn và liên kết lịch sử. Bản demo tĩnh dùng bản sao trong dist. Bản ghi quality=placeholder giữ nguyên văn bản để đối chiếu và hiện cảnh báo ở trang đọc.
- book_metadata lưu thông tin bổ sung. imports giữ tên, bảng mã và mã tệp. TXT nhập mới và ảnh bìa lưu theo SHA-256 trong data/storage. Văn bản dán được giữ dạng UTF-8. Không thể dựng lại tệp gốc của lần nhập cũ chỉ từ nội dung đã tách. Không xóa data/storage hay đưa lên Git.
- translations lưu riêng theo chương, mã nội dung, engine và phiên bản. Bản biên tập ưu tiên trên AI và VietPhrase. VietPhrase tính khi đọc lần đầu và dùng lại theo mã từ điển và mã bộ chuyển đổi. Chưa có dịch vụ AI/TTS tự sinh. chapter_audio lưu các giọng, active_audio chọn bản phát gần nhất. Hai WAV mẫu vẫn có BLOB cũ để tương thích.
- shelf giữ vị trí gần nhất và cờ đã lưu. reading_history giữ tiến độ từng chương theo tài khoản. book_stats.reads đếm mỗi cặp tài khoản và chương một lần khi đồng bộ thành công. Tủ khách ở localStorage. Không tính khách vào bảng lượt đọc.
- data/cn/fanqie.sqlite là kho nghiên cứu cũ. Nếu cần nâng cấp một bản SQLite v1 đã lưu, đặt `LEGACY_CHAPTER_DIR` trỏ vào thư mục chương trong kho lưu trữ. App EC2 và bản dựng frontend không cần thư mục đó.

### Công cụ chạy từ thư mục gốc

Thay ID, thứ tự chương và đường dẫn bằng dữ liệu thực tế. Hai lệnh edition nhận tệp đã chuẩn bị sẵn. JSON bản dịch có title và body. Dùng edited hoặc ai để phân loại bản dịch.

```sh
node scripts/export-source.mjs 8 ./ban-goc.txt
node --env-file=.env.dataflare scripts/translate.mjs 6 1 20
node --env-file=.env.dataflare scripts/edition.mjs translation 6 2 edited ./ban-dich.json
node --env-file=.env.dataflare scripts/edition.mjs audio 6 2 giong-01 ./chuong-2.mp3
```

Lệnh xuất không ghi đè tệp đích. Lệnh translate chạy riêng, có thể chạy lại. Lệnh translate và edition cần kết nối MySQL; nên tạo backup MySQL trước khi chỉnh dữ liệu hàng loạt.

## Tài khoản local

Chạy `PORT=3081 npm start` và mở http://localhost:3081. Dùng email thử, mật khẩu 10–128 ký tự. Chưa có xác minh email hoặc quên mật khẩu. Phiên có hạn 7 ngày, trình duyệt giữ token trong sessionStorage của tab. DB và backup chứa dữ liệu riêng tư, giữ ngoài Git. Chỉ dùng trên máy tin cậy.

Google Identity Services dùng OAuth Web Client ID. Thêm http://localhost và http://localhost:3081 vào Authorized JavaScript origins, chạy `GOOGLE_CLIENT_ID=YOUR_ID.apps.googleusercontent.com PORT=3081 npm start`. Không dùng Client Secret. Backend kiểm tra chữ ký, issuer, audience, email_verified, thời hạn và định danh sub. Hai phương thức cùng email không tự động ghép.

## Nguồn chữ

`node scripts/zongheng.mjs` tải mục lục https://book.zongheng.com/showchapter/672340.html và ghi seed/kiem.json. Mục lục này chỉ dùng khi khởi tạo kho nguồn cũ. Chạy import-text bên dưới chỉ sửa bản lưu trữ z, không thay đổi bản k công khai. Các liên kết tới Zongheng có thể cần đăng nhập hoặc bị giới hạn theo khu vực. Trang mở đầu chứa tóm tắt do Bến Kể viết, không phải toàn văn bản dịch.

Với văn bản bạn được phép dùng, chạy từ gốc repo trên máy chứa DB, ví dụ `node --env-file=.env.dataflare scripts/import-text.mjs z36898237 vi ./chuong-1.txt` khi đã mở đường hầm. Thay vi bằng zh cho nguyên bản hoặc thay đường dẫn bằng URL HTTPS trực tiếp text/plain. Script chỉ ghi vào MySQL và từ chối ghi đè toàn văn. Không commit văn bản riêng hay file DB. Chỉ chạy trên đúng DB đích, không tự đồng bộ giữa Mac và EC2.

## Cấu hình mạng EC2

Trên máy có Docker và Compose v2 hỗ trợ --wait, lần đầu chạy

```sh
git clone https://github.com/ismethanhtung/truyen-audio.git
cd truyen-audio
```

Cấu hình HTTPS bên dưới trước khi chạy lần đầu. Để cập nhật từ thư mục truyen-audio dùng

```sh
git pull --ff-only
docker build -t truyen-audio-app:latest .
docker compose up -d --wait
```

Hoặc sau git pull dùng lệnh sau để có thêm bản sao trước deploy.

```sh
bash scripts/deploy.sh
```

Lệnh sao lưu DB có sẵn, build và đợi app khỏe. Mặc định chỉ nghe 127.0.0.1:3080 trên máy chủ. Để bật HTTPS, trỏ DNS về máy, dành cổng 80 và 443 cho Caddy và tạo .env trước khi chạy lệnh trên.

```ini
COMPOSE_PROFILES=https
DOMAIN=api.example.com
```

Thay domain bằng tên thật. Nếu dùng chung máy với hitrang đang chiếm 443, bỏ profile https và cấu hình proxy hiện có đến app thay vì chạy thêm Caddy. Nếu Caddy của hitrang chạy trong container, localhost trong đó không trỏ tới host. Có thể nối container Caddy đó vào mạng truyen-audio_default và proxy tới alias riêng truyen-audio-app, cần khai báo mạng trong Compose của Caddy để bền qua recreate. Không dùng tên app chung hai stack. Không công khai cổng DB. Kiểm tra bằng `docker compose ps` và mở /api/health trên tên miền.

## Vercel tùy chọn

EC2 đã phục vụ cả trang web. Nếu muốn tách FE, import repo từ gốc vào Vercel, chọn Other, giữ lệnh build mặc định của repo và output dist.
- Mặc định bản dựng dùng API EC2. Chỉ đặt `API_ORIGIN=demo` khi muốn bản demo tĩnh với hai audio mẫu; không đóng gói kho truyện.
- Để dùng DB thật, đặt biến môi trường Production API_ORIGIN bằng URL HTTPS của EC2 (ví dụ https://api.example.com, không kèm /api), sau đó redeploy Vercel. FE gọi trực tiếp API và phát WAV từ EC2. Kiểm tra /api/stories trên tên miền API và tua audio sau deploy.

## Sao lưu và phục hồi SQLite ngoại tuyến

Khi app chạy, kiểm tra mỗi phút, tạo bản đầu ngay và sao lưu mỗi 3 giờ, giữ 16 bản auto trong backups. Bản manual và trước deploy cần tự dọn. Bản manual v2 đóng gói các tệp vào SQLite để mang sang máy khác. Bản auto v2 dùng chung thư mục backups/storage, cần giữ thư mục đó bên cạnh file SQLite khi phục hồi. Xoay vòng file SQLite không tự xóa kho tệp dùng chung. Không dùng bản auto riêng lẻ để chuyển máy. Sao lưu đồng bộ có thể làm gián đoạn phát khi DB lớn. Chỉ dùng cho MVP một máy. Bản trên cùng ổ sẽ mất nếu mất ổ.

Tạo bản trên Mac bằng `npm run backup`. Để tải một bản mới từ EC2 về Mac, thay SSH alias và đường dẫn cho đúng.

```sh
ssh truyen 'cd ~/Truyen-audio && docker compose exec -T app node backend/db.mjs backup --stdout' > library.part && mv library.part library-$(date +%s).sqlite
```

Máy mới chỉ cần code và bản sao tin cậy đặt tại backups/restore.sqlite. Chạy lệnh deploy hoặc npm start khi chưa có data/library.sqlite. App kiểm tra tính toàn vẹn trước khi cài. Sau đó chuyển restore.sqlite ra ngoài để tránh dùng lại bản cũ.

Trên máy đã có DB, đặt bản cần phục hồi tại backups/restore.sqlite rồi chạy khi app dừng. Hệ thống lưu thêm một bản trước khi thay DB.

```sh
docker compose stop app && docker compose run --rm --no-deps app node backend/db.mjs restore && docker compose up -d --wait
```

Local dừng server rồi chạy `npm run restore -- backups/restore.sqlite && npm start`. Nếu DB hiện tại hỏng, bước sao lưu sẽ chặn ghi đè. Dừng app và chuyển nguyên thư mục data sang nơi khác để giữ bằng chứng rồi làm theo quy trình máy mới.

### Tài khoản trên Vercel

Bản Production nối sáu tuyến tài khoản cùng tên miền qua EC2; trên EC2 cần bật `ACCOUNTS_ENABLED=true`. Với Google, đặt `GOOGLE_CLIENT_ID` trên EC2 và thêm origin HTTPS của Vercel trong Google Auth Platform. Bản demo và Vercel Preview vẫn ẩn đăng nhập.
