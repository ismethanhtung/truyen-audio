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
function Card({
  book: b,
  index,
  kind: k,
}: {
  book: Book;
  index: number;
  kind: Kind;
}) {
  const src = cover(b);
  return (
    <a
      href={"/truyen/" + b.id}
      className={
        k === "lib"
          ? "lib-card"
          : k === "rank"
            ? "rank-row" + (index < 3 ? " rank-row--top" : "")
            : "search-row"
      }
    >
      {k === "rank" && (
        <span className="rank-index">{String(index + 1).padStart(2, "0")}</span>
      )}
      <span
        className={
          k +
          "-cover" +
          (!src ? " " + k + "-cover--jacket " + k + "-cover--" + b.id : "")
        }
      >
        {src ? (
          <img
            src={src}
            loading="lazy"
            alt=""
            referrerPolicy="no-referrer"
            onError={(e) => {
              (e.currentTarget as HTMLImageElement).style.display = "none";
            }}
          />
        ) : (
          <>
            <b>{b.title[0]}</b>
            <small>{b.title}</small>
          </>
        )}
      </span>
      <span className={k === "lib" ? "lib-card-copy" : k + "-copy"}>
        <h2>{b.title}</h2>
        <p className={k === "lib" ? "lib-card-meta" : k + "-author"}>
          {b.author}
        </p>
        <p className={k === "lib" ? "lib-card-meta" : k + "-meta"}>
          {genre(b)} ·{" "}
          {b.pending
            ? "Chưa có chương"
            : format(b.total ?? b.chapters?.length ?? 0) + " chương"}{" "}
          {(b.sourceCount ?? 0) > 1 && (
            <span className={k + "-badge"}>{b.sourceCount} nguồn</span>
          )}{" "}
          {b.audioCount > 0 && <span className={k + "-badge"}>Có audio</span>}
        </p>
        {b.description && (
          <p className={k === "lib" ? "lib-card-desc" : k + "-desc"}>
            {b.description}
          </p>
        )}
        {k === "search" && b.latest && (
          <p className="search-foot">{b.latest}</p>
        )}
      </span>
      {k === "search" && <span className="search-read">Đọc ngay</span>}
    </a>
  );
}

const boards = {
  pick: "Bảng đề cử",
  reads: "Bảng lượt đọc",
  chapters: "Bảng nhiều chương",
  audio: "Bảng có audio",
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
  const list = data.filter(
    (b) =>
      (filter === "all" || filter === genre(b)) &&
      (board !== "audio" || b.audioCount > 0),
  );
  const key =
    board === "audio" ? "audioCount" : board === "chapters" ? "total" : "reads";
  list.sort((a, b) => b[key] - a[key]);
  function select(id: string, g: string) {
    change(id);
    set(g);
    history.replaceState(
      null,
      "",
      "?" + new URLSearchParams({ board: id, genre: g }),
    );
  }
  return (
    <main className="rank-main">
      <div className="rank-container">
        <aside className="rank-sidebar">
          <nav id="rankBoards">
            {Object.entries(boards).map(([id, name]) => (
              <div
                key={id}
                className={"rank-group" + (board === id ? " is-open" : "")}
              >
                <button
                  className="rank-group-head"
                  onClick={() => select(id, "all")}
                  aria-expanded={board === id}
                >
                  {name}
                  <span className="rank-chevron" />
                </button>
                <div className="rank-genres">
                  {choices.map((g) => (
                    <button
                      key={g}
                      className={
                        "rank-genre" + (g === filter ? " is-active" : "")
                      }
                      onClick={() => select(id, g)}
                    >
                      {g === "all" ? "Tất cả" : g}
                    </button>
                  ))}
                </div>
              </div>
            ))}
          </nav>
        </aside>
        <section className="rank-panel">
          <div className="rank-panel-head">
            <h1 className="rank-title" id="rankTitle">
              {boards[board as keyof typeof boards] || boards.pick}
            </h1>
            <p className="rank-note">
              {filter === "all" ? "Tất cả thể loại" : filter}
            </p>
          </div>
          <div className="rank-list" id="rankList">
            {error ? (
              <p style={{ padding: "24px 0", color: "#b91c1c" }}>{error}</p>
            ) : list.length === 0 ? (
              <p style={{ padding: "32px 0", color: "#6b7280" }}>
                Chưa có truyện nào trong bảng xếp hạng này.{" "}
                <a href="/thu-vien" style={{ color: "#ed642a", fontWeight: 600 }}>
                  Khám phá thư viện ›
                </a>
              </p>
            ) : (
              list.map((b, i) => (
                <Card key={b.id} kind="rank" index={i} book={b} />
              ))
            )}
          </div>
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
    const list = query && !looksLikeNovelUrl(query)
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
    <>
      <form
        id="searchForm"
        className="search-box"
        role="search"
        onSubmit={(e) => {
          e.preventDefault();
          void submit(text);
        }}
      >
        <span className="search-box-icon" />
        <input
          type="search"
          autoComplete="off"
          id="bigSearchInput"
          aria-label="Tìm truyện hoặc dán link truyện Trung"
          value={text}
          placeholder="Nhập tên truyện, tác giả hoặc dán link truyện Trung (PTWXZ, Qimao, Tadu, Zongheng…)"
          onChange={(e) => {
            set(e.target.value);
            setEmbedError("");
            toggle(true);
          }}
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
              onClick={() => void submit(v)}
            >
              {v}
            </button>
          ))}
        </div>
      </form>
      {isUrl && !embedError && (
        <p style={{ marginTop: 8, fontSize: 12.5, color: "#1f5e4d" }}>
          Phát hiện liên kết truyện Trung — bấm <b>Nhúng truyện</b> (hoặc Enter) để tự động lấy metadata & mở trang đọc ngay.
        </p>
      )}
      {embedError && (
        <p style={{ marginTop: 8, fontSize: 12.5, color: "#b91c1c" }} role="alert">
          {embedError}
        </p>
      )}
      {!!recent.length && (
        <div className="search-recent">
          <div className="sr-head">
            Tìm gần đây
            <button
              className="sr-clear"
              onClick={() => {
                remember([]);
                localStorage.removeItem("thongtha-search-recent");
              }}
            >
              Xóa hết
            </button>
          </div>
          <div className="sr-chips">
            {recent.map((v) => (
              <button key={v} className="sr-chip" onClick={() => void submit(v)}>
                {v}
              </button>
            ))}
          </div>
        </div>
      )}
    </>
  );
}

