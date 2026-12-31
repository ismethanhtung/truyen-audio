import { useState, useEffect } from "react";
import {
  type Book,
  type Chapter,
  base,
  genre,
  chapterLabel,
  isPrologue,
  norm,
  useData,
  usePositions,
  savePosition,
  format,
  formatCh,
  formatChLong,
  demo,
} from "../../lib/api";
import { Footer } from "../Footer/Footer";
import { Topbar } from "../Topbar/Topbar";
import { SiteIcon } from "../SiteIcon";
import { BookCover } from "../BookCover/BookCover";
import { MobileBookView } from "./MobileBookView";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import { useI18n } from "../../lib/i18n";
import {
  readTranslateOptIn,
  translateChapterLocally,
  warmupClientDict,
  writeTranslateOptIn,
} from "../../lib/clientTranslator";
import type { PageProps } from "../../App";
import "./book.css";

const editorialSynopsis: Readonly<Record<string, string>> = Object.freeze({
  txt9206:
    "Tiêu Viêm từng là thiên tài của Tiêu gia, cho đến khi tu vi tụt dốc không rõ lý do. Sau khi lời hôn ước bị hủy, cậu gặp Dược Lão, một luyện dược sư ẩn trong chiếc nhẫn mẹ để lại. Từ đó, Tiêu Viêm vừa học luyện dược, vừa truy tìm những ngọn dị hỏa để giành lại thực lực và tự định đoạt con đường của mình.",
  txt7002:
    "Sau khi chuyển sinh đến Đấu La Đại Lục, Đường Tam lớn lên trong một thế giới nơi mỗi người thức tỉnh một võ hồn. Võ hồn tưởng chừng tầm thường không ngăn cậu gia nhập học viện Sử Lai Khắc, kết bạn với Tiểu Vũ và cùng đồng đội rèn luyện. Khi thân thế dần hé lộ, hành trình trở thành hồn sư của Đường Tam cũng cuốn cậu vào cuộc đối đầu với Võ Hồn Điện.",
});

function sourceShortCode(
  s: { provider?: string; name?: string },
  idx: number,
): string {
  const key = (s.provider || s.name || "").toLowerCase();
  if (key.includes("czbooks") || key.includes("cz")) return "CZ";
  if (key.includes("ptwxz") || key.includes("pt")) return "PT";
  if (key.includes("qimao") || key.includes("qm")) return "QM";
  if (key.includes("ttshu") || key.includes("tt")) return "TT";
  if (key.includes("3ywx") || key.includes("3y")) return "3Y";
  if (key.includes("uukanshu") || key.includes("uu")) return "UU";
  if (key.includes("quanben") || key.includes("qb")) return "QB";
  if (key.includes("zongheng") || key.includes("zh")) return "ZH";
  if (key.includes("tadu") || key.includes("td")) return "TD";
  if (key.includes("biqu") || key.includes("bq")) return "BQ";
  const raw = (s.provider || s.name || "").replace(/[^a-zA-Z0-9]/g, "");
  return raw ? raw.slice(0, 2).toUpperCase() : `N${idx + 1}`;
}

