import { useEffect, useMemo, useState } from "react";
import {
  type Book,
  base,
  demo,
  format,
  formatChLong,
  genre,
  useData,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { BookCover } from "../BookCover/BookCover";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileChapterSlider } from "../MobileShell/MobileChapterSlider";
import "../MobileShell/mobileInner.css";

type Result = {
  page: number;
  pages: number;
  genres: string[];
  total: number;
  items: Book[];
};

type StatsData = {
  total?: number;
  completed?: number;
  genres?: Record<string, number>;
};

const FEATURED_GENRE_TILES = [
  { label: "Huyền huyễn", slug: "Huyền huyễn" },
  { label: "Tiên hiệp", slug: "Võ hiệp, tiên hiệp" },
  { label: "Đô thị", slug: "Đô thị" },
  { label: "Ngôn tình", slug: "Ngôn tình" },
  { label: "Đồng nhân", slug: "Đồng nhân" },
  { label: "Khoa huyễn", slug: "Khoa học viễn tưởng" },
  { label: "Võng du", slug: "Võng du" },
];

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

function shortCount(n?: number) {
  if (!n) return "";
  if (n >= 10000) return `${Math.round(n / 1000)}k truyện`;
  return `${format(n)} truyện`;
}

export function MobileLibrary() {
  const { tGenre } = useI18n();
  const [params, setParams] = useState(
    () =>
      new URLSearchParams(
        typeof window !== "undefined" ? window.location.search : "",
      ),
  );
  const [filtersOpen, setFiltersOpen] = useState(true);

  useEffect(() => {
    const read = () => setParams(new URLSearchParams(location.search));
    window.addEventListener("popstate", read);
    return () => window.removeEventListener("popstate", read);
  }, []);

  const activeStatus = normalizeStatusParam(params.get("status"));
  const activeGenre = params.get("genre") || "all";
  const activeSort = params.get("sort") || "pick";
  const isCompletedPage = activeStatus === "completed";

  useEffect(() => {
    document.title = isCompletedPage
      ? "Truyện hoàn thành · Thong Thả"
      : "Thư viện truyện · Thong Thả";
  }, [isCompletedPage]);

  const commitParams = (p: URLSearchParams, scrollTop = false) => {
    history.pushState(null, "", location.pathname + (p.size ? "?" + p : ""));
    setParams(p);
    window.dispatchEvent(new Event("thongtha-url-change"));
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

  const queryStr = useMemo(() => params.toString(), [params]);
  const { data, error } = useData<Result>(
    demo ? "" : base + "/api/library?" + queryStr,
  );
  const { data: stats } = useData<StatsData>(demo ? "" : base + "/api/stats");

  const items = data?.items ?? [];
  const { page = 1, pages = 1, total = items.length, genres = [] } = data || {};
  const cleanGenres = genres.filter(
    (g) => !/quân sự|đam mỹ|quan trường/i.test(g),
  );

  const pageNums = [...new Set([1, page - 1, page, page + 1, pages])]
    .filter((n) => n >= 1 && n <= pages)
    .sort((a, b) => a - b);

  return (
    <div className="qmi-page">
      <MobileSubHeader
        title={isCompletedPage ? "Truyện hoàn thành" : "Thư viện truyện"}
        showSearch
      />

      <main>
        {/* Genre Showcase Tiles Card (Ảnh 2 "热门标签" style) */}
        <section
          className="qmi-card qmi-card-pad"
          aria-label="Thể loại nổi bật"
        >
          <div className="qmi-sec-head">
            <h2>Khám phá thể loại</h2>
            <span>
              {stats?.total ? `${format(stats.total)} tác phẩm` : "Đa nguồn"}
            </span>
          </div>
          <div className="qmi-genre-tiles">
            {FEATURED_GENRE_TILES.map((item, i) => {
              const cnt = stats?.genres?.[item.slug];
              const active = activeGenre === item.slug;
              return (
                <button
                  key={item.slug}
                  type="button"
                  className={
                    `qmi-genre-tile t${i % 7}` + (active ? " is-active" : "")
                  }
                  onClick={() => change("genre", active ? "all" : item.slug)}
                >
                  <strong>{item.label}</strong>
                  <small>{shortCount(cnt) || "Xem ngay"}</small>
                </button>
              );
            })}
          </div>
        </section>

        {/* Filter Card (Trạng thái + Thể loại + Số chương dual slider) */}
        <section className="qmi-card qmi-card-pad" aria-label="Bộ lọc thư viện">
          <div className="qmi-filter-group">
            <div className="qmi-filter-title">
              <span>Trạng thái</span>
              <button
                type="button"
                className="tt-ch-reset"
                onClick={() => setFiltersOpen((v) => !v)}
              >
                {filtersOpen ? "Thu gọn" : "Mở rộng lọc"}
              </button>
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

          {filtersOpen && (
            <>
              <div className="qmi-filter-group">
                <div className="qmi-filter-title">
                  <span>Thể loại</span>
                </div>
                <div className="qmi-pill-wrap">
                  <button
                    type="button"
                    className={
                      "qmi-pill" + (activeGenre === "all" ? " is-active" : "")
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
                        "qmi-pill" + (activeGenre === g ? " is-active" : "")
                      }
                      onClick={() => change("genre", g)}
                    >
                      {tGenre(g)}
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
            </>
          )}
        </section>

        {/* Results Card (Sort bar + Ảnh 4 clean horizontal book rows) */}
        <section className="qmi-card" aria-label="Danh sách truyện">
          <div className="qmi-sort-row">
            <div className="qmi-sort-tabs">
              {[
                ["pick", "Đề cử"],
                ["chapters", "Nhiều chương"],
                ["az", "Tên A–Z"],
              ].map(([v, label]) => (
                <button
                  key={v}
                  type="button"
                  className={
                    "qmi-sort-btn" + (activeSort === v ? " is-active" : "")
                  }
                  onClick={() => change("sort", v)}
                >
                  {label}
                </button>
              ))}
            </div>
            <span className="qmi-count">
              <strong>{format(total)}</strong> truyện
            </span>
          </div>

          {error ? (
            <div className="qmi-empty">{error}</div>
          ) : !data ? (
            <div className="qmi-book-list">
              {Array.from({ length: 6 }).map((_, i) => (
                <div key={i} className="qmi-sk-row" aria-hidden="true">
                  <div className="qmi-sk" style={{ width: 66, height: 88 }} />
                  <div
                    style={{ display: "grid", gap: 8, alignContent: "center" }}
                  >
                    <div
                      className="qmi-sk"
                      style={{ height: 15, width: "80%" }}
                    />
                    <div
                      className="qmi-sk"
                      style={{ height: 12, width: "62%" }}
                    />
                    <div
                      className="qmi-sk"
                      style={{ height: 12, width: "45%" }}
                    />
                  </div>
                </div>
              ))}
            </div>
          ) : items.length === 0 ? (
            <div className="qmi-empty">
              Không tìm thấy truyện phù hợp bộ lọc này.
            </div>
          ) : (
            <div className="qmi-book-list">
              {items.map((b) => {
                const primaryGenre = genre(b).split(",")[0].trim() || "Khác";
                const done = b.status === "Hoàn thành";
                return (
                  <a
                    key={b.id}
                    href={"/truyen/" + b.id}
                    className="qmi-book-row"
                  >
                    <span className="qmi-book-cover">
                      <BookCover
                        title={b.title}
                        author={b.author}
                        genre={b.genre}
                        coverUrl={b.cover}
                      />
                    </span>
                    <div className="qmi-book-info">
                      <h3 className="qmi-book-title">{b.title}</h3>
                      <p className="qmi-book-desc">
                        {formatChLong(b.total)} · {genre(b)}
                      </p>
                      <div className="qmi-book-foot">
                        <span className="qmi-book-author">
                          {b.author || "Đang cập nhật"}
                        </span>
                        <div className="qmi-book-tags">
                          <span className="qmi-tag">{primaryGenre}</span>
                          <span
                            className={"qmi-tag" + (done ? " is-done" : "")}
                          >
                            {b.status || "Đang ra"}
                          </span>
                        </div>
                      </div>
                    </div>
                  </a>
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
                  className={"qmi-page-btn" + (n === page ? " is-active" : "")}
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
