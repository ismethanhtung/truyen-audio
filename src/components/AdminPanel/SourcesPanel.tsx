import { useEffect, useState } from "react";
import { request, errorMessage, labels } from "./client";
import { format } from "../../lib/api";

type SourceItem = {
  id: string;
  name: string;
  host: string;
  kind?: string;
  note?: string;
  enabled: boolean;
  pull_supported?: boolean;
  crawl_supported?: boolean;
  default_health?: string;
  catalog_count: number;
  imported_count: number;
  synopses_count: number;
  clean_covers: number;
  mirrors_count?: number;
  active_mirrors?: number;
  dead_mirrors?: number;
  last_updated?: number;
  catalog_job?: { state: string; source_pages: number; note: string };
  synopsis_job?: { state: string; note: string };
  covers_job?: { state: string; inserted: number; note: string };
  crawl_job?: { state: string; next_page: number; inserted: number; note: string };
};

export function SourcesPanel({
  onNavigate,
}: {
  onNavigate: (tab: string) => void;
}) {
  const [sources, setSources] = useState<SourceItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busyKey, setBusyKey] = useState("");
  const [embedInput, setEmbedInput] = useState("");
  const [embeddedBook, setEmbeddedBook] = useState<{
    novelId: number;
    title: string;
    provider: string;
    chapters: number;
    url: string;
  } | null>(null);

  const load = (silent = false) => {
    if (!silent) setLoading(true);
    setError("");
    request<SourceItem[]>("sources")
      .then(setSources)
      .catch((e) => setError(errorMessage(e)))
      .finally(() => {
        if (!silent) setLoading(false);
      });
  };

  useEffect(() => {
    load();
  }, []);

  const anyRunning = sources.some((s) => s.crawl_job?.state === "running");
  useEffect(() => {
    if (!anyRunning) return;
    const t = window.setInterval(() => load(true), 3000);
    return () => clearInterval(t);
  }, [anyRunning]);

  async function runSourceAction(
    sourceId: string,
    action: "fetch-new" | "update-chapters" | "crawl/start" | "crawl/stop",
  ) {
    const key = sourceId + ":" + action;
    setBusyKey(key);
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("sources/" + action, {
        section: sourceId,
      });
      setNotice(res.message);
      load(true);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusyKey("");
    }
  }

  async function handleEmbed(e: React.FormEvent) {
    e.preventDefault();
    if (!embedInput.trim() || busyKey) return;
    setBusyKey("embed");
    setError("");
    setNotice("");
    setEmbeddedBook(null);
    try {
      const res = await request<{
        novelId: number;
        sourceId: number;
        provider: string;
        title: string;
        chapters: number;
        existed?: boolean;
        url: string;
      }>("sources/embed", { links: embedInput.trim() });
      setEmbeddedBook(res);
      setNotice(
        `${res.existed ? "Đã có sẵn" : "Đã nhúng thành công"}: ${res.title} (${res.provider} · ${format(res.chapters)} chương).`,
      );
      setEmbedInput("");
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyKey("");
    }
  }

  async function handleMigrate() {
    if (busyKey) return;
    setBusyKey("migrate");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("sources/migrate", {});
      setNotice(res.message);
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyKey("");
    }
  }

  const liveSources = sources.filter((s) => s.enabled);
  const archivedSources = sources.filter((s) => !s.enabled);

  const healthLabel = (h?: string) => {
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
        return "Lưu trữ";
    }
  };

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">KIẾN TRÚC 3 TẦNG · ĐA NGUỒN</span>
          <h1>Quản lý nguồn truyện</h1>
          <p>
            Cào metadata tự động (Tầng 0), nhúng link trực tiếp từ &gt;25 trang Trung,
            tải lười mục lục (Tầng 1) và kéo chương theo yêu cầu lên R2 (Tầng 2).
          </p>
        </div>
        <div style={{ display: "flex", gap: 8 }}>
          <button
            type="button"
            onClick={() => void handleMigrate()}
            disabled={busyKey !== ""}
          >
            {busyKey === "migrate" ? "Đang đồng bộ…" : "↻ Đồng bộ đa nguồn"}
          </button>
          <button type="button" onClick={() => load()} disabled={loading}>
            Làm mới
          </button>
        </div>
      </div>

      <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
        <div className="ht-sys-head" style={{ marginBottom: 10 }}>
          <div>
            <h2>＋ Nhúng truyện nhanh theo liên kết (Crowdsourced Embed)</h2>
            <p>
              Dán link từ <b>PTWXZ</b>, <b>Qimao</b>, <b>Tadu</b>, <b>Zongheng</b>,{" "}
              <b>TXT80</b>, <b>TXT520</b>, <b>ZXCS</b> hoặc link <b>SangTacViet</b> —
              tự động gom nhóm theo tên chữ Hán và lấy ảnh bìa HD gốc.
            </p>
          </div>
        </div>
        <form
          onSubmit={(e) => void handleEmbed(e)}
          style={{ display: "flex", gap: 8, flexWrap: "wrap" }}
        >
          <input
            type="url"
            value={embedInput}
            onChange={(e) => setEmbedInput(e.target.value)}
            placeholder="https://www.ptwxz.com/bookinfo/8/8717.html hoặc https://www.qimao.com/shuku/143170/"
            style={{
              flex: "1 1 360px",
              padding: "8px 12px",
              borderRadius: 7,
              border: "1px solid #d6d3cd",
              background: "#fff",
            }}
          />
          <button
            type="submit"
            className="primary"
            disabled={!embedInput.trim() || busyKey !== ""}
          >
            {busyKey === "embed" ? "Đang lấy metadata…" : "Nhúng ngay"}
          </button>
        </form>
        {embeddedBook && (
          <div style={{ marginTop: 10, fontSize: 13 }}>
            Mở truyện vừa nhúng:{" "}
            <a
              href={embeddedBook.url}
              target="_blank"
              rel="noreferrer"
              style={{ color: "#1f5e4d", fontWeight: 600, textDecoration: "underline" }}
            >
              {embeddedBook.title} ({embeddedBook.provider}) →
            </a>
          </div>
        )}
      </section>

      {error && (
        <div className="ht-alert is-error" style={{ marginBottom: 14 }}>
          {error}
        </div>
      )}
      {notice && (
        <div className="ht-alert is-success" style={{ marginBottom: 14 }}>
          {notice}
        </div>
      )}

      {loading && sources.length === 0 ? (
        <section className="ht-card ht-sys-card">
          <p className="ht-muted">Đang tải danh sách nguồn…</p>
        </section>
      ) : (
        <>
          <div className="ht-sources-list">
            {liveSources.map((src) => {
              const synPct =
                src.catalog_count > 0
                  ? Math.round((src.synopses_count / src.catalog_count) * 100)
                  : 0;
              const crawling = src.crawl_job?.state === "running";
              return (
                <section key={src.id} className="ht-card ht-sys-card">
                  <div className="ht-sys-head">
                    <div>
                      <h2>
                        {src.name}{" "}
                        {src.kind && <span className="ht-badge">{src.kind}</span>}
                        {src.pull_supported && src.kind !== "Pull-on-Read" && (
                          <span
                            className="ht-badge"
                            style={{
                              background: "#e7f3ee",
                              color: "#1f5e4d",
                              marginLeft: 6,
                            }}
                          >
                            Pull-on-Read
                          </span>
                        )}
                      </h2>
                      <p>
                        Domain: <b>{src.host}</b> · Mã: <code>{src.id}</code>
                        {src.note ? " · " + src.note : ""}
                      </p>
                    </div>
                    <span className="ht-status-dot is-ok">
                      {crawling ? "Đang cào metadata…" : "Hoạt động"}
                    </span>
                  </div>

                  {src.crawl_job?.note && (
                    <div
                      className={
                        "ht-alert " + (crawling ? "is-running" : "is-success")
                      }
                    >
                      <span>{src.crawl_job.note}</span>
                    </div>
                  )}

                  <div className="ht-kpi-grid">
                    <div
                      className="ht-kpi"
                      onClick={() => onNavigate("catalog2")}
                    >
                      <span>Kho metadata</span>
                      <strong>
                        {format(src.mirrors_count || src.catalog_count || 0)}
                      </strong>
                      <small>
                        {src.catalog_job?.source_pages
                          ? format(src.catalog_job.source_pages) + " trang"
                          : src.crawl_job?.next_page
                            ? "Đã quét " + format(src.crawl_job.next_page) + " trang"
                            : "Trong novel_sources"}
                      </small>
                    </div>
                    <div
                      className="ht-kpi"
                      onClick={() => onNavigate("library")}
                    >
                      <span>Đã nhập / R2</span>
                      <strong>{format(src.imported_count || 0)}</strong>
                      <small>
                        {src.pull_supported
                          ? "Cache lười theo chương"
                          : "Đóng gói 100 ch./tệp"}
                      </small>
                    </div>
                    <div className="ht-kpi">
                      <span>Đã có giới thiệu</span>
                      <strong>{format(src.synopses_count || 0)}</strong>
                      <small>
                        {synPct}%
                        {src.synopsis_job?.state
                          ? " · " +
                            (labels[src.synopsis_job.state] ||
                              src.synopsis_job.state)
                          : ""}
                      </small>
                    </div>
                    <div className="ht-kpi">
                      <span>Ảnh bìa sạch</span>
                      <strong>{format(src.clean_covers || 0)}</strong>
                      <small>Hotlink CDN gốc</small>
                    </div>
                  </div>

                  <div className="ht-sys-actions">
                    {src.crawl_supported &&
                      src.id !== "txt80" &&
                      (crawling ? (
                        <button
                          type="button"
                          className="ht-btn-danger"
                          disabled={busyKey !== ""}
                          onClick={() =>
                            void runSourceAction(src.id, "crawl/stop")
                          }
                        >
                          ⏸ Dừng cào metadata
                        </button>
                      ) : (
                        <button
                          type="button"
                          className="primary"
                          disabled={busyKey !== ""}
                          onClick={() =>
                            void runSourceAction(src.id, "crawl/start")
                          }
                        >
                          ▶ Cào metadata tự động
                        </button>
                      ))}
                    {src.crawl_supported && (
                      <button
                        type="button"
                        className={src.id === "txt80" ? "primary" : ""}
                        disabled={busyKey !== ""}
                        onClick={() => void runSourceAction(src.id, "fetch-new")}
                      >
                        {busyKey === src.id + ":fetch-new"
                          ? "Đang quét nhanh…"
                          : "＋ Quét nhanh trang mới"}
                      </button>
                    )}
                    {src.id === "txt80" && (
                      <button
                        type="button"
                        disabled={busyKey !== ""}
                        onClick={() =>
                          void runSourceAction(src.id, "update-chapters")
                        }
                      >
                        {busyKey === src.id + ":update-chapters"
                          ? "Đang cập nhật chương…"
                          : "↻ Cập nhật chương mới"}
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => onNavigate("catalog2")}
                    >
                      Mở kho truyện →
                    </button>
                  </div>
                </section>
              );
            })}
          </div>

          {archivedSources.length > 0 && (
            <section
              className="ht-card ht-sys-card"
              style={{ marginTop: 20 }}
            >
              <div className="ht-sys-head" style={{ marginBottom: 12 }}>
                <div>
                  <h2>
                    Nguồn lưu trữ / Chặn bot / Nguồn chết ({archivedSources.length})
                  </h2>
                  <p>
                    Các nguồn cũ vẫn được giữ nguyên trong cơ sở dữ liệu với nhãn
                    trạng thái rõ ràng để đối chiếu giống SangTacViet (không xóa dữ
                    liệu cũ).
                  </p>
                </div>
              </div>
              <div style={{ overflowX: "auto" }}>
                <table className="ht-table" style={{ width: "100%" }}>
                  <thead>
                    <tr>
                      <th>Nguồn</th>
                      <th>Domain</th>
                      <th>Trạng thái</th>
                      <th>Mirror đã lưu</th>
                      <th>Ghi chú</th>
                    </tr>
                  </thead>
                  <tbody>
                    {archivedSources.map((src) => (
                      <tr key={src.id}>
                        <td>
                          <strong>{src.name}</strong>{" "}
                          <code style={{ fontSize: 11 }}>{src.id}</code>
                        </td>
                        <td>{src.host}</td>
                        <td>
                          <span className="ht-badge">
                            {healthLabel(src.default_health)}
                          </span>
                        </td>
                        <td>{format(src.mirrors_count || 0)}</td>
                        <td style={{ color: "#6b7280", fontSize: 12.5 }}>
                          {src.note}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}
        </>
      )}
    </div>
  );
}
