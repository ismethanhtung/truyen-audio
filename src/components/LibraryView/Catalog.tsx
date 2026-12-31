import { useState, useEffect, useMemo, useRef } from "react";
import { BookCover } from "../BookCover/BookCover";
import { useI18n } from "../../lib/i18n";
import {
  type Book,
  base,
  demo,
  embedNovelUrl,
  format,
  formatCh,
  formatChLong,
  genre,
  local,
  looksLikeNovelUrl,
  norm,
  useBooks,
  useData,
  useHomeShelves,
} from "../../lib/api";

type Result = {
  page: number;
  pages: number;
  genres: string[];
  total: number;
  items: Book[];
};
type Kind = "lib" | "search" | "rank";

function CoverImg({ book: b, className }: { book: Book; className: string }) {
  return (
    <span className={className}>
      <BookCover
        title={b.title}
        author={b.author}
        genre={b.genre}
        coverUrl={b.cover}
      />
    </span>
  );
}

function Card({
  book: b,
  index,
  kind: k,
}: {
  book: Book;
  index: number;
  kind: Kind;
}) {
  if (k === "search") {
    const primaryGenre = genre(b).split(",")[0].trim() || "Khác";
    return (
      <article className="stv-card">
        <a href={"/truyen/" + b.id} className="stv-card-cover-wrap">
          <CoverImg book={b} className="stv-card-cover" />
          <div className="stv-card-stats" aria-hidden="true">
            <span className="stv-stat-pill">
              {format(b.reads || 0)}
              <svg
                viewBox="0 0 24 24"
                width="13"
                height="13"
                fill="none"
                stroke="currentColor"
                strokeWidth="2.1"
                strokeLinecap="round"
                strokeLinejoin="round"
              >
                <path d="M2 12s3.8-6.5 10-6.5S22 12 22 12s-3.8 6.5-10 6.5S2 12 2 12Z" />
                <circle
                  cx="12"
                  cy="12"
                  r="3"
                  fill="currentColor"
                  stroke="none"
                />
                <circle cx="13.2" cy="10.8" r="0.9" fill="#fff" stroke="none" />
              </svg>
            </span>
            <span className="stv-stat-pill">
              {formatCh(b.total)}
              <svg
                viewBox="0 0 24 24"
                width="13"
                height="13"
                fill="none"
                stroke="currentColor"
                strokeWidth="2.1"
              >
                <circle cx="12" cy="12" r="9.2" />
                <text
                  x="12"
                  y="16"
                  textAnchor="middle"
                  fontSize="12"
                  fontWeight="800"
                  fill="currentColor"
                  stroke="none"
                  fontFamily="system-ui, sans-serif"
                >
                  C
                </text>
              </svg>
            </span>
          </div>
        </a>
        <div className="stv-card-body">
          <h3 className="stv-card-title">
            <a href={"/truyen/" + b.id} title={b.title}>
              {b.title}
            </a>
          </h3>
          <a
            href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
            className="stv-card-author"
            title={b.author}
          >
            {b.author || "Đang cập nhật"}
          </a>
          <div className="stv-card-tags">
            <span className="stv-tag">{primaryGenre}</span>
            <span className="stv-tag is-status">{b.status || "Đang ra"}</span>
          </div>
        </div>
      </article>
    );
  }
  if (k === "rank") {
    return (
      <div className={k === "rank" ? "rank-row" : "search-row"}>
        <a href={"/truyen/" + b.id} className={k + "-cover-link"}>
          {k === "rank" && (
            <span
              className={"rank-tag" + (index < 3 ? ` is-top-${index + 1}` : "")}
            >
              {index + 1}
            </span>
          )}
          <CoverImg book={b} className={k + "-cover"} />
        </a>
        <div className={k + "-copy"}>
          <h3>
            <a href={"/truyen/" + b.id}>{b.title}</a>
          </h3>
          <p className={k + "-author"}>
            <a href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}>
              {b.author}
            </a>
            <em>|</em>
            <span>{genre(b)}</span>
            <em>|</em>
            <span>{b.status || "Đang ra"}</span>
            {(b.sourceCount ?? 0) > 1 && (
              <span className={k + "-badge"}>{b.sourceCount} nguồn</span>
            )}
          </p>
          <p className={k + "-desc"}>
            {`${formatChLong(b.total)} · ${genre(b)}.`}
          </p>
          <p className={k + "-foot"}>
            {b.latest ? `Mới nhất: ${b.latest}` : formatChLong(b.total)}
          </p>
        </div>
        <div className={k + "-right"}>
          <div className={k + "-stats"}>
            <p>
              <strong>{formatCh(b.total)}</strong> chương
            </p>
            <p>
              <strong>{format(b.reads || 0)}</strong> lượt đọc
            </p>
          </div>
          <div className={k + "-btns"}>
            <a href={"/truyen/" + b.id} className="qd-row-red">
              Chi tiết truyện
            </a>
            <a
              href={
                b.total > 0 ? `/truyen/${b.id}/chuong/1` : `/truyen/${b.id}`
              }
              className="qd-row-blue"
            >
              Đọc ngay
            </a>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="lib-card">
      <a href={"/truyen/" + b.id}>
        <CoverImg book={b} className="lib-cover" />
      </a>
      <div className="lib-card-copy">
        <h2>
          <a href={"/truyen/" + b.id}>{b.title}</a>
        </h2>
        <p className="lib-card-meta">
          <span>{b.author}</span>
          <em>|</em>
          <span>{genre(b)}</span>
          <em>|</em>
          <span>{b.status || "Đang ra"}</span>
        </p>
        <p className="lib-card-desc">
          {`${formatChLong(b.total)} · ${genre(b)}.`}
        </p>
        <p className="lib-card-update">
          <span>
            {b.pending
              ? "Chưa xác định"
              : formatChLong(b.total ?? b.chapters?.length)}
          </span>
          {(b.sourceCount ?? 0) > 1 && (
            <span className="lib-badge">{b.sourceCount} nguồn</span>
          )}
        </p>
      </div>
    </div>
  );
}

