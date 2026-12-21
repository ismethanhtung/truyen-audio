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
  catalog_count: number;
  imported_count: number;
  synopses_count: number;
  clean_covers: number;
  last_updated?: number;
  catalog_job?: { state: string; source_pages: number; note: string };
  synopsis_job?: { state: string; note: string };
  covers_job?: { state: string; inserted: number; note: string };
};

export function SourcesPanel({ onNavigate }: { onNavigate: (tab: string) => void }) {
  const [sources, setSources] = useState<SourceItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busyKey, setBusyKey] = useState("");

  const load = () => {
    setLoading(true);
    setError("");
    request<SourceItem[]>("sources")
      .then(setSources)
      .catch((e) => setError(errorMessage(e)))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  async function runSourceAction(
    sourceId: string,
    action: "fetch-new" | "update-chapters",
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
      load();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusyKey("");
    }
  }

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">QUẢN LÝ TRUYỆN · ĐA NGUỒN</span>
          <h1>Quản lý nguồn truyện</h1>
          <p>
            Quét metadata từ nhiều nguồn mở (TXT80, TXT520, ZXCS, Tadu, PTWXZ) —
            tạm chỉ lưu metadata + bìa + mô tả, chưa tải TXT hàng loạt.
          </p>
        </div>
        <button type="button" onClick={load} disabled={loading}>
          Làm mới
        </button>
      </div>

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
        <div className="ht-sources-list">
          {sources.map((src) => {
            const synPct =
              src.catalog_count > 0
                ? Math.round((src.synopses_count / src.catalog_count) * 100)
                : 0;
            return (
              <section
                key={src.id}
                className={
                  "ht-card ht-sys-card" +
                  (!src.enabled ? " ht-source-placeholder" : "")
                }
              >
                <div className="ht-sys-head">
                  <div>
                    <h2>
                      {src.name}{" "}
                      {src.kind && <span className="ht-badge">{src.kind}</span>}
                    </h2>
                    <p>
                      Domain: <b>{src.host}</b> · Mã: <code>{src.id}</code>
                      {src.note ? " · " + src.note : ""}
                    </p>
                  </div>
                  <span
                    className={
                      "ht-status-dot " + (src.enabled ? "is-ok" : "is-off")
                    }
                  >
                    {src.enabled ? "Sẵn sàng" : "Chặn bot"}
                  </span>
                </div>

                {src.enabled && (
                  <>
                    <div className="ht-kpi-grid">
                      <div
                        className="ht-kpi"
                        onClick={() => onNavigate("catalog2")}
                      >
                        <span>Kho metadata</span>
                        <strong>{format(src.catalog_count || 0)}</strong>
                        <small>
                          {src.catalog_job?.source_pages
                            ? format(src.catalog_job.source_pages) + " trang"
                            : "Trong source_catalog"}
                        </small>
                      </div>
                      <div
                        className="ht-kpi"
                        onClick={() => onNavigate("library")}
                      >
                        <span>Đã nhập TXT (R2)</span>
                        <strong>{format(src.imported_count || 0)}</strong>
                        <small>Đóng gói 100 ch./tệp</small>
                      </div>
                      <div className="ht-kpi">
                        <span>Đã có giới thiệu</span>
                        <strong>{format(src.synopses_count || 0)}</strong>
                        <small>
                          {synPct}%
                          {src.synopsis_job?.state
                            ? " · " + (labels[src.synopsis_job.state] || src.synopsis_job.state)
                            : ""}
                        </small>
                      </div>
                      <div className="ht-kpi">
                        <span>Ảnh bìa sạch</span>
                        <strong>{format(src.clean_covers || 0)}</strong>
                        <small>Không watermark</small>
                      </div>
                    </div>

                    <div className="ht-sys-actions">
                      <button
                        type="button"
                        className="primary"
                        disabled={busyKey !== ""}
                        onClick={() => void runSourceAction(src.id, "fetch-new")}
                      >
                        {busyKey === src.id + ":fetch-new"
                          ? "Đang quét metadata…"
                          : "＋ Quét truyện mới (metadata)"}
                      </button>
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
                  </>
                )}
              </section>
            );
          })}
        </div>
      )}
    </div>
  );
}
