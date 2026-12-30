import { useEffect, useState } from "react";
import {
  type Book,
  format,
  formatCh,
  genre,
  useBooks,
} from "../../lib/api";
import { BookCover } from "../BookCover/BookCover";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileFooter } from "../MobileShell/MobileFooter";
import "../MobileShell/mobileInner.css";

type BoardId = "pick" | "reads" | "chapters" | "sources";

const BOARD_TABS: { id: BoardId; label: string; title: string; tone: string }[] = [
  { id: "pick", label: "Tổng hợp", title: "Bảng Tổng Hợp", tone: "" },
  { id: "reads", label: "Lượt đọc", title: "Bảng Lượt Đọc", tone: "" },
  { id: "chapters", label: "Nhiều chương", title: "Bảng Nhiều Chương", tone: "is-rose" },
  { id: "sources", label: "Đa nguồn", title: "Bảng Đa Nguồn", tone: "is-sky" },
];

function shortGenre(b: Book) {
  return genre(b).split(",")[0].trim() || "Khác";
}

function RankBookRow({
  book,
  rank,
  metric,
}: {
  book: Book;
  rank: number;
  metric: string;
}) {
  return (
    <a href={"/truyen/" + book.id} className="qmi-rank-row">
      <span className="qmi-rank-cover">
        <BookCover
          title={book.title}
          author={book.author}
          genre={book.genre}
          coverUrl={book.cover}
        />
      </span>
      <span
        className={
          "qmi-rank-num" + (rank <= 3 ? ` is-top-${rank}` : "")
        }
      >
        {rank}
      </span>
      <div className="qmi-rank-meta">
        <span className="qmi-rank-title">{book.title}</span>
        <span className="qmi-rank-sub">
          {book.author || "Đang cập nhật"} · {shortGenre(book)} ·{" "}
          {formatCh(book.total)} ch.
        </span>
        <div className="qmi-rank-metric">
          <span className="qmi-rank-badge">{metric}</span>
          <span>{book.status || "Đang ra"}</span>
        </div>
      </div>
    </a>
  );
}

