import { useState } from "react";
import {
  type Book,
  type Chapter,
  type NovelSource,
  type Position,
  chapterLabel,
  format,
  formatCh,
  formatChLong,
  genre,
  isPrologue,
} from "../../lib/api";
import { BookCover } from "../BookCover/BookCover";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileFooter } from "../MobileShell/MobileFooter";
import "../MobileShell/mobileInner.css";

type MobileBookViewProps = {
  id: string;
  isNumeric: boolean;
  book?: Book;
  error?: string;
  sources: NovelSource[];
  activeSid: number;
  selectSource: (sid: number) => void;
  sourceShortCode: (s: { provider?: string; name?: string }, idx: number) => string;
  healthBadge: (h: string) => string;
  pos?: Position;
  isSaved: boolean;
  shelfBusy: boolean;
  shelfMsg: string;
  toggleShelf: () => void;
  firstReadHref: string;
  chapters: Chapter[];
  matches: Chapter[];
  groups: Chapter[][];
  hasLast: boolean;
  tocHydrating?: boolean;
  synHydrating?: boolean;
  displayNum: (c: Chapter) => number;
  chapterHref: (seq: number) => string;
  query: string;
  onSearch: (q: string) => void;
  reverse: boolean;
  onToggleReverse: () => void;
  onRefreshToc: () => void;
  rawSynopsis: string;
  activeViSynopsis: string;
  showRawSynopsis: boolean;
  synBusy: boolean;
  onToggleRawSynopsis: () => void;
  authorName: string;
  sameAuthorBooks: Book[];
};

