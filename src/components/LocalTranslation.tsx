import { InfoNav } from "./InfoNav";
import { useEffect } from "react";
import { Topbar } from "./Topbar/Topbar";
import { Footer } from "./Footer/Footer";
import "./CopyrightView/copyright.css";

export default function LocalTranslation() {
  useEffect(() => {
    document.title = "Hướng dẫn dịch · Thong Thả";
  }, []);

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
