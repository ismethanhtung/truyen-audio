export function Footer() {
  return (
    <footer className="zone-footer lib-footer">
      <div className="zone-footer-ctn">
        <div className="zone-footer-ctn-left">
          <div className="zone-footer-ctn-left-left">
            <div className="zone-footer-logo">
              <img src="/fanqie/assets/img/logo-footer.png" alt="Thong Thả" />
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
            <img src="/fanqie/assets/img/qr-2.jpg" alt="Mã QR kênh chính thức" />
            <div className="zone-footer-ctn-right-tiktok-desc">
              Quét mã QR để theo dõi kênh chính thức
            </div>
          </div>
        </div>
      </div>
    </footer>
  );
}
