import { StudioNav } from "./StudioNav";
import { ImportPanel } from "./ImportPanel";
import { CatalogPanel } from "./CatalogPanel";
import { BookTable, type Book } from "./BookTable";
import { Editor } from "./Editor";
import { useEffect, useRef, useState } from "react";
import { post, request, type Job, errorMessage } from "./client";
export function Studio({ css, script }: { css: string; script: string }) {
  const [tab, setTab] = useState("importer"),
    [job, setJob] = useState<Job>(),
    [books, setBooks] = useState<Book[]>([]),
    [editing, edit] = useState<Book>(),
    [message, report] = useState(""),
    [filter, setFilter] = useState("");
  const dialog = useRef<HTMLDialogElement>(null);
  const refresh = () =>
    request<Book[]>("books")
      .then(setBooks)
      .catch((e) => report(errorMessage(e)));
  function view(id: string) {
    setTab(id);
    report("");
    history.replaceState(
      null,
      "",
      id === "catalog2" ? "?tab=catalog2" : location.pathname,
    );
    window.scrollTo(0, 0);
  }
  useEffect(() => {
    if (new URLSearchParams(location.search).get("tab") === "catalog2")
      setTab("catalog2");
  }, []);
  useEffect(() => {
    if (tab === "library") void refresh();
  }, [tab]);
  useEffect(() => {
    let live = true,
      timer: number;
    async function check() {
      try {
        const data = await request<Job>("import/status", { filter });
        if (live) setJob(data);
      } catch (e) {
        if (live) report(errorMessage(e));
      } finally {
        if (live)
          timer = window.setTimeout(
            check,
            job?.state === "running" ? 1600 : 10000,
          );
      }
    }
    void check();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [filter, job?.state]);
  async function command(action: string, values: unknown = {}) {
    try {
      report("");
      setJob(await request<Job>("import/" + action, values));
    } catch (e) {
      report(errorMessage(e));
    }
  }
  return (
    <html lang="vi">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width,initial-scale=1" />
        <title>Thư viện · Thong Thả Studio</title>
        <style>{css}</style>
      </head>
      <body>
        <StudioNav tab={tab} view={view} job={job} />
        <main>
          <output id="message" role="status">
            {message}
          </output>
          <div hidden={tab !== "importer"}>
            <ImportPanel
              active={tab === "importer"}
              job={job}
              command={command}
              setFilter={setFilter}
            />
          </div>
          {tab === "catalog2" && <CatalogPanel job={job} command={command} />}
          {tab === "library" && (
            <div id="library">
              <div className="bar">
                <h1>Thư viện truyện</h1>
                <button
                  className="primary"
                  id="add"
                  onClick={() => view("editor")}
                >
                  ＋ Thêm truyện
                </button>
              </div>
              <section id="bookTable">
                <BookTable
                  books={books}
                  describe={(b) => {
                    edit(b);
                    dialog.current?.showModal();
                  }}
                />
              </section>
            </div>
          )}
          {tab === "editor" && (
            <Editor
              finish={(msg) => {
                view("library");
                report(msg);
              }}
            />
          )}
        </main>
        <dialog ref={dialog}>
          <h2 id="editTitle">{editing?.title}</h2>
          <textarea
            id="desc"
            rows={10}
            maxLength={15000}
            value={editing?.description || ""}
            onChange={(e) =>
              editing && edit({ ...editing, description: e.target.value })
            }
          />
          <output id="editError">{message}</output>
          <div className="actions">
            <button id="cancel" onClick={() => dialog.current?.close()}>
              Đóng
            </button>
            <button
              id="update"
              className="primary"
              onClick={async () => {
                try {
                  await post("description", {
                    id: editing?.id,
                    description: editing?.description,
                  });
                  dialog.current?.close();
                  await refresh();
                } catch (e) {
                  report(errorMessage(e));
                }
              }}
            >
              Lưu mô tả
            </button>
          </div>
        </dialog>
        <script type="module">{script}</script>
      </body>
    </html>
  );
}
