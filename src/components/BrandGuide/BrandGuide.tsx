import { useEffect, useState, useRef } from "react";
import type { PageProps } from "../../App";
import { icons, words, shapes } from "./samples";
export function BrandGuide({ attributes }: PageProps) {
  const [selected, pick] = useState(6),
    [word, set] = useState(0),
    [night, darken] = useState(false),
    [mono, contrast] = useState(false);
  const [status, report] = useState("");
  const ref = useRef<SVGSVGElement>(null);
  const key = "thong-tha-identity-v1";
  useEffect(() => {
    try {
      const stored = JSON.parse(localStorage.getItem(key) || "null");
      if (stored && icons[stored.app] && words[stored.word]) {
        pick(stored.app);
        set(stored.word);
        darken(stored.night);
        contrast(stored.mono);
      }
    } catch {}
  }, []);
  useEffect(
    () =>
      localStorage.setItem(
        key,
        JSON.stringify({ app: selected, word, night, mono }),
      ),
    [selected, word, night, mono],
  );
  function icon(i: number, main = false) {
    return (
      <svg
        ref={main ? ref : null}
        className="app-icon icon-tile"
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 96 96"
        fill={mono ? "white" : icons[i][4]}
      >
        <rect
          width="96"
          height="96"
          rx="22"
          fill={mono ? "black" : icons[i][3]}
        />
        {shapes[i]}
      </svg>
    );
  }
  const letters = (i: number) => (
    <span
      className="word-glyph"
      style={{
        fontFamily: words[i][1],
        fontWeight: words[i][2],
        fontStyle: words[i][3],
        letterSpacing: words[i][4],
      }}
    >
      Thong Thả
    </span>
  );
  const label =
    "A" +
    (selected + 1) +
    " " +
    icons[selected][0] +
    " · C" +
    (word + 1) +
    " " +
    words[word][0];
  function download(png: boolean) {
    const svg = ref.current!.cloneNode(true) as SVGSVGElement;
    svg.setAttribute("width", "1024");
    svg.setAttribute("height", "1024");
    const url =
      "data:image/svg+xml;charset=utf-8," +
      encodeURIComponent(new XMLSerializer().serializeToString(svg));
    const a = document.createElement("a");
    a.download = "Thong-Tha." + (png ? "png" : "svg");
    if (!png) {
      a.href = url;
      a.click();
      return;
    }
    const img = new Image();
    img.onload = () => {
      const canvas = document.createElement("canvas");
      canvas.width = canvas.height = 1024;
      canvas.getContext("2d")!.drawImage(img, 0, 0);
      a.href = canvas.toDataURL();
      a.click();
    };
    img.src = url;
  }

  return (
    <html lang="vi" {...attributes}>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width,initial-scale=1" />
        <meta name="robots" content="noindex, nofollow" />
        <title>Thong Thả · Chọn chữ và logo</title>
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link
          rel="preconnect"
          href="https://fonts.gstatic.com"
          crossOrigin="anonymous"
        />
        <link
          rel="stylesheet"
          href="https://fonts.googleapis.com/css2?family=Lora:wght@500&amp;family=Cormorant+Garamond:ital,wght@1,600&amp;family=Fraunces:wght@500&amp;family=Literata:wght@500&amp;family=Source+Serif+4:wght@500&amp;family=Alegreya:ital,wght@1,500&amp;family=Playfair+Display:ital,wght@1,500&amp;family=Bona+Nova:ital,wght@1,400&amp;family=EB+Garamond:wght@500&amp;family=Noto+Serif:wght@400&amp;family=Be+Vietnam+Pro:wght@500&amp;family=DM+Sans:wght@500&amp;family=Manrope:wght@500&amp;family=Quicksand:wght@600&amp;family=Mulish:wght@400&amp;family=Nunito+Sans:wght@600&amp;family=Raleway:wght@500&amp;family=Inter:wght@500&amp;family=Bricolage+Grotesque:wght@600&amp;family=Lobster:wght@400&amp;display=swap&amp;text=Thong%20Th%E1%BA%A3"
        />
        <link rel="stylesheet" href="/css/guide.css" />
        <script type="module" src="/assets/site.js" />
      </head>
      <body>
        <div className="top">
          <div className="wrap">
            <a className="home" href="/" aria-label="Về trang chủ Thong Thả">
              Thong Thả
            </a>
            <span className="top-label">Bộ icon app · 25 mẫu</span>
          </div>
        </div>
        <main className="wrap">
          <section className="intro">
            <div>
              <div className="eyebrow">Đọc truyện · Nghe giọng kể</div>
              <h1>Thong Thả</h1>
            </div>
            <p>
              25 icon app thiết kế riêng cho Thong Thả. Xem bằng màu hoặc đen
              trắng, rồi thử biểu tượng ở kích thước nhỏ trước khi chốt.
            </p>
          </section>
          <div className="layout">
            <div className="gallery">
              <nav className="jump" aria-label="Đi đến nhóm mẫu">
                <a href="#logo">
                  Icon app <span className="number">25</span>
                </a>
                <a href="#chu">
                  Kiểu chữ <span className="number">20</span>
                </a>
                <a href="#phoi">Bàn phối</a>
              </nav>
              <section className="block" id="logo">
                <header>
                  <h2>Icon app</h2>
                  <p>
                    Năm hướng riêng, mỗi hướng năm mẫu. Bấm một icon để xem ở
                    24, 40 và 64 px.
                  </p>
                  <button
                    type="button"
                    className="chip"
                    id="mono"
                    onClick={() => contrast(!mono)}
                    aria-pressed={mono}
                  >
                    Xem đen trắng
                  </button>
                </header>
                <div id="marks">
                  {[...new Set(icons.map((x) => x[1]))].map((g) => (
                    <section key={g} className="app-group">
                      <h3>{g}</h3>
                      <div className="app-grid">
                        {icons.map(
                          (a, i) =>
                            a[1] === g && (
                              <button
                                key={i}
                                className="sample app-card"
                                aria-pressed={selected === i}
                                onClick={() => pick(i)}
                              >
                                {icon(i)}
                                <span>{a[0]}</span>
                              </button>
                            ),
                        )}
                      </div>
                    </section>
                  ))}
                </div>
              </section>
              <section className="block" id="chu">
                <header>
                  <h2>Kiểu chữ</h2>
                  <p>Chọn theo dáng chữ và cách đặt dấu trong “Thả”.</p>
                </header>
                <div id="words" className="grid">
                  {words.map((w, i) => (
                    <button
                      key={i}
                      className="sample"
                      aria-pressed={i === word}
                      onClick={() => set(i)}
                    >
                      <span className="sample-top">{w[0]}</span>
                      {letters(i)}
                      <small>{w[6]}</small>
                    </button>
                  ))}
                </div>
              </section>
            </div>
            <aside className="tray" id="phoi">
              <div className="eyebrow">Xem mẫu đang chọn</div>
              <h2>Bàn phối</h2>
              <p className="info">Chọn thử không làm đổi logo trên web.</p>
              <div className={"board" + (night ? " night" : "")} id="board">
                <div className="main-app">{icon(selected, true)}</div>
                {letters(word)}
              </div>
              <div id="scale" aria-label="Các kích thước icon">
                {[24, 40, 64].map((n) => (
                  <div key={n} style={{ width: n }}>
                    {icon(selected)}
                    {n}px
                  </div>
                ))}
              </div>
              <div id="compact">
                {icon(selected)}
                {letters(word)}
              </div>
              <p className="selection-meta" id="selection-meta">
                {label}
              </p>
              <div className="actions">
                <button
                  type="button"
                  className="chip"
                  id="night"
                  onClick={() => darken(!night)}
                  aria-pressed={night}
                >
                  Nền tối
                </button>
                <button
                  type="button"
                  className="chip"
                  id="copy"
                  onClick={() =>
                    navigator.clipboard
                      .writeText(label)
                      .then(() => report("Đã sao chép"))
                  }
                >
                  Sao chép mã
                </button>
                <button
                  type="button"
                  className="chip"
                  id="download"
                  onClick={() => download(false)}
                >
                  Tải SVG
                </button>
                <button
                  type="button"
                  className="chip"
                  id="png"
                  onClick={() => download(true)}
                >
                  PNG 1024 px
                </button>
              </div>
              <div id="status" role="status">
                {status}
              </div>
            </aside>
          </div>
        </main>
        <footer className="wrap foot">Thong Thả · Trang thử nhận diện</footer>
      </body>
    </html>
  );
}
