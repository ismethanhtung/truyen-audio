import { useEffect, useState } from "react";
import type { PageProps } from "../../App";
import { base, demo, useData, type Book } from "../../lib/api";
export function Demo({ attributes }: PageProps) {
  const { data = [], error } = useData<Book[]>(
    demo ? "/stories.json" : base + "/api/stories",
  );
  const [search, set] = useState(""),
    [audio, play] = useState<number>();
  useEffect(() => {
    if (location.hash === "#shelf") location.replace("/tu-truyen");
  }, []);
  return (
    <html lang="vi" {...attributes}>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width,initial-scale=1" />
        <title>Bến Kể · Đọc và nghe truyện</title>
        <link rel="stylesheet" href="/test/ben-ke/style.css" />
        <script type="module" src="/assets/site.js" />
      </head>
      <body>
        <header>
          <nav className="wrap">
            <a href="/">Trang chủ</a>
            <a href="/thu-vien">Thư viện</a>
            <a href="/tu-truyen">Tủ truyện</a>
            <input
              type="search"
              aria-label="Tìm truyện"
              onChange={(e) => set(e.target.value)}
            />
          </nav>
        </header>
        <main className="wrap">
          {error ||
            data
              .filter((b) =>
                b.title.toLowerCase().includes(search.toLowerCase()),
              )
              .map((b) => (
                <article key={b.id}>
                  <h2>
                    <a href={"/truyen/" + b.id}>{b.title}</a>
                  </h2>
                  <p>{b.author}</p>
                  {b.chapters
                    ?.filter((c) => demo || c.audio)
                    .map((c) => (
                      <button key={c.id} onClick={() => play(c.audio || c.id)}>
                        {c.title}
                      </button>
                    ))}
                </article>
              ))}
        </main>
        {audio && (
          <footer>
            <audio
              controls
              autoPlay
              src={demo ? "/" + audio + ".wav" : base + "/api/audio/" + audio}
            />
            <button onClick={() => play(undefined)}>Đóng</button>
          </footer>
        )}
      </body>
    </html>
  );
}