const boards: Record<string, string> = {
  pick: "Tổng hợp các bảng",
  featured: "Bảng Đề Cử Chọn Lọc",
  trending: "Bảng Đang Thịnh Hành",
  new: "Bảng Tân Thư Nổi Bật",
  classic: "Bảng Kinh Điển Hoàn Thành",
  chapters: "Bảng Trường Thiên Nhiều Chương",
};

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

function mapBoardToSort(bKey: string): string {
  if (bKey === "trending" || bKey === "reads") return "trending";
  if (bKey === "new") return "new";
  if (bKey === "classic" || bKey === "sources") return "classic";
  if (bKey === "chapters") return "chapters";
  return "pick";
}

export function Rankings() {
  const { data: home, error: homeErr } = useHomeShelves();
  const [board, change] = useState(() => {
    if (typeof window === "undefined") return "pick";
    const raw = new URLSearchParams(location.search).get("board") || "pick";
    if (raw === "reads") return "trending";
    if (raw === "sources") return "classic";
    return boards[raw] ? raw : "pick";
  });
  const [filter, set] = useState(() => {
    if (typeof window === "undefined") return "all";
    return new URLSearchParams(location.search).get("genre") || "all";
  });

  useEffect(() => {
    const onPop = () => {
      const q = new URLSearchParams(location.search);
      const raw = q.get("board") || "pick";
      change(raw === "reads" ? "trending" : raw === "sources" ? "classic" : boards[raw] ? raw : "pick");
      set(q.get("genre") || "all");
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);

  // Fetch full 36-item curated leaderboard from 1.28M SQLite index when viewing a specific board or genre filter
  const boardQuery = useMemo(() => {
    if (demo) return "";
    if (board === "pick" && filter === "all" && home) return "";
    const qs = new URLSearchParams();
    qs.set("sort", mapBoardToSort(board));
    qs.set("limit", "36");
    if (filter !== "all") qs.set("genre", filter);
    return base + "/api/library?" + qs.toString();
  }, [board, filter, home]);

  const { data: libBoard, error: libErr } = useData<Result>(boardQuery);
  const error = libErr || homeErr;

  const filterGenre = (arr: Book[] = []) =>
    filter === "all" ? arr : arr.filter((b) => genre(b) === filter);

  const genreBase = filter !== "all" ? (home?.byGenre?.[filter] ?? libBoard?.items ?? []) : [];

  const overviewBoards = [
    {
      id: "featured",
      title: "Bảng Đề Cử",
      items: (filter === "all" ? home?.featured : genreBase)?.slice(0, 10) ?? filterGenre(libBoard?.items).slice(0, 10),
      val: (b: Book) => `${b.sourceCount || 1} nguồn`,
    },
    {
      id: "trending",
      title: "Bảng Thịnh Hành",
      items: (filter === "all" ? home?.trending : filterGenre(home?.trending).length >= 3 ? filterGenre(home?.trending) : genreBase)?.slice(0, 10) ?? [],
      val: (b: Book) => `${formatCh(b.total)} ch.`,
    },
    {
      id: "new",
      title: "Bảng Tân Thư",
      items: (filter === "all" ? home?.newHot : filterGenre(home?.newHot).length >= 3 ? filterGenre(home?.newHot) : genreBase)?.slice(0, 10) ?? [],
      val: (b: Book) => `${formatCh(b.total)} ch.`,
    },
    {
      id: "classic",
      title: "Bảng Kinh Điển Full",
      items: (filter === "all" ? home?.classic : genreBase.filter((b) => b.status === "Hoàn thành"))?.slice(0, 10) ?? [],
      val: (b: Book) => "Hoàn thành",
    },
    {
      id: "chapters",
      title: "Bảng Trường Thiên",
      items: (filter === "all" ? home?.byChapters : [...genreBase].sort((a, b) => (b.total || 0) - (a.total || 0)))?.slice(0, 10) ?? [],
      val: (b: Book) => `${formatCh(b.total)} ch.`,
    },
    {
      id: "featured_multi",
      targetBoard: "featured",
      title: "Bảng Đa Nguồn",
      items: [...(filter === "all" ? (home?.featured ?? []) : genreBase)]
        .sort((a, b) => (b.sourceCount || 0) - (a.sourceCount || 0) || (b.total || 0) - (a.total || 0))
        .slice(0, 10),
      val: (b: Book) => `${b.sourceCount || 1} nguồn`,
    },
  ];

  const list: Book[] = useMemo(() => {
    if (libBoard?.items) return libBoard.items;
    if (!home) return [];
    if (board === "trending") return filterGenre(home.trending);
    if (board === "new") return filterGenre(home.newHot);
    if (board === "classic") return filterGenre(home.classic);
    if (board === "chapters") return filterGenre(home.byChapters);
    return filterGenre(home.featured);
  }, [libBoard, home, board, filter]);

  function select(id: string, g: string) {
    change(id);
    set(g);
    const qs = new URLSearchParams();
    if (id !== "pick") qs.set("board", id);
    if (g !== "all") qs.set("genre", g);
    history.replaceState(
      null,
      "",
      location.pathname + (qs.size ? "?" + qs.toString() : ""),
    );
  }

  return (
    <main className="rank-main">
      <div className="rank-container">
        {/* 1:1 Qidian 216px Left Sidebar (.rank-nav-list) */}
        <aside className="rank-sidebar">
          <div className="rank-nav-section">
            <button
              type="button"
              className={
                "rank-nav-top" + (board === "pick" ? " is-active" : "")
              }
              onClick={() => select("pick", filter)}
            >
              Bảng Tổng Hợp
            </button>
          </div>
          <div className="rank-nav-section">
            <h4>Bảng xếp hạng tác phẩm</h4>
            {Object.entries(boards)
              .filter(([id]) => id !== "pick")
              .map(([id, name]) => (
                <button
                  key={id}
                  type="button"
                  className={
                    "rank-nav-item" + (board === id ? " is-active" : "")
                  }
                  onClick={() => select(id, filter)}
                >
                  {name}
                </button>
              ))}
          </div>
        </aside>

        {/* Right Main Panel (.main-content-wrap) */}
        <section className="rank-panel">
          <div className="rank-panel-head">
            <h1 className="rank-title" id="rankTitle">
              {boards[board as keyof typeof boards] || boards.pick}
            </h1>
            <p className="rank-note">
              Cập nhật theo dữ liệu thực tế trên Thong Thả
            </p>
          </div>

          <div className="rank-genre-strip">
            {RANK_GENRES.map((g) => (
              <button
                key={g}
                type="button"
                className={
                  "rank-genre-btn" + (g === filter ? " is-active" : "")
                }
                onClick={() => select(board, g)}
              >
                {g === "all" ? "Tất cả thể loại" : g}
              </button>
            ))}
          </div>

          {error ? (
            <p style={{ padding: "24px 0", color: "#bf2c24" }}>{error}</p>
          ) : board === "pick" ? (
            <div className="rank-overview-grid">
              {overviewBoards.map((ob) => {
                const top1 = ob.items[0];
                const jumpBoard = ("targetBoard" in ob && ob.targetBoard) ? ob.targetBoard : ob.id;
                return (
                  <div key={ob.id} className="rank-ov-col">
                    <div className="rank-ov-head">
                      <h3>{ob.title}</h3>
                      <button
                        type="button"
                        className="rank-ov-more"
                        onClick={() => select(jumpBoard, filter)}
                      >
                        Xem thêm ›
                      </button>
                    </div>
                    {top1 && (
                      <div className="rank-ov-no1">
                        <div style={{ minWidth: 0 }}>
                          <span className="rank-ov-badge">NO.1</span>
                          <a
                            href={"/truyen/" + top1.id}
                            className="rank-ov-title"
                          >
                            {top1.title}
                          </a>
                          <div className="rank-ov-metric">{ob.val(top1)}</div>
                          <div className="rank-ov-meta">
                            {genre(top1).split(",")[0]} · {top1.author}
                          </div>
                        </div>
                        <a href={"/truyen/" + top1.id}>
                          <CoverImg book={top1} className="rank-ov-cover" />
                        </a>
                      </div>
                    )}
                    <ol className="rank-ov-rows">
                      {ob.items.slice(1, 10).map((b, i) => (
                        <li key={b.id}>
                          <span
                            className={
                              "rank-ov-num" +
                              (i === 0 ? " n2" : i === 1 ? " n3" : "")
                            }
                          >
                            {i + 2}
                          </span>
                          <a href={"/truyen/" + b.id} className="rank-ov-name">
                            {b.title}
                          </a>
                        </li>
                      ))}
                    </ol>
                  </div>
                );
              })}
            </div>
          ) : list.length === 0 ? (
            <p style={{ padding: "32px 0", color: "#666" }}>
              Chưa có truyện nào trong bảng xếp hạng này.
            </p>
          ) : (
            <div className="rank-list" id="rankList">
              {list.map((b, i) => (
                <Card key={b.id} kind="rank" index={i} book={b} />
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  );
}

function SearchBox({
  query,
  onSearch,
}: {
  query: string;
  onSearch: (text: string) => void;
}) {
  const [text, set] = useState(query),
    [recent, remember] = useState<string[]>([]),
    [open, toggle] = useState(false),
    [suggestReady, setSuggestReady] = useState(false),
    [embedding, setEmbedding] = useState(false),
    [embedError, setEmbedError] = useState("");
  const { data = [] } = useData<Book[]>(
    suggestReady ? (demo ? "/stories.json" : base + "/api/books") : "",
  );

  useEffect(() => {
    set(query);
    const history = local<string[]>("thongtha-search-recent", []);
    const list =
      query && !looksLikeNovelUrl(query)
        ? [query, ...history.filter((x) => x !== query)].slice(0, 8)
        : history;
    remember(list);
    localStorage.setItem("thongtha-search-recent", JSON.stringify(list));
  }, [query]);

  const choices = [...new Set(data.flatMap((b) => [b.title, b.author]))]
    .filter((v) => norm(v).includes(norm(text)))
    .slice(0, 6);
  const isUrl = looksLikeNovelUrl(text);

  const submit = async (v: string) => {
    const trimmed = v.trim();
    toggle(false);
    setEmbedError("");
    if (looksLikeNovelUrl(trimmed)) {
      setEmbedding(true);
      try {
        const res = await embedNovelUrl(trimmed);
        location.href = res.url || "/truyen/" + res.novelId;
      } catch (e) {
        setEmbedError(
          e instanceof Error ? e.message : "Không nhúng được liên kết này.",
        );
      } finally {
        setEmbedding(false);
      }
      return;
    }
    onSearch(trimmed);
  };

  return (
    <div className="so-header-bar">
      <div className="so-center">
        <form
          id="searchForm"
          className="search-box"
          role="search"
          onSubmit={(e) => {
            e.preventDefault();
            void submit(text);
          }}
        >
          <input
            type="search"
            autoComplete="off"
            id="bigSearchInput"
            aria-label="Tìm truyện hoặc dán link truyện Trung"
            value={text}
            placeholder="Nhập tên truyện, tác giả hoặc dán link PTWXZ, Qimao, Tadu, Zongheng…"
            onFocus={() => setSuggestReady(true)}
            onChange={(e) => {
              set(e.target.value);
              setEmbedError("");
              setSuggestReady(true);
              toggle(true);
            }}
            onBlur={() => window.setTimeout(() => toggle(false), 150)}
            onKeyDown={(e) => {
              if (e.key === "Escape") toggle(false);
            }}
          />
          <button
            id="searchClear"
            className="search-box-clear"
            aria-label="Xóa từ khóa"
            hidden={!text}
            type="button"
            onClick={() => {
              set("");
              setEmbedError("");
              void submit("");
            }}
          >
            ×
          </button>
          <button className="search-box-btn" disabled={embedding}>
            {embedding ? "Đang nhúng…" : isUrl ? "Nhúng truyện" : "Tìm kiếm"}
          </button>
          <div
            className="search-suggest"
            id="searchSuggest"
            role="listbox"
            hidden={!open || !text || isUrl || !choices.length}
          >
            {choices.map((v) => (
              <button
                type="button"
                role="option"
                key={v}
                onMouseDown={() => void submit(v)}
              >
                {v}
              </button>
            ))}
          </div>
        </form>
        {isUrl && !embedError && (
          <p className="so-embed-hint">
            Phát hiện liên kết truyện Trung — bấm <b>Nhúng truyện</b> (hoặc
            Enter) để tự động lấy metadata &amp; mở trang đọc ngay.
          </p>
        )}
        {embedError && (
          <p className="so-embed-err" role="alert">
            {embedError}
          </p>
        )}
        {!!recent.length && (
          <div className="search-recent">
            <span>Tìm gần đây:</span>
            {recent.map((v) => (
              <button
                key={v}
                className="sr-chip"
                onClick={() => void submit(v)}
              >
                {v}
              </button>
            ))}
            <button
              className="sr-clear"
              onClick={() => {
                remember([]);
                localStorage.removeItem("thongtha-search-recent");
              }}
            >
              Xóa
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

const CHAPTER_STOPS = [
  0, 10, 20, 30, 50, 80, 100, 150, 200, 300, 400, 500, 700, 1000, 1500, 2000,
  3000, 5000,
] as const;
const MAX_STOP_IDX = CHAPTER_STOPS.length - 1;
const CHAPTER_TICKS: { idx: number; label: string }[] = [
  { idx: 0, label: "0" },
  { idx: 6, label: "100" },
  { idx: 11, label: "500" },
  { idx: 13, label: "1k" },
  { idx: MAX_STOP_IDX, label: "5k+" },
];

function closestStopIndex(val: number): number {
  let best = 0;
  let bestDiff = Infinity;
  for (let i = 0; i < CHAPTER_STOPS.length; i++) {
    const diff = Math.abs(CHAPTER_STOPS[i] - val);
    if (diff < bestDiff) {
      bestDiff = diff;
      best = i;
    }
  }
  return best;
}

function parseChapterBounds(params: URLSearchParams): [number, number] {
  const minRaw = Number(params.get("minChapters") || 0);
  const maxRaw = Number(params.get("maxChapters") || 0);
  if (minRaw > 0 || maxRaw > 0) {
    const lo = minRaw > 0 ? closestStopIndex(minRaw) : 0;
    const hi = maxRaw > 0 ? closestStopIndex(maxRaw) : MAX_STOP_IDX;
    if (lo < hi) return [lo, hi];
    return [Math.max(0, hi - 1), Math.min(MAX_STOP_IDX, Math.max(1, hi))];
  }
  switch (params.get("size")) {
    case "short":
      return [0, 1];
    case "mid":
      return [1, 6];
    case "long":
      return [6, MAX_STOP_IDX];
    case "500":
      return [11, MAX_STOP_IDX];
    case "1000":
      return [13, MAX_STOP_IDX];
    default:
      return [0, MAX_STOP_IDX];
  }
}

function formatChapterRange(minIdx: number, maxIdx: number): string {
  if (minIdx <= 0 && maxIdx >= MAX_STOP_IDX) return "Tất cả";
  if (minIdx <= 0) return `≤ ${format(CHAPTER_STOPS[maxIdx])} ch.`;
  if (maxIdx >= MAX_STOP_IDX) return `Từ ${format(CHAPTER_STOPS[minIdx])} ch.`;
  return `${format(CHAPTER_STOPS[minIdx])} – ${format(CHAPTER_STOPS[maxIdx])} ch.`;
}

function normalizeStatusParam(raw: string | null): string {
  const v = (raw || "").trim().toLowerCase();
  if (v === "completed" || v === "hoàn thành" || v === "done" || v === "full") {
    return "completed";
  }
  if (v === "ongoing" || v === "đang ra") {
    return "ongoing";
  }
  return "all";
}

function ChapterRangeSlider({
  params,
  label,
  variant,
  onCommit,
}: {
  params: URLSearchParams;
  label: string;
  variant: "sidebar" | "inline";
  onCommit: (minCh: number, maxCh: number) => void;
}) {
  const [urlMin, urlMax] = parseChapterBounds(params);
  const [draft, setDraft] = useState<[number, number]>([urlMin, urlMax]);
  const draftRef = useRef<[number, number]>([urlMin, urlMax]);

  useEffect(() => {
    draftRef.current = [urlMin, urlMax];
    setDraft([urlMin, urlMax]);
  }, [urlMin, urlMax]);

  const [minIdx, maxIdx] = draft;
  const isCustom = minIdx > 0 || maxIdx < MAX_STOP_IDX;
  const leftPct = (minIdx / MAX_STOP_IDX) * 100;
  const rightPct = (maxIdx / MAX_STOP_IDX) * 100;

  const commitLatest = () => {
    const [lo, hi] = draftRef.current;
    if (lo === urlMin && hi === urlMax) return;
    const minCh = lo > 0 ? CHAPTER_STOPS[lo] : 0;
    const maxCh = hi < MAX_STOP_IDX ? CHAPTER_STOPS[hi] : 0;
    onCommit(minCh, maxCh);
  };

  const reset = () => {
    draftRef.current = [0, MAX_STOP_IDX];
    setDraft([0, MAX_STOP_IDX]);
    onCommit(0, 0);
  };

  const k = variant === "inline" ? "search" : "lib";

  return (
    <div className={k + "-filter-row"}>
      <span className={k + "-filter-label"}>{label}</span>
      <div className={`tt-ch-slider is-${variant}`}>
        <div className="tt-ch-slider-head">
          <span className={"tt-ch-range-val" + (isCustom ? " is-active" : "")}>
            {formatChapterRange(minIdx, maxIdx)}
          </span>
          {isCustom && (
            <button
              type="button"
              className="tt-ch-reset"
              onClick={reset}
            >
              Đặt lại
            </button>
          )}
        </div>
        <div className="tt-ch-track-wrap">
          <div className="tt-ch-track" aria-hidden="true">
            <div
              className="tt-ch-fill"
              style={{
                left: `${leftPct}%`,
                width: `${Math.max(0, rightPct - leftPct)}%`,
              }}
            />
          </div>
          <input
            type="range"
            min={0}
            max={MAX_STOP_IDX}
            step={1}
            value={minIdx}
            aria-label="Số chương tối thiểu"
            className="tt-ch-input is-min"
            style={{ zIndex: minIdx >= MAX_STOP_IDX - 1 ? 4 : 3 }}
            onChange={(e) => {
              const nextMin = Math.min(Number(e.target.value), draftRef.current[1] - 1);
              const next: [number, number] = [nextMin, draftRef.current[1]];
              draftRef.current = next;
              setDraft(next);
            }}
            onPointerUp={commitLatest}
            onMouseUp={commitLatest}
            onTouchEnd={commitLatest}
            onKeyUp={commitLatest}
          />
          <input
            type="range"
            min={0}
            max={MAX_STOP_IDX}
            step={1}
            value={maxIdx}
            aria-label="Số chương tối đa"
            className="tt-ch-input is-max"
            style={{ zIndex: 3 }}
            onChange={(e) => {
              const nextMax = Math.max(Number(e.target.value), draftRef.current[0] + 1);
              const next: [number, number] = [draftRef.current[0], nextMax];
              draftRef.current = next;
              setDraft(next);
            }}
            onPointerUp={commitLatest}
            onMouseUp={commitLatest}
            onTouchEnd={commitLatest}
            onKeyUp={commitLatest}
          />
        </div>
        <div className="tt-ch-ticks" aria-hidden="true">
          {CHAPTER_TICKS.map((tk) => (
            <span
              key={tk.idx}
              style={{ left: `${(tk.idx / MAX_STOP_IDX) * 100}%` }}
            >
              {tk.label}
            </span>
          ))}
        </div>
      </div>
    </div>
  );
}

export function Catalog({ search = false }: { search?: boolean }) {
  const { t, tGenre } = useI18n();
  const [params, set] = useState(
    () =>
      new URLSearchParams(
        typeof window !== "undefined" ? window.location.search : "",
      ),
  );

  useEffect(() => {
    const read = () => set(new URLSearchParams(location.search));
    read();
    window.addEventListener("popstate", read);
    return () => window.removeEventListener("popstate", read);
  }, []);

  useEffect(() => {
    if (search) return;
    const isDone = normalizeStatusParam(params.get("status")) === "completed";
    document.title = isDone
      ? "Truyện hoàn thành · Thong Thả"
      : "Thư viện truyện · Thong Thả";
  }, [params, search]);

  const k = search ? "search" : "lib";
  const commitParams = (p: URLSearchParams, scrollTop = false) => {
    history.pushState(null, "", location.pathname + (p.size ? "?" + p : ""));
    set(p);
    window.dispatchEvent(new Event("thongtha-url-change"));
    if (scrollTop) window.scrollTo(0, 0);
  };

  const change = (key: string, value: string) => {
    const p = new URLSearchParams(params);
    p.delete("page");
    if (value && value !== "all") p.set(key, value);
    else p.delete(key);
    commitParams(p, key === "page");
  };

  const changeChapters = (minCh: number, maxCh: number) => {
    const p = new URLSearchParams(params);
    p.delete("page");
    p.delete("size");
    if (minCh > 0) p.set("minChapters", String(minCh));
    else p.delete("minChapters");
    if (maxCh > 0) p.set("maxChapters", String(maxCh));
    else p.delete("maxChapters");
    commitParams(p, false);
  };

  const queryStr = useMemo(() => {
    if (!search) return params.toString();
    const p = new URLSearchParams(params);
    if (!p.get("limit")) p.set("limit", "48");
    return p.toString();
  }, [params, search]);
  const { data, error } = useData<Result>(
    demo ? "" : base + "/api/library?" + queryStr,
  );
  const { data: samples } = useData<Book[]>(demo ? "/stories.json" : "");
  const items = data?.items ?? samples ?? [];
  const { page = 1, pages = 1, total = items.length, genres = [] } = data || {};

  function filterGroup(key: string, label: string, options: string[][]) {
    const activeVal =
      key === "status"
        ? normalizeStatusParam(params.get("status"))
        : params.get(key) || "all";
    return (
      <div className={k + "-filter-row"}>
        <span className={k + "-filter-label"}>{label}</span>
        <div className={k + "-filter-options"}>
          {options.map(([v, name]) => (
            <button
              key={v}
              type="button"
              className={k + "-pill" + (activeVal === v ? " is-active" : "")}
              onClick={() => change(key, v)}
            >
              {name}
            </button>
          ))}
        </div>
      </div>
    );
  }

  const sortBar = (
    <div className={search ? "search-tabs" : "lib-sortbar"}>
      <span
        className={search ? "" : "lib-sort-tabs"}
        id={search ? "searchSortTabs" : "libSortTabs"}
      >
        {[
          ["pick", "Đề cử ↓"],
          ["trending", "Thịnh hành"],
          ["new", "Tân thư"],
          ["classic", "Kinh điển Full"],
          ["chapters", "Nhiều chương"],
          ["az", "Tên A–Z"],
        ].map(([v, label]) => (
          <button
            key={v}
            type="button"
            className={
              (search ? "search-tab" : "lib-sort-tab") +
              ((params.get("sort") || "pick") === v ? " is-active" : "")
            }
            onClick={() => change("sort", v)}
          >
            {label}
          </button>
        ))}
      </span>
      <p className="lib-count" id={search ? "searchCount" : "libCount"}>
        {params.get("q") ? `“${params.get("q")}” · ` : ""}
        <strong>{format(total)}</strong> truyện
      </p>
    </div>
  );

  const pageNums = [
    ...new Set([1, page - 2, page - 1, page, page + 1, page + 2, pages]),
  ]
    .filter((n) => n >= 1 && n <= pages)
    .sort((a, b) => a - b);

  const pagination =
    pages > 1 ? (
      <nav className={k + "-pagination tt-pager"} aria-label="Phân trang">
        <button
          type="button"
          className={k + "-page-btn"}
          disabled={page <= 1}
          aria-label="Trang đầu"
          onClick={() => change("page", "1")}
        >
          «
        </button>
        <button
          type="button"
          className={k + "-page-btn"}
          disabled={page <= 1}
          aria-label="Trang trước"
          onClick={() => change("page", String(Math.max(1, page - 1)))}
        >
          ‹ Trước
        </button>
        {pageNums.map((n, idx) => (
          <span key={n} className="tt-pager-item">
            {idx > 0 && n - pageNums[idx - 1] > 1 && (
              <span className="tt-pager-ellipsis" aria-hidden="true">
                …
              </span>
            )}
            <button
              type="button"
              className={k + "-page-btn" + (n === page ? " is-active" : "")}
              aria-current={n === page ? "page" : undefined}
              onClick={() => change("page", String(n))}
            >
              {n}
            </button>
          </span>
        ))}
        <button
          type="button"
          className={k + "-page-btn"}
          disabled={page >= pages}
          aria-label="Trang sau"
          onClick={() => change("page", String(Math.min(pages, page + 1)))}
        >
          Sau ›
        </button>
        <button
          type="button"
          className={k + "-page-btn"}
          disabled={page >= pages}
          aria-label="Trang cuối"
          onClick={() => change("page", String(pages))}
        >
          »
        </button>
      </nav>
    ) : null;

  // Full-width Search Layout: filter bar on top + 4-column card grid (no right sidebar)
  if (search) {
    return (
      <main className="search-main">
        <SearchBox
          query={params.get("q") || ""}
          onSearch={(q) => change("q", q)}
        />
        <div className="so-body so-center is-full">
          <div className="so-main-col">
            <div className="search-filter-panel">
              {filterGroup("genre", t("catalog.genre"), [
                ["all", t("catalog.all")],
                ...genres
                  .filter((g) => !/quân sự|đam mỹ|quan trường/i.test(g))
                  .map((g) => [g, tGenre(g)]),
              ])}
              {filterGroup("status", t("catalog.status"), [
                ["all", t("catalog.all")],
                ["completed", t("catalog.finished")],
                ["ongoing", t("catalog.ongoing")],
              ])}
              <ChapterRangeSlider
                params={params}
                label={t("catalog.chapters")}
                variant="inline"
                onCommit={changeChapters}
              />
              {filterGroup("sort", t("catalog.sort"), [
                ["pick", t("catalog.sortPick")],
                ["trending", "Thịnh hành"],
                ["new", "Tân thư"],
                ["classic", "Kinh điển Full"],
                ["chapters", t("catalog.sortChapters")],
                ["az", t("catalog.sortTitle")],
              ])}
            </div>
            <div className="stv-result-count">
              {t("catalog.booksCount", { count: format(data?.total ?? total) })}
            </div>
            <div className="stv-grid" id="searchList">
              {error ? (
                <div className="stv-state">{error}</div>
              ) : !data && !samples ? (
                Array.from({ length: 48 }).map((_, i) => (
                  <div
                    key={i}
                    className="stv-card stv-card-sk"
                    aria-hidden="true"
                  >
                    <div className="stv-sk-cover" />
                    <div className="stv-sk-line" />
                    <div className="stv-sk-line is-short" />
                  </div>
                ))
              ) : !items.length ? (
                <div className="stv-state">Không tìm thấy truyện phù hợp.</div>
              ) : (
                items.map((b, i) => (
                  <Card kind="search" key={b.id} index={i} book={b} />
                ))
              )}
            </div>
            {pagination}
          </div>
        </div>
      </main>
    );
  }

  // 1:1 Qidian All Works Layout (all.qidian.com): 216px LEFT vertical filter sidebar + RIGHT 2-col grid
  return (
    <main className="lib-main">
      <div className="lib-container">
        <aside className="lib-sidebar" id="libFilters">
          {filterGroup("status", "Trạng thái", [
            ["all", "Tất cả"],
            ["completed", "Hoàn thành"],
            ["ongoing", "Đang ra"],
          ])}
          {filterGroup("genre", "Thể loại", [
            ["all", "Tất cả"],
            ...genres
              .filter((g) => !/quân sự|đam mỹ|quan trường/i.test(g))
              .map((g) => [g, tGenre(g)]),
          ])}
          <ChapterRangeSlider
            params={params}
            label="Số chương"
            variant="sidebar"
            onCommit={changeChapters}
          />
        </aside>

        <section className="lib-right">
          {sortBar}
          <div className="lib-grid" id="libGrid">
            {error ? (
              <div className="stv-state">{error}</div>
            ) : !data && !samples ? (
              Array.from({ length: 18 }).map((_, i) => (
                <div key={i} className="lib-card lib-card-sk" aria-hidden="true">
                  <div className="lib-cover lib-sk-box" />
                  <div className="lib-card-copy">
                    <div className="lib-sk-line is-title" />
                    <div className="lib-sk-line is-meta" />
                    <div className="lib-sk-line is-desc" />
                    <div className="lib-sk-line is-foot" />
                  </div>
                </div>
              ))
            ) : !items.length ? (
              <div className="stv-state">Không tìm thấy truyện phù hợp.</div>
            ) : (
              items.map((b, i) => (
                <Card kind="lib" key={b.id} index={i} book={b} />
              ))
            )}
          </div>
          {pagination}
        </section>
      </div>
    </main>
  );
}
