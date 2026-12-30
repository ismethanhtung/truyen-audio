import { useState } from "react";
import { TranslationAudit } from "./TranslationAudit";
import { WordInspector } from "./WordInspector";
import { Topbar } from "../Topbar/Topbar";
import { chapterLabel } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { navigateBack } from "../../lib/mobileNav";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import { useReader } from "./useReader";
import type { PageProps } from "../../App";
import "../Topbar/topbar.css";
import "./reader.css";
const READER_COLORS = [
  "#eae2cd",
  "#ffffff",
  "#000000",
  "#cccccc",
  "#a3e6a1",
  "#a8d5ec",
  "#d4ffff",
  "#8c8c8c",
  "#fddcdc",
  "#6e3535",
  "#5ac491",
  "#c99ce6",
  "#1a7040",
  "#e6e6e6",
];

const READER_FONTS = [
  "Be Vietnam Pro",
  "Helvetica",
  "Arial",
  "Georgia",
  "Times New Roman",
  "System UI",
];

export function ReaderView(_props: PageProps) {
  const isMobile = useIsMobileViewport(768);
  const { t } = useI18n();
  const {
    story,
    seq,
    sourceId,
    go,
    vi,
    translating,
    tokens,
    retranslateAfterDictSave,
    clientEngine,
    dictStage,
    dictProgress,
    toggleClientTranslate,
    localMode,
    setLocalMode,
    openLocalFile,
    openLocalPaste,
    mode,
    setMode,
    dark,
    cycleTheme,
    font,
    setFont,
    size,
    resize,
    prefs,
    updatePrefs,
    resetReaderPrefs,
    message,
    url,
    body,
    book,
    chapter,
    loadError,
    chapters,
    prevChapterId,
    nextChapterId,
    dialog,
    ready,
    signed,
    bookmark,
    saved,
    report,
  } = useReader();
  const [pasteText, setPasteText] = useState("");
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const bookUrl = "/truyen/" + story + (sourceId ? "?source=" + sourceId : "");
  const paragraphs = chapter?.body
    ? chapter.body.split(/\n+/).filter((p) => p.trim())
    : [];
  const themeLabel =
    mode === "dark"
      ? t("reader.themeDark")
      : mode === "sepia"
        ? t("reader.themeSepia")
        : t("reader.themeLight");
  const engineLabel = !vi
    ? "Nguyên văn (Chưa dịch)"
    : clientEngine === "client-vietphrase"
      ? "VietPhrase cục bộ (Trên máy bạn)"
      : dictStage === "failed-full"
        ? "Hán–Việt cục bộ (Chưa tải được bộ VietPhrase)"
        : `Hán–Việt cục bộ (Đang nạp VietPhrase ${dictProgress > 0 ? dictProgress + "%" : "…"})`;

  return (
    <>
      <a className="skip" href="#reader">
        Đến nội dung chương
      </a>
      {isMobile ? (
        <header className="rdm-topbar" aria-label="Thanh đọc truyện">
          <a
            href={bookUrl}
            className="rdm-back"
            aria-label="Về trang truyện"
            onClick={(e) => {
              e.preventDefault();
              navigateBack(bookUrl);
            }}
          >
            <svg
              viewBox="0 0 24 24"
              width="20"
              height="20"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.1"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <path d="M15 18l-6-6 6-6" />
            </svg>
            <span>{book?.title || (localMode ? "Tệp cục bộ" : "Trang truyện")}</span>
          </a>
          <div className="rdm-top-acts">
            <button
              id="convertBtn"
              type="button"
              className={"rdm-pill-btn" + (!vi ? " is-active" : "")}
              aria-pressed={vi}
              onClick={() => void toggleClientTranslate()}
              disabled={!chapter?.body || translating}
            >
              {translating ? "Đang dịch…" : vi ? "Nguyên văn" : "Dịch"}
            </button>
          </div>
        </header>
      ) : (
        <Topbar page="reader" utilityOnly />
      )}
      <main
        id="reader"
        className={"sheet" + (isMobile ? " is-mobile" : "")}
        tabIndex={-1}
      >
        <article aria-labelledby="title">
          {isMobile ? (
            <>
              <div className="rdm-ch-head">
                <h1 id="title" className="rdm-ch-title" aria-live="polite">
                  {chapter ? (
                    chapterLabel(chapter)
                  ) : loadError ? (
                    loadError
                  ) : (
                    <span
                      className="rd-skel rd-skel-ch"
                      aria-label="Đang tải chương…"
                    />
                  )}
                </h1>
                {dictStage === "loading-full" && (
                  <div className="rdm-dict-note">
                    Đang nạp bộ từ điển vào trình duyệt…
                  </div>
                )}
              </div>
              <nav className="rdm-simple-nav is-top" aria-label="Điều hướng chương">
                <button
                  type="button"
                  disabled={!prevChapterId}
                  onClick={() => go(prevChapterId)}
                >
                  ‹ Trước
                </button>
                <span className="rdm-nav-sep" aria-hidden="true" />
                <button
                  type="button"
                  onClick={() => dialog("toc")?.showModal()}
                >
                  Mục lục
                </button>
                <span className="rdm-nav-sep" aria-hidden="true" />
                <button
                  type="button"
                  disabled={!nextChapterId}
                  onClick={() => go(nextChapterId)}
                >
                  Sau ›
                </button>
              </nav>
            </>
          ) : (
            <>
              <div className="chapter-heading reader-title-block">
                {book?.title ? (
                  <a className="reader-book-title" href={bookUrl}>
                    {book.title}
                  </a>
                ) : !localMode ? (
                  <div className="rd-skel rd-skel-book" aria-hidden="true" />
                ) : null}
                <h1 id="title" className="reader-chapter-title" aria-live="polite">
                  {chapter ? (
                    chapterLabel(chapter)
                  ) : loadError ? (
                    loadError
                  ) : (
                    <span
                      className="rd-skel rd-skel-ch"
                      aria-label="Đang tải chương…"
                    />
                  )}
                </h1>
              </div>
              <nav className="reader-strip-nav" aria-label="Điều hướng chương">
                <button
                  type="button"
                  disabled={!prevChapterId}
                  onClick={() => go(prevChapterId)}
                >
                  {t("reader.prev")}
                </button>
                <a href={bookUrl} className="reader-strip-toc">
                  {t("reader.toc")}
                </a>
                <button
                  type="button"
                  disabled={!nextChapterId}
                  onClick={() => go(nextChapterId)}
                >
                  {t("reader.next")}
                </button>
              </nav>
              <div className="chapter-meta">
                <div className="reader-action-row">
                  <button
                    id="convertBtn"
                    className={"translation-toggle" + (!vi ? " is-primary" : "")}
                    type="button"
                    aria-pressed={vi}
                    onClick={() => void toggleClientTranslate()}
                    disabled={!chapter?.body || translating}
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
                      {translating
                        ? t("reader.translating")
                        : vi
                          ? t("reader.showRaw")
                          : t("reader.translate")}
                    </span>
                  </button>
                  <a
                    href={`/lien-he?novel=${story}`}
                    className="translation-toggle"
                    style={{ textDecoration: "none" }}
                  >
                    <svg
                      viewBox="0 0 24 24"
                      width="15"
                      height="15"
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
                </div>
                {dictStage === "loading-full" && (
                  <div style={{ marginTop: 6, fontSize: 12, opacity: 0.72 }}>
                    Đang nạp bộ từ điển vào trình duyệt…
                  </div>
                )}
              </div>
            </>
          )}

          {localMode && (
            <section
              style={{
                margin: "14px 0 20px",
                padding: "14px 16px",
                border: "1px dashed #c9c3b8",
                borderRadius: 10,
                background: "rgba(128,128,128,0.06)",
              }}
            >
              <div style={{ fontWeight: 600, marginBottom: 8, fontSize: 14 }}>
                Trình đọc Tệp Cục Bộ (100% chạy trên trình duyệt của bạn, không
                tải lên máy chủ)
              </div>
              <div
                style={{
                  display: "flex",
                  gap: 10,
                  flexWrap: "wrap",
                  alignItems: "center",
                  marginBottom: 10,
                }}
              >
                <input
                  id="localFileInput"
                  type="file"
                  accept=".txt,text/plain"
                  onChange={(e) => {
                    const f = e.target.files?.[0];
                    if (f) void openLocalFile(f);
                  }}
                />
              </div>
              <textarea
                rows={3}
                value={pasteText}
                onChange={(e) => setPasteText(e.target.value)}
                placeholder="Hoặc dán đoạn văn bản tiếng Trung từ thiết bị của bạn vào đây rồi bấm Nạp vào trình đọc…"
                style={{
                  width: "100%",
                  boxSizing: "border-box",
                  padding: 10,
                  borderRadius: 8,
                  border: "1px solid #d5d0c7",
                  font: "inherit",
                  fontSize: 13.5,
                }}
              />
              <div style={{ marginTop: 8, display: "flex", gap: 8 }}>
                <button
                  type="button"
                  className="translation-toggle"
                  onClick={() => openLocalPaste(pasteText)}
                  disabled={!pasteText.trim()}
                >
                  Nạp văn bản cục bộ
                </button>
              </div>
            </section>
          )}

          <div
            id="content"
            ref={body}
            className="chapter-body"
            aria-busy={!localMode && !chapter && !loadError}
          >
            {loadError ? (
              <p className="empty">
                {loadError}{" "}
                <button
                  type="button"
                  className="translation-toggle"
                  onClick={() => setLocalMode(true)}
                >
                  Mở tệp .TXT trên máy của bạn
                </button>
              </p>
            ) : chapter && vi && tokens.length > 0 ? (
              <WordInspector
                storyId={story}
                tokens={tokens}
                onSaved={() => void retranslateAfterDictSave()}
                report={report}
              />
            ) : chapter && paragraphs.length > 0 ? (
              paragraphs.map((p, i) => <p key={i}>{p}</p>)
            ) : chapter ? (
              <p className="empty">
                {chapter.note || "Chương này chưa có nội dung."}{" "}
                <button
                  type="button"
                  className="translation-toggle"
                  onClick={() => setLocalMode(true)}
                >
                  Đọc từ tệp .TXT trên máy
                </button>
              </p>
            ) : localMode ? (
              <p className="empty">
                Hãy chọn tệp <code>.txt</code> từ thiết bị hoặc dán văn bản
                tiếng Trung ở khung phía trên, sau đó nhấn nút{" "}
                <strong>Dịch trên thiết bị</strong>.
              </p>
            ) : (
              <div
                className="rd-skel-body"
                aria-label="Đang tải nội dung chương…"
              >
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "92%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "98%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "84%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "62%" }}
                />
                <div className="rd-skel-gap" />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "95%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "89%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "96%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "71%" }}
                />
                <div className="rd-skel-gap" />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "90%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "94%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "56%" }}
                />
                <div className="rd-skel-gap" />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "97%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "86%" }}
                />
                <div
                  className="rd-skel rd-skel-line"
                  style={{ width: "48%" }}
                />
              </div>
            )}
          </div>
        </article>
        {isMobile ? (
          <nav className="rdm-simple-nav is-bottom" aria-label="Chuyển chương">
            <button
              id="prevBot"
              type="button"
              disabled={!prevChapterId}
              onClick={() => go(prevChapterId)}
            >
              ‹ Trước
            </button>
            <span className="rdm-nav-sep" aria-hidden="true" />
            <button
              id="tocBot"
              type="button"
              onClick={() => dialog("toc")?.showModal()}
            >
              Mục lục
            </button>
            <span className="rdm-nav-sep" aria-hidden="true" />
            <button
              id="nextBot"
              type="button"
              disabled={!nextChapterId}
              onClick={() => go(nextChapterId)}
            >
              Sau ›
            </button>
          </nav>
        ) : (
          <nav
            className="reader-strip-nav reader-strip-nav-bottom"
            aria-label="Chuyển chương"
          >
            <button
              id="prevBot"
              type="button"
              disabled={!prevChapterId}
              onClick={() => go(prevChapterId)}
            >
              {t("reader.prev")}
            </button>
            <a id="tocBot" className="reader-strip-toc" href={bookUrl}>
              {t("reader.toc")}
            </a>
            <button
              id="nextBot"
              type="button"
              disabled={!nextChapterId}
              onClick={() => go(nextChapterId)}
            >
              {t("reader.next")}
            </button>
          </nav>
        )}
      </main>
      {isMobile ? (
        <>
          <div
            className={"rdm-fab-backdrop" + (mobileMenuOpen ? " is-open" : "")}
            aria-hidden="true"
            onClick={() => setMobileMenuOpen(false)}
          />
          <div
            className={"rdm-fab-stack" + (mobileMenuOpen ? " is-open" : "")}
            role="menu"
            aria-label="Công cụ đọc"
            aria-hidden={!mobileMenuOpen}
          >
            <button
              id="saveBtn"
              type="button"
              className="rdm-sq-item"
              tabIndex={mobileMenuOpen ? 0 : -1}
              disabled={!ready}
              aria-pressed={saved}
              onClick={() => {
                bookmark();
                setMobileMenuOpen(false);
              }}
            >
              <span className="rdm-sq-label">
                {saved ? t("reader.saved") : t("reader.save")}
              </span>
              <span className="rdm-sq-ico is-pink" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none">
                  <defs>
                    <linearGradient id="rdm-g-pink" x1="6" y1="5" x2="26" y2="27" gradientUnits="userSpaceOnUse">
                      <stop stopColor="#FF7585" />
                      <stop offset="1" stopColor="#EE3E54" />
                    </linearGradient>
                  </defs>
                  <path
                    d="M9.5 7.5A2.5 2.5 0 0 1 12 5h8a2.5 2.5 0 0 1 2.5 2.5v18.8a1 1 0 0 1-1.56.83L16 23.6l-4.94 3.53A1 1 0 0 1 9.5 26.3V7.5Z"
                    fill="url(#rdm-g-pink)"
                  />
                  <rect x="13" y="10.5" width="6" height="2" rx="1" fill="#fff" opacity="0.9" />
                </svg>
              </span>
            </button>

            <button
              id="tocBtn"
              type="button"
              className="rdm-sq-item"
              tabIndex={mobileMenuOpen ? 0 : -1}
              onClick={() => {
                setMobileMenuOpen(false);
                dialog("toc")?.showModal();
              }}
            >
              <span className="rdm-sq-label">{t("reader.toc")}</span>
              <span className="rdm-sq-ico is-blue" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none">
                  <defs>
                    <linearGradient id="rdm-g-blue" x1="7" y1="6" x2="25" y2="26" gradientUnits="userSpaceOnUse">
                      <stop stopColor="#77B1FF" />
                      <stop offset="1" stopColor="#4383F5" />
                    </linearGradient>
                  </defs>
                  <rect x="6.5" y="6" width="19" height="20" rx="4.5" fill="url(#rdm-g-blue)" />
                  <rect x="10.5" y="11" width="11" height="2.2" rx="1.1" fill="#fff" opacity="0.92" />
                  <rect x="10.5" y="15.2" width="11" height="2.2" rx="1.1" fill="#fff" opacity="0.88" />
                  <rect x="10.5" y="19.4" width="7.5" height="2.2" rx="1.1" fill="#fff" opacity="0.85" />
                </svg>
              </span>
            </button>

            <button
              id="themeBtn"
              type="button"
              className="rdm-sq-item"
              tabIndex={mobileMenuOpen ? 0 : -1}
              aria-pressed={dark}
              onClick={cycleTheme}
            >
              <span className="rdm-sq-label">{themeLabel}</span>
              <span className="rdm-sq-ico is-amber" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none">
                  <defs>
                    <linearGradient id="rdm-g-amber" x1="7" y1="6" x2="25" y2="26" gradientUnits="userSpaceOnUse">
                      <stop stopColor="#FFD26A" />
                      <stop offset="1" stopColor="#F59B23" />
                    </linearGradient>
                  </defs>
                  {dark ? (
                    <>
                      <circle cx="16" cy="16" r="5.5" fill="url(#rdm-g-amber)" />
                      <path
                        d="M16 5.5v2.6M16 23.9v2.6M5.5 16h2.6M23.9 16h2.6M8.6 8.6l1.8 1.8M21.6 21.6l1.8 1.8M23.4 8.6l-1.8 1.8M10.4 21.6l-1.8 1.8"
                        stroke="#F59B23"
                        strokeWidth="2.2"
                        strokeLinecap="round"
                      />
                    </>
                  ) : (
                    <path
                      d="M23.6 19.2A8.6 8.6 0 0 1 12.8 8.4a8.8 8.8 0 1 0 10.8 10.8Z"
                      fill="url(#rdm-g-amber)"
                    />
                  )}
                </svg>
              </span>
            </button>

            <button
              id="fontBtn"
              type="button"
              className="rdm-sq-item"
              tabIndex={mobileMenuOpen ? 0 : -1}
              onClick={() => {
                setMobileMenuOpen(false);
                dialog("font")?.showModal();
              }}
            >
              <span className="rdm-sq-label">{t("reader.settings")}</span>
              <span className="rdm-sq-ico is-purple" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none">
                  <defs>
                    <linearGradient id="rdm-g-purple" x1="7" y1="6" x2="25" y2="26" gradientUnits="userSpaceOnUse">
                      <stop stopColor="#A892FF" />
                      <stop offset="1" stopColor="#6E52F5" />
                    </linearGradient>
                  </defs>
                  <rect x="6" y="7" width="20" height="18" rx="5" fill="url(#rdm-g-purple)" />
                  <path
                    d="M11.8 20.5 15.2 11.5h1.7l3.4 9h-2l-.7-2h-3.1l-.7 2h-2Zm3.3-3.6h2l-1-3-1 3Z"
                    fill="#fff"
                  />
                </svg>
              </span>
            </button>

            <button
              id="shareBtn"
              type="button"
              className="rdm-sq-item"
              tabIndex={mobileMenuOpen ? 0 : -1}
              onClick={() => {
                setMobileMenuOpen(false);
                dialog("share")?.showModal();
              }}
            >
              <span className="rdm-sq-label">{t("reader.share")}</span>
              <span className="rdm-sq-ico is-green" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none">
                  <defs>
                    <linearGradient id="rdm-g-green" x1="7" y1="6" x2="25" y2="26" gradientUnits="userSpaceOnUse">
                      <stop stopColor="#66DF8E" />
                      <stop offset="1" stopColor="#26B966" />
                    </linearGradient>
                  </defs>
                  <circle cx="21.5" cy="9.5" r="3.5" fill="url(#rdm-g-green)" />
                  <circle cx="10.5" cy="16" r="3.5" fill="url(#rdm-g-green)" />
                  <circle cx="21.5" cy="22.5" r="3.5" fill="url(#rdm-g-green)" />
                  <path
                    d="M13.5 14.3 18.5 11.2M13.5 17.7 18.5 20.8"
                    stroke="#26B966"
                    strokeWidth="2.2"
                    strokeLinecap="round"
                  />
                </svg>
              </span>
            </button>

            <a
              id="reportBtn"
              href={`/lien-he?novel=${story}`}
              className="rdm-sq-item"
              tabIndex={mobileMenuOpen ? 0 : -1}
              onClick={() => setMobileMenuOpen(false)}
            >
              <span className="rdm-sq-label">Báo cáo</span>
              <span className="rdm-sq-ico is-coral" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none">
                  <defs>
                    <linearGradient id="rdm-g-coral" x1="8" y1="6" x2="25" y2="25" gradientUnits="userSpaceOnUse">
                      <stop stopColor="#FF9B6A" />
                      <stop offset="1" stopColor="#F05638" />
                    </linearGradient>
                  </defs>
                  <path
                    d="M9.5 6.5v19"
                    stroke="#F05638"
                    strokeWidth="2.4"
                    strokeLinecap="round"
                  />
                  <path
                    d="M10.5 7.5h12.2a1 1 0 0 1 .84 1.54L21.3 12.5l2.24 3.46a1 1 0 0 1-.84 1.54H10.5v-10Z"
                    fill="url(#rdm-g-coral)"
                  />
                </svg>
              </span>
            </a>
          </div>

          <button
            type="button"
            className={"rdm-fab" + (mobileMenuOpen ? " is-open" : "")}
            aria-label={mobileMenuOpen ? "Đóng công cụ đọc" : "Mở công cụ đọc"}
            aria-expanded={mobileMenuOpen}
            onClick={() => setMobileMenuOpen((v) => !v)}
          >
            <span className="rdm-fab-glyph is-grid" aria-hidden="true">
              <svg viewBox="0 0 32 32" width="28" height="28" fill="none">
                <defs>
                  <linearGradient id="rdm-fab-grad" x1="6" y1="6" x2="26" y2="26" gradientUnits="userSpaceOnUse">
                    <stop stopColor="#FF7585" />
                    <stop offset="1" stopColor="#EE3E54" />
                  </linearGradient>
                </defs>
                <rect x="7" y="7" width="8" height="8" rx="2.6" fill="url(#rdm-fab-grad)" />
                <rect x="17" y="7" width="8" height="8" rx="2.6" fill="url(#rdm-fab-grad)" opacity="0.62" />
                <rect x="7" y="17" width="8" height="8" rx="2.6" fill="url(#rdm-fab-grad)" opacity="0.62" />
                <rect x="17" y="17" width="8" height="8" rx="2.6" fill="url(#rdm-fab-grad)" />
              </svg>
            </span>
            <span className="rdm-fab-glyph is-close" aria-hidden="true">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round">
                <path d="M6.5 6.5l11 11M17.5 6.5l-11 11" />
              </svg>
            </span>
          </button>
        </>
      ) : (
      <nav className="reader-tools" aria-label="Công cụ đọc">
        <button
          id="saveBtn"
          type="button"
          disabled={!ready}
          onClick={bookmark}
          aria-pressed={saved}
        >
          <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            <path
              fillRule="evenodd"
              clipRule="evenodd"
              d="M22.2659 16.604C22.5416 16.6279 22.7524 16.9501 22.75 17.2249C22.7476 17.4942 22.5502 17.791 22.2827 17.821C22.2716 17.8223 22.2608 17.8231 22.2496 17.8241C22.1002 17.8382 20.9498 17.9429 19.7693 17.9429C18.606 17.9429 17.447 17.8249 17.2672 17.8058C17.2506 17.804 17.2347 17.8028 17.2182 17.8007C16.9526 17.767 16.75 17.4932 16.75 17.2249C16.75 16.9519 16.9602 16.6587 17.234 16.6351L18.6765 16.4879C19.3742 16.4277 20.0758 16.4279 20.7735 16.4884L22.2659 16.604Z"
            />
            <path
              fillRule="evenodd"
              clipRule="evenodd"
              d="M19.1563 14.6823C19.1802 14.4067 19.5023 14.1959 19.7772 14.1983 20.0464 14.2006 20.3432 14.398 20.3733 14.6655 20.3745 14.6767 20.3753 14.6875 20.3764 14.6987 20.3905 14.8481 20.4951 15.9985 20.4951 17.179 20.4951 18.3422 20.3771 19.5012 20.358 19.6811 20.3562 19.6977 20.3551 19.7135 20.353 19.7301 20.3192 19.9956 20.0454 20.1982 19.7772 20.1982 19.5041 20.1982 19.2109 19.9881 19.1873 19.7142L19.0401 18.2717C18.9799 17.574 18.9801 16.8724 19.0406 16.1748L19.1563 14.6823zM3.5 6.74515C3.49998 5.5025 4.50735 4.49512 5.75 4.49512H9.1516C11.2227 4.49512 12.9016 6.17402 12.9016 8.24507L12.9017 19.6994C12.9017 20.0185 12.6998 20.3027 12.3984 20.4076 12.097 20.5126 11.7622 20.4153 11.564 20.1652 10.801 19.2025 9.62125 18.5862 8.296 18.5862H5.75013C4.5075 18.5862 3.50015 17.5788 3.50013 16.3362L3.5 6.74515zM5.75 5.99512C5.33578 5.99512 4.99999 6.33091 5 6.74513L5.00013 16.3362C5.00014 16.7504 5.33592 17.0862 5.75013 17.0862H8.296C9.4427 17.0862 10.5101 17.4266 11.4017 18.011L11.4016 8.24509C11.4016 7.00246 10.3942 5.99512 9.1516 5.99512H5.75z"
            />
            <path
              fillRule="evenodd"
              clipRule="evenodd"
              d="M18.2461 4.49512C19.4887 4.49512 20.4961 5.50248 20.4961 6.74512L20.3205 12.3478C20.3116 12.631 20.0795 12.856 19.7962 12.856C19.5165 12.856 19.286 12.6365 19.2722 12.3572L18.9961 6.74512C18.9961 6.3309 18.6603 5.99512 18.2461 5.99512H15.1514C13.9087 5.99512 12.9014 7.00248 12.9014 8.24512V17.9929C13.659 17.4962 14.4786 17.2632 15.4114 17.2043C15.6902 17.1868 15.917 17.4155 15.917 17.6949C15.917 17.9742 15.6886 18.1963 15.414 18.2481C14.3149 18.4552 13.4033 19.3091 12.7391 20.147C12.5409 20.3971 12.2061 20.4944 11.9047 20.3895C11.6033 20.2845 11.4014 20.0003 11.4014 19.6812V8.24512C11.4014 6.17405 13.0803 4.49512 15.1514 4.49512H18.2461Z"
            />
          </svg>
          <span>{saved ? t("reader.saved") : t("reader.save")}</span>
        </button>
        <a id="tocBtn" className="reader-tool-link" href={bookUrl}>
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <rect x="4.5" y="3.5" width="15" height="17" rx="2" />
            <path d="M8.5 8.5h7M8.5 12h7M8.5 15.5h4.5" />
          </svg>
          <span>{t("reader.toc")}</span>
        </a>
        <button
          id="themeBtn"
          type="button"
          aria-pressed={dark}
          onClick={cycleTheme}
          title="Chuyển nền đọc: Sáng → Vàng kem → Tối"
        >
          <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            <g className="moon-icon">
              <path
                fillRule="evenodd"
                clipRule="evenodd"
                d="M17.8594 7.73041C17.7972 7.69239 17.7427 7.64339 17.6963 7.58716C16.7647 6.4575 15.2771 5.68597 13.8177 5.26246C14.1694 6.39374 14.2536 7.59817 14.0468 8.80275C13.7934 10.2806 13.1057 11.6041 12.1336 12.6481C11.1969 13.7241 9.95246 14.5465 8.50907 14.953C7.33274 15.2846 6.12614 15.3268 4.96433 15.0953C6.29448 18.3564 9.83676 20.2784 13.4209 19.4638C17.0706 18.6337 19.473 14.3522 19.0113 10.6489C19.0043 10.5926 19.0046 10.5357 19.0132 10.4795C19.1125 9.83164 20.0361 9.80445 20.1734 10.4454L20.3209 11.1344C20.9476 15.7137 18.304 20.0577 13.7895 21.0845C8.98859 22.1757 4.23275 19.2523 3.03569 14.5386L3.02941 14.5138L3.02466 14.4887C3.00155 14.3668 2.99216 14.238 2.9988 14.115C3.00213 14.0535 3.01028 13.9781 3.0295 13.8974C3.0457 13.8293 3.08423 13.6932 3.18337 13.5559C3.41601 13.2337 3.76588 13.1975 3.83752 13.1901C3.84002 13.1898 3.84398 13.1894 3.84398 13.1894C4.12938 13.1579 4.42979 13.2281 4.6911 13.3172L4.70929 13.3195L4.77352 13.3384C5.83528 13.6501 6.96025 13.6628 8.0583 13.3532C9.08414 13.0643 9.98559 12.5027 10.6941 11.7606L10.6851 11.7513C10.7579 11.6813 10.829 11.6094 10.8982 11.5358C10.9641 11.4594 11.0281 11.3812 11.0901 11.3016L11.1003 11.3095C11.7642 10.5273 12.2285 9.57227 12.4086 8.52184C12.6017 7.39745 12.4715 6.2798 12.0505 5.25644L12.0251 5.19454L12.0209 5.17668C11.9049 4.92613 11.8037 4.6347 11.8052 4.34757C11.8052 4.34757 11.8052 4.34358 11.8052 4.34107C11.8051 4.26905 11.8045 3.91732 12.1006 3.65227C12.2268 3.53932 12.3581 3.48678 12.4241 3.46355C12.5024 3.43599 12.5765 3.42001 12.6374 3.41026C12.759 3.39081 12.8881 3.38668 13.0118 3.39691L13.0372 3.39902L13.0625 3.40268C15.3442 3.73348 17.2809 5.0675 18.6522 6.73669C18.7451 6.84975 18.7937 6.99224 18.7937 7.13856L18.7937 7.20659C18.7937 7.68616 18.2686 7.9806 17.8594 7.73041Z"
              />
            </g>
            <g
              className="sun-icon"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.65"
              strokeLinecap="round"
            >
              <circle cx="12" cy="12" r="4.25" />
              <path d="M12 2.5v2m0 15v2M2.5 12h2m15 0h2M5.25 5.25l1.4 1.4m10.7 10.7 1.4 1.4m0-13.5-1.4 1.4m-10.7 10.7-1.4 1.4" />
            </g>
          </svg>
          <span>{themeLabel}</span>
        </button>
        <button
          id="fontBtn"
          onClick={() => dialog("font")?.showModal()}
          type="button"
          aria-haspopup="dialog"
        >
          <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            <path d="M10.936 3.90631C11.1694 3.40577 11.7644 3.18921 12.265 3.42262L12.4718 3.51907C12.9863 3.759 13.1981 4.37867 12.9381 4.88337L4.71162 20.8509C4.51384 21.2348 4.03636 21.3771 3.66072 21.164C3.31592 20.9684 3.17927 20.5407 3.3468 20.1815L10.936 3.90631Z" />
            <path d="M13.0903 3.90631C12.8569 3.40577 12.262 3.18921 11.7614 3.42262L11.5482 3.52202C11.0361 3.76084 10.8234 4.37625 11.0788 4.88032L19.1397 20.7889C19.3408 21.1857 19.8198 21.3522 20.2236 21.1656C20.6389 20.9736 20.8192 20.4808 20.6258 20.0662L13.0903 3.90631Z" />
            <path d="M7.61731 12.0747H16.691V13.7615H7.61731V12.0747Z" />
          </svg>
          <span>{t("reader.settings")}</span>
        </button>
        <button
          id="shareBtn"
          onClick={() => dialog("share")?.showModal()}
          type="button"
          aria-haspopup="dialog"
          aria-label={t("reader.share")}
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <rect x="3.5" y="3.5" width="7" height="7" rx="1" />
            <rect x="3.5" y="13.5" width="7" height="7" rx="1" />
            <rect x="13.5" y="3.5" width="7" height="7" rx="1" />
            <path d="M13.5 13.5h3v3h-3zM18.5 13.5h2v2M13.5 19h3.5M19 17.5v3h1.5" />
          </svg>
          <span>{t("reader.share")}</span>
        </button>
      </nav>
      )}
      <dialog id="tocDialog" aria-labelledby="tocTitle">
        <form method="dialog" className="dialog-head">
          <h2 id="tocTitle">Mục lục</h2>
          <button aria-label="Đóng">×</button>
        </form>
        <label htmlFor="chapterSelect">Chọn chương</label>
        <select
          id="chapterSelect"
          value={seq}
          onChange={(e) => go(+e.target.value)}
        >
          {chapters.map((c) => (
            <option key={c.id} value={c.id}>
              {chapterLabel(c)}
            </option>
          ))}
        </select>
        <div className="dialog-actions">
          <button
            id="prevTop"
            type="button"
            disabled={!prevChapterId}
            onClick={() => go(prevChapterId)}
          >
            Chương trước
          </button>
          <button
            id="nextTop"
            type="button"
            disabled={!nextChapterId}
            onClick={() => go(nextChapterId)}
          >
            Chương sau
          </button>
        </div>
        <a id="fullToc" href={"/truyen/" + story + "#muc-luc"}>
          Xem toàn bộ mục lục
        </a>
        {story === 2 && <TranslationAudit />}
      </dialog>
      <dialog
        id="fontDialog"
        className="reader-settings-dialog"
        aria-labelledby="fontTitle"
      >
        <form method="dialog" className="dialog-head">
          <h2 id="fontTitle">{t("reader.settingsTitle")}</h2>
          <button aria-label="Đóng">×</button>
        </form>

        <div className="rs-row">
          <span className="rs-label">{t("reader.bgColor")}</span>
          <input
            type="color"
            className="rs-color-input"
            aria-label="Chọn màu nền tùy chỉnh"
            value={
              prefs.bgColor ||
              (mode === "dark"
                ? "#1e1f22"
                : mode === "sepia"
                  ? "#f4ebd7"
                  : "#f6f4ec")
            }
            onChange={(e) => updatePrefs({ bgColor: e.target.value })}
          />
        </div>
        <div className="rs-swatches">
          {READER_COLORS.map((hex) => (
            <button
              key={"bg-" + hex}
              type="button"
              className={
                "rs-swatch" + (prefs.bgColor === hex ? " is-active" : "")
              }
              style={{
                background: hex,
                color:
                  hex === "#000000" || hex === "#6e3535" || hex === "#1a7040"
                    ? "#fff"
                    : "#111",
              }}
              onClick={() => updatePrefs({ bgColor: hex })}
              title={"Màu nền " + hex}
            >
              A
            </button>
          ))}
        </div>

        <div className="rs-row">
          <span className="rs-label">{t("reader.textColor")}</span>
          <label className="rs-shadow-toggle">
            <span>{t("reader.shadow")}</span>
            <input
              type="checkbox"
              checked={prefs.textShadow}
              onChange={(e) => updatePrefs({ textShadow: e.target.checked })}
            />
          </label>
          <input
            type="color"
            className="rs-color-input"
            aria-label="Chọn màu chữ tùy chỉnh"
            value={
              prefs.textColor ||
              (mode === "dark"
                ? "#c9cbd1"
                : mode === "sepia"
                  ? "#3b2f21"
                  : "#262626")
            }
            onChange={(e) => updatePrefs({ textColor: e.target.value })}
          />
        </div>
        <div className="rs-swatches">
          {READER_COLORS.map((hex) => (
            <button
              key={"fg-" + hex}
              type="button"
              className={
                "rs-swatch is-text" +
                (prefs.textColor === hex ? " is-active" : "")
              }
              style={{ color: hex }}
              onClick={() => updatePrefs({ textColor: hex })}
              title={"Màu chữ " + hex}
            >
              A
            </button>
          ))}
        </div>

        <div className="rs-steppers">
          <div className="rs-stepper">
            <button
              id="fontDown"
              type="button"
              onClick={() => resize(Math.max(14, size - 1))}
              aria-label="Giảm cỡ chữ"
            >
              −
            </button>
            <div className="rs-stepper-val">
              <span className="rs-aa">Aa</span>
              <output id="fontSize" aria-live="polite">
                {size}
              </output>
            </div>
            <button
              id="fontUp"
              type="button"
              onClick={() => resize(Math.min(36, size + 1))}
              aria-label="Tăng cỡ chữ"
            >
              +
            </button>
          </div>
          <div className="rs-stepper">
            <button
              type="button"
              onClick={() =>
                updatePrefs({
                  lineHeight: Math.max(
                    1.1,
                    Math.round((prefs.lineHeight - 0.1) * 10) / 10,
                  ),
                })
              }
              aria-label="Giảm giãn dòng"
            >
              −
            </button>
            <div className="rs-stepper-val">
              <span className="rs-aa">↕</span>
              <output>{prefs.lineHeight.toFixed(1)}</output>
            </div>
            <button
              type="button"
              onClick={() =>
                updatePrefs({
                  lineHeight: Math.min(
                    2.6,
                    Math.round((prefs.lineHeight + 0.1) * 10) / 10,
                  ),
                })
              }
              aria-label="Tăng giãn dòng"
            >
              +
            </button>
          </div>
        </div>

        <select
          className="rs-font-select"
          aria-label="Chọn phông chữ"
          value={prefs.fontFamily}
          onChange={(e) => updatePrefs({ fontFamily: e.target.value })}
        >
          {READER_FONTS.map((f) => (
            <option key={f} value={f}>
              {f}
            </option>
          ))}
        </select>

        <div
          className="rs-align-grid"
          role="group"
          aria-label="Căn lề và thụt đầu dòng"
        >
          <button
            type="button"
            className={!prefs.textIndent ? "is-active" : ""}
            onClick={() => updatePrefs({ textIndent: false })}
            title="Bỏ thụt đầu dòng"
            aria-label="Bỏ thụt đầu dòng"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M21 6H9M21 12H9M21 18H9M6 9l-3 3 3 3" />
            </svg>
          </button>
          <button
            type="button"
            className={prefs.textAlign === "left" ? "is-active" : ""}
            onClick={() => updatePrefs({ textAlign: "left" })}
            title="Căn trái"
            aria-label="Căn trái"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M4 6h16M4 10h10M4 14h16M4 18h10" />
            </svg>
          </button>
          <button
            type="button"
            className={prefs.textAlign === "center" ? "is-active" : ""}
            onClick={() => updatePrefs({ textAlign: "center" })}
            title="Căn giữa"
            aria-label="Căn giữa"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M4 6h16M7 10h10M4 14h16M7 18h10" />
            </svg>
          </button>
          <button
            type="button"
            className={prefs.textAlign === "justify" ? "is-active" : ""}
            onClick={() => updatePrefs({ textAlign: "justify" })}
            title="Căn đều hai bên"
            aria-label="Căn đều hai bên"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M4 6h16M4 10h16M4 14h16M4 18h16" />
            </svg>
          </button>
          <button
            type="button"
            className={prefs.textAlign === "right" ? "is-active" : ""}
            onClick={() => updatePrefs({ textAlign: "right" })}
            title="Căn phải"
            aria-label="Căn phải"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M4 6h16M10 10h10M4 14h16M10 18h10" />
            </svg>
          </button>
          <button
            type="button"
            className={prefs.textIndent ? "is-active" : ""}
            onClick={() => updatePrefs({ textIndent: true })}
            title="Thụt đầu dòng"
            aria-label="Thụt đầu dòng"
          >
            <svg
              viewBox="0 0 24 24"
              width="18"
              height="18"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M21 6H9M21 12H9M21 18H9M3 9l3 3-3 3" />
            </svg>
          </button>
        </div>

        <button type="button" className="rs-reset" onClick={resetReaderPrefs}>
          Đặt lại mặc định
        </button>
      </dialog>
      <dialog id="shareDialog" aria-labelledby="shareTitle">
        <form method="dialog" className="dialog-head">
          <h2 id="shareTitle">Chia sẻ chương</h2>
          <button aria-label="Đóng">×</button>
        </form>
        <label htmlFor="shareUrl">Liên kết đọc</label>
        <div className="share-controls">
          <input id="shareUrl" value={url} type="url" readOnly />
          <button
            id="copyLink"
            onClick={() =>
              navigator.clipboard
                .writeText(url)
                .then(() => report("Đã sao chép"))
                .catch(() => report("Hãy sao chép liên kết ở trên."))
            }
            type="button"
          >
            Sao chép
          </button>
        </div>
        <p id="shareStatus" role="status">
          {message}
        </p>
      </dialog>
      <div
        id="reader-status"
        className="notice"
        role="status"
        hidden={!message}
      >
        {message}
      </div>
    </>
  );
}
