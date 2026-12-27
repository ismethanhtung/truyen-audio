# Truyện Audio · Thong Thả

Máy chủ Go phục vụ API, Studio, giao diện đã dựng sẵn và audio từ MySQL 8. Giao diện React TypeScript có thể phát hành riêng trên Vercel. Node.js chỉ dùng khi phát triển, build và kiểm thử giao diện.

## Chạy cục bộ

Cần Go 1.24 trở lên và Node.js từ 24.12.

```sh
npm ci
npm run dev
```

Mở http://127.0.0.1:3090. Chế độ này chuyển tiếp API và thao tác Studio đến máy chủ thật. Các thay đổi sau đăng nhập có hiệu lực trên dữ liệu thật. Dùng MySQL riêng khi kiểm thử thao tác ghi.

Để chạy độc lập, tạo database MySQL 8 với charset utf8mb4 và collation utf8mb4_0900_as_cs. Nạp `internal/httpapi/schema.sql` cho database mới hoặc khôi phục bản sao lưu. Đặt các biến môi trường trong shell chạy máy chủ.

| Biến                               | Ý nghĩa                                                       |
| ---------------------------------- | ------------------------------------------------------------- |
| DB_DRIVER                          | Đặt thành mysql khi chạy độc lập                              |
| DB_HOST, DB_PORT                   | Địa chỉ MySQL, mặc định cổng 3306                             |
| DB_NAME, DB_USER, DB_PASSWORD      | Database và tài khoản ứng dụng                                |
| DB_SERVER_PUBLIC_KEY               | Đường dẫn PEM tùy chọn khi kết nối qua đường hầm              |
| ADMIN_PASSWORD                     | Mật khẩu Studio tại /thanhtung                                |
| ACCOUNTS_ENABLED, GOOGLE_CLIENT_ID | Đặt true để bật tài khoản, thêm client ID để đăng nhập Google |
| HOST, PORT                         | Mặc định 127.0.0.1 và 3080                                    |

```sh
npm run build:server
./.generated/api
```

Giữ thư mục `dict` và `.generated` bên cạnh thư mục làm việc của tiến trình. Lệnh `./.generated/api -health` kiểm tra HTTP và MySQL. Nếu bỏ DB_DRIVER, chương trình chạy chế độ chuyển tiếp trên loopback.

## Bố cục

- `cmd/api` đọc cấu hình, mở kết nối, khởi chạy HTTP hoặc tác vụ nền.
- `internal/httpapi` chứa handler, truy vấn MySQL, nhập bản thảo, chuyển ngữ, đồng bộ danh mục và kiểm thử Go.
- `src/components` tổ chức giao diện theo chức năng. `src/lib` dùng chung kiểu dữ liệu, phiên đăng nhập và vị trí đọc.
- `scripts/build.tsx` dựng trang từ React và đóng gói tài nguyên. `npm run build` tạo `dist` cho Vercel, mặc định trỏ tới https://truyen-api.thanhtung.xyz. Đổi API_ORIGIN và các rewrite trong vercel.json cùng lúc khi chuyển tên miền.
- `public` chứa tài nguyên tĩnh. `public-demo` chỉ được sao chép khi chạy `API_ORIGIN=demo npm run build`.

## Kiểm thử

```sh
npx playwright install chromium
npm run check
```

Lệnh trên kiểm tra TypeScript, Go, go vet, các tuyến HTTP, giao diện đăng nhập và Studio, bản build công khai và phiên bản changelog.

Kiểm thử tích hợp ghi dữ liệu mẫu vào MySQL cục bộ tại 127.0.0.1 cổng 33321. Dùng database và user riêng cùng tên tt_test với mật khẩu thử nghiệm local-fixture-only, chỉ cấp quyền trong database này. Nạp schema trước khi chạy.

```sh
TT_TEST_MYSQL=1 go test -race -count=1 ./...
```

Để chạy bộ trình duyệt tích hợp, khởi động binary với các thông số MySQL trên, PORT=31989, ADMIN_PASSWORD=fixture-only và ACCOUNTS_ENABLED=true. Dùng database thử mới với truyện đầu tiên do test Go tạo.

```sh
export TEST_ORIGIN=http://127.0.0.1:31989
TEST_QUERY=Đêm node tests/navigation.ts
node tests/topbar.ts
node tests/standalone.ts
```

## Vận hành

Dockerfile tách hai bước biên dịch khỏi image chạy ứng dụng. Image cuối gồm binary Go, chứng chỉ CA, từ điển và tài nguyên giao diện, chạy với UID 1000. Trên máy hạn chế RAM, build image ở máy khác cùng kiến trúc hoặc dùng buildx rồi chuyển image sang máy chủ.

Compose đọc MYSQL_PASSWORD, MYSQL_ROOT_PASSWORD và ADMIN_PASSWORD từ .env. Giữ các giá trị này ngoài Git. Với MySQL đã có dữ liệu, chạy `bash scripts/deploy.sh` trên máy đủ tài nguyên. Script sao lưu trước khi thay app và gắn lại image trước nếu kiểm tra sức khỏe thất bại. Khi quay lại bản Node cũ, khôi phục cả compose.yaml với healthcheck tương ứng.

```sh
docker compose exec -T backup /bin/bash /backup.sh manual
docker compose exec -T app /app/api -health
docker compose -f compose.yaml -f compose.sync.yaml up -d --no-deps sync
```

Tác vụ backfill chạy đồng bộ danh mục cũ và mô tả trong cùng tiến trình. Có thể chạy riêng với -sync legacy hoặc -sync synopsis. Dùng -sync catalog cho danh mục chính. Các tiến trình dùng khóa MySQL và lưu tiến độ. Kiểm tra trạng thái các bảng studio_source_sync, studio_legacy_catalog_sync và studio_synopsis_sync trước khi tiếp tục.

Dịch vụ backup giữ 16 bản tự động, mỗi bản cách nhau 3 giờ. Kiểm tra file bằng `gzip -t` rồi phục hồi vào database trống để đối chiếu trước khi chuyển ứng dụng. Các lệnh SQLite và script bảo trì Node của bản cũ đã ngừng sử dụng.

Dịch vụ sync dùng cùng image với app, chỉ nhận biến kết nối MySQL, không mở cổng HTTP. Trên máy có compose.override.yaml, thêm `-f compose.override.yaml` trước `-f compose.sync.yaml`. Sau khi triển khai, chạy `node tests/production.ts` để kiểm tra bằng Chromium ở chế độ khách.

ssh bằng: ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -i "/Users/thanhtung/Downloads/key-pair/tung-ec2.pem" -L 127.0.0.1:3307:127.0.0.1:3307 ec2-user@52.77.72.207
