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
import { Footer } from "../Footer/Footer";
import type { PageProps } from "../../App";
import "./book.css";

const editorialSynopsis: Readonly<Record<string, string>> = Object.freeze({
  txt9206:
    "Tiêu Viêm từng là thiên tài của Tiêu gia, cho đến khi tu vi tụt dốc không rõ lý do. Sau khi lời hôn ước bị hủy, cậu gặp Dược Lão, một luyện dược sư ẩn trong chiếc nhẫn mẹ để lại. Từ đó, Tiêu Viêm vừa học luyện dược, vừa truy tìm những ngọn dị hỏa để giành lại thực lực và tự định đoạt con đường của mình.",
  txt7002:
    "Sau khi chuyển sinh đến Đấu La Đại Lục, Đường Tam lớn lên trong một thế giới nơi mỗi người thức tỉnh một võ hồn. Võ hồn tưởng chừng tầm thường không ngăn cậu gia nhập học viện Sử Lai Khắc, kết bạn với Tiểu Vũ và cùng đồng đội rèn luyện. Khi thân thế dần hé lộ, hành trình trở thành hồn sư của Đường Tam cũng cuốn cậu vào cuộc đối đầu với Võ Hồn Điện.",
});

export function BookView(_props: PageProps) {
  const [id, setId] = useState(""),
    [sourceId, setSourceId] = useState<number>(0),
    [refreshTick, setRefreshTick] = useState(0),
    [query, search] = useState(""),
    [reverse, sort] = useState(false),
    [copied, copy] = useState(false),
    [coverBroken, setCoverBroken] = useState(false),
    [shelfBusy, setShelfBusy] = useState(false),
    [shelfMsg, setShelfMsg] = useState(""),
    [activeRail, setActiveRail] = useState<"info" | "sources" | "toc">("info");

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
  const { items: positions, set: setPositions, signed } = usePositions();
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
  const firstReadHref = last
    ? pos?.seq
      ? href(pos.seq) +
        (pos.paragraph ? (activeSid ? "&p=" : "?p=") + pos.paragraph : "")
      : href(chapters[0]?.id || 1)
    : "#muc-luc";

  return (
    <div className="qdb-page">
      {/* 1:1 Sticky 68px White Modern Qidian Header (.nav-wrap) */}
      <header className="qdb-nav-wrap">
        <div className="qdb-nav-inner">
          <a href="/" className="qdb-logo">
            <span className="qdb-logo-mark" aria-hidden="true">
              T
            </span>
            <span>Thong Thả</span>
          </a>
          <nav className="qdb-nav-links" aria-label="Điều hướng chính">
            <a href="/thu-vien">Phân loại ⌄</a>
            <a href="/bang-xep-hang">Xếp hạng</a>
            <a href="/thu-vien?sort=chapters">Hoàn thành</a>
            <a href="/thu-vien?format=ready">Miễn phí</a>
            <span className="qdb-nav-div" />
            {b && genre(b) && (
              <a href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                {genre(b).split(",")[0]}
              </a>
            )}
          </nav>
          <form className="qdb-nav-search" action="/tim-kiem" role="search">
            <input
              type="search"
              name="q"
              placeholder="Tìm truyện, tác giả hoặc link…"
              aria-label="Tìm kiếm"
            />
            <button type="submit" aria-label="Tìm kiếm">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                <circle cx="11" cy="11" r="7" />
                <path d="m20 20-3.5-3.5" />
              </svg>
            </button>
          </form>
          <div className="qdb-nav-auth">
            {signed ? (
              <a href="/tai-khoan">Tài khoản</a>
            ) : (
              <>
                <a href="/dang-nhap" className="qdb-nav-login">
                  Đăng nhập
                </a>
                <a href="/dang-ky">Đăng ký</a>
              </>
            )}
            <span className="qdb-nav-div" />
            <a href="/tu-truyen" className="qdb-nav-shelf">
              Tủ truyện
            </a>
          </div>
        </div>
      </header>

      <div className="qdb-ambient" aria-hidden="true" />

      {!b ? (
        <main className="page-state" id="page-state" role="status">
          {error || "Đang tải thông tin truyện…"}
        </main>
      ) : (
        <div className="qdb-shell" id="novel">
          {/* 1:1 Left Vertical Navigation Rail (.left-nav) */}
          <aside className="qdb-left-rail" aria-label="Mục trang truyện">
            <nav className="qdb-rail-sticky">
              <a
                href="#gioi-thieu"
                className={"qdb-rail-item" + (activeRail === "info" ? " is-active" : "")}
                onClick={() => setActiveRail("info")}
              >
                Thông tin
              </a>
              <a
                href="#nguon-truyen"
                className={"qdb-rail-item" + (activeRail === "sources" ? " is-active" : "")}
                onClick={() => setActiveRail("sources")}
              >
                Nguồn ({sources.length})
              </a>
              <a
                href="#muc-luc"
                className={"qdb-rail-item" + (activeRail === "toc" ? " is-active" : "")}
                onClick={() => setActiveRail("toc")}
              >
                Mục lục
              </a>
            </nav>
          </aside>

          <main className="qdb-content-col" id="main" tabIndex={-1}>
            {/* Breadcrumb (.crumbs-nav-new) */}
            <nav className="qdb-crumb" aria-label="Đường dẫn">
              <a href="/">Trang chủ</a>
              <span>›</span>
              {genre(b) && (
                <>
                  <a href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                    {genre(b)}
                  </a>
                  <span>›</span>
                </>
              )}
              <span id="crumb-title">{b.title}</span>
            </nav>

            {/* Combined White Rounded Hero + Integrated Author Card (.book-author) */}
            <section className="qdb-book-author" aria-labelledby="book-title">
              <div className="qdb-cover" id="book-cover">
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

              <div className="qdb-info">
                <h1 id="book-title">{b.title}</h1>
                <div className="qdb-meta">
                  <span>
                    Tác giả:{" "}
                    <a
                      href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
                      id="author-name"
                    >
                      {b.author}
                    </a>
                  </span>
                  {b.originalTitle && <span>Tên gốc: {b.originalTitle}</span>}
                </div>
                {last && (
                  <p className="qdb-latest" id="latest">
                    Chương mới nhất:{" "}
                    <a href={href(last.id)}>{chapterLabel(last)}</a>
                  </p>
                )}
                <div className="qdb-attr" id="book-tags">
                  {b.status && <span>{b.status}</span>}
                  {b.status && <i>·</i>}
                  <span>Miễn phí</span>
                  {genre(b) && (
                    <>
                      <i>·</i>
                      <a href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                        {genre(b)}
                      </a>
                    </>
                  )}
                  {sources.length > 1 && (
                    <>
                      <i>·</i>
                      <span>{sources.length} nguồn</span>
                    </>
                  )}
                </div>
                <p className="qdb-intro-line">
                  {editorialSynopsis[id] ||
                    b.description ||
                    "Bản dịch VietPhrase 1,38 triệu mục kèm tra từ gốc chữ Hán & nghe Audio TTS."}
                </p>
                <div className="qdb-count">
                  <span>
                    <strong id="book-count">{format(chapters.length)}</strong>
                    Chương
                  </span>
                  <span>
                    <strong>{format(b.reads || 0)}</strong>
                    Lượt đọc
                  </span>
                  {sources.length > 0 && (
                    <span>
                      <strong>{sources.length}</strong>
                      Nguồn mirror
                    </span>
                  )}
                </div>

                <div className="qdb-all-btn">
                  {last && (
                    <a href={firstReadHref} id="read-first" className="qdb-btn-blue">
                      Đọc thử miễn phí
                    </a>
                  )}
                  {isNumeric && (
                    <button
                      type="button"
                      className={"qdb-btn-blue" + (isSaved ? " is-saved" : "")}
                      disabled={shelfBusy}
                      aria-pressed={isSaved}
                      onClick={() => void toggleShelf()}
                    >
                      {isSaved ? "✓ Đã lưu tủ" : "+ Thêm tủ truyện"}
                    </button>
                  )}
                  <button
                    type="button"
                    className="qdb-btn-blue"
                    id="share"
                    onClick={async () => {
                      try {
                        await navigator.clipboard.writeText(location.href);
                        copy(true);
                      } catch {
                        window.prompt("Liên kết", location.href);
                      }
                    }}
                  >
                    {copied ? "Đã sao chép" : "Chia sẻ"}
                  </button>
                  {last && (
                    <a href={firstReadHref} className="qdb-btn-red">
                      {pos?.seq ? `Đọc tiếp · Ch. ${pos.seq}` : "Đọc ngay chương 1"}
                    </a>
                  )}
                  {shelfMsg && <span className="qdb-shelf-msg">{shelfMsg}</span>}
                </div>
              </div>

              {/* Integrated Author Card (.author-information) */}
              <div className="qdb-author-panel">
                <div className="qdb-author-ava" aria-hidden="true">
                  {b.author?.[0] || "T"}
                </div>
                <span className="qdb-author-lvl">Tác giả</span>
                <strong>
                  <a href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}>
                    {b.author}
                  </a>
                </strong>
                <p className="qdb-author-bio">
                  “Tác giả tiêu biểu trên kho truyện đa nguồn Thong Thả.”
                </p>
                <div className="qdb-author-stats">
                  <div>
                    <b>{format(chapters.length)}</b>
                    <span>Chương</span>
                  </div>
                  <div>
                    <b>{sources.length || 1}</b>
                    <span>Nguồn</span>
                  </div>
                  <div>
                    <b>{format(b.reads || 0)}</b>
                    <span>Lượt đọc</span>
                  </div>
                </div>
              </div>
            </section>

            {/* Lower 2-Column Body (788px left cards + 276px right sidebar) */}
            <div className="qdb-lower">
              <div className="qdb-main-stack">
                {/* Synopsis Card */}
                <section id="gioi-thieu" className="qdb-card" aria-labelledby="synopsis-heading">
                  <div className="qdb-card-head">
                    <h2 id="synopsis-heading">Giới thiệu tác phẩm</h2>
                  </div>
                  {(b.sourceCount || sources.length) > 1 && (
                    <div className="qdb-honor-pill">
                      ★ Truyện Đa Nguồn · {sources.length} nguồn mirror
                    </div>
                  )}
                  <p id="synopsis" className="qdb-synopsis-text">
                    {editorialSynopsis[id] ||
                      b.description ||
                      "Chưa có giới thiệu."}
                  </p>
                </section>

                {/* Multi-Source Card */}
                {sources.length > 0 && (
                  <section id="nguon-truyen" className="qdb-card" aria-labelledby="sources-heading">
                    <div className="qdb-card-head">
                      <h2 id="sources-heading">
                        Nguồn truyện <span>({sources.length} nguồn)</span>
                      </h2>
                      {b.originalTitle && (
                        <span style={{ fontSize: 12.5, color: "#888" }}>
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
                            {badge && <span className="source-badge">{badge}</span>}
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

                {/* 3-Column Catalog Card (.book-catalog) */}
                <section id="muc-luc" className="qdb-card" aria-labelledby="toc-heading">
                  <div className="qdb-card-head">
                    <h2 id="toc-heading">
                      Mục lục <span id="toc-count">· {format(chapters.length)} chương</span>
                    </h2>
                    <div className="toc-tools" id="toc-tools">
                      {b.activeSource &&
                        (b.activeSource.health === "active" ||
                          b.activeSource.health === "vip_only") && (
                          <button
                            type="button"
                            id="refresh-toc"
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

              {/* Right 276px Sidebar Cards */}
              <aside className="qdb-side-stack">
                {related.length > 0 && (
                  <div className="qdb-side-card">
                    <h3>Có thể bạn thích</h3>
                    <div className="qdb-rel-list">
                      {related.map((rb) => (
                        <a
                          key={rb.id}
                          href={"/truyen/" + rb.id}
                          className="qdb-rel-item"
                        >
                          <div className="qdb-rel-cover">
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
                          <div className="qdb-rel-info">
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
          </main>
        </div>
      )}
      <Footer />
    </div>
  );
}
