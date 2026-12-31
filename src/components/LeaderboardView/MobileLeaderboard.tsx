import { useEffect, useMemo, useState } from "react";
import {
  type Book,
  base,
  demo,
  formatCh,
  genre,
  useData,
  useHomeShelves,
} from "../../lib/api";
import { BookCover } from "../BookCover/BookCover";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileFooter } from "../MobileShell/MobileFooter";
import "../MobileShell/mobileInner.css";

type BoardId = "pick" | "featured" | "trending" | "new" | "classic" | "chapters";

const BOARD_TABS: { id: BoardId; label: string; title: string; tone: string; sort: string }[] = [
  { id: "pick", label: "Tổng hợp", title: "Bảng Tổng Hợp", tone: "", sort: "pick" },
  { id: "featured", label: "Đề cử", title: "Bảng Đề Cử Chọn Lọc", tone: "", sort: "pick" },
  { id: "trending", label: "Thịnh hành", title: "Bảng Đang Thịnh Hành", tone: "is-rose", sort: "trending" },
  { id: "new", label: "Tân thư", title: "Bảng Tân Thư Nổi Bật", tone: "is-sky", sort: "new" },
  { id: "classic", label: "Kinh điển", title: "Bảng Kinh Điển Full", tone: "", sort: "classic" },
  { id: "chapters", label: "Trường thiên", title: "Bảng Trường Thiên", tone: "is-rose", sort: "chapters" },
];

const RANK_GENRES = [
  "all",
  "Huyền huyễn",
  "Võ hiệp, tiên hiệp",
  "Đô thị",
  "Khoa học viễn tưởng",
  "Võng du",
  "Ngôn tình",
  "Đồng nhân",
];

function normalizeBoardParam(raw: string | null): BoardId {
  if (raw === "reads" || raw === "trending") return "trending";
  if (raw === "sources" || raw === "classic") return "classic";
  if (raw === "new") return "new";
  if (raw === "chapters") return "chapters";
  if (raw === "featured") return "featured";
  return "pick";
}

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
  const { data: home, error: homeErr } = useHomeShelves();
  const [board, setBoard] = useState<BoardId>(() => {
    if (typeof window === "undefined") return "pick";
    return normalizeBoardParam(new URLSearchParams(window.location.search).get("board"));
  });
  const [filter, setFilter] = useState(() => {
    if (typeof window === "undefined") return "all";
    return new URLSearchParams(window.location.search).get("genre") || "all";
  });

  useEffect(() => {
    document.title = "Bảng xếp hạng · Thong Thả";
  }, []);

  const activeBoardMeta =
    BOARD_TABS.find((t) => t.id === board) || BOARD_TABS[0];

  const boardQuery = useMemo(() => {
    if (demo) return "";
    if (board === "pick" && filter === "all" && home) return "";
    const qs = new URLSearchParams();
    qs.set("sort", activeBoardMeta.sort);
    qs.set("limit", "36");
    if (filter !== "all") qs.set("genre", filter);
    return base + "/api/library?" + qs.toString();
  }, [board, filter, home, activeBoardMeta.sort]);

  const { data: libRes, error: libErr } = useData<{ items: Book[] }>(boardQuery);
  const error = libErr || homeErr;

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

  const filterGenre = (arr: Book[] = []) =>
    filter === "all" ? arr : arr.filter((b) => genre(b) === filter);

  const genrePool = filter !== "all" ? (home?.byGenre?.[filter] ?? libRes?.items ?? []) : [];

  const overviewBoards: {
    id: BoardId;
    title: string;
    tone: string;
    items: Book[];
    metric: (b: Book) => string;
  }[] = [
    {
      id: "featured",
      title: "Bảng Đề Cử Chọn Lọc",
      tone: "",
      items: (filter === "all" ? home?.featured : genrePool)?.slice(0, 5) ?? [],
      metric: (b) => `${b.sourceCount || 1} nguồn mở`,
    },
    {
      id: "trending",
      title: "Bảng Đang Thịnh Hành",
      tone: "is-rose",
      items: (filter === "all" ? home?.trending : filterGenre(home?.trending).length >= 3 ? filterGenre(home?.trending) : genrePool)?.slice(0, 5) ?? [],
      metric: (b) => `${formatCh(b.total)} chương`,
    },
    {
      id: "new",
      title: "Bảng Tân Thư Nổi Bật",
      tone: "is-sky",
      items: (filter === "all" ? home?.newHot : filterGenre(home?.newHot).length >= 3 ? filterGenre(home?.newHot) : genrePool)?.slice(0, 5) ?? [],
      metric: (b) => `${formatCh(b.total)} chương`,
    },
    {
      id: "classic",
      title: "Bảng Kinh Điển Full",
      tone: "",
      items: (filter === "all" ? home?.classic : genrePool.filter((b) => b.status === "Hoàn thành"))?.slice(0, 5) ?? [],
      metric: (b) => `${formatCh(b.total)} chương`,
    },
  ];

  const fullList: Book[] = useMemo(() => {
    if (libRes?.items) return libRes.items;
    if (!home) return [];
    if (board === "trending") return filterGenre(home.trending);
    if (board === "new") return filterGenre(home.newHot);
    if (board === "classic") return filterGenre(home.classic);
    if (board === "chapters") return filterGenre(home.byChapters);
    return filterGenre(home.featured);
  }, [libRes, home, board, filter]);

  const loading = !home && !libRes;

  return (
    <div className="qmi-page">
      <MobileSubHeader title="Bảng xếp hạng" showSearch />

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

      <div className="qmi-chip-strip" role="group" aria-label="Lọc thể loại">
        {RANK_GENRES.map((g) => (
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

      <main>
        {error && loading ? (
          <div className="qmi-card qmi-empty">{error}</div>
        ) : loading ? (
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
          overviewBoards
            .filter((ob) => ob.items.length > 0)
            .map((ob) => (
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
                    board === "featured"
                      ? `${b.sourceCount || 1} nguồn mở`
                      : `${formatCh(b.total)} chương`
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
