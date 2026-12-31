import { StudioNav } from "./StudioNav";
import { ImportPanel } from "./ImportPanel";
import { CatalogPanel } from "./CatalogPanel";
import { UsersPanel } from "./UsersPanel";
import { OverviewPanel } from "./OverviewPanel";
import { ObservabilityPanel } from "./ObservabilityPanel";
import { SourcesPanel } from "./SourcesPanel";
import { CompliancePanel } from "./CompliancePanel";
import { TakedownsPanel } from "./TakedownsPanel";
import { FeedbackPanel } from "./FeedbackPanel";
import { TranslationPanel } from "./TranslationPanel";
import { BookTable, type Book } from "./BookTable";
import { Editor } from "./Editor";
import { useEffect, useRef, useState } from "react";
import { post, request, type Job, errorMessage } from "./client";
import "./studio.css";

const VALID_TABS = new Set([
  "observability",
  "overview",
  "users",
  "sources",
  "takedowns",
  "feedback",
  "compliance",
  "translation",
  "catalog2",
  "library",
  "importer",
  "editor",
]);

export function Studio() {
  const [tab, setTab] = useState("observability");
  const [job, setJob] = useState<Job>();
  const [books, setBooks] = useState<Book[]>([]);
  const [editing, edit] = useState<Book>();
  const [message, report] = useState("");
  const [filter, setFilter] = useState("");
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
      id === "observability" ? location.pathname : location.pathname + "#" + id,
    );
    if (id === "library") void refresh();
  }

  useEffect(() => {
    document.title = "Trang Quản Trị · Thong Thả";
    const id = location.hash.slice(1);
    if (VALID_TABS.has(id)) {
      setTab(id);
      if (id === "library") void refresh();
    }
  }, []);

  useEffect(() => {
    let live = true;
    let timer = 0;
    const poll = () =>
      request<Job>("import/status", { filter })
        .then((next) => {
          if (!live) return;
          setJob(next);
          if (next.state === "running" || next.busy)
            timer = window.setTimeout(poll, 2000);
        })
        .catch(() => {});
    void poll();
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [filter, job?.state, job?.busy]);

  async function command(action: string, values: unknown = {}) {
    try {
      report("");
      setJob(await request<Job>("import/" + action, values));
    } catch (e) {
      report(errorMessage(e));
    }
  }

  async function handleDeleteBook(book: Book) {
    try {
      report("");
      await request("delete", { id: book.id });
      await refresh();
      setJob(await request<Job>("import/status", { filter }));
      report(`Đã xóa sạch truyện "${book.title}".`);
    } catch (e) {
      report(errorMessage(e));
    }
  }

  return (
    <div className="admin-shell">
      <StudioNav tab={tab} view={view} job={job} />
      <main className="ht-main">
        <div className="ht-container">
          <output id="message" role="status">
            {message}
          </output>
          {tab === "observability" && <ObservabilityPanel onNavigate={view} />}
          {tab === "overview" && <OverviewPanel onNavigate={view} />}
          {tab === "users" && <UsersPanel />}
          {tab === "sources" && <SourcesPanel onNavigate={view} />}
          {tab === "takedowns" && <TakedownsPanel />}
          {tab === "feedback" && <FeedbackPanel />}
          {tab === "compliance" && <CompliancePanel />}
          {tab === "translation" && <TranslationPanel />}
          {tab === "catalog2" && (
            <CatalogPanel
              job={job}
              command={command}
              onChanged={() => {
                void refresh();
                void request<Job>("import/status", { filter }).then(setJob).catch(() => {});
              }}
            />
          )}
          <div hidden={tab !== "importer"}>
            <ImportPanel
              active={tab === "importer"}
              job={job}
              command={command}
              setFilter={setFilter}
            />
          </div>
          {tab === "library" && (
            <div id="library" className="ht-page">
              <div className="ht-page-head">
                <div>
                  <span className="ht-kicker">QUẢN LÝ TRUYỆN</span>
                  <h1>Thư viện truyện</h1>
                  <p>Danh sách truyện đã nhập vào hệ thống và đang hiển thị cho độc giả.</p>
                </div>
                <button
                  type="button"
                  className="primary"
                  id="add"
                  onClick={() => view("editor")}
                >
                  ＋ Thêm truyện
                </button>
              </div>
              <section id="bookTable" className="ht-card">
                <BookTable
                  books={books}
                  describe={(b) => {
                    edit(b);
                    dialog.current?.showModal();
                  }}
                  onDelete={handleDeleteBook}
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
        </div>
      </main>
      <dialog ref={dialog} className="admin-dialog">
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
          <button
            type="button"
            id="cancel"
            onClick={() => dialog.current?.close()}
          >
            Đóng
          </button>
          <button
            type="button"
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
    </div>
  );
}
