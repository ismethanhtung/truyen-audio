import { useState } from "react";
import {
  usePositions,
  useBooks,
  savePosition,
  cover,
  format,
} from "../../lib/api";
import { Topbar } from "../Topbar/Topbar";
import type { PageProps } from "../../App";
export function ShelfView({ attributes, active }: PageProps) {
  const { items, set, ready, error, signed } = usePositions();
  const { data: books = [], error: bookError } = useBooks();
  const [recent, toggle] = useState(false),
    [message, report] = useState("");
  const saved = items.filter((x) => x.saved),
    history = items.filter((x) => x.seq);
  const list = recent ? history : saved;
  return (
    <html lang="vi" {...attributes}>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>Tủ truyện · Thong Thả</title>
        <link rel="stylesheet" href="/shared/topbar.css" />
        <link rel="stylesheet" href="/shelf/shelf.css" />

        <script type="module" src="/assets/site.js" />
      </head>
      <body>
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
                return (
                  <article className="shelf-row" key={item.story}>
                    <a href={url} className="shelf-cover">
                      <span>{b.title[0]}</span>
                      {cover(b) && <img src={cover(b)} alt="" />}
                    </a>
                    <div className="shelf-item-text">
                      <strong>{b.title}</strong>
                      <small>
                        {b.author} · {format(b.total || 0)} chương
                      </small>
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
                          ? "Đọc tiếp · Chương " + item.seq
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
        <footer className="shelf-footer">Thong Thả · Đọc và nghe truyện</footer>
      </body>
    </html>
  );
}
