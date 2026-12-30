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

export default function About() {
  const isMobile = useIsMobileViewport(768);

  useEffect(() => {
    document.title = "Về Thong Thả · Thong Thả";
  }, []);

  if (isMobile) {
    return (
      <div className="qmi-page">
        <MobileSubHeader title="Về Thong Thả" showSearch />
        <MobileInfoTabs currentPath="/ve-thong-tha" />
        <main id="main">
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <span className="qmi-cr-kicker">THONG THẢ · 01</span>
            <h2>Về Thong Thả</h2>
            <p>
              Thong Thả là thư viện truyện chữ dành cho người đọc tiếng Việt.
              Chúng tôi mong nơi đây là một góc đọc yên tĩnh, nơi bạn tìm được
              câu chuyện mình yêu thích và biết đến người đã viết nên câu chuyện
              ấy.
            </p>
            <a href="/thu-vien" className="qmi-btn-primary qmi-cr-cta">
              Khám phá thư viện →
            </a>
          </section>
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>Trân trọng người viết</h3>
            </div>
            <p>
              Một chương truyện có thể chỉ mất vài phút để đọc. Với người viết,
              đó có thể là nhiều đêm tìm cho nhân vật một câu nói thật vừa ý.
              Chúng tôi trân trọng công sức ấy và tôn trọng quyền của tác giả
              cũng như các đơn vị được phép phát hành tác phẩm.
            </p>
            <p>
              Nếu yêu thích một cuốn truyện, bạn có thể ủng hộ tác giả bằng cách
              tìm đọc ấn bản chính thức. Khi nhận được phản ánh về bản quyền,
              chúng tôi sẽ kiểm tra và gỡ bỏ nội dung vi phạm.
            </p>
            <a href="/ban-quyen" className="qmi-cr-link">
              Xem chính sách bản quyền →
            </a>
          </section>
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>Những gì chúng tôi từ chối đưa lên kệ</h3>
            </div>
            <p>
              Thong Thả kiên quyết loại bỏ tác phẩm có nội dung xuyên tạc chủ
              quyền lãnh thổ Việt Nam, kể cả khi chi tiết đó chỉ xuất hiện trong
              một chương. Chúng tôi cũng lọc và loại bỏ truyện 18+, nội dung
              khiêu dâm và các tác phẩm xâm phạm quyền tác giả.
            </p>
          </section>
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>Khi bạn thấy điều chúng tôi bỏ sót</h3>
            </div>
            <p>
              Đôi khi chỉ một dòng trong hàng nghìn chương cũng cần được xem
              xét. Bạn hãy gửi cho chúng tôi đường dẫn truyện, số chương và vài
              lời mô tả để chúng tôi tìm đúng đoạn và xử lý.
            </p>
            <a href="/lien-he" className="qmi-cr-link">
              Liên hệ và báo cáo vi phạm →
            </a>
          </section>
        </main>
        <MobileFooter />
      </div>
    );
  }

  return (
    <div className="cr-page">
      <Topbar page="about" />
      <div className="cr-layout">
        <InfoNav />
        <main className="cr-main" id="main">
          <header className="cr-hero">
            <span className="cr-kicker">THONG THẢ / 01</span>
            <h1>Về Thong Thả</h1>
            <p className="cr-lead">
              Thong Thả là thư viện truyện chữ dành cho người đọc tiếng Việt.
              Chúng tôi mong nơi đây là một góc đọc yên tĩnh, nơi bạn tìm được
              câu chuyện mình yêu thích và biết đến người đã viết nên câu chuyện ấy.
            </p>
            <a href="/thu-vien">Khám phá thư viện →</a>
          </header>
          <section className="cr-card">
            <h2>Trân trọng người viết</h2>
            <p>
              Một chương truyện có thể chỉ mất vài phút để đọc. Với người viết,
              đó có thể là nhiều đêm tìm cho nhân vật một câu nói thật vừa ý.
              Chúng tôi trân trọng công sức ấy và tôn trọng quyền của tác giả
              cũng như các đơn vị được phép phát hành tác phẩm.
            </p>
            <p>
              Nếu yêu thích một cuốn truyện, bạn có thể ủng hộ tác giả bằng cách
              tìm đọc ấn bản chính thức. Khi nhận được phản ánh về bản quyền,
              chúng tôi sẽ kiểm tra và gỡ bỏ nội dung vi phạm.
            </p>
            <a href="/ban-quyen">Xem chính sách bản quyền →</a>
          </section>
          <section className="cr-card">
            <h2>Những gì chúng tôi từ chối đưa lên kệ</h2>
            <p>
              Thong Thả kiên quyết loại bỏ tác phẩm có nội dung xuyên tạc
              chủ quyền lãnh thổ Việt Nam, kể cả khi chi tiết đó chỉ xuất hiện
              trong một chương. Chúng tôi cũng lọc và loại bỏ truyện 18+,
              nội dung khiêu dâm và các tác phẩm xâm phạm quyền tác giả.
            </p>
          </section>
          <section className="cr-card">
            <h2>Khi bạn thấy điều chúng tôi bỏ sót</h2>
            <p>
              Đôi khi chỉ một dòng trong hàng nghìn chương cũng cần được xem xét.
              Bạn hãy gửi cho chúng tôi đường dẫn truyện, số chương và vài lời
              mô tả để chúng tôi tìm đúng đoạn và xử lý.
            </p>
            <a href="/lien-he">Liên hệ và báo cáo vi phạm →</a>
          </section>
        </main>
      </div>
      <Footer />
    </div>
  );
}
