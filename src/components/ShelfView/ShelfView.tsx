import { useState } from "react";
import {
  usePositions,
  useBooks,
  savePosition,
  cover,
  format,
} from "../../lib/api";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import type { PageProps } from "../../App";
import "./shelf.css";
export function ShelfView({ active }: PageProps) {
  const { items, set, ready, error, signed } = usePositions();
  const { data: books = [], error: bookError } = useBooks();
  const [recent, toggle] = useState(false),
    [message, report] = useState("");
  const saved = items.filter((x) => x.saved),
    history = items.filter((x) => x.seq);
  const list = recent ? history : saved;
  return (
    <>
      <Topbar page="shelf" active={active} />
        <main className="shelf-wrap">
          <header className="shelf-heading">
            <nav aria-label="Đường dẫn">
              <a href="/">Trang chủ</a>
              <span aria-hidden="true">/</span>
              <span aria-current="page">Tủ truyện</span>
            </nav>
            <h1>Tủ truyện của bạn</h1>
            <p id="shelfHint">Truyện đã lưu và những chương bạn đang đọc dở.</p>
          </header>
          <div className="shelf-card">
            <nav className="shelf-tabs">
              <button
                id="savedTab"
                aria-pressed={!recent}
                onClick={() => toggle(false)}
              >
                Đã lưu ({saved.length})
              </button>
              <button
                id="recentTab"
                aria-pressed={recent}
                onClick={() => toggle(true)}
              >
                Đọc gần đây ({history.length})
              </button>
            </nav>
            <p id="shelfStatus" role="status">
              {message ||
                error ||
                bookError ||
                (!ready
                  ? "Đang tải…"
                  : signed
                    ? ""
                    : "Tủ truyện trên trình duyệt này")}
            </p>
            <div id="shelfRows" className="shelf-rows">
              {list.map((item) => {
                const b = books.find((b) => b.id === item.story);
                if (!b) return null;
                const url = "/truyen/" + b.id;
                const pct =
                  b.total > 0 && item.seq
                    ? Math.min(100, Math.round((item.seq / b.total) * 100))
                    : 0;
                return (
                  <article className="shelf-row" key={item.story}>
                    <a href={url} className="shelf-cover">
                      <span>{b.title[0]}</span>
                      {cover(b) && <img src={cover(b)} alt="" />}
                    </a>
                    <div className="shelf-item-text">
                      <strong>
                        <a href={url}>{b.title}</a>
                      </strong>
                      <small>
                        {b.author} · {format(b.total || 0)} chương
                        {pct > 0 ? ` · Đã đọc ${pct}%` : ""}
                      </small>
                      {pct > 0 && (
                        <div className="shelf-progress" aria-hidden="true">
                          <span style={{ width: pct + "%" }} />
                        </div>
                      )}
                      <a
                        href={
                          item.seq
                            ? url +
                              "/chuong/" +
                              item.seq +
                              (item.paragraph ? "?p=" + item.paragraph : "")
                            : url
                        }
                      >
                        {item.seq
                          ? "Đọc tiếp · Chương " + format(item.seq)
                          : "Xem truyện"}
                      </a>
                    </div>
                    {!recent && (
                      <button
                        onClick={() =>
                          savePosition({ story: item.story, saved: false })
                            .then(set)
                            .catch(() => report("Không thể bỏ lưu."))
                        }
                      >
                        Bỏ lưu
                      </button>
                    )}
                  </article>
                );
              })}
            </div>
            {ready && !list.length && (
              <section className="shelf-empty">
                <h2>
                  {recent
                    ? "Chưa có chương đọc gần đây"
                    : "Chưa có truyện đã lưu"}
                </h2>
                <a className="primary" href="/thu-vien">
                  Khám phá thư viện
                </a>
              </section>
            )}
          </div>
        </main>
        <Footer />
    </>
  );
}
