import { useEffect, useMemo, useState } from "react";
import {
  type Book,
  base,
  demo,
  format,
  formatCh,
  genre,
  local,
  useData,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { BookCover } from "../BookCover/BookCover";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import {
  MobileChapterSlider,
  formatChapterRange,
  parseChapterBounds,
} from "../MobileShell/MobileChapterSlider";
import "../MobileShell/mobileInner.css";

type Result = {
  page: number;
  pages: number;
  genres: string[];
  total: number;
  items: Book[];
};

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

export function MobileSearch() {
  const { tGenre } = useI18n();
  const [params, setParams] = useState(
    () =>
      new URLSearchParams(
        typeof window !== "undefined" ? window.location.search : "",
      ),
  );
  const [text, setText] = useState(() => params.get("q") || "");
  const [recent, setRecent] = useState<string[]>(() =>
    local<string[]>("thongtha-search-recent", []),
  );
  const [moreOpen, setMoreOpen] = useState(false);

  useEffect(() => {
    document.title = "Tìm nhanh · Thong Thả";
    const read = () => {
      const next = new URLSearchParams(location.search);
      setParams(next);
      setText(next.get("q") || "");
    };
    window.addEventListener("popstate", read);
    return () => window.removeEventListener("popstate", read);
  }, []);

  const commitParams = (p: URLSearchParams, scrollTop = false) => {
    history.pushState(null, "", location.pathname + (p.size ? "?" + p : ""));
    setParams(p);
    if (scrollTop) window.scrollTo({ top: 0, behavior: "smooth" });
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

  const runSearch = (raw: string) => {
    const q = raw.trim();
    setText(q);
    if (q) {
      const nextRecent = [q, ...recent.filter((x) => x !== q)].slice(0, 6);
      setRecent(nextRecent);
      try {
        localStorage.setItem(
          "thongtha-search-recent",
          JSON.stringify(nextRecent),
        );
      } catch {
        // ignore quota errors
      }
    }
    change("q", q);
  };

  const queryStr = useMemo(() => {
    const p = new URLSearchParams(params);
    if (!p.get("limit")) p.set("limit", "36");
    return p.toString();
  }, [params]);

  const { data, error } = useData<Result>(
    demo ? "" : base + "/api/library?" + queryStr,
  );

  const items = data?.items ?? [];
  const { page = 1, pages = 1, total = items.length, genres = [] } = data || {};
  const cleanGenres = genres.filter(
    (g) => !/quân sự|đam mỹ|quan trường/i.test(g),
  );

  const activeGenre = params.get("genre") || "all";
  const activeStatus = normalizeStatusParam(params.get("status"));
  const activeSort = params.get("sort") || "pick";
  const [minIdx, maxIdx] = parseChapterBounds(params);
  const chLabel = formatChapterRange(minIdx, maxIdx);
  const hasAdvanced =
    activeStatus !== "all" || chLabel !== "Tất cả" || activeSort !== "pick";

  const pageNums = [...new Set([1, page - 1, page, page + 1, pages])]
    .filter((n) => n >= 1 && n <= pages)
    .sort((a, b) => a - b);

  return (
    <div className="qmi-page">
      <MobileSubHeader title="Tìm nhanh" showSearch={false} />

      {/* Search Bar */}
      <div className="qmi-search-bar-wrap">
        <form
          className="qmi-search-form"
          role="search"
          onSubmit={(e) => {
            e.preventDefault();
            runSearch(text);
          }}
        >
          <div className="qmi-search-input-box">
            <span className="qmi-search-ico" aria-hidden="true">
              <svg
                viewBox="0 0 24 24"
                width="16"
                height="16"
                fill="none"
                stroke="currentColor"
                strokeWidth="2.1"
                strokeLinecap="round"
                strokeLinejoin="round"
              >
                <circle cx="11" cy="11" r="7" />
                <path d="m20 20-3.5-3.5" />
              </svg>
            </span>
            <input
              type="search"
              className="qmi-search-input"
              value={text}
              onChange={(e) => setText(e.target.value)}
              placeholder="Tìm tên truyện, tác giả…"
              aria-label="Tìm tên truyện hoặc tác giả"
              autoComplete="off"
            />
            {text && (
              <button
                type="button"
                className="qmi-search-clear"
                aria-label="Xóa từ khóa"
                onClick={() => runSearch("")}
              >
                ×
              </button>
            )}
          </div>
          <button type="submit" className="qmi-search-submit">
            Tìm
          </button>
        </form>

        {recent.length > 0 && (
          <div className="qmi-recent-row">
            <span>Gần đây:</span>
            {recent.map((q) => (
              <button
                key={q}
                type="button"
                className="qmi-recent-chip"
                onClick={() => runSearch(q)}
              >
                {q}
              </button>
            ))}
          </div>
        )}
      </div>

      <main>
        {/* Ảnh 5-inspired clean wrapped genre pills directly on canvas */}
        <div
          className="qmi-canvas-pills"
          role="group"
          aria-label="Lọc nhanh thể loại"
        >
          <button
            type="button"
            className={
              "qmi-canvas-pill" + (activeGenre === "all" ? " is-active" : "")
            }
            onClick={() => change("genre", "all")}
          >
            Tất cả
          </button>
          {cleanGenres.map((g) => (
            <button
              key={g}
              type="button"
              className={
                "qmi-canvas-pill" + (activeGenre === g ? " is-active" : "")
              }
              onClick={() => change("genre", g)}
            >
              {tGenre(g)}
            </button>
          ))}
        </div>

        {/* Result Count & Collapsible Advanced Filter Toggle */}
        <div className="qmi-meta-bar">
          <span>
            {params.get("q") ? `“${params.get("q")}” · ` : ""}
            <strong style={{ color: "var(--qmi-text)" }}>
              {format(total)}
            </strong>{" "}
            truyện
          </span>
          <button
            type="button"
            className={
              "qmi-filter-toggle" + (hasAdvanced ? " has-active" : "")
            }
            aria-expanded={moreOpen}
            onClick={() => setMoreOpen((v) => !v)}
          >
            <svg
              viewBox="0 0 24 24"
              width="13"
              height="13"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.1"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <path d="M4 6h16M7 12h10M10 18h4" />
            </svg>
            <span>{moreOpen ? "Ẩn bộ lọc" : "Lọc thêm"}</span>
          </button>
        </div>

        {/* Expandable Advanced Filter Card (Trạng thái + Số chương slider + Sắp xếp) */}
        {moreOpen && (
          <section
            className="qmi-card qmi-card-pad"
            aria-label="Bộ lọc nâng cao"
          >
            <div className="qmi-filter-group">
              <div className="qmi-filter-title">
                <span>Trạng thái</span>
              </div>
              <div className="qmi-pill-wrap">
                {[
                  ["all", "Tất cả"],
                  ["completed", "Hoàn thành"],
                  ["ongoing", "Đang ra"],
                ].map(([v, label]) => (
                  <button
                    key={v}
                    type="button"
                    className={
                      "qmi-pill" + (activeStatus === v ? " is-active" : "")
                    }
                    onClick={() => change("status", v)}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>

            <div className="qmi-filter-group">
              <div className="qmi-filter-title">
                <span>Số chương</span>
              </div>
              <MobileChapterSlider
                params={params}
                onCommit={changeChapters}
              />
            </div>

            <div className="qmi-filter-group">
              <div className="qmi-filter-title">
                <span>Sắp xếp</span>
              </div>
              <div className="qmi-pill-wrap">
                {[
                  ["pick", "Đề cử"],
                  ["chapters", "Nhiều chương"],
                  ["views", "Lượt đọc"],
                  ["az", "Tên A–Z"],
                ].map(([v, label]) => (
                  <button
                    key={v}
                    type="button"
                    className={
                      "qmi-pill" + (activeSort === v ? " is-active" : "")
                    }
                    onClick={() => change("sort", v)}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>
          </section>
        )}

        {/* 3-Books-Per-Row Result Grid Card (User's explicit 3/row requirement) */}
        <section className="qmi-card" aria-label="Kết quả tìm nhanh">
          {error ? (
            <div className="qmi-empty">{error}</div>
          ) : !data ? (
            <div className="qmi-grid-3">
              {Array.from({ length: 12 }).map((_, i) => (
                <div key={i} className="qmi-grid-card" aria-hidden="true">
                  <div
                    className="qmi-sk"
                    style={{ width: "100%", aspectRatio: "3 / 4" }}
                  />
                  <div
                    className="qmi-sk"
                    style={{ height: 12, marginTop: 7, width: "90%" }}
                  />
                  <div
                    className="qmi-sk"
                    style={{ height: 10, marginTop: 5, width: "60%" }}
                  />
                </div>
              ))}
            </div>
          ) : items.length === 0 ? (
            <div className="qmi-empty">
              Không tìm thấy truyện phù hợp. Hãy thử từ khóa hoặc bộ lọc khác.
            </div>
          ) : (
            <div className="qmi-grid-3">
              {items.map((b) => {
                const primaryGenre = genre(b).split(",")[0].trim() || "Khác";
                const done = b.status === "Hoàn thành";
                return (
                  <article key={b.id} className="qmi-grid-card">
                    <a
                      href={"/truyen/" + b.id}
                      className="qmi-grid-cover-wrap"
                    >
                      <BookCover
                        title={b.title}
                        author={b.author}
                        genre={b.genre}
                        coverUrl={b.cover}
                      />
                      <span className="qmi-grid-ch">
                        {formatCh(b.total)} ch.
                      </span>
                    </a>
                    <a
                      href={"/truyen/" + b.id}
                      className="qmi-grid-title"
                      title={b.title}
                    >
                      {b.title}
                    </a>
                    <span className="qmi-grid-author">
                      {b.author || "Đang cập nhật"}
                    </span>
                    <div className="qmi-grid-tags">
                      <span className="qmi-tag">{primaryGenre}</span>
                      {done && <span className="qmi-tag is-done">Full</span>}
                    </div>
                  </article>
                );
              })}
            </div>
          )}
        </section>

        {/* Pagination */}
        {pages > 1 && (
          <nav className="qmi-pager" aria-label="Phân trang">
            <button
              type="button"
              className="qmi-page-btn"
              disabled={page <= 1}
              onClick={() => change("page", String(Math.max(1, page - 1)))}
            >
              ‹ Trước
            </button>
            {pageNums.map((n, idx) => (
              <span key={n} style={{ display: "inline-flex", gap: 6 }}>
                {idx > 0 && n - pageNums[idx - 1] > 1 && (
                  <span style={{ alignSelf: "center", color: "#9da2ab" }}>
                    …
                  </span>
                )}
                <button
                  type="button"
                  className={
                    "qmi-page-btn" + (n === page ? " is-active" : "")
                  }
                  aria-current={n === page ? "page" : undefined}
                  onClick={() => change("page", String(n))}
                >
                  {n}
                </button>
              </span>
            ))}
            <button
              type="button"
              className="qmi-page-btn"
              disabled={page >= pages}
              onClick={() => change("page", String(Math.min(pages, page + 1)))}
            >
              Sau ›
            </button>
          </nav>
        )}
      </main>
    </div>
  );
}
