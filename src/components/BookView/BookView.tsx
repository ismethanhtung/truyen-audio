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
const editorialSynopsis: Readonly<Record<string, string>> = Object.freeze({
  txt9206:
    "Tiêu Viêm từng là thiên tài của Tiêu gia, cho đến khi tu vi tụt dốc không rõ lý do. Sau khi lời hôn ước bị hủy, cậu gặp Dược Lão, một luyện dược sư ẩn trong chiếc nhẫn mẹ để lại. Từ đó, Tiêu Viêm vừa học luyện dược, vừa truy tìm những ngọn dị hỏa để giành lại thực lực và tự định đoạt con đường của mình.",
  txt7002:
    "Sau khi chuyển sinh đến Đấu La Đại Lục, Đường Tam lớn lên trong một thế giới nơi mỗi người thức tỉnh một võ hồn. Võ hồn tưởng chừng tầm thường không ngăn cậu gia nhập học viện Sử Lai Khắc, kết bạn với Tiểu Vũ và cùng đồng đội rèn luyện. Khi thân thế dần hé lộ, hành trình trở thành hồn sư của Đường Tam cũng cuốn cậu vào cuộc đối đầu với Võ Hồn Điện.",
});
const known: Record<string, string[]> = {
  1: [
    "Truyện ngắn",
    "Một tiếng chuông dưới đáy sông, một chiếc chìa khóa cũ và người cha mất tích từ mười năm trước.",
  ],
  2: [
    "Tiên hiệp",
    "Từ một thị trấn làm gốm nhỏ bé, thiếu niên Trần Bình An bước vào thế giới rộng lớn của kiếm khách và tiên nhân.",
  ],
  3: [
    "Truyện ngắn",
    "Bức thư đầu tiên bà ngoại gửi cho tôi là một chiếc phong bì rỗng.",
  ],
  4: [
    "Truyện ngắn",
    "Sáu tháng qua, đêm nào người khách ấy cũng ngủ quên trên chuyến xe cuối.",
  ],
};
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import type { PageProps } from "../../App";
import "./book.css";
export function BookView({ attributes, active }: PageProps) {
  const [id, setId] = useState(""),
    [sourceId, setSourceId] = useState<number>(0),
    [refreshTick, setRefreshTick] = useState(0),
    [query, search] = useState(""),
    [reverse, sort] = useState(false),
    [copied, copy] = useState(false),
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
  return (
    <>
      <a className="skip" href="#main">
          Đến nội dung
        </a>
        <Topbar page="library" active={active} />
        <main id="main" tabIndex={-1}>
          <p
            className="wrap page-state"
            role="status"
            id="page-state"
            hidden={!!b}
          >
            {error || "Đang tải thông tin truyện…"}
          </p>
          {b && (
            <div id="novel">
              <section className="hero" aria-labelledby="book-title">
                <div className="wrap">
                  <nav className="crumb" aria-label="Đường dẫn">
                    <a href="/">Trang chủ</a>
                    <span aria-hidden="true">/</span>
                    <span id="crumb-title" aria-current="page">
                      {b.title}
                    </span>
                  </nav>
                  <div className="hero-grid">
                    <div className="cover" id="book-cover" aria-hidden="true">
                      {cover(b) ? (
                        <img src={cover(b)} alt="" referrerPolicy="no-referrer" />
                      ) : (
                        <span>{b.title?.[0]}</span>
                      )}
                    </div>
                    <div className="intro">
                      <h1 id="book-title">{b.title}</h1>
                      <ul
                        className="badges"
                        id="book-tags"
                        aria-label="Thông tin truyện"
                      >
                        {genre(b) && (
                          <li>
                            <a href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                              {genre(b)}
                            </a>
                          </li>
                        )}
                        {b.status && <li>{b.status}</li>}
                        {b.audioCount > 0 && <li>Có audio</li>}
                      </ul>
                      <p className="stat">
                        <strong id="book-count">
                          {format(chapters.length)}
                        </strong>
                        <span>chương</span>
                        {b.reads > 0 && (
                          <>
                            <span aria-hidden="true">·</span>
                            <strong>{format(b.reads)}</strong>
                            <span>lượt đọc</span>
                          </>
                        )}
                      </p>
                      <p className="latest" hidden={!last} id="latest">
                        <span>Chương mới nhất:</span>{" "}
                        {last && (
                          <a href={href(last.id)}>{chapterLabel(last)}</a>
                        )}
                      </p>
                      <div className="actions" aria-label="Tùy chọn đọc">
                        <a
                          className="pill primary"
                          id="read-first"
                          hidden={!last}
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
                            : "Bắt đầu đọc"}
                        </a>
                        {isNumeric && (
                          <button
                            className={
                              "pill " + (isSaved ? "saved-pill" : "secondary")
                            }
                            type="button"
                            disabled={shelfBusy}
                            aria-pressed={isSaved}
                            onClick={() => void toggleShelf()}
                          >
                            {isSaved ? "✓ Đã lưu tủ" : "+ Lưu tủ truyện"}
                          </button>
                        )}
                        <a className="pill secondary" href="#muc-luc">
                          Xem mục lục
                        </a>
                        <button
                          className="pill share"
                          type="button"
                          id="share"
                          onClick={async () => {
                            try {
                              await navigator.clipboard.writeText(
                                location.href,
                              );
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
                        <span id="share-state" role="status" className="sr" />
                      </div>
                    </div>
                    <aside className="author" aria-label="Tác giả">
                      <a
                        className="author-link"
                        href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
                        title={"Xem các truyện của " + b.author}
                      >
                        <div
                          className="avatar"
                          id="author-avatar"
                          aria-hidden="true"
                        >
                          {b.author?.[0]}
                        </div>
                        <p className="author-line">
                          <span>Tác giả</span>
                          <strong id="author-name">{b.author}</strong>
                        </p>
                      </a>
                      {shelfMsg && (
                        <p className="shelf-toast" role="status">
                          {shelfMsg}
                        </p>
                      )}
                    </aside>
                  </div>
                </div>
              </section>
              <div className="wrap content">
                {sources.length > 0 && (
                  <section className="sources-strip" aria-labelledby="sources-heading">
                    <div className="sources-head">
                      <h2 id="sources-heading">
                        Nguồn truyện{" "}
                        <span className="sources-count">{sources.length} nguồn</span>
                      </h2>
                      {b.originalTitle && (
                        <span className="orig-title-tag" title="Tên gốc chữ Hán dùng để gom nhóm tự động">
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
                              <span className="source-ch">({format(s.chapterCount)})</span>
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
                            (b.activeSource.tocError ? "dead" : b.activeSource.health)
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
                  className="synopsis"
                  aria-labelledby="synopsis-heading"
                >
                  <h2 id="synopsis-heading">Giới thiệu truyện</h2>
                  <p id="synopsis">
                    {editorialSynopsis[id] ||
                      b.description ||
                      known[id]?.[1] ||
                      "Chưa có giới thiệu."}
                  </p>
                </section>
                <section id="muc-luc" aria-labelledby="toc-heading">
                  <div className="toc-head">
                    <h2 id="toc-heading">
                      Mục lục{" "}
                      <span id="toc-count">
                        {format(chapters.length)} chương
                      </span>
                    </h2>
                    <div
                      className="toc-tools"
                      id="toc-tools"
                    >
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
                        : "Truyện này chưa có chương."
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
                {related.length > 0 && (
                  <section className="related-section" aria-labelledby="related-heading">
                    <div className="toc-head">
                      <h2 id="related-heading">Truyện cùng thể loại</h2>
                      <a className="related-more" href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                        Xem thêm ›
                      </a>
                    </div>
                    <div className="related-grid">
                      {related.map((rb) => (
                        <a key={rb.id} href={"/truyen/" + rb.id} className="related-card">
                          <div className="related-cover">
                            {cover(rb) ? (
                              <img src={cover(rb)} alt="" loading="lazy" referrerPolicy="no-referrer" />
                            ) : (
                              <span>{rb.title?.[0]}</span>
                            )}
                          </div>
                          <div className="related-info">
                            <strong>{rb.title}</strong>
                            <small>{rb.author}</small>
                            <span>
                              {format(rb.total || 0)} chương
                              {rb.reads > 0 ? ` · ${format(rb.reads)} đọc` : ""}
                            </span>
                          </div>
                        </a>
                      ))}
                    </div>
                  </section>
                )}
              </div>
              <nav className="quick-tools" aria-label="Lối tắt">
                <a href="/thu-vien">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M4 4h6v6H4zm10 0h6v6h-6zM4 14h6v6H4zm10 0h6v6h-6z" />
                  </svg>
                  <span>Thư viện</span>
                </a>
                <a href="#muc-luc">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M9 6h11M9 12h11M9 18h11M4 6h.1M4 12h.1M4 18h.1" />
                  </svg>
                  <span>Mục lục</span>
                </a>
                <a href="#main">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <path d="M12 20V5m-5 5 5-5 5 5" />
                  </svg>
                  <span>Lên đầu</span>
                </a>
              </nav>
            </div>
          )}
        </main>
        <Footer />
      </>
  );
}
