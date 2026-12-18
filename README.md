# Bến Kể

Chạy từ gốc Truyen-audio với Node 24.12+ bằng `npm ci && npm start`, mở http://127.0.0.1:3080. Chạy `npm test` với DB tạm.

Trang chủ có tìm kiếm, đọc chữ, tủ truyện và trình phát nền. Node phục vụ GET /api/health, /api/stories và /api/audio/:id (WAV, hỗ trợ một byte range). DB data/library.sqlite chứa stories và chapters, bao gồm audio. Hai WAV trong seed chỉ dùng lần đầu, giọng Linh macOS, chưa nối VieNeu. Bản công khai chỉ đọc. Vercel khóa biểu mẫu đăng nhập khi build, Docker mặc định ACCOUNTS_ENABLED=false. Tủ khách và chương gần nhất lưu trong localStorage trên thiết bị, xóa dữ liệu trình duyệt sẽ mất. Chưa thu phí VIP.

## Tài khoản local

Chạy `PORT=3081 npm start` và mở http://localhost:3081. Dùng email thử, mật khẩu 10–128 ký tự. Chưa có xác minh email hoặc quên mật khẩu. Phiên có hạn 7 ngày, trình duyệt giữ token trong sessionStorage của tab. DB và backup chứa dữ liệu riêng tư, giữ ngoài Git. Chỉ dùng trên máy tin cậy.

Google Identity Services dùng OAuth Web Client ID. Thêm http://localhost và http://localhost:3081 vào Authorized JavaScript origins, chạy `GOOGLE_CLIENT_ID=YOUR_ID.apps.googleusercontent.com PORT=3081 npm start`. Không dùng Client Secret. Backend kiểm tra chữ ký, issuer, audience, email_verified, thời hạn và định danh sub. Hai phương thức cùng email không tự động ghép.

## Nguồn chữ

`node scripts/zongheng.mjs` tải mục lục https://book.zongheng.com/showchapter/672340.html và ghi seed/kiem.json. Khởi động lại để thêm mục mới, giữ nguyên nội dung hiện có. Các liên kết tới Zongheng có thể cần đăng nhập hoặc bị giới hạn theo khu vực. Trang mở đầu chứa tóm tắt do Bến Kể viết, không phải toàn văn bản dịch.

Với văn bản bạn được phép dùng, chạy từ gốc repo trên máy chứa DB, ví dụ `node scripts/import-text.mjs z36898237 vi ./chuong-1.txt`. Thay vi bằng zh cho nguyên bản hoặc thay đường dẫn bằng URL HTTPS trực tiếp text/plain. Script sao lưu trước khi thay tóm tắt và từ chối ghi đè toàn văn. Không commit văn bản riêng hay file DB. Chỉ chạy trên đúng DB đích, không tự đồng bộ giữa Mac và EC2.

## EC2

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
- Để trống API_ORIGIN để nghe demo tĩnh, không truy vấn EC2.
- Để dùng DB thật, đặt biến môi trường Production API_ORIGIN bằng URL HTTPS của EC2 (ví dụ https://api.example.com, không kèm /api), sau đó redeploy Vercel. FE gọi trực tiếp API và phát WAV từ EC2. Kiểm tra /api/stories trên tên miền API và tua audio sau deploy.

## Sao lưu và phục hồi

Khi app chạy, kiểm tra mỗi phút, tạo bản đầu ngay và sao lưu mỗi 3 giờ, giữ 16 bản auto trong backups. Bản manual và trước deploy cần tự dọn. Mỗi bản chứa cả WAV nên cần theo dõi dung lượng. Sao lưu đồng bộ có thể làm gián đoạn phát khi DB lớn. Chỉ dùng cho MVP một máy. Bản trên cùng ổ sẽ mất nếu mất ổ.

Tạo bản trên Mac bằng `npm run backup`. Để tải một bản mới từ EC2 về Mac, thay SSH alias và đường dẫn cho đúng.

```sh
ssh truyen 'cd ~/Truyen-audio && docker compose exec -T app node db.mjs backup --stdout' > library.part && mv library.part library-$(date +%s).sqlite
```

Máy mới chỉ cần code và bản sao tin cậy đặt tại backups/restore.sqlite. Chạy lệnh deploy hoặc npm start khi chưa có data/library.sqlite. App kiểm tra tính toàn vẹn trước khi cài. Sau đó chuyển restore.sqlite ra ngoài để tránh dùng lại bản cũ.

Trên máy đã có DB, đặt bản cần phục hồi tại backups/restore.sqlite rồi chạy khi app dừng. Hệ thống lưu thêm một bản trước khi thay DB.

```sh
docker compose stop app && docker compose run --rm --no-deps app node db.mjs restore && docker compose up -d --wait
```

Local dừng server rồi chạy `npm run restore -- backups/restore.sqlite && npm start`. Nếu DB hiện tại hỏng, bước sao lưu sẽ chặn ghi đè. Dừng app và chuyển nguyên thư mục data sang nơi khác để giữ bằng chứng rồi làm theo quy trình máy mới.
