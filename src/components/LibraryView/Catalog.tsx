import { useState, useEffect } from "react";
import {
  type Book,
  base,
  cover,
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
  const [broken, setBroken] = useState(false);
  const src = broken ? "" : cover(b);
  return (
    <span className={className}>
      <b>{b.title?.[0] || "T"}</b>
      {src && (
        <img
          src={src}
          loading="lazy"
          alt={b.title}
          referrerPolicy="no-referrer"
          onError={() => setBroken(true)}
        />
      )}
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
  if (k === "search" || k === "rank") {
    return (
      <div className={k === "rank" ? "rank-row" : "search-row"}>
        <a href={"/truyen/" + b.id} className={k + "-cover-link"}>
          {k === "rank" && (
            <span className={"rank-tag" + (index < 3 ? ` is-top-${index + 1}` : "")}>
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
            {b.description ||
              "Bản dịch VietPhrase 1,38 triệu mục, hỗ trợ tra từ gốc chữ Hán và nghe Audio TTS."}
          </p>
          <p className={k + "-foot"}>
            {b.latest ? `Mới nhất: ${b.latest}` : `${format(b.total || 0)} chương`}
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
              href={b.total > 0 ? `/truyen/${b.id}/chuong/1` : `/truyen/${b.id}`}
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
          {b.description ||
            `${format(b.total || 0)} chương · Đọc miễn phí trên Thong Thả.`}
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
          {b.audioCount > 0 && <span className="lib-badge">Có audio</span>}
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
  audio: "Bảng Có Audio",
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
    if (bKey === "audio") arr.sort((a, b) => (b.audioCount || 0) - (a.audioCount || 0));
    else if (bKey === "chapters") arr.sort((a, b) => (b.total || 0) - (a.total || 0));
    else if (bKey === "sources")
      arr.sort((a, b) => (b.sourceCount || 0) - (a.sourceCount || 0) || (b.total || 0) - (a.total || 0));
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
    { id: "reads", title: "Bảng Lượt Đọc", items: sortFor("reads").slice(0, 10), val: (b: Book) => `${format(b.reads || 0)} đọc` },
    { id: "chapters", title: "Bảng Nhiều Chương", items: sortFor("chapters").slice(0, 10), val: (b: Book) => `${format(b.total || 0)} ch.` },
    { id: "sources", title: "Bảng Đa Nguồn", items: sortFor("sources").slice(0, 10), val: (b: Book) => `${b.sourceCount || 1} nguồn` },
  ];

  return (
    <main className="rank-main">
      <div className="rank-container">
        {/* 1:1 Qidian 216px Left Sidebar (.rank-nav-list) */}
        <aside className="rank-sidebar">
          <div className="rank-nav-section">
            <button
              type="button"
              className={"rank-nav-top" + (board === "pick" ? " is-active" : "")}
              onClick={() => select("pick", filter)}
            >
              Bảng Nhân Khí (Tổng hợp)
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
                  className={"rank-nav-item" + (board === id ? " is-active" : "")}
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
            <p className="rank-note">Cập nhật theo dữ liệu thực tế trên Thong Thả</p>
          </div>

          <div className="rank-genre-strip">
            {choices.map((g) => (
              <button
                key={g}
                type="button"
                className={"rank-genre-btn" + (g === filter ? " is-active" : "")}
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
                          <a href={"/truyen/" + top1.id} className="rank-ov-title">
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
            Phát hiện liên kết truyện Trung — bấm <b>Nhúng truyện</b> (hoặc Enter)
            để tự động lấy metadata &amp; mở trang đọc ngay.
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
              <button key={v} className="sr-chip" onClick={() => void submit(v)}>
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

  const { data, error } = useData<Result>(
    demo ? "" : base + "/api/library?" + params,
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

  const pagination = (
    <nav className={k + "-pagination"} aria-label="Phân trang">
      {[
        ...new Set([
          1,
          page - 2,
          page - 1,
          page,
          page + 1,
          page + 2,
          pages,
        ]),
      ]
        .filter((n) => n >= 1 && n <= pages)
        .map((n) => (
          <button
            key={n}
            type="button"
            className={k + "-page-btn" + (n === page ? " is-active" : "")}
            onClick={() => change("page", String(n))}
          >
            {n}
          </button>
        ))}
    </nav>
  );

  // 1:1 Qidian Search Layout (so.qidian.com): #F7F6F2 top search bar + 2-col (Main | 225px Đề cử tuần này)
  if (search) {
    return (
      <main className="search-main">
        <SearchBox
          query={params.get("q") || ""}
          onSearch={(q) => change("q", q)}
        />
        <div className="so-body so-center">
          <div className="so-main-col">
            <div className="search-filter-panel">
              {filterGroup("genre", "Thể loại", [
                ["all", "Tất cả"],
                ...genres.map((g) => [g, g]),
              ])}
              {filterGroup("format", "Hình thức", [
                ["all", "Tất cả"],
                ["ready", "Đọc ngay"],
                ["audio", "Có audio"],
                ["text", "Chỉ đọc chữ"],
              ])}
              {filterGroup("size", "Số chương", [
                ["all", "Tất cả"],
                ["short", "Dưới 10"],
                ["mid", "10–100"],
                ["long", "Trên 100"],
              ])}
            </div>
            {sortBar}
            <div className="search-list" id="searchList">
              {error ||
                (!data && !samples
                  ? "Đang tải…"
                  : !items.length
                    ? "Không tìm thấy truyện phù hợp."
                    : items.map((b, i) => (
                        <Card kind="search" key={b.id} index={i} book={b} />
                      )))}
            </div>
            {pagination}
          </div>

          <aside className="so-right-side">
            <h3>Đề cử tuần này</h3>
            <div className="so-rec-list">
              {featured.slice(0, 6).map((rb) => (
                <a key={rb.id} href={"/truyen/" + rb.id} className="so-rec-item">
                  <CoverImg book={rb} className="so-rec-cover" />
                  <div style={{ minWidth: 0 }}>
                    <strong>{rb.title}</strong>
                    <small>{rb.author}</small>
                    <span>{format(rb.total || 0)} chương</span>
                  </div>
                </a>
              ))}
            </div>
          </aside>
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
              className={(params.get("format") || "all") === "all" ? "is-active" : ""}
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
            <button
              type="button"
              className={params.get("format") === "audio" ? "is-active" : ""}
              onClick={() => change("format", "audio")}
            >
              Audio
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
