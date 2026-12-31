import { useEffect, useState } from "react";
import {
  usePositions,
  useBooksByIds,
  savePosition,
  base,
  demo,
  useData,
  type Position,
  type Book,
  format,
  formatChLong,
} from "../../lib/api";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { BookCover } from "../BookCover/BookCover";
import { MobileShelf } from "./MobileShelf";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import { useI18n } from "../../lib/i18n";
import type { PageProps } from "../../App";
import "./shelf.css";
export function ShelfView({ active }: PageProps) {
  const isMobile = useIsMobileViewport(768);
  const { t } = useI18n();
  const { items, set, ready, error, signed } = usePositions();
  const { data: books = [], error: bookError } = useBooksByIds(
    items.map((x) => x.story),
  );
  const [selectedRecent, toggle] = useState<boolean | null>(() =>
    typeof window !== "undefined" && window.location.hash === "#da-doc"
      ? true
      : null,
  );
  const [message, report] = useState("");

  useEffect(() => {
    const syncHash = () => {
      if (window.location.hash === "#da-doc") toggle(true);
      else if (window.location.hash === "" || window.location.hash === "#danh-dau") toggle(false);
    };
    window.addEventListener("hashchange", syncHash);
    return () => window.removeEventListener("hashchange", syncHash);
  }, []);

  const saved = items.filter((x) => Boolean(Number(x.saved))),
    history = items.filter((x) => Boolean(Number(x.seq)));
  const recent = selectedRecent ?? (saved.length === 0 && history.length > 0);
  const list = recent ? history : saved;

  function selectTab(isRecent: boolean) {
    toggle(isRecent);
    history.length;
    const nextHash = isRecent ? "#da-doc" : "";
    if (window.location.hash !== nextHash) {
      window.history.replaceState(null, "", window.location.pathname + nextHash);
    }
  }

  if (isMobile) {
    return <MobileShelf />;
  }

  return (
    <>
      <Topbar page="shelf" active={active} />
        <main className="shelf-wrap">
          <header className="shelf-heading">
            <nav aria-label={t("nav.shelf")}>
              <a href="/">{t("nav.home")}</a>
              <span aria-hidden="true">/</span>
              <span aria-current="page">{t("nav.shelf")}</span>
            </nav>
            <h1>{t("shelf.title")}</h1>
            <p id="shelfHint">{t("auth.subtitle")}</p>
          </header>
          <div className="shelf-card">
            <nav className="shelf-tabs">
              <button
                id="savedTab"
                aria-pressed={!recent}
                onClick={() => selectTab(false)}
              >
                {t("shelf.bookmarksTab")} ({saved.length})
              </button>
              <button
                id="recentTab"
                aria-pressed={recent}
                onClick={() => selectTab(true)}
              >
                {t("shelf.historyTab")} ({history.length})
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
              {list.map((item) => (
                <ShelfRow key={item.story} item={item} recent={recent}
                  summary={books.find((book) => String(book.id) === String(item.story))}
                  onRemove={() => savePosition({ story: item.story, saved: false })
                    .then(set).catch(() => report("Không thể bỏ lưu."))}
                />
              ))}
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


function ShelfRow({ item, summary, recent, onRemove }: {
  item: Position;
  summary?: Book;
  recent: boolean;
  onRemove: () => void;
}) {
  const id = encodeURIComponent(item.story);
  const isNumericId = /^\d+$/.test(id);
  // Numeric IDs are already resolved in 1ms via batch useBooksByIds; only fetch legacy slug IDs individually
  const { data: detail } = useData<Book>(
    summary || demo || isNumericId ? "" : base + "/api/library/" + id,
  );
  const b = summary ?? detail;
  const title = b?.title || `Truyện #${item.story}`;
  const url = "/truyen/" + id;
  const pct =
    b?.total && b.total > 0 && item.seq
      ? Math.min(100, Math.round((item.seq / b.total) * 100))
      : 0;
  return (
    <article className="shelf-row">
      <a href={url} className="shelf-cover">
        <BookCover
          title={title}
          author={b?.author || ""}
          genre={b?.genre}
          coverUrl={b?.cover}
        />
      </a>
      <div className="shelf-item-text">
        <strong>
          <a href={url}>{title}</a>
        </strong>
        <small>
          {b && `${b.author} · ${formatChLong(b.total)}`}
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
          onClick={onRemove}
        >
          Bỏ lưu
        </button>
      )}
    </article>
  );
}
