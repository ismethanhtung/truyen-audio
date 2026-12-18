# Bến Kể

Chạy từ gốc Truyen-audio với Node 24.12+ bằng `npm start`, mở http://127.0.0.1:3080. Không có thư viện cần cài. Chạy `npm test` với DB tạm.

Trang tĩnh public/index.html hiển thị truyện đầu tiên. Node phục vụ GET /api/health, /api/stories và /api/audio/:id (WAV, hỗ trợ một byte range). DB data/library.sqlite chứa stories và chapters, bao gồm audio. Hai WAV trong seed chỉ dùng lần đầu, giọng Linh macOS, chưa nối VieNeu. API công khai chỉ đọc.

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