export function Catalog({ search = false }: { search?: boolean }) {
  const [params, set] = useState(new URLSearchParams()),
    [expanded, toggle] = useState(false);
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
  function pills(key: string, label: string, options: string[][]) {
    return (
      <div className={k + "-filter-row"}>
        <span className={k + "-filter-label"}>{label}</span>
        <div className={k + "-filter-options"}>
          {options.map(([v, name]) => (
            <button
              key={v}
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
  const filters = (
    <div
      id={search ? "filterPanel" : "libFilters"}
      hidden={search && !expanded}
      className={search ? "search-filter-panel" : "lib-filters"}
    >
      {pills("genre", "Thể loại", [
        ["all", "Tất cả"],
        ...genres.map((g) => [g, g]),
      ])}
      {pills("format", "Hình thức", [
        ["all", "Tất cả"],
        ["ready", "Đọc được"],
        ["audio", "Có audio"],
        ["text", "Chỉ đọc chữ"],
      ])}
      {pills("size", "Số chương", [
        ["all", "Tất cả"],
        ["short", "Dưới 10 chương"],
        ["mid", "10–100 chương"],
        ["long", "Trên 100 chương"],
      ])}
    </div>
  );
  return (
    <main className={k + "-main"}>
      <div className={search ? "search-card" : "lib-container"}>
        {search ? (
          <SearchBox
            query={params.get("q") || ""}
            onSearch={(q) => change("q", q)}
          />
        ) : (
          <>
            <h1 className="lib-title">Thư viện truyện</h1>
            {filters}
          </>
        )}
        <div className={search ? "search-tabs" : "lib-sortbar"}>
          <span
            className={search ? "" : "lib-sort-tabs"}
            id={search ? "searchSortTabs" : "libSortTabs"}
          >
            {[
              ["pick", "Đề cử"],
              ["chapters", "Nhiều chương"],
              ["az", "Tên A–Z"],
            ].map(([v, label]) => (
              <button
                key={v}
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
          {search ? (
            <button
              id="filterToggle"
              className="search-filter-toggle"
              onClick={() => toggle(!expanded)}
              aria-expanded={expanded}
            >
              Lọc
            </button>
          ) : (
            <p className="lib-count" id="libCount">
              {format(total)} truyện
            </p>
          )}
        </div>
        {search && (
          <>
            {filters}
            <p className="search-count" id="searchCount">
              {format(total)} kết quả
            </p>
          </>
        )}
        <div
          className={search ? "search-list" : "lib-grid"}
          id={search ? "searchList" : "libGrid"}
        >
          {error ||
            (!data && !samples
              ? "Đang tải…"
              : !items.length
                ? "Không tìm thấy truyện."
                : items.map((b, i) => (
                    <Card kind={k} key={b.id} index={i} book={b} />
                  )))}
        </div>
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
                className={k + "-page-btn" + (n === page ? " is-active" : "")}
                onClick={() => change("page", String(n))}
              >
                {n}
              </button>
            ))}
        </nav>
      </div>
    </main>
  );
}
