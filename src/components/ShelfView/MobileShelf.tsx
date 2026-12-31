import { useEffect, useState } from "react";
import {
  type Book,
  type Position,
  base,
  demo,
  format,
  formatChLong,
  savePosition,
  useBooksByIds,
  useData,
  usePositions,
} from "../../lib/api";
import { BookCover } from "../BookCover/BookCover";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileFooter } from "../MobileShell/MobileFooter";
import "../MobileShell/mobileInner.css";

function MobileShelfRow({
  item,
  summary,
  recent,
  onRemove,
}: {
  item: Position;
  summary?: Book;
  recent: boolean;
  onRemove: () => void;
}) {
  const id = encodeURIComponent(item.story);
  const isNumericId = /^\d+$/.test(id);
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
  const readHref = item.seq
    ? url +
      "/chuong/" +
      item.seq +
      (item.paragraph ? "?p=" + item.paragraph : "")
    : url;

  return (
    <article className="qmi-shelf-row">
      <a href={url} className="qmi-shelf-cover">
        <BookCover
          title={title}
          author={b?.author || ""}
          genre={b?.genre}
          coverUrl={b?.cover}
        />
      </a>
      <div className="qmi-shelf-info">
        <a href={url} className="qmi-shelf-title">
          {title}
        </a>
        <p className="qmi-shelf-meta">
          {b
            ? `${b.author || "Đang cập nhật"} · ${formatChLong(b.total)}`
            : "Đang tải thông tin…"}
          {pct > 0 ? ` · ${pct}%` : ""}
        </p>
        {pct > 0 && (
          <div className="qmi-shelf-bar" aria-hidden="true">
            <span style={{ width: `${pct}%` }} />
          </div>
        )}
        <div className="qmi-shelf-actions">
          <a href={readHref} className="qmi-shelf-read">
            {item.seq ? `Đọc tiếp · Ch. ${format(item.seq)}` : "Xem truyện"}
          </a>
          {!recent && (
            <button
              type="button"
              className="qmi-shelf-remove"
              onClick={onRemove}
            >
              Bỏ lưu
            </button>
          )}
        </div>
      </div>
    </article>
  );
}

export function MobileShelf() {
  const { items, set, ready, error, signed } = usePositions();
  const { data: books = [], error: bookError } = useBooksByIds(
    items.map((x) => x.story),
  );
  const [selectedRecent, setSelectedRecent] = useState<boolean | null>(() =>
    typeof window !== "undefined" && window.location.hash === "#da-doc"
      ? true
      : null,
  );
  const [message, setMessage] = useState("");

  useEffect(() => {
    document.title = "Tủ truyện · Thong Thả";
    const syncHash = () => {
      if (window.location.hash === "#da-doc") setSelectedRecent(true);
      else if (window.location.hash === "" || window.location.hash === "#danh-dau")
        setSelectedRecent(false);
    };
    window.addEventListener("hashchange", syncHash);
    return () => window.removeEventListener("hashchange", syncHash);
  }, []);

  const saved = items.filter((x) => Boolean(Number(x.saved)));
  const history = items.filter((x) => Boolean(Number(x.seq)));
  const recent = selectedRecent ?? (saved.length === 0 && history.length > 0);
  const list = recent ? history : saved;

  function selectTab(isRecent: boolean) {
    setSelectedRecent(isRecent);
    const nextHash = isRecent ? "#da-doc" : "";
    if (window.location.hash !== nextHash) {
      window.history.replaceState(null, "", window.location.pathname + nextHash);
    }
  }

  return (
    <div className="qmi-page">
      <MobileSubHeader title="Tủ truyện" showSearch />

      {/* Sticky Tab Strip (Đã lưu / Đọc gần đây) */}
      <nav className="qmi-sticky-tabs" aria-label="Phân mục tủ truyện">
        <button
          type="button"
          className={"qmi-tab-pill" + (!recent ? " is-active" : "")}
          aria-pressed={!recent}
          onClick={() => selectTab(false)}
        >
          Đã lưu ({saved.length})
        </button>
        <button
          type="button"
          className={"qmi-tab-pill" + (recent ? " is-active" : "")}
          aria-pressed={recent}
          onClick={() => selectTab(true)}
        >
          Đọc gần đây ({history.length})
        </button>
      </nav>

      <main>
        {/* Subtle Sync Banner for Guests */}
        {ready && !signed && (
          <div className="qmi-shelf-banner">
            <span>Đang lưu trên trình duyệt này</span>
            <a href="/dang-nhap?next=%2Ftu-truyen" className="qmi-shelf-sync">
              Đăng nhập đồng bộ ›
            </a>
          </div>
        )}

        {(message || error || bookError) && (
          <div className="qmi-card qmi-card-pad" role="status">
            <p style={{ fontSize: 13, color: "var(--qmi-red)" }}>
              {message || error || bookError}
            </p>
          </div>
        )}

        <section className="qmi-card" aria-label="Danh sách tủ truyện">
          {!ready ? (
            <div className="qmi-book-list">
              {Array.from({ length: 4 }).map((_, i) => (
                <div key={i} className="qmi-sk-row" aria-hidden="true">
                  <div className="qmi-sk" style={{ width: 62, height: 83 }} />
                  <div
                    style={{ display: "grid", gap: 8, alignContent: "center" }}
                  >
                    <div
                      className="qmi-sk"
                      style={{ height: 15, width: "78%" }}
                    />
                    <div
                      className="qmi-sk"
                      style={{ height: 12, width: "58%" }}
                    />
                    <div
                      className="qmi-sk"
                      style={{ height: 24, width: "42%" }}
                    />
                  </div>
                </div>
              ))}
            </div>
          ) : list.length === 0 ? (
            <div className="qmi-shelf-empty">
              <div className="qmi-shelf-empty-ico" aria-hidden="true">
                <svg
                  viewBox="0 0 24 24"
                  width="28"
                  height="28"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.7"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                >
                  <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
                  <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z" />
                </svg>
              </div>
              <h2>
                {recent
                  ? "Chưa có lịch sử đọc gần đây"
                  : "Chưa có truyện đã lưu"}
              </h2>
              <p>
                {recent
                  ? "Mở đọc một chương bất kỳ, hệ thống sẽ tự ghi nhớ vị trí đọc cho bạn."
                  : "Nhấn Lưu truyện ở trang tác phẩm để theo dõi nhanh tại đây."}
              </p>
              <a href="/thu-vien" className="qmi-shelf-cta">
                Khám phá thư viện
              </a>
            </div>
          ) : (
            <div className="qmi-shelf-list">
              {list.map((item) => (
                <MobileShelfRow
                  key={item.story}
                  item={item}
                  recent={recent}
                  summary={books.find(
                    (book) => String(book.id) === String(item.story),
                  )}
                  onRemove={() =>
                    void savePosition({ story: item.story, saved: false })
                      .then(set)
                      .catch(() => setMessage("Không thể bỏ lưu truyện này."))
                  }
                />
              ))}
            </div>
          )}
        </section>
      </main>
      <MobileFooter signed={signed} />
    </div>
  );
}
