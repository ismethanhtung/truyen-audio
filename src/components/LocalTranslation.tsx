import { InfoNav } from "./InfoNav";
import { useEffect } from "react";
import { Topbar } from "./Topbar/Topbar";
import { Footer } from "./Footer/Footer";
import { MobileSubHeader } from "./MobileShell/MobileSubHeader";
import { MobileInfoTabs } from "./MobileShell/MobileInfoTabs";
import { MobileFooter } from "./MobileShell/MobileFooter";
import { useIsMobileViewport } from "../lib/useIsMobile";
import "./MobileShell/mobileInner.css";
import "./CopyrightView/copyright.css";

export default function LocalTranslation() {
  const isMobile = useIsMobileViewport(768);

  useEffect(() => {
    document.title = "Hướng dẫn dịch · Thong Thả";
  }, []);

  if (isMobile) {
    return (
      <div className="qmi-page">
        <MobileSubHeader title="Hướng dẫn dịch" showSearch />
        <MobileInfoTabs currentPath="/dich-cuc-bo" />
        <main id="main">
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <span className="qmi-cr-kicker">THONG THẢ · 02</span>
            <h2>Hướng dẫn dịch</h2>
            <p>
              Trình duyệt tự động tra bộ từ điển cục bộ ngay trên thiết bị của
              bạn và hiển thị bản dịch trong khung đọc, luôn cho phép chuyển về
              nguyên văn gốc bất cứ lúc nào.
            </p>
            <a href="/thu-vien" className="qmi-btn-primary qmi-cr-cta">
              Chọn truyện trong thư viện →
            </a>
          </section>
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>Dịch chương đang đọc</h3>
            </div>
            <ol className="qmi-cr-steps">
              <li>Mở trang truyện và chọn chương bạn muốn đọc.</li>
              <li>
                Trình duyệt tự động dịch văn án và nội dung chương trên thiết bị
                của bạn.
              </li>
              <li>
                Để đối chiếu một câu hoặc tên riêng, bấm{" "}
                <strong>Xem nguyên văn gốc</strong>.
              </li>
            </ol>
          </section>
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>Dùng tệp của bạn</h3>
            </div>
            <p>
              Trong trang truyện, chọn <strong>Mở tệp .TXT trên máy</strong>.
              Chọn tệp <code>.txt</code> hoặc dán văn bản tiếng Trung vào ô
              nhập. Trình duyệt sẽ nạp và dịch trực tiếp ngay trên máy bạn mà
              không gửi tệp lên máy chủ.
            </p>
            <p>
              <strong>Lưu ý lần mở đầu tiên:</strong> trình duyệt có thể mất
              thêm 1–2 giây để nạp bộ từ điển vào bộ nhớ đệm cục bộ.
            </p>
          </section>
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>Trước khi dịch hoặc chia sẻ</h3>
            </div>
            <p>
              Bạn chịu trách nhiệm về văn bản mình chọn dịch và cách sử dụng kết
              quả. Hãy kiểm tra phạm vi quyền của bạn trước khi dịch hoặc đăng
              lại tác phẩm.
            </p>
            <a href="/ban-quyen" className="qmi-cr-link">
              Xem chính sách bản quyền →
            </a>
          </section>
        </main>
        <MobileFooter />
      </div>
    );
  }

  return (
    <div className="cr-page">
      <Topbar page="translation" />
      <div className="cr-layout">
        <InfoNav />
        <main className="cr-main" id="main">
          <header className="cr-hero">
            <span className="cr-kicker">THONG THẢ / 02</span>
            <h1>Hướng dẫn dịch</h1>
            <p className="cr-lead">
              Bạn chọn văn bản và bật dịch. Trình duyệt tra từ điển trên thiết
              bị của bạn và hiển thị kết quả ngay trong khung đọc.
            </p>
            <a href="/thu-vien">Chọn truyện trong thư viện →</a>
          </header>
          <section className="cr-card">
            <h2>Dịch chương đang đọc</h2>
            <ol>
              <li>Mở trang truyện và chọn chương bạn muốn đọc.</li>
              <li>
                Chờ nguyên văn hiện ra, rồi bấm{" "}
                <strong>Dịch trên thiết bị</strong>.
              </li>
              <li>
                Để đối chiếu một câu hoặc tên riêng, bấm{" "}
                <strong>Xem nguyên văn gốc</strong>.
              </li>
            </ol>
          </section>
          <section className="cr-card">
            <h2>Dùng tệp của bạn</h2>
            <p>
              Trong trang truyện, chọn <strong>Mở tệp .TXT trên máy</strong>.
              Chọn tệp <code>.txt</code>
              hoặc dán văn bản tiếng Trung vào ô nhập. Khi văn bản hiện trong
              khung đọc, bấm <strong>Dịch trên thiết bị</strong>.
            </p>
            <h3>Nếu nút dịch bị mờ</h3>
            <p>
              Kiểm tra xem chương đã có chữ chưa. Nếu trang đang hiện “Đang dịch
              trên máy bạn…”, hãy đợi thao tác hoàn tất. Lần đầu mở, trình duyệt
              có thể mất thêm thời gian tải từ điển.
            </p>
          </section>
          <section className="cr-card">
            <h2>Trước khi dịch hoặc chia sẻ</h2>
            <p>
              Bạn chịu trách nhiệm về văn bản mình chọn dịch và cách sử dụng kết
              quả. Hãy kiểm tra phạm vi quyền của bạn trước khi dịch hoặc đăng
              lại tác phẩm. Chẳng hạn, nếu tác giả chỉ cho phép dịch để đọc
              riêng, hãy xin phép thêm trước khi đăng công khai.
            </p>
            <a href="/ban-quyen">Xem chính sách bản quyền →</a>
          </section>
        </main>
      </div>
      <Footer />
    </div>
  );
}
