export function Footer() {
  return (
    <footer className="zone-footer lib-footer">
      <div className="zone-footer-ctn">
        <div className="zone-footer-ctn-left">
          <div className="zone-footer-ctn-left-left">
            <div className="zone-footer-logo">
              <img src="/fanqie/assets/img/logo-footer.png" alt="Thong Thả" />
            </div>
            <a href="/thu-vien">Kho truyện 85k+</a>
            <a href="/thu-vien?format=audio">Truyện Audio</a>
            <p>© 2026 Thong Thả · Đọc và nghe truyện</p>
          </div>
          <div className="zone-footer-ctn-left-right">
            <a href="/thu-vien">Thư viện truyện</a>
            <a href="/tu-truyen">Tủ truyện của tôi</a>
            <a href="/bang-xep-hang">Bảng xếp hạng</a>
            <div className="zone-footer-ctn-left-licence">
              <a href="/tim-kiem">Tìm kiếm nâng cao</a>
              <a href="/tai-khoan">Tài khoản</a>
              <a href="/thanhtung">Quản trị</a>
            </div>
            <div className="zone-footer-ctn-left-right-msg">
              <p>
                Thong Thả — Nền tảng đọc truyện chữ &amp; nghe truyện audio mượt
                mà trên mọi thiết bị.
              </p>
            </div>
          </div>
        </div>
        <div className="zone-footer-ctn-right">
          <div className="zone-footer-ctn-right-wechat">
            <img src="/fanqie/assets/img/qr-1.jpg" alt="Mã QR cộng đồng" />
            <div className="zone-footer-ctn-right-wechat-desc">
              Cộng đồng bạn đọc
            </div>
          </div>
          <div className="zone-footer-ctn-right-tiktok">
            <img src="/fanqie/assets/img/qr-2.jpg" alt="Mã QR kênh chính thức" />
            <div className="zone-footer-ctn-right-tiktok-desc">
              Kênh Thong Thả
            </div>
          </div>
        </div>
      </div>
    </footer>
  );
}