export function MobileLeaderboard() {
  const { data = [], error } = useBooks();
  const [board, setBoard] = useState<BoardId>(() => {
    if (typeof window === "undefined") return "pick";
    const b = new URLSearchParams(window.location.search).get("board");
    return b === "reads" || b === "chapters" || b === "sources" ? b : "pick";
  });
  const [filter, setFilter] = useState(() => {
    if (typeof window === "undefined") return "all";
    return new URLSearchParams(window.location.search).get("genre") || "all";
  });

  useEffect(() => {
    document.title = "Bảng xếp hạng · Thong Thả";
  }, []);

  const choices = [
    "all",
    ...new Set(
      data
        .map(genre)
        .filter((g) => !/quân sự|đam mỹ|quan trường/i.test(g)),
    ),
  ];

  const filtered = data.filter(
    (b) => filter === "all" || filter === genre(b),
  );

  const sortFor = (bKey: BoardId) => {
    const arr = [...filtered];
    if (bKey === "chapters") {
      arr.sort((a, b) => (b.total || 0) - (a.total || 0));
    } else if (bKey === "sources") {
      arr.sort(
        (a, b) =>
          (b.sourceCount || 0) - (a.sourceCount || 0) ||
          (b.total || 0) - (a.total || 0),
      );
    } else {
      arr.sort((a, b) => (b.reads || 0) - (a.reads || 0));
    }
    return arr;
  };

  function select(id: BoardId, g: string) {
    setBoard(id);
    setFilter(g);
    const qs = new URLSearchParams();
    if (id !== "pick") qs.set("board", id);
    if (g !== "all") qs.set("genre", g);
    history.replaceState(
      null,
      "",
      window.location.pathname + (qs.size ? "?" + qs : ""),
    );
    window.dispatchEvent(new Event("thongtha-url-change"));
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  const overviewBoards: {
    id: BoardId;
    title: string;
    tone: string;
    items: Book[];
    metric: (b: Book) => string;
  }[] = [
    {
      id: "reads",
      title: "Bảng Lượt Đọc",
      tone: "",
      items: sortFor("reads").slice(0, 5),
      metric: (b) => `${format(b.reads || 0)} lượt đọc`,
    },
    {
      id: "chapters",
      title: "Bảng Nhiều Chương",
      tone: "is-rose",
      items: sortFor("chapters").slice(0, 5),
      metric: (b) => `${formatCh(b.total)} chương`,
    },
    {
      id: "sources",
      title: "Bảng Đa Nguồn",
      tone: "is-sky",
      items: sortFor("sources").slice(0, 5),
      metric: (b) => `${b.sourceCount || 1} nguồn mở`,
    },
  ];

  const activeBoardMeta =
    BOARD_TABS.find((t) => t.id === board) || BOARD_TABS[0];
  const fullList = sortFor(board);

  return (
    <div className="qmi-page">
      <MobileSubHeader title="Bảng xếp hạng" showSearch />

      {/* Sticky Board Pill Strip (Ảnh 1 style) */}
      <nav className="qmi-sticky-tabs" aria-label="Chọn bảng xếp hạng">
        {BOARD_TABS.map((tab) => (
          <button
            key={tab.id}
            type="button"
            className={"qmi-tab-pill" + (board === tab.id ? " is-active" : "")}
            onClick={() => select(tab.id, filter)}
          >
            {tab.label}
          </button>
        ))}
      </nav>

      {/* Genre Chips */}
      {choices.length > 1 && (
        <div className="qmi-chip-strip" role="group" aria-label="Lọc thể loại">
          {choices.map((g) => (
            <button
              key={g}
              type="button"
              className={"qmi-chip" + (g === filter ? " is-active" : "")}
              onClick={() => select(board, g)}
            >
              {g === "all" ? "Tất cả thể loại" : g}
            </button>
          ))}
        </div>
      )}

      <main>
        {error ? (
          <div className="qmi-card qmi-empty">{error}</div>
        ) : data.length === 0 ? (
          <div className="qmi-card qmi-card-pad">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="qmi-sk-row" aria-hidden="true">
                <div className="qmi-sk" style={{ width: 50, height: 67 }} />
                <div style={{ display: "grid", gap: 8, alignContent: "center" }}>
                  <div className="qmi-sk" style={{ height: 14, width: "78%" }} />
                  <div className="qmi-sk" style={{ height: 11, width: "56%" }} />
                </div>
              </div>
            ))}
          </div>
        ) : board === "pick" ? (
          overviewBoards.map((ob) => (
            <section
              key={ob.id}
              className="qmi-card"
              aria-label={ob.title}
            >
              <div className={`qmi-rank-banner ${ob.tone}`}>
                <span className="qmi-laurel" aria-hidden="true">
                  ✦
                </span>
                <span>{ob.title}</span>
                <span className="qmi-laurel" aria-hidden="true">
                  ✦
                </span>
              </div>
              <div className="qmi-rank-list">
                {ob.items.map((b, idx) => (
                  <RankBookRow
                    key={b.id}
                    book={b}
                    rank={idx + 1}
                    metric={ob.metric(b)}
                  />
                ))}
              </div>
              <div className="qmi-card-more-wrap">
                <button
                  type="button"
                  className="qmi-card-more"
                  onClick={() => select(ob.id, filter)}
                >
                  <span>Xem thêm</span>
                  <span aria-hidden="true">›</span>
                </button>
              </div>
            </section>
          ))
        ) : fullList.length === 0 ? (
          <div className="qmi-card qmi-empty">
            Chưa có truyện nào trong bảng xếp hạng này.
          </div>
        ) : (
          <section className="qmi-card" aria-label={activeBoardMeta.title}>
            <div className={`qmi-rank-banner ${activeBoardMeta.tone}`}>
              <span className="qmi-laurel" aria-hidden="true">
                ✦
              </span>
              <span>{activeBoardMeta.title}</span>
              <span className="qmi-laurel" aria-hidden="true">
                ✦
              </span>
            </div>
            <div className="qmi-rank-list">
              {fullList.map((b, idx) => (
                <RankBookRow
                  key={b.id}
                  book={b}
                  rank={idx + 1}
                  metric={
                    board === "chapters"
                      ? `${formatCh(b.total)} chương`
                      : board === "sources"
                        ? `${b.sourceCount || 1} nguồn mở`
                        : `${format(b.reads || 0)} lượt đọc`
                  }
                />
              ))}
            </div>
          </section>
        )}
      </main>
      <MobileFooter />
    </div>
  );
}
