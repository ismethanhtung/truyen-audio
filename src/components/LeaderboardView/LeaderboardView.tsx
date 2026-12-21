import { Rankings } from "../LibraryView/Catalog";
import { Topbar } from "../Topbar/Topbar";
import type { PageProps } from "../../App";
export function LeaderboardView({ attributes, active }: PageProps) {
  return (
    <html lang="vi" {...attributes}>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>Bảng xếp hạng · Thong Thả</title>
        <meta
          name="description"
          content="Bảng xếp hạng truyện Thong Thả theo đề cử, số chương và bản audio."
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
        <link rel="stylesheet" href="/fanqie/rank.css" />
        <link rel="stylesheet" href="/shared/topbar.css" />

        <script type="module" src="/assets/site.js" />
      </head>
      <body className="lib-page rank-page">
        <Topbar page="rank" active={active} />

        <Rankings />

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

        <div className="float-wrapper lib-float" id="floatBar">
          <a href="/">
            <div className="float-wrapper-item">
              <i className="muyeicon muyeicon-tomato float-wrapper-item-icon" />
              <div>Thong Thả</div>
            </div>
          </a>
          <a href="/#help">
            <div className="float-wrapper-item">
              <i className="muyeicon muyeicon-question-circle float-wrapper-item-icon" />
              <div>Trợ giúp</div>
            </div>
          </a>
          <a href="/#writer">
            <div className="float-wrapper-item">
              <i className="muyeicon muyeicon-helper float-wrapper-item-icon" />
              <div>Tác giả</div>
            </div>
          </a>
        </div>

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
          <a href="/bang-xep-hang" className="is-active" aria-current="page">
            <span>Xếp hạng</span>
          </a>
          <a href="/#writer">
            <span>Tác giả</span>
          </a>
        </nav>
      </body>
    </html>
  );
}
