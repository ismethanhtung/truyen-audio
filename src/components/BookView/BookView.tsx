import { useState, useEffect } from "react";
import {
  type Book,
  type Chapter,
  base,
  cover,
  genre,
  chapterLabel,
  isPrologue,
  norm,
  useData,
  usePositions,
  savePosition,
  format,
  demo,
} from "../../lib/api";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import type { PageProps } from "../../App";
import "./book.css";

const editorialSynopsis: Readonly<Record<string, string>> = Object.freeze({
  txt9206:
    "Tiêu Viêm từng là thiên tài của Tiêu gia, cho đến khi tu vi tụt dốc không rõ lý do. Sau khi lời hôn ước bị hủy, cậu gặp Dược Lão, một luyện dược sư ẩn trong chiếc nhẫn mẹ để lại. Từ đó, Tiêu Viêm vừa học luyện dược, vừa truy tìm những ngọn dị hỏa để giành lại thực lực và tự định đoạt con đường của mình.",
  txt7002:
    "Sau khi chuyển sinh đến Đấu La Đại Lục, Đường Tam lớn lên trong một thế giới nơi mỗi người thức tỉnh một võ hồn. Võ hồn tưởng chừng tầm thường không ngăn cậu gia nhập học viện Sử Lai Khắc, kết bạn với Tiểu Vũ và cùng đồng đội rèn luyện. Khi thân thế dần hé lộ, hành trình trở thành hồn sư của Đường Tam cũng cuốn cậu vào cuộc đối đầu với Võ Hồn Điện.",
});