export function BookView(_props: PageProps) {
  const isMobile = useIsMobileViewport(768);
  const { t, tGenre, tStatus } = useI18n();
  const [id, setId] = useState(""),
    [sourceId, setSourceId] = useState<number>(0),
    [refreshTick, setRefreshTick] = useState(0),
    [query, search] = useState(""),
    [reverse, sort] = useState(false),
    [copied, copy] = useState(false),
    [shelfBusy, setShelfBusy] = useState(false),
    [shelfMsg, setShelfMsg] = useState(""),
    [activeRail, setActiveRail] = useState<"info" | "sources" | "toc">("info"),
    [viSynopsis, setViSynopsis] = useState<{ src: string; text: string }>({
      src: "",
      text: "",
    }),
    [showRawSynopsis, setShowRawSynopsis] = useState(
      () => !readTranslateOptIn(),
    ),
    [synBusy, setSynBusy] = useState(false);

  useEffect(() => {
    setId(location.pathname.split("/")[2]);
    const s = Number(new URLSearchParams(location.search).get("source") || 0);
    if (s > 0) setSourceId(s);
    if (readTranslateOptIn()) warmupClientDict();
  }, []);

  const isNumeric = /^\d+$/.test(id);
  // Phase 1: Instant local-DB snapshot (~3ms, zero upstream HTTP wait!) so book page renders immediately like SangTacViet
  const fastBookUrl = (() => {
    if (!id || demo || !isNumeric || refreshTick > 0) return "";
    const qs = new URLSearchParams();
    qs.set("fast", "1");
    if (sourceId > 0) qs.set("source", String(sourceId));
    return base + "/api/books/" + id + "?" + qs.toString();
  })();

  const { data: fastBook, error: fastError } = useData<Book>(fastBookUrl);
  const fastHasToc = Boolean(fastBook?.chapters && fastBook.chapters.length > 0);

  // Phase 2: If Phase 1 already delivered the cached TOC, pass ?meta=1 to fetch ONLY the 200-byte RAM synopsis
  // (avoiding re-downloading 3,000 chapters); if unindexed or manually refreshing, fetch full TOC + synopsis!
  const hydrateUrl = (() => {
    if (!id || demo) return "";
    if (!isNumeric) return base + "/api/library/" + id;
    // Wait ~1 tick for fastBook when not refreshing so we know whether TOC is already cached!
    if (refreshTick === 0 && !fastBook && !fastError) return "";
    const qs = new URLSearchParams();
    if (sourceId > 0) qs.set("source", String(sourceId));
    if (refreshTick > 0) {
      qs.set("refresh", "1");
      qs.set("t", String(refreshTick));
    } else if (fastHasToc) {
      qs.set("meta", "1");
    }
    const qStr = qs.toString();
    return base + "/api/books/" + id + (qStr ? "?" + qStr : "");
  })();

  const { data: fullBook, error: fullError } = useData<Book>(hydrateUrl);
  const b: Book | undefined = fullBook
    ? !fullBook.rightsBlocked &&
      fastHasToc &&
      (!fullBook.chapters || fullBook.chapters.length === 0)
      ? {
          ...fastBook,
          ...fullBook,
          chapters: fastBook!.chapters,
          total: fastBook!.chapters!.length,
        }
      : fullBook
    : fastBook;
  const error = b ? undefined : (fullError || fastError);
  const tocHydrating = Boolean(
    isNumeric && !fullBook && !fullError && !(b?.chapters && b.chapters.length > 0),
  );
  const synHydrating = Boolean(
    isNumeric && !fullBook && !fullError && !b?.ephemeralDescription,
  );
  const authorName =
    b?.author && b.author !== "Đang cập nhật" ? b.author.trim() : "";
  const { data: authorSearch } = useData<{ items?: Book[] }>(
    authorName && !demo
      ? base + "/api/library?q=" + encodeURIComponent(authorName) + "&limit=24"
      : "",
  );
  const sameAuthorBooks = (authorSearch?.items || [])
    .filter(
      (rb) =>
        String(rb.id) !== String(id) &&
        norm(rb.author || "") === norm(authorName),
    )
    .slice(0, 10);
  const { items: positions, set: setPositions, signed } = usePositions();
  const numericId = isNumeric ? Number(id) : 0;
  const pos = numericId
    ? positions.find((p) => Number(p.story) === numericId)
    : undefined;
  const isSaved = Boolean(Number(pos?.saved));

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

  // Translate ephemeral RAM synopsis locally once user has opted in (remembered in localStorage)
  const rawSynopsis = b?.ephemeralDescription || "";
  useEffect(() => {
    setShowRawSynopsis(!readTranslateOptIn());
  }, [rawSynopsis, numericId]);

  const toggleSynopsisTranslate = () => {
    setShowRawSynopsis((prev) => {
      const nextShowRaw = !prev;
      writeTranslateOptIn(!nextShowRaw);
      return nextShowRaw;
    });
  };

  useEffect(() => {
    if (!rawSynopsis || showRawSynopsis) {
      setSynBusy(false);
      return;
    }
    if (viSynopsis.src === rawSynopsis && viSynopsis.text) return;
    let cancelled = false;
    setSynBusy(true);
    void translateChapterLocally({
      title: "",
      body: rawSynopsis,
      storyId: numericId,
      waitFull: true,
    })
      .then((res) => {
        if (!cancelled) {
          setViSynopsis({ src: rawSynopsis, text: res.body });
        }
      })
      .catch(() => {
        // Keep raw synopsis if local worker fails
      })
      .finally(() => {
        if (!cancelled) setSynBusy(false);
      });
    return () => {
      cancelled = true;
    };
  }, [rawSynopsis, numericId, showRawSynopsis, viSynopsis.src, viSynopsis.text]);

  const activeViSynopsis =
    !showRawSynopsis && viSynopsis.src === rawSynopsis ? viSynopsis.text : "";

  const chapters = b?.chapters || [],
    last = chapters.at(-1);
  const href = (seq: number) =>
    "/truyen/" +
    id +
    "/chuong/" +
    seq +
    (activeSid ? "?source=" + activeSid : "");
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
    { length: Math.ceil(matches.length / 500) },
    (_, i) => matches.slice(i * 500, i * 500 + 500),
  );
  const canStartReading = Boolean(
    last ||
      ((b?.bestTotal || b?.total || 0) > 0 &&
        !b?.rightsBlocked &&
        b?.streamAllowed !== false),
  );
  const firstReadHref = canStartReading
    ? pos?.seq
      ? href(pos.seq) +
        (pos.paragraph ? (activeSid ? "&p=" : "?p=") + pos.paragraph : "")
      : href(chapters[0]?.id || 1)
    : "#muc-luc";

  if (isMobile) {
    return (
      <MobileBookView
        id={id}
        isNumeric={isNumeric}
        book={b}
        error={error}
        sources={sources}
        activeSid={activeSid}
        selectSource={selectSource}
        sourceShortCode={sourceShortCode}
        healthBadge={healthBadge}
        pos={pos}
        isSaved={isSaved}
        shelfBusy={shelfBusy}
        shelfMsg={shelfMsg}
        toggleShelf={() => void toggleShelf()}
        firstReadHref={firstReadHref}
        chapters={chapters}
        matches={matches}
        groups={groups}
        hasLast={canStartReading}
        tocHydrating={tocHydrating}
        synHydrating={synHydrating}
        displayNum={displayNum}
        chapterHref={href}
        query={query}
        onSearch={search}
        reverse={reverse}
        onToggleReverse={() => sort((v) => !v)}
        onRefreshToc={() => setRefreshTick((n) => n + 1)}
        rawSynopsis={rawSynopsis}
        activeViSynopsis={activeViSynopsis}
        showRawSynopsis={showRawSynopsis}
        synBusy={synBusy}
        onToggleRawSynopsis={toggleSynopsisTranslate}
        authorName={authorName}
        sameAuthorBooks={sameAuthorBooks}
      />
    );
  }

  return (
    <div className="qdb-page">
      <Topbar page="book" />

      <div className="qdb-ambient" aria-hidden="true" />

      {!b ? (
        error ? (
          <main
            className="page-state qdb-error-state"
            id="page-state"
            role="alert"
          >
            <p>{error}</p>
            <button
              type="button"
              className="qdb-fbtn"
              onClick={() => location.reload()}
            >
              Thử tải lại
            </button>
          </main>
        ) : (
          <div
            className="qdb-shell qdb-skeleton"
            id="page-state"
            role="status"
            aria-label="Đang tải thông tin truyện"
          >
            <div className="qdb-crumb">
              <span className="qdb-sk" style={{ width: 220, height: 14 }} />
            </div>
            <section className="qdb-book-author">
              <div className="qdb-sk qdb-cover" />
              <div className="qdb-info">
                <span className="qdb-sk" style={{ width: "62%", height: 30 }} />
                <span className="qdb-sk" style={{ width: "42%", height: 16 }} />
                <div style={{ display: "flex", gap: 8 }}>
                  <span className="qdb-sk" style={{ width: 72, height: 24 }} />
                  <span className="qdb-sk" style={{ width: 96, height: 24 }} />
                </div>
                <div style={{ display: "flex", gap: 24, marginTop: 4 }}>
                  <span className="qdb-sk" style={{ width: 96, height: 28 }} />
                  <span className="qdb-sk" style={{ width: 96, height: 28 }} />
                </div>
                <div
                  style={{
                    display: "flex",
                    gap: 10,
                    marginTop: "auto",
                    paddingTop: 10,
                  }}
                >
                  <span className="qdb-sk" style={{ width: 128, height: 38 }} />
                  <span className="qdb-sk" style={{ width: 136, height: 38 }} />
                  <span className="qdb-sk" style={{ width: 124, height: 38 }} />
                </div>
              </div>
              <div className="qdb-author-panel">
                <span
                  className="qdb-sk"
                  style={{ width: 68, height: 68, borderRadius: "50%" }}
                />
                <span className="qdb-sk" style={{ width: 56, height: 18 }} />
                <span className="qdb-sk" style={{ width: 130, height: 18 }} />
              </div>
            </section>
            <div className="qdb-lower">
              <div className="qdb-main-stack">
                <div>
                  <span
                    className="qdb-sk"
                    style={{ width: 180, height: 22, marginBottom: 14 }}
                  />
                  <span
                    className="qdb-sk"
                    style={{ width: "96%", height: 14, marginBottom: 10 }}
                  />
                  <span
                    className="qdb-sk"
                    style={{ width: "90%", height: 14, marginBottom: 10 }}
                  />
                  <span
                    className="qdb-sk"
                    style={{ width: "74%", height: 14 }}
                  />
                </div>
                <div>
                  <span
                    className="qdb-sk"
                    style={{ width: 200, height: 22, marginBottom: 16 }}
                  />
                  <div className="chapters">
                    {Array.from({ length: 18 }).map((_, i) => (
                      <div key={i} style={{ padding: "9px 2px" }}>
                        <span
                          className="qdb-sk"
                          style={{ width: `${68 + (i % 4) * 7}%`, height: 14 }}
                        />
                      </div>
                    ))}
                  </div>
                </div>
              </div>
            </div>
          </div>
        )
      ) : (
        <div className="qdb-shell" id="novel">
          {/* 1:1 Left Vertical Navigation Rail (.left-nav) */}
          <aside className="qdb-left-rail" aria-label="Mục trang truyện">
            <nav className="qdb-rail-sticky">
              <a
                href="#gioi-thieu"
                className={
                  "qdb-rail-item" + (activeRail === "info" ? " is-active" : "")
                }
                onClick={() => setActiveRail("info")}
              >
                Thông tin
              </a>
              <a
                href="#nguon-truyen"
                className={
                  "qdb-rail-item" +
                  (activeRail === "sources" ? " is-active" : "")
                }
                onClick={() => setActiveRail("sources")}
              >
                Nguồn ({sources.length})
              </a>
              <a
                href="#muc-luc"
                className={
                  "qdb-rail-item" + (activeRail === "toc" ? " is-active" : "")
                }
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
                <BookCover
                  title={b.title}
                  author={b.author}
                  genre={b.genre}
                  coverUrl={b.cover}
                />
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
                <div className="qdb-attr" id="book-tags">
                  {b.status && <span>{b.status}</span>}
                  {genre(b) && (
                    <a href={"/thu-vien?genre=" + encodeURIComponent(genre(b))}>
                      {genre(b)}
                    </a>
                  )}
                  {sources.length > 1 && <span>{sources.length} nguồn</span>}
                </div>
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

                <div className="qdb-all-btn qdb-footer-style-actions">
                  {b.rightsBlocked ? (
                    <span
                      className="qdb-shelf-msg"
                      style={{ color: "#b91c1c", fontWeight: 600 }}
                    >
                      {/bộ lọc|an toàn|chủ quyền|18\+/i.test(b.rightsHolder || "")
                        ? "Tác phẩm đã bị gỡ bỏ do vi phạm tiêu chuẩn nội dung."
                        : `Tác phẩm đang hạn chế truy cập theo yêu cầu bản quyền${b.rightsHolder ? ` (${b.rightsHolder})` : ""}.`}
                      {b.officialUrl && (
                        <>
                          {" "}
                          <a
                            href={b.officialUrl}
                            target="_blank"
                            rel="noreferrer"
                            style={{ textDecoration: "underline" }}
                          >
                            Đọc tại kênh chính thức →
                          </a>
                        </>
                      )}
                    </span>
                  ) : (
                    <>
                      {last && (
                        <a
                          href={firstReadHref}
                          id="read-first"
                          className="qdb-fbtn is-primary"
                        >
                          <svg
                            viewBox="0 0 24 24"
                            width="16"
                            height="16"
                            fill="none"
                            stroke="currentColor"
                            strokeWidth="2"
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            aria-hidden="true"
                          >
                            <path d="M2 5.5A2.5 2.5 0 0 1 4.5 3H12v17H4.5A2.5 2.5 0 0 0 2 22V5.5Z" />
                            <path d="M22 5.5A2.5 2.5 0 0 0 19.5 3H12v17h7.5A2.5 2.5 0 0 1 22 22V5.5Z" />
                          </svg>
                          <span>
                            {pos?.seq
                              ? `Đọc tiếp · Ch. ${pos.seq}`
                              : "Mở trình đọc"}
                          </span>
                        </a>
                      )}
                      <a
                        href={"/truyen/" + id + "/chuong/1?local=1"}
                        className="qdb-fbtn"
                      >
                        <svg
                          viewBox="0 0 24 24"
                          width="16"
                          height="16"
                          fill="none"
                          stroke="currentColor"
                          strokeWidth="2"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          aria-hidden="true"
                        >
                          <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Z" />
                          <path d="M14 2v6h6" />
                          <path d="M8 15h8M8 11h3" />
                        </svg>
                        <span>Mở .TXT trên máy</span>
                      </a>
                    </>
                  )}
                  {isNumeric && (
                    <button
                      type="button"
                      className={"qdb-fbtn" + (isSaved ? " is-saved" : "")}
                      disabled={shelfBusy}
                      aria-pressed={isSaved}
                      onClick={() => void toggleShelf()}
                    >
                      <svg
                        viewBox="0 0 24 24"
                        width="16"
                        height="16"
                        fill={isSaved ? "currentColor" : "none"}
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        aria-hidden="true"
                      >
                        <path d="M6 3h12a1 1 0 0 1 1 1v17l-7-4-7 4V4a1 1 0 0 1 1-1Z" />
                      </svg>
                      <span>
                        {isSaved ? t("book.inShelf") : t("book.addShelf")}
                      </span>
                    </button>
                  )}
                  <a
                    href={`/lien-he?novel=${encodeURIComponent(id)}&title=${encodeURIComponent(b.title || "")}`}
                    className="qdb-fbtn"
                  >
                    <svg
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                      aria-hidden="true"
                    >
                      <path d="M4 21V4" />
                      <path d="M4 5h12l-2 4 2 4H4" />
                    </svg>
                    <span>{t("reader.report")}</span>
                  </a>
                  {shelfMsg && (
                    <span className="qdb-shelf-msg">{shelfMsg}</span>
                  )}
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

                <div className="qdb-author-stats">
                  <div>
                    <b>{formatCh(chapters.length || b.total)}</b>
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
              {!b.rightsBlocked && (
              <div className="qdb-main-stack">
                {/* Ephemeral RAM Synopsis (Zero DB storage) + Automatic Client-side Translation */}
                <section
                  id="gioi-thieu"
                  className="qdb-card"
                  aria-labelledby="synopsis-heading"
                >
                  <div className="qdb-card-head">
                    <h2 id="synopsis-heading">{t("book.synopsis")}</h2>
                    {rawSynopsis && (
                      <button
                        type="button"
                        className={
                          "qdb-fbtn" +
                          (!synBusy && (showRawSynopsis || !activeViSynopsis)
                            ? " is-primary"
                            : "")
                        }
                        disabled={synBusy}
                        onClick={toggleSynopsisTranslate}
                      >
                        <svg
                          viewBox="0 0 24 24"
                          width="16"
                          height="16"
                          fill="none"
                          stroke="currentColor"
                          strokeWidth="2"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                          aria-hidden="true"
                        >
                          <path d="m5 8 6 6" />
                          <path d="m4 14 6-6 2-3" />
                          <path d="M2 5h12" />
                          <path d="M7 2h1" />
                          <path d="m22 22-5-10-5 10" />
                          <path d="M14 18h6" />
                        </svg>
                        <span>
                          {synBusy
                            ? "Đang dịch cục bộ…"
                            : !showRawSynopsis && activeViSynopsis
                              ? "Xem nguyên văn gốc"
                              : t("book.translateSynopsis")}
                        </span>
                      </button>
                    )}
                  </div>
                  <p
                    id="synopsis"
                    className="qdb-synopsis-text"
                    style={{ whiteSpace: "pre-line" }}
                  >
                    {activeViSynopsis ||
                      rawSynopsis ||
                      (synHydrating
                        ? "Đang tải giới thiệu tạm thời từ nguồn mở…"
                        : "Trang này không lưu trữ văn án hay ảnh bìa trên máy chủ. Văn án chỉ được tải tạm qua RAM khi nguồn mở phản hồi và dịch cục bộ trên trình duyệt của bạn.")}
                  </p>
                  <p style={{ marginTop: 10, fontSize: 12.5, color: "#666" }}>
                    Chủ sở hữu bản quyền có thể gửi yêu cầu tạm ẩn tức thời tại{" "}
                    <a
                      href={`/lien-he?novel=${encodeURIComponent(id)}&title=${encodeURIComponent(b.title || "")}`}
                      style={{ color: "#c8421b", fontWeight: 600 }}
                    >
                      Trang Bản quyền
                    </a>
                    .
                  </p>
                </section>

                {/* Multi-Source Card */}
                {sources.length > 0 && (
                  <section
                    id="nguon-truyen"
                    className="qdb-card"
                    aria-labelledby="sources-heading"
                  >
                    <div className="qdb-card-head">
                      <h2 id="sources-heading">
                        {t("book.sourcesTitle")} <span>({sources.length})</span>
                      </h2>
                      {b.originalTitle && (
                        <span style={{ fontSize: 12.5, color: "#888" }}>
                          Gốc: {b.originalTitle}
                        </span>
                      )}
                    </div>
                    <div className="sources-pills" role="list">
                      {sources.map((s, idx) => {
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
                            onClick={() => selectSource(s.id)}
                          >
                            <span className="source-dot" aria-hidden="true" />
                            <span className="source-name">
                              {sourceShortCode(s, idx)}
                            </span>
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

                {/* 3-Column Catalog Card (.book-catalog) */}
                <section
                  id="muc-luc"
                  className="qdb-card"
                  aria-labelledby="toc-heading"
                >
                  <div className="qdb-card-head">
                    <h2 id="toc-heading">
                      {t("book.toc")}{" "}
                      <span id="toc-count">
                        · {formatChLong(chapters.length)}
                      </span>
                    </h2>
                    <div className="toc-tools" id="toc-tools">
                      {b.activeSource &&
                        (b.activeSource.health === "active" ||
                          b.activeSource.health === "vip_only") && (
                          <button
                            type="button"
                            id="refresh-toc"
                            className="toc-refresh-btn"
                            onClick={() => setRefreshTick((n) => n + 1)}
                          >
                            <svg
                              viewBox="0 0 24 24"
                              width="14"
                              height="14"
                              fill="none"
                              stroke="currentColor"
                              strokeWidth="2"
                              strokeLinecap="round"
                              strokeLinejoin="round"
                              aria-hidden="true"
                            >
                              <path d="M21 12a9 9 0 1 1-2.64-6.36" />
                              <path d="M21 3v6h-6" />
                            </svg>
                            <span>{t("book.refreshToc")}</span>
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
                        : tocHydrating
                          ? `Đang đồng bộ danh sách ${formatChLong(b.bestTotal || b.total)} từ nguồn mở… (Bạn có thể bấm Đọc ngay ở trên mà không cần chờ).`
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
              )}

              {/* Full-Width Bottom Section: Truyện cùng tác giả */}
              <aside className="qdb-side-stack">
                {sameAuthorBooks.length > 0 && (
                  <div className="qdb-side-card">
                    <div className="qdb-card-head">
                      <h2>{t("book.sameAuthor")}</h2>
                      {authorName && (
                        <a
                          href={"/tim-kiem?q=" + encodeURIComponent(authorName)}
                          style={{
                            fontSize: 13,
                            color: "#bf2c24",
                            fontWeight: 600,
                          }}
                        >
                          {t("home.viewAll")} ›
                        </a>
                      )}
                    </div>
                    <div className="qdb-rel-list">
                      {sameAuthorBooks.map((rb) => (
                        <a
                          key={rb.id}
                          href={"/truyen/" + rb.id}
                          className="qdb-rel-item"
                        >
                          <div className="qdb-rel-cover">
                            <BookCover
                              title={rb.title}
                              author={rb.author}
                              genre={rb.genre}
                              coverUrl={rb.cover}
                            />
                          </div>
                          <div className="qdb-rel-info">
                            <strong>{rb.title}</strong>
                            <span>{formatCh(rb.total)} chương</span>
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
