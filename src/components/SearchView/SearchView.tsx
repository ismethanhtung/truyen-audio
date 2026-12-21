import { Catalog } from "../LibraryView/Catalog";
import { Topbar } from "../Topbar/Topbar";
import type { PageProps } from "../../App";
export function SearchView({ attributes, active }: PageProps) {
  return (
    <html lang="vi" {...attributes}>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>Tìm kiếm truyện · Thong Thả</title>
        <meta
          name="description"
          content="Tìm truyện theo tên hoặc tác giả trên Thong Thả, có gợi ý và lịch sử tìm gần đây."
        />
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link
          rel="preconnect"
          href="https://fonts.gstatic.com"
          crossOrigin="anonymous"
        />
        <link
          rel="stylesheet"
          href="https://fonts.googleapis.com/css2?family=Be+Vietnam+Pro:wght@400;500;600;700&amp;display=swap"
        />
        <link rel="stylesheet" href="/fanqie/styles.css" />
        <link rel="stylesheet" href="/fanqie/library.css" />
        <link rel="stylesheet" href="/fanqie/search.css" />
        <link rel="stylesheet" href="/shared/topbar.css" />

        <script type="module" src="/assets/site.js" />
      </head>
      <body className="lib-page search-page">
        <Topbar page="search" active={active} />

        <Catalog search />

        <footer className="zone-footer lib-footer">
          <div className="zone-footer-ctn">
            <div className="zone-footer-ctn-left">
              <div className="zone-footer-ctn-left-left">
                <div className="zone-footer-logo">
                  <img
                    src="/fanqie/assets/img/logo-footer.png"
                    alt="Thong Thả"
                  />
                </div>
                <a href="/#terms">Điều khoản sử dụng</a>
                <a href="/#privacy">Chính sách bảo mật</a>
                <p>© 2026 Thong Thả</p>
              </div>
              <div className="zone-footer-ctn-left-right">
                <a href="/thu-vien">Thư viện truyện</a>
                <a href="/tu-truyen">Tủ truyện của tôi</a>
                <a href="/bang-xep-hang">Bảng xếp hạng</a>
                <div className="zone-footer-ctn-left-licence">
                  <a href="/#writer">Khu vực tác giả</a>
                  <a href="/#copyright">Chuyển thể bản quyền</a>
                  <a href="/#help">Trung tâm trợ giúp</a>
                </div>
                <div className="zone-footer-ctn-left-right-msg">
                  <p>Liên hệ góp ý &amp; bản quyền qua trang chủ Thong Thả</p>
                </div>
              </div>
            </div>
            <div className="zone-footer-ctn-right">
              <div className="zone-footer-ctn-right-wechat">
                <img src="/fanqie/assets/img/qr-1.jpg" alt="Mã QR cộng đồng" />
                <div className="zone-footer-ctn-right-wechat-desc">
                  Quét mã QR để theo dõi cộng đồng
                </div>
              </div>
              <div className="zone-footer-ctn-right-tiktok">
                <img
                  src="/fanqie/assets/img/qr-2.jpg"
                  alt="Mã QR kênh chính thức"
                />
                <div className="zone-footer-ctn-right-tiktok-desc">
                  Quét mã QR để theo dõi kênh chính thức
                </div>
              </div>
            </div>
          </div>
        </footer>

        <nav className="lib-tabbar" aria-label="Điều hướng di động">
          <a href="/">
            <span>Trang chủ</span>
          </a>
          <a href="/thu-vien">
            <span>Thư viện</span>
          </a>
          <a href="/tu-truyen">
            <span>Tủ truyện</span>
          </a>
          <a href="/bang-xep-hang">
            <span>Xếp hạng</span>
          </a>
          <a href="/tim-kiem" className="is-active" aria-current="page">
            <span>Tìm kiếm</span>
          </a>
        </nav>
      </body>
    </html>
  );
}