export function BookView({ active }: PageProps) {
  const [id, setId] = useState(""),
    [sourceId, setSourceId] = useState<number>(0),
    [refreshTick, setRefreshTick] = useState(0),
    [query, search] = useState(""),
    [reverse, sort] = useState(false),
    [copied, copy] = useState(false),
    [coverBroken, setCoverBroken] = useState(false),
    [shelfBusy, setShelfBusy] = useState(false),
    [shelfMsg, setShelfMsg] = useState("");

  useEffect(() => {
    setId(location.pathname.split("/")[2]);
    const s = Number(new URLSearchParams(location.search).get("source") || 0);
    if (s > 0) setSourceId(s);
  }, []);

  const isNumeric = /^\d+$/.test(id);
  const bookUrl = (() => {
    if (!id || demo) return "";
    if (!isNumeric) return base + "/api/library/" + id;
    const qs = new URLSearchParams();
    if (sourceId > 0) qs.set("source", String(sourceId));
    if (refreshTick > 0) {
      qs.set("refresh", "1");
      qs.set("t", String(refreshTick));
    }
    const qStr = qs.toString();
    return base + "/api/books/" + id + (qStr ? "?" + qStr : "");
  })();

  const { data: b, error } = useData<Book>(bookUrl);
  const { data: related = [] } = useData<Book[]>(
    isNumeric && !demo ? base + "/api/books/" + id + "/related" : "",
  );
  const { items: positions, set: setPositions } = usePositions();
  const numericId = isNumeric ? Number(id) : 0;
  const pos = numericId
    ? positions.find((p) => p.story === numericId)
    : undefined;
  const isSaved = !!pos?.saved;

  function selectSource(sid: number) {
    setSourceId(sid);
    setRefreshTick(0);
    const u = new URL(location.href);
    u.searchParams.set("source", String(sid));
    history.replaceState(null, "", u.pathname + u.search);
  }

  const activeSid = sourceId || b?.activeSourceId || 0;
  const sources = b?.sources || [];
  const healthBadge = (h: string) => {
    switch (h) {
      case "vip_only":
        return "VIP";
      case "blocked":
        return "Chặn bot";
      case "dead":
        return "Nguồn chết";
      case "mismatch":
        return "Sai ID";
      default:
        return "";
    }
  };

  async function toggleShelf() {
    if (!numericId || shelfBusy) return;
    setShelfBusy(true);
    setShelfMsg("");
    try {
      const next = !isSaved;
      setPositions(await savePosition({ story: numericId, saved: next }));
      setShelfMsg(next ? "Đã lưu vào tủ truyện." : "Đã bỏ khỏi tủ truyện.");
    } catch {
      setShelfMsg("Không thể cập nhật tủ truyện.");
    } finally {
      setShelfBusy(false);
    }
  }

  useEffect(() => {
    setCoverBroken(false);
    if (b?.canonicalId) location.replace("/truyen/" + b.canonicalId);
    else if (b?.title) document.title = b.title + " · Thong Thả";
    else if (demo) location.replace("/test/ben-ke/");
  }, [b]);

  const chapters = b?.chapters || [],
    last = chapters.at(-1);
  const href = (seq: number) =>
    "/truyen/" + id + "/chuong/" + seq + (activeSid ? "?source=" + activeSid : "");
  const number = /^\d+$/.test(query);
  let matches = chapters.filter((c) =>
    number
      ? Number(c.source_number || c.id) === Number(query)
      : norm(c.title).includes(norm(query)),
  );
  if (number && !matches.length)
    matches = chapters.filter((c) => c.id === Number(query));
  if (reverse) matches = [...matches].reverse();
  const hasPrologue = chapters.length > 0 && isPrologue(chapters[0]);
  const displayNum = (c: Chapter) =>
    hasPrologue ? Math.max(1, c.id - 1) : c.id;
  const groups = Array.from(
    { length: Math.ceil(matches.length / 100) },
    (_, i) => matches.slice(i * 100, i * 100 + 100),
  );
  const coverSrc = !coverBroken && b ? cover(b) : "";

  return (
    <div className="qd-book-page">
      <Topbar page="library" active={active} />
      <main id="main" className="qd-bwrap" tabIndex={-1}>
        {!b ? (
          <p className="page-state" role="status" id="page-state">
            {error || "Đang tải thông tin truyện…"}
          </p>
        ) : (
          <div id="novel">
            <nav className="qd-crumb" aria-label="Đường dẫn">
              <a href="/">Trang chủ</a>
              <span aria-hidden="true">›</span>
              {genre(b) && (
                <>
                  <a href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                    {genre(b)}
                  </a>
                  <span aria-hidden="true">›</span>
                </>
              )}
              <span id="crumb-title" aria-current="page">
                {b.title}
              </span>
            </nav>

            {/* Qidian Elevated Book Info Card */}
            <section className="qd-book-hero" aria-labelledby="book-title">
              <div className="qd-book-cover" id="book-cover">
                {coverSrc ? (
                  <img
                    src={coverSrc}
                    alt={b.title}
                    referrerPolicy="no-referrer"
                    onError={() => setCoverBroken(true)}
                  />
                ) : (
                  <span>{b.title?.[0]}</span>
                )}
              </div>

              <div className="qd-book-info">
                <div className="qd-book-title-row">
                  <h1 id="book-title">{b.title}</h1>
                  <a
                    className="qd-book-author-inline"
                    href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
                  >
                    Tác giả: <strong id="author-name">{b.author}</strong>
                  </a>
                </div>

                <div className="qd-book-tags" id="book-tags">
                  {b.status && <span className="qd-tag is-blue">{b.status}</span>}
                  {genre(b) && (
                    <a
                      className="qd-tag is-red"
                      href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}
                    >
                      {genre(b)}
                    </a>
                  )}
                  {sources.length > 0 && (
                    <span className="qd-tag is-green">
                      {sources.length} nguồn mirror
                    </span>
                  )}
                  {b.audioCount > 0 && (
                    <span className="qd-tag is-blue">Có Audio</span>
                  )}
                </div>

                {b.originalTitle && (
                  <p className="qd-book-orig">Tên gốc: {b.originalTitle}</p>
                )}

                <div className="qd-book-metrics">
                  <div className="qd-metric">
                    <strong id="book-count">{format(chapters.length)}</strong>
                    <span>chương</span>
                  </div>
                  {sources.length > 0 && (
                    <div className="qd-metric">
                      <strong>{sources.length}</strong>
                      <span>nguồn</span>
                    </div>
                  )}
                  <div className="qd-metric">
                    <strong>{format(b.reads || 0)}</strong>
                    <span>lượt đọc</span>
                  </div>
                </div>

                {last && (
                  <p className="qd-book-latest" id="latest">
                    Chương mới nhất:{" "}
                    <a href={href(last.id)}>{chapterLabel(last)}</a>
                  </p>
                )}

                <div className="qd-book-actions">
                  {last && (
                    <a
                      className="qd-btn qd-btn-primary"
                      id="read-first"
                      href={
                        pos?.seq
                          ? href(pos.seq) +
                            (pos.paragraph
                              ? (activeSid ? "&p=" : "?p=") + pos.paragraph
                              : "")
                          : href(chapters[0]?.id || 1)
                      }
                    >
                      {pos?.seq
                        ? `Đọc tiếp · Ch. ${pos.seq}`
                        : "Đọc ngay miễn phí"}
                    </a>
                  )}
                  {isNumeric && (
                    <button
                      className={
                        "qd-btn " + (isSaved ? "qd-btn-saved" : "qd-btn-blue")
                      }
                      type="button"
                      disabled={shelfBusy}
                      aria-pressed={isSaved}
                      onClick={() => void toggleShelf()}
                    >
                      {isSaved ? "✓ Đã lưu tủ" : "+ Lưu tủ truyện"}
                    </button>
                  )}
                  <a className="qd-btn qd-btn-outline" href="#muc-luc">
                    Xem mục lục
                  </a>
                  <button
                    className="qd-btn qd-btn-outline qd-btn-icon"
                    type="button"
                    id="share"
                    onClick={async () => {
                      try {
                        await navigator.clipboard.writeText(location.href);
                        copy(true);
                      } catch {
                        window.prompt("Liên kết", location.href);
                      }
                    }}
                    aria-label="Sao chép liên kết"
                    title={copied ? "Đã sao chép" : "Sao chép liên kết"}
                  >
                    <svg viewBox="0 0 24 24" aria-hidden="true">
                      <path d="m10 13 4-4m-6 6-1.5 1.5a3 3 0 0 1-4.2-4.2l4-4a3 3 0 0 1 4.2 0m3 7.7a3 3 0 0 0 4.2 0l4-4a3 3 0 0 0-4.2-4.2L16 9" />
                    </svg>
                  </button>
                  {shelfMsg && (
                    <span className="qd-shelf-toast" role="status">
                      {shelfMsg}
                    </span>
                  )}
                </div>
              </div>
            </section>

            {/* 2-Column Qidian Content + Right Sidebar */}
            <div className="qd-book-body">
              <div className="qd-book-main">
                <div className="qd-book-tabs">
                  <a href="#gioi-thieu" className="is-active">
                    Thông tin tác phẩm
                  </a>
                  <a href="#muc-luc">
                    Mục lục ({format(chapters.length)} chương)
                  </a>
                </div>

                {sources.length > 0 && (
                  <section
                    className="sources-strip"
                    aria-labelledby="sources-heading"
                  >
                    <div className="sources-head">
                      <h2 id="sources-heading">
                        Nguồn truyện{" "}
                        <span className="sources-count">
                          {sources.length} nguồn
                        </span>
                      </h2>
                      {b.originalTitle && (
                        <span
                          className="orig-title-tag"
                          title="Tên gốc chữ Hán dùng để gom nhóm tự động"
                        >
                          Gốc: {b.originalTitle}
                        </span>
                      )}
                    </div>
                    <div className="sources-pills" role="list">
                      {sources.map((s) => {
                        const isCur = s.id === activeSid;
                        const badge = healthBadge(s.health);
                        return (
                          <button
                            key={s.id}
                            type="button"
                            className={
                              "source-pill is-" +
                              s.health +
                              (isCur ? " is-selected" : "")
                            }
                            aria-pressed={isCur}
                            title={s.healthNote || s.sourceUrl}
                            onClick={() => selectSource(s.id)}
                          >
                            <span className="source-dot" aria-hidden="true" />
                            <span className="source-name">{s.name}</span>
                            {s.chapterCount > 0 && (
                              <span className="source-ch">
                                ({format(s.chapterCount)})
                              </span>
                            )}
                            {badge && (
                              <span className="source-badge">{badge}</span>
                            )}
                          </button>
                        );
                      })}
                    </div>
                    {b.activeSource &&
                      (b.activeSource.health !== "active" ||
                        b.activeSource.tocError ||
                        b.activeSource.healthNote) && (
                        <p
                          className={
                            "source-status-note is-" +
                            (b.activeSource.tocError
                              ? "dead"
                              : b.activeSource.health)
                          }
                        >
                          <strong>{b.activeSource.name}:</strong>{" "}
                          {b.activeSource.tocError || b.activeSource.healthNote}
                          {b.activeSource.health !== "active" &&
                            " · Bạn hãy chọn một nguồn màu xanh (như PTWXZ, Qimao, TXT80) để đọc miễn phí."}
                        </p>
                      )}
                  </section>
                )}

                <section
                  id="gioi-thieu"
                  className="qd-synopsis"
                  aria-labelledby="synopsis-heading"
                >
                  <div className="qd-block-head">
                    <h2 id="synopsis-heading">Giới thiệu tác phẩm</h2>
                  </div>
                  <p id="synopsis">
                    {editorialSynopsis[id] ||
                      b.description ||
                      "Chưa có giới thiệu."}
                  </p>
                </section>

                <section id="muc-luc" aria-labelledby="toc-heading">
                  <div className="qd-block-head">
                    <h2 id="toc-heading">
                      Mục lục{" "}
                      <span id="toc-count">
                        {format(chapters.length)} chương
                      </span>
                    </h2>
                    <div className="toc-tools" id="toc-tools">
                      {b.activeSource &&
                        (b.activeSource.health === "active" ||
                          b.activeSource.health === "vip_only") && (
                          <button
                            type="button"
                            id="refresh-toc"
                            title="Kiểm tra và tải lại chương mới nhất từ nguồn"
                            onClick={() => setRefreshTick((n) => n + 1)}
                          >
                            ↻ Làm mới mục lục
                          </button>
                        )}
                      {chapters.length >= 2 && (
                        <>
                          <input
                            type="search"
                            id="chapter-search"
                            onChange={(e) => search(e.target.value.trim())}
                            placeholder="Tìm số hoặc tên chương"
                            aria-label="Tìm số hoặc tên chương"
                          />
                          <button
                            type="button"
                            id="reverse"
                            aria-pressed={reverse}
                            onClick={() => sort(!reverse)}
                          >
                            {reverse ? "Thứ tự ↓" : "Thứ tự ↑"}
                          </button>
                        </>
                      )}
                    </div>
                  </div>
                  <div id="chapter-groups">
                    {!matches.length
                      ? query
                        ? "Không tìm thấy chương phù hợp."
                        : "Truyện này chưa có chương trên nguồn đang chọn."
                      : groups.map((group, i) => (
                          <details
                            key={group[0].id}
                            className="chapter-group"
                            open={i === 0}
                          >
                            <summary>
                              {isPrologue(group[0])
                                ? group.length > 1
                                  ? `Mở đầu & Chương ${format(displayNum(group[1]))} – ${format(displayNum(group.at(-1)!))}`
                                  : group[0].title
                                : `Chương ${format(displayNum(group[0]))} – ${format(displayNum(group.at(-1)!))}`}{" "}
                              · {group.length} chương
                            </summary>
                            <ul className="chapters">
                              {group.map((c) => (
                                <li key={c.id}>
                                  <a href={href(c.id)}>
                                    {chapterLabel(c)}
                                    {c.quality === "placeholder"
                                      ? " · Thiếu nội dung"
                                      : ""}
                                  </a>
                                </li>
                              ))}
                            </ul>
                          </details>
                        ))}
                  </div>
                </section>
              </div>

              {/* Right Sidebar: Author + Related Works */}
              <aside className="qd-book-side">
                <div className="qd-side-card qd-author-card">
                  <div className="qd-author-avatar" aria-hidden="true">
                    {b.author?.[0] || "T"}
                  </div>
                  <span className="qd-author-badge">Tác giả</span>
                  <strong>{b.author}</strong>
                  <a
                    className="qd-author-more"
                    href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
                  >
                    Xem tất cả truyện cùng tác giả ›
                  </a>
                </div>

                {related.length > 0 && (
                  <div className="qd-side-card">
                    <h3>Truyện cùng thể loại</h3>
                    <div className="qd-related-list">
                      {related.map((rb) => (
                        <a
                          key={rb.id}
                          href={"/truyen/" + rb.id}
                          className="qd-rel-item"
                        >
                          <div className="qd-rel-cover">
                            <span>{rb.title?.[0]}</span>
                            {cover(rb) && (
                              <img
                                src={cover(rb)}
                                alt=""
                                loading="lazy"
                                referrerPolicy="no-referrer"
                                onError={(e) => {
                                  e.currentTarget.style.display = "none";
                                }}
                              />
                            )}
                          </div>
                          <div className="qd-rel-info">
                            <strong>{rb.title}</strong>
                            <small>{rb.author}</small>
                            <span>{format(rb.total || 0)} chương</span>
                          </div>
                        </a>
                      ))}
                    </div>
                  </div>
                )}
              </aside>
            </div>
          </div>
        )}
      </main>
      <Footer />
    </div>
  );
}