export function MobileBookView({
  id,
  isNumeric,
  book: b,
  error,
  sources,
  activeSid,
  selectSource,
  sourceShortCode,
  healthBadge,
  pos,
  isSaved,
  shelfBusy,
  shelfMsg,
  toggleShelf,
  firstReadHref,
  chapters,
  matches,
  groups,
  hasLast,
  tocHydrating,
  synHydrating,
  displayNum,
  chapterHref,
  query,
  onSearch,
  reverse,
  onToggleReverse,
  onRefreshToc,
  rawSynopsis,
  activeViSynopsis,
  showRawSynopsis,
  synBusy,
  onToggleRawSynopsis,
  authorName,
  sameAuthorBooks,
}: MobileBookViewProps) {
  const [synExpanded, setSynExpanded] = useState(false);
  const [sourcesExpanded, setSourcesExpanded] = useState(false);

  const visibleSources = (() => {
    if (sourcesExpanded || sources.length <= 9) return sources;
    const head = sources.slice(0, 9);
    if (activeSid && !head.some((s) => s.id === activeSid)) {
      const cur = sources.find((s) => s.id === activeSid);
      if (cur) return [cur, ...head.slice(0, 8)];
    }
    return head;
  })();

  const synopsisText =
    activeViSynopsis ||
    rawSynopsis ||
    (synHydrating
      ? "Đang tải giới thiệu tạm thời từ nguồn mở…"
      : "Trang này không lưu trữ văn án hay ảnh bìa trên máy chủ. Văn án chỉ được tải tạm qua RAM khi nguồn mở phản hồi và tự động dịch cục bộ trên trình duyệt của bạn.");
  const isLongSynopsis = synopsisText.length > 180;

  return (
    <div className="qmi-page qmi-book-page">
      <MobileSubHeader title={b?.title || "Chi tiết truyện"} showSearch />

      <main>
        {!b ? (
          error ? (
            <div className="qmi-card qmi-empty">
              <p style={{ color: "var(--qmi-red)", marginBottom: 12 }}>
                {error}
              </p>
              <button
                type="button"
                className="qmi-btn-primary"
                onClick={() => location.reload()}
              >
                Thử tải lại
              </button>
            </div>
          ) : (
            <div className="qmi-card qmi-card-pad" aria-label="Đang tải truyện">
              <div className="qmi-bd-hero">
                <div
                  className="qmi-sk"
                  style={{ width: 92, height: 124, borderRadius: 8 }}
                />
                <div
                  style={{ display: "grid", gap: 10, alignContent: "start" }}
                >
                  <div className="qmi-sk" style={{ height: 20, width: "90%" }} />
                  <div className="qmi-sk" style={{ height: 14, width: "58%" }} />
                  <div className="qmi-sk" style={{ height: 22, width: "74%" }} />
                </div>
              </div>
              <div
                className="qmi-sk"
                style={{ height: 42, marginTop: 14, borderRadius: 999 }}
              />
            </div>
          )
        ) : (
          <>
            {/* 1. Book Hero Card */}
            <section className="qmi-card qmi-card-pad" aria-label="Thông tin truyện">
              <div className="qmi-bd-hero">
                <div className="qmi-bd-cover">
                  <BookCover
                    title={b.title}
                    author={b.author}
                    genre={b.genre}
                    coverUrl={b.cover}
                  />
                </div>
                <div className="qmi-bd-info">
                  <h2 className="qmi-bd-title">{b.title}</h2>
                  <a
                    href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
                    className="qmi-bd-author"
                  >
                    <span>{b.author || "Đang cập nhật"}</span>
                    <span aria-hidden="true">›</span>
                  </a>
                  {b.originalTitle && (
                    <p className="qmi-bd-orig">{b.originalTitle}</p>
                  )}
                  <div className="qmi-bd-tags">
                    {genre(b) && (
                      <a
                        href={
                          "/thu-vien?genre=" + encodeURIComponent(genre(b))
                        }
                        className="qmi-tag"
                      >
                        {genre(b).split(",")[0].trim()}
                      </a>
                    )}
                    {b.status && (
                      <span
                        className={
                          "qmi-tag" +
                          (b.status === "Hoàn thành" ? " is-done" : "")
                        }
                      >
                        {b.status}
                      </span>
                    )}
                    {sources.length > 1 && (
                      <span className="qmi-tag is-src">
                        {sources.length} nguồn
                      </span>
                    )}
                  </div>
                </div>
              </div>

              {/* 3-Column Metrics */}
              <div className="qmi-bd-stats">
                <div>
                  <strong>{formatCh(chapters.length || b.total)}</strong>
                  <span>Chương</span>
                </div>
                <div>
                  <strong>{format(b.reads || 0)}</strong>
                  <span>Lượt đọc</span>
                </div>
                <div>
                  <strong>{sources.length || 1}</strong>
                  <span>Nguồn mở</span>
                </div>
              </div>

              {/* 4 Pastel Squircle Action Icons (Homepage QuickNav style) */}
              {b.rightsBlocked ? (
                <>
                  <div className="qmi-bd-blocked" role="alert">
                    {/bộ lọc|an toàn|chủ quyền|18\+/i.test(b.rightsHolder || "")
                      ? "Tác phẩm đã bị gỡ bỏ do vi phạm tiêu chuẩn nội dung."
                      : `Tác phẩm đang hạn chế truy cập theo yêu cầu bản quyền${b.rightsHolder ? ` (${b.rightsHolder})` : ""}.`}
                    {b.officialUrl && (
                      <a
                        href={b.officialUrl}
                        target="_blank"
                        rel="noreferrer"
                        className="qmi-bd-official"
                      >
                        Đọc tại kênh chính thức →
                      </a>
                    )}
                  </div>
                  <div className="qmi-bd-sq-grid is-single">
                    <a
                      href={`/lien-he?novel=${encodeURIComponent(id)}&title=${encodeURIComponent(b.title || "")}`}
                      className="qmi-bd-sq-btn"
                    >
                      <span className="qmi-bd-sq-ico is-coral" aria-hidden="true">
                        <svg viewBox="0 0 32 32" fill="none">
                          <defs>
                            <linearGradient id="qmi-g-coral-blk" x1="8" y1="6" x2="25" y2="25" gradientUnits="userSpaceOnUse">
                              <stop stopColor="#FF9B6A" />
                              <stop offset="1" stopColor="#F05638" />
                            </linearGradient>
                          </defs>
                          <path d="M9.5 6.5v19" stroke="#F05638" strokeWidth="2.4" strokeLinecap="round" />
                          <path d="M10.5 7.5h12.2a1 1 0 0 1 .84 1.54L21.3 12.5l2.24 3.46a1 1 0 0 1-.84 1.54H10.5v-10Z" fill="url(#qmi-g-coral-blk)" />
                        </svg>
                      </span>
                      <span>Báo cáo</span>
                    </a>
                  </div>
                </>
              ) : (
                <div className="qmi-bd-sq-grid">
                  {hasLast && (
                    <a href={firstReadHref} className="qmi-bd-sq-btn is-primary">
                      <span className="qmi-bd-sq-ico is-pink" aria-hidden="true">
                        <svg viewBox="0 0 32 32" fill="none">
                          <defs>
                            <linearGradient id="qmi-g-read" x1="6" y1="6" x2="26" y2="26" gradientUnits="userSpaceOnUse">
                              <stop stopColor="#FF7585" />
                              <stop offset="1" stopColor="#EE3E54" />
                            </linearGradient>
                          </defs>
                          <path
                            d="M6.5 8.5A2.5 2.5 0 0 1 9 6h5.5a3 3 0 0 1 1.5.4A3 3 0 0 1 17.5 6H23a2.5 2.5 0 0 1 2.5 2.5v14A2.5 2.5 0 0 1 23 25h-5.2c-.8 0-1.45.4-1.8.95-.35-.55-1-.95-1.8-.95H9a2.5 2.5 0 0 1-2.5-2.5v-14Z"
                            fill="url(#qmi-g-read)"
                          />
                          <path d="M16 9.5v12.5" stroke="#fff" strokeWidth="1.8" strokeLinecap="round" opacity="0.85" />
                        </svg>
                      </span>
                      <span>
                        {pos?.seq ? `Đọc Ch. ${format(pos.seq)}` : "Đọc ngay"}
                      </span>
                    </a>
                  )}
                  {isNumeric && (
                    <button
                      type="button"
                      className={
                        "qmi-bd-sq-btn" + (isSaved ? " is-saved" : "")
                      }
                      disabled={shelfBusy}
                      aria-pressed={isSaved}
                      onClick={toggleShelf}
                    >
                      <span className="qmi-bd-sq-ico is-amber" aria-hidden="true">
                        <svg viewBox="0 0 32 32" fill="none">
                          <defs>
                            <linearGradient id="qmi-g-save" x1="7" y1="5" x2="25" y2="27" gradientUnits="userSpaceOnUse">
                              <stop stopColor="#FFD26A" />
                              <stop offset="1" stopColor="#F59B23" />
                            </linearGradient>
                          </defs>
                          <path
                            d="M9.5 7.5A2.5 2.5 0 0 1 12 5h8a2.5 2.5 0 0 1 2.5 2.5v18.8a1 1 0 0 1-1.56.83L16 23.6l-4.94 3.53A1 1 0 0 1 9.5 26.3V7.5Z"
                            fill="url(#qmi-g-save)"
                          />
                          {isSaved ? (
                            <path d="m12.8 14 2.2 2.2 4.2-4.4" stroke="#fff" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
                          ) : (
                            <rect x="13" y="10.5" width="6" height="2" rx="1" fill="#fff" opacity="0.9" />
                          )}
                        </svg>
                      </span>
                      <span>{isSaved ? "Đã lưu" : "Lưu tủ"}</span>
                    </button>
                  )}
                  <a
                    href={`/truyen/${encodeURIComponent(id)}/chuong/1?local=1`}
                    className="qmi-bd-sq-btn"
                  >
                    <span className="qmi-bd-sq-ico is-blue" aria-hidden="true">
                      <svg viewBox="0 0 32 32" fill="none">
                        <defs>
                          <linearGradient id="qmi-g-txt" x1="7" y1="5" x2="25" y2="27" gradientUnits="userSpaceOnUse">
                            <stop stopColor="#77B1FF" />
                            <stop offset="1" stopColor="#4383F5" />
                          </linearGradient>
                        </defs>
                        <path
                          d="M9 5.5h9.2L24 11.3V24a2.5 2.5 0 0 1-2.5 2.5H9A2.5 2.5 0 0 1 6.5 24V8A2.5 2.5 0 0 1 9 5.5Z"
                          fill="url(#qmi-g-txt)"
                        />
                        <path d="M18 5.5V11a1 1 0 0 0 1 1h5" fill="#fff" opacity="0.45" />
                        <rect x="10.5" y="15.2" width="9.5" height="2" rx="1" fill="#fff" opacity="0.92" />
                        <rect x="10.5" y="19.2" width="6.5" height="2" rx="1" fill="#fff" opacity="0.86" />
                      </svg>
                    </span>
                    <span>Mở .TXT</span>
                  </a>
                  <a
                    href={`/lien-he?novel=${encodeURIComponent(id)}&title=${encodeURIComponent(b.title || "")}`}
                    className="qmi-bd-sq-btn"
                  >
                    <span className="qmi-bd-sq-ico is-purple" aria-hidden="true">
                      <svg viewBox="0 0 32 32" fill="none">
                        <defs>
                          <linearGradient id="qmi-g-flag" x1="8" y1="6" x2="25" y2="25" gradientUnits="userSpaceOnUse">
                            <stop stopColor="#A892FF" />
                            <stop offset="1" stopColor="#6E52F5" />
                          </linearGradient>
                        </defs>
                        <path d="M9.5 6.5v19" stroke="#6E52F5" strokeWidth="2.4" strokeLinecap="round" />
                        <path d="M10.5 7.5h12.2a1 1 0 0 1 .84 1.54L21.3 12.5l2.24 3.46a1 1 0 0 1-.84 1.54H10.5v-10Z" fill="url(#qmi-g-flag)" />
                      </svg>
                    </span>
                    <span>Báo cáo</span>
                  </a>
                </div>
              )}

              {shelfMsg && <p className="qmi-bd-msg">{shelfMsg}</p>}
            </section>

            {!b.rightsBlocked && (
              <>
                {/* 2. Synopsis Card (Auto-translated locally in browser Web Worker) */}
                <section
                  id="gioi-thieu"
                  className="qmi-card qmi-card-pad"
                  aria-label="Giới thiệu tác phẩm"
                >
                  <div className="qmi-bd-sec-head">
                    <h3>Giới thiệu</h3>
                    {rawSynopsis && (
                      <button
                        type="button"
                        className="qmi-bd-mini-btn"
                        aria-pressed={!synBusy && (showRawSynopsis || !activeViSynopsis)}
                        disabled={synBusy}
                        onClick={onToggleRawSynopsis}
                      >
                        {synBusy
                          ? "Đang dịch…"
                          : !showRawSynopsis && activeViSynopsis
                            ? "Nguyên văn"
                            : "Dịch cục bộ"}
                      </button>
                    )}
                  </div>
                  <p
                    id="synopsis"
                    className={
                      "qmi-bd-synopsis" +
                      (!synExpanded && isLongSynopsis ? " is-clamped" : "")
                    }
                  >
                    {synopsisText}
                  </p>
                  {isLongSynopsis && (
                    <button
                      type="button"
                      className="qmi-bd-expand"
                      onClick={() => setSynExpanded((v) => !v)}
                    >
                      {synExpanded ? "Thu gọn ▴" : "Xem thêm ▾"}
                    </button>
                  )}
                </section>

                {/* 3. Multi-Source Selector Card */}
                {sources.length > 0 && (
                  <section
                    id="nguon-truyen"
                    className="qmi-card qmi-card-pad"
                    aria-label="Nguồn đọc"
                  >
                    <div className="qmi-bd-sec-head">
                      <h3>
                        Nguồn truyện <span>({sources.length})</span>
                      </h3>
                      {sources.length > 9 && (
                        <button
                          type="button"
                          className="qmi-bd-mini-btn"
                          onClick={() => setSourcesExpanded((v) => !v)}
                        >
                          {sourcesExpanded
                            ? "Thu gọn ▴"
                            : `Xem thêm ${sources.length - 9} ▾`}
                        </button>
                      )}
                    </div>
                    <div className="qmi-bd-sources">
                      {visibleSources.map((s, idx) => {
                        const isCur = s.id === activeSid;
                        const badge = healthBadge(s.health);
                        return (
                          <button
                            key={s.id}
                            type="button"
                            className={
                              `qmi-bd-src is-${s.health}` +
                              (isCur ? " is-selected" : "")
                            }
                            aria-pressed={isCur}
                            onClick={() => selectSource(s.id)}
                          >
                            <span className="qmi-bd-dot" aria-hidden="true" />
                            <strong>{sourceShortCode(s, idx)}</strong>
                            {s.chapterCount > 0 && (
                              <small>({format(s.chapterCount)})</small>
                            )}
                            {badge && <em>{badge}</em>}
                          </button>
                        );
                      })}
                    </div>
                    {b.activeSource &&
                      (b.activeSource.health !== "active" ||
                        b.activeSource.tocError ||
                        b.activeSource.healthNote) && (
                        <p className="qmi-bd-src-note">
                          <strong>{b.activeSource.name}:</strong>{" "}
                          {b.activeSource.tocError || b.activeSource.healthNote}
                        </p>
                      )}
                  </section>
                )}

                {/* 4. TOC Card (500 chapters per collapsible group) */}
                <section
                  id="muc-luc"
                  className="qmi-card qmi-card-pad"
                  aria-label="Mục lục"
                >
                  <div className="qmi-bd-sec-head">
                    <h3>
                      Mục lục <span>· {formatChLong(chapters.length)}</span>
                    </h3>
                    <div className="qmi-bd-toc-btns">
                      {b.activeSource &&
                        (b.activeSource.health === "active" ||
                          b.activeSource.health === "vip_only") && (
                          <button
                            type="button"
                            className="qmi-bd-sq-mini is-blue"
                            aria-label="Làm mới mục lục"
                            title="Làm mới mục lục"
                            onClick={onRefreshToc}
                          >
                            <svg
                              viewBox="0 0 24 24"
                              width="16"
                              height="16"
                              fill="none"
                              stroke="url(#qmi-g-ref)"
                              strokeWidth="2.2"
                              strokeLinecap="round"
                              strokeLinejoin="round"
                              aria-hidden="true"
                            >
                              <defs>
                                <linearGradient id="qmi-g-ref" x1="3" y1="3" x2="21" y2="21" gradientUnits="userSpaceOnUse">
                                  <stop stopColor="#65A7FF" />
                                  <stop offset="1" stopColor="#3B7BF2" />
                                </linearGradient>
                              </defs>
                              <path d="M21 12a9 9 0 1 1-2.64-6.36" />
                              <path d="M21 3v6h-6" />
                            </svg>
                          </button>
                        )}
                      {chapters.length >= 2 && (
                        <button
                          type="button"
                          className={
                            "qmi-bd-sq-mini " + (reverse ? "is-pink" : "is-purple")
                          }
                          aria-pressed={reverse}
                          aria-label={reverse ? "Đang sắp mới nhất — bấm để xếp từ đầu" : "Đang xếp từ đầu — bấm để đảo mới nhất"}
                          title={reverse ? "Mới nhất ↓" : "Từ đầu ↑"}
                          onClick={onToggleReverse}
                        >
                          <svg
                            viewBox="0 0 24 24"
                            width="16"
                            height="16"
                            fill="none"
                            stroke={reverse ? "#EE3E54" : "#6E52F5"}
                            strokeWidth="2.2"
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            aria-hidden="true"
                          >
                            {reverse ? (
                              <>
                                <path d="M12 5v14" />
                                <path d="m7 14 5 5 5-5" />
                              </>
                            ) : (
                              <>
                                <path d="M12 19V5" />
                                <path d="m7 10 5-5 5 5" />
                              </>
                            )}
                          </svg>
                        </button>
                      )}
                    </div>
                  </div>

                  {chapters.length >= 2 && (
                    <div className="qmi-bd-toc-search">
                      <input
                        type="search"
                        value={query}
                        onChange={(e) => onSearch(e.target.value.trim())}
                        placeholder="Tìm số hoặc tên chương…"
                        aria-label="Tìm số hoặc tên chương"
                      />
                    </div>
                  )}

                  <div className="qmi-bd-groups">
                    {!matches.length ? (
                      <p className="qmi-empty" style={{ padding: "20px 8px" }}>
                        {query
                          ? "Không tìm thấy chương phù hợp."
                          : tocHydrating
                            ? `Đang đồng bộ danh sách ${formatChLong(b.bestTotal || b.total)} từ nguồn mở… (Bạn có thể nhấn Đọc ngay ở trên).`
                            : "Truyện này chưa có chương trên nguồn đang chọn."}
                      </p>
                    ) : (
                      groups.map((group, i) => (
                        <details
                          key={group[0].id}
                          className="qmi-bd-group"
                          open={i === 0}
                        >
                          <summary>
                            <span>
                              {isPrologue(group[0])
                                ? group.length > 1
                                  ? `Mở đầu & Ch. ${format(displayNum(group[1]))} – ${format(displayNum(group.at(-1)!))}`
                                  : group[0].title
                                : `Chương ${format(displayNum(group[0]))} – ${format(displayNum(group.at(-1)!))}`}
                            </span>
                            <small>{group.length} ch.</small>
                          </summary>
                          <ul className="qmi-bd-ch-list">
                            {group.map((c) => (
                              <li key={c.id}>
                                <a href={chapterHref(c.id)}>
                                  {chapterLabel(c)}
                                </a>
                              </li>
                            ))}
                          </ul>
                        </details>
                      ))
                    )}
                  </div>
                </section>
              </>
            )}

            {/* 5. Same Author Horizontal Strip */}
            {sameAuthorBooks.length > 0 && (
              <section
                className="qmi-card qmi-card-pad"
                aria-label="Truyện cùng tác giả"
              >
                <div className="qmi-bd-sec-head">
                  <h3>Truyện cùng tác giả</h3>
                  {authorName && (
                    <a
                      href={"/tim-kiem?q=" + encodeURIComponent(authorName)}
                      className="qmi-bd-more-link"
                    >
                      Xem tất cả ›
                    </a>
                  )}
                </div>
                <div className="qmi-bd-rel-strip">
                  {sameAuthorBooks.map((rb) => (
                    <a
                      key={rb.id}
                      href={"/truyen/" + rb.id}
                      className="qmi-bd-rel-card"
                    >
                      <span className="qmi-bd-rel-cover">
                        <BookCover
                          title={rb.title}
                          author={rb.author}
                          genre={rb.genre}
                          coverUrl={rb.cover}
                        />
                      </span>
                      <strong>{rb.title}</strong>
                      <small>{formatChLong(rb.total)}</small>
                    </a>
                  ))}
                </div>
              </section>
            )}
          </>
        )}
      </main>
      <MobileFooter />
    </div>
  );
}
