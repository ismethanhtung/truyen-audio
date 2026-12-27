import { useState, useEffect, useMemo } from "react";
import { BookCover } from "../BookCover/BookCover";
import { useI18n } from "../../lib/i18n";
import {
  type Book,
  base,
  demo,
  embedNovelUrl,
  format,
  genre,
  local,
  looksLikeNovelUrl,
  norm,
  useBooks,
  useData,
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
      <BookCover title={b.title} author={b.author} genre={b.genre} />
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
              {format(b.total || 0)}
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
            {`${format(b.total || 0)} chương · ${genre(b)}.`}
          </p>
          <p className={k + "-foot"}>
            {b.latest
              ? `Mới nhất: ${b.latest}`
              : `${format(b.total || 0)} chương`}
          </p>
        </div>
        <div className={k + "-right"}>
          <div className={k + "-stats"}>
            <p>
              <strong>{format(b.total || 0)}</strong> chương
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
          {`${format(b.total || 0)} chương · ${genre(b)}.`}
        </p>
        <p className="lib-card-update">
          <span>
            {b.pending
              ? "Chưa có chương"
              : format(b.total ?? b.chapters?.length ?? 0) + " chương"}
          </span>
          {(b.sourceCount ?? 0) > 1 && (
            <span className="lib-badge">{b.sourceCount} nguồn</span>
          )}
        </p>
      </div>
    </div>
  );
}

const boards = {
  pick: "Tổng hợp các bảng",
  reads: "Bảng Lượt Đọc",
  chapters: "Bảng Nhiều Chương",
  sources: "Bảng Đa Nguồn",
};

export function Rankings() {
  const { data = [], error } = useBooks();
  const [board, change] = useState("pick"),
    [filter, set] = useState("all");

  useEffect(() => {
    const q = new URLSearchParams(location.search);
    change(q.get("board") || "pick");
    set(q.get("genre") || "all");
  }, []);

  const choices = ["all", ...new Set(data.map(genre))];
  const filtered = data.filter(
    (b) =>
      (filter === "all" || filter === genre(b)) &&
      (board !== "audio" || b.audioCount > 0),
  );
  const sortFor = (bKey: string) => {
    const arr = [...filtered];
    if (bKey === "audio")
      arr.sort((a, b) => (b.audioCount || 0) - (a.audioCount || 0));
    else if (bKey === "chapters")
      arr.sort((a, b) => (b.total || 0) - (a.total || 0));
    else if (bKey === "sources")
      arr.sort(
        (a, b) =>
          (b.sourceCount || 0) - (a.sourceCount || 0) ||
          (b.total || 0) - (a.total || 0),
      );
    else arr.sort((a, b) => (b.reads || 0) - (a.reads || 0));
    return arr;
  };
  const list = sortFor(board);

  function select(id: string, g: string) {
    change(id);
    set(g);
    history.replaceState(
      null,
      "",
      "?" + new URLSearchParams({ board: id, genre: g }),
    );
  }

  const overviewBoards = [
    {
      id: "reads",
      title: "Bảng Lượt Đọc",
      items: sortFor("reads").slice(0, 10),
      val: (b: Book) => `${format(b.reads || 0)} đọc`,
    },
    {
      id: "chapters",
      title: "Bảng Nhiều Chương",
      items: sortFor("chapters").slice(0, 10),
      val: (b: Book) => `${format(b.total || 0)} ch.`,
    },
    {
      id: "sources",
      title: "Bảng Đa Nguồn",
      items: sortFor("sources").slice(0, 10),
      val: (b: Book) => `${b.sourceCount || 1} nguồn`,
    },
  ];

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
            {choices.map((g) => (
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
                return (
                  <div key={ob.id} className="rank-ov-col">
                    <div className="rank-ov-head">
                      <h3>{ob.title}</h3>
                      <button
                        type="button"
                        className="rank-ov-more"
                        onClick={() => select(ob.id, filter)}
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
    [embedding, setEmbedding] = useState(false),
    [embedError, setEmbedError] = useState("");
  const { data = [] } = useBooks();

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
            onChange={(e) => {
              set(e.target.value);
              setEmbedError("");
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

export function Catalog({ search = false }: { search?: boolean }) {
  const { t, tGenre } = useI18n();
  const [params, set] = useState(new URLSearchParams());
  const { data: featured = [] } = useBooks();

  useEffect(() => {
    const read = () => set(new URLSearchParams(location.search));
    read();
    window.addEventListener("popstate", read);
    return () => window.removeEventListener("popstate", read);
  }, []);

  const k = search ? "search" : "lib";
  const change = (key: string, value: string) => {
    const p = new URLSearchParams(params);
    p.delete("page");
    if (value && value !== "all") p.set(key, value);
    else p.delete(key);
    history.pushState(null, "", location.pathname + (p.size ? "?" + p : ""));
    set(p);
    if (key === "page") window.scrollTo(0, 0);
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
    return (
      <div className={k + "-filter-row"}>
        <span className={k + "-filter-label"}>{label}</span>
        <div className={k + "-filter-options"}>
          {options.map(([v, name]) => (
            <button
              key={v}
              type="button"
              className={
                k +
                "-pill" +
                ((params.get(key) || "all") === v ? " is-active" : "")
              }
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
                ["Hoàn thành", t("catalog.finished")],
                ["Đang ra", t("catalog.ongoing")],
              ])}
              {filterGroup("size", t("catalog.chapters"), [
                ["all", t("catalog.all")],
                ["short", "< 10"],
                ["mid", "10–100"],
                ["long", "100+"],
                ["500", "500+"],
                ["1000", "1000+"],
              ])}
              {filterGroup("format", t("catalog.format"), [
                ["all", t("catalog.all")],
                ["ready", t("catalog.readNow")],
                ["text", t("catalog.textOnly")],
              ])}
              {filterGroup("sort", t("catalog.sort"), [
                ["pick", t("catalog.sortPick")],
                ["chapters", t("catalog.sortChapters")],
                ["views", t("catalog.sortReads")],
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
          <div className="lib-site-tabs">
            <button
              type="button"
              className={
                (params.get("format") || "all") === "all" ? "is-active" : ""
              }
              onClick={() => change("format", "all")}
            >
              Tất cả
            </button>
            <button
              type="button"
              className={params.get("format") === "ready" ? "is-active" : ""}
              onClick={() => change("format", "ready")}
            >
              Đọc ngay
            </button>
          </div>
          {filterGroup("genre", "Thể loại", [
            ["all", "Tất cả"],
            ...genres.map((g) => [g, g]),
          ])}
          {filterGroup("size", "Số chương", [
            ["all", "Tất cả"],
            ["short", "Dưới 10 ch."],
            ["mid", "10–100 ch."],
            ["long", "Trên 100 ch."],
          ])}
        </aside>

        <section className="lib-right">
          {sortBar}
          <div className="lib-grid" id="libGrid">
            {error ||
              (!data && !samples
                ? "Đang tải…"
                : !items.length
                  ? "Không tìm thấy truyện phù hợp."
                  : items.map((b, i) => (
                      <Card kind="lib" key={b.id} index={i} book={b} />
                    )))}
          </div>
          {pagination}
        </section>
      </div>
    </main>
  );
}
