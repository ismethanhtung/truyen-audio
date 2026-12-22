import { useState } from "react";
import { TranslationAudit } from "./TranslationAudit";
import { WordInspector } from "./WordInspector";
import { AudioTTSBar } from "./AudioTTSBar";
import { base, chapterLabel } from "../../lib/api";
import { useReader } from "./useReader";
import type { PageProps } from "../../App";
import "./reader.css";
export function ReaderView({ attributes, active }: PageProps) {
  const {
    story,
    seq,
    sourceId,
    go,
    vi,
    inspect,
    setInspect,
    reloadChapter,
    mode,
    setMode,
    dark,
    cycleTheme,
    font,
    setFont,
    progress,
    size,
    resize,
    message,
    url,
    audio,
    body,
    book,
    chapter,
    loadError,
    chapters,
    index,
    dialog,
    ready,
    signed,
    bookmark,
    saved,
    report,
  } = useReader();
  const [spokenIdx, setSpokenIdx] = useState(-1);
  const paragraphs = chapter?.body
    ? chapter.body.split(/\n+/).filter((p) => p.trim())
    : [];
  const themeLabel =
    mode === "dark" ? "Ban đêm" : mode === "sepia" ? "Vàng kem" : "Ban ngày";

  return (
    <>
      <div className="read-progress" aria-hidden="true">
        <span style={{ width: progress.toFixed(1) + "%" }} />
      </div>
      <a className="skip" href="#reader">
          Đến nội dung chương
        </a>
        <header className="reader-nav">
          <nav className="nav-inner" aria-label="Điều hướng trang đọc">
            <a id="bookLink" href={"/truyen/" + story + (sourceId ? "?source=" + sourceId : "")}>
              <svg
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.65"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="m15 4-8 8 8 8" />
              </svg>
              <span id="bookMeta">{book?.title || "Mục lục"}</span>
            </a>
            <a
              id="accountLink"
              href={
                signed
                  ? "/tai-khoan"
                  : "/dang-nhap?next=" +
                    encodeURIComponent("/truyen/" + story + "/chuong/" + seq)
              }
            >
              {signed ? "Tài khoản" : "Đăng nhập"}
            </a>
          </nav>
        </header>
        <main id="reader" className="sheet" tabIndex={-1}>
          <article aria-labelledby="title">
            <div className="chapter-heading">
              <h1 id="title" aria-live="polite">
                {chapter
                  ? chapterLabel(chapter)
                  : loadError || "Đang tải chương…"}
              </h1>
              <div className="chapter-meta">
                <div className="sub" id="sub">
                  {book?.title} · {book?.author}
                </div>
                <div style={{ display: "flex", gap: 6, alignItems: "center" }}>
                  <button
                    id="convertBtn"
                    className="translation-toggle"
                    type="button"
                    aria-pressed={vi}
                    onClick={() => go(seq, !vi)}
                    disabled={!chapter}
                  >
                    <span>VietPhrase</span>
                  </button>
                  {vi && (
                    <button
                      id="inspectBtn"
                      className="translation-toggle"
                      type="button"
                      aria-pressed={inspect}
                      onClick={() => setInspect(!inspect)}
                      disabled={!chapter}
                      title="Bật chế độ bấm vào từ để xem gốc Hán, Hán–Việt, đa nghĩa và sửa Name"
                    >
                      <span>{inspect ? "Tra từ: Bật" : "Tra từ"}</span>
                    </button>
                  )}
                </div>
              </div>
            </div>
            <audio
              id="chapterAudio"
              ref={audio}
              src={
                chapter?.audio
                  ? base + "/api/audio/" + chapter.audio
                  : undefined
              }
              controls
              preload="none"
              hidden={!chapter?.audio}
              aria-label="Nghe chương truyện"
            />
            {chapter && vi && !chapter.audio && paragraphs.length > 0 && (
              <AudioTTSBar
                paragraphs={paragraphs}
                hasNext={index >= 0 && index < chapters.length - 1}
                onNextChapter={() => go(chapters[index + 1]?.id)}
                onActiveParagraph={(idx) => {
                  setSpokenIdx(idx);
                  if (idx >= 0) {
                    body.current?.children[idx]?.scrollIntoView({
                      behavior: "smooth",
                      block: "center",
                    });
                  }
                }}
              />
            )}
            <div
              id="content"
              ref={body}
              className="chapter-body"
              aria-busy={!chapter}
            >
              {chapter &&
                (inspect && chapter.tokens && chapter.tokens.length > 0 ? (
                  <WordInspector
                    storyId={story}
                    tokens={chapter.tokens}
                    onSaved={reloadChapter}
                    report={report}
                  />
                ) : paragraphs.length > 0 ? (
                  paragraphs.map((p, i) => (
                    <p
                      key={i}
                      className={spokenIdx === i ? "is-speaking" : undefined}
                    >
                      {p}
                    </p>
                  ))
                ) : (
                  <p className="empty">
                    {chapter.note || "Chương này chưa có nội dung."}
                    {chapter.note && (
                      <>
                        {" "}
                        <a
                          href={"/truyen/" + story}
                          style={{ color: "#ed642a", fontWeight: 600, textDecoration: "underline" }}
                        >
                          Quay lại chọn nguồn khác →
                        </a>
                      </>
                    )}
                  </p>
                ))}
            </div>
          </article>
          <nav className="bottom-nav" aria-label="Chuyển chương">
            <button
              id="prevBot"
              type="button"
              disabled={index <= 0}
              onClick={() => go(chapters[index - 1]?.id)}
            >
              Chương trước
            </button>
            <button
              id="tocBot"
              type="button"
              onClick={() => dialog("toc")?.showModal()}
            >
              Mục lục
            </button>
            <button
              id="nextBot"
              type="button"
              disabled={index < 0 || index >= chapters.length - 1}
              onClick={() => go(chapters[index + 1]?.id)}
            >
              Chương sau
            </button>
          </nav>
        </main>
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
            <span>{saved ? "Đã lưu" : "Lưu truyện"}</span>
          </button>
          <button
            id="tocBtn"
            onClick={() => dialog("toc")?.showModal()}
            type="button"
            aria-haspopup="dialog"
          >
            <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path
                d="M4.5 5.75C4.5 4.50736 5.50736 3.5 6.75 3.5H17.25C18.4926 3.5 19.5 4.50736 19.5 5.75V18.25C19.5 19.4926 18.4926 20.5 17.25 20.5H6.75C5.50736 20.5 4.5 19.4926 4.5 18.25V5.75Z"
                stroke="#252525"
                strokeWidth="1.5"
              />
              <path
                fillRule="evenodd"
                clipRule="evenodd"
                d="M8.31738 8.75831C8.31738 8.17312 8.7595 7.91016 9.15259 7.91016L14.9997 8.16598C15.9177 8.16598 15.9177 9.5 14.9997 9.5L9.15259 9.60916C8.7595 9.60916 8.31738 9.34351 8.31738 8.75831zM8.31738 12.6436C8.31738 12.0584 8.7595 11.7954 9.15259 11.7954L13.4997 12C14.4177 12 14.4177 13.3212 13.4997 13.3212L9.15259 13.4944C8.7595 13.4944 8.31738 13.2288 8.31738 12.6436z"
                fill="#252525"
              />
            </svg>
            <span>{book?.title || "Mục lục"}</span>
          </button>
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
            <span>Cỡ chữ</span>
          </button>
          <button
            id="shareBtn"
            onClick={() => dialog("share")?.showModal()}
            type="button"
            aria-haspopup="dialog"
            aria-label="Chia sẻ liên kết chương"
          >
            <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <rect
                x="3.75"
                y="3.75"
                width="6.938"
                height="6.938"
                rx=".75"
                stroke="#252525"
                strokeWidth="1.5"
              />
              <rect
                x="3.75"
                y="13.313"
                width="6.938"
                height="6.938"
                rx=".75"
                stroke="#252525"
                strokeWidth="1.5"
              />
              <rect
                x="13.313"
                y="3.75"
                width="6.938"
                height="6.938"
                rx=".75"
                stroke="#252525"
                strokeWidth="1.5"
              />
              <path
                d="M13.125 12.5625H15V16H13.125V12.5625zM15 16H19.2001V18.2H15V16zM13.125 18.1875H15V21H13.125V18.1875z"
                fill="#252525"
              />
              <path
                d="M18.1875 18.1875H21V19.5C21 20.3284 20.3284 21 19.5 21H18.1875V18.1875zM19.1875 12.5625H21V16.5H19.1875V12.5625z"
                fill="#252525"
              />
            </svg>
            <span>Chia sẻ</span>
          </button>
        </nav>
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
              disabled={index <= 0}
              onClick={() => go(chapters[index - 1]?.id)}
            >
              Chương trước
            </button>
            <button
              id="nextTop"
              type="button"
              disabled={index < 0 || index >= chapters.length - 1}
              onClick={() => go(chapters[index + 1]?.id)}
            >
              Chương sau
            </button>
          </div>
          <a id="fullToc" href={"/truyen/" + story + "#muc-luc"}>
            Xem toàn bộ mục lục
          </a>
          {story === 2 && <TranslationAudit />}
        </dialog>
        <dialog id="fontDialog" aria-labelledby="fontTitle">
          <form method="dialog" className="dialog-head">
            <h2 id="fontTitle">Giao diện &amp; Cỡ chữ</h2>
            <button aria-label="Đóng">×</button>
          </form>
          <div className="font-actions">
            <button
              id="fontDown"
              onClick={() => resize(Math.max(14, size - 2))}
              type="button"
              aria-label="Giảm cỡ chữ"
            >
              A−
            </button>
            <output id="fontSize" aria-live="polite">
              {size}px
            </output>
            <button
              id="fontUp"
              onClick={() => resize(Math.min(30, size + 2))}
              type="button"
              aria-label="Tăng cỡ chữ"
            >
              A+
            </button>
          </div>
          <div className="reader-pref-row">
            <span>Nền đọc</span>
            <div className="reader-pref-pills">
              {(
                [
                  ["light", "Sáng"],
                  ["sepia", "Vàng kem"],
                  ["dark", "Ban đêm"],
                ] as const
              ).map(([m, lbl]) => (
                <button
                  key={m}
                  type="button"
                  className={mode === m ? "is-active" : ""}
                  onClick={() => setMode(m)}
                >
                  {lbl}
                </button>
              ))}
            </div>
          </div>
          <div className="reader-pref-row">
            <span>Phông chữ</span>
            <div className="reader-pref-pills">
              <button
                type="button"
                className={font === "sans" ? "is-active" : ""}
                onClick={() => setFont("sans")}
              >
                Hiện đại
              </button>
              <button
                type="button"
                className={font === "serif" ? "is-active" : ""}
                onClick={() => setFont("serif")}
              >
                Sách in (Serif)
              </button>
            </div>
          </div>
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
