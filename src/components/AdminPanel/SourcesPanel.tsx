import { useEffect, useState } from "react";
import { request, errorMessage, labels } from "./client";
import { format } from "../../lib/api";

type SourceItem = {
  id: string;
  name: string;
  host: string;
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
            Quản lý các nguồn crawl, quét nhanh truyện mới đăng hằng ngày và cập
            nhật chương mới cho toàn bộ truyện đang ra.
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
              <section key={src.id} className="ht-card ht-sys-card">
                <div className="ht-sys-head">
                  <div>
                    <h2>{src.name}</h2>
                    <p>
                      Domain: <b>{src.host}</b> · Mã nguồn: <code>{src.id}</code>
                      {src.last_updated
                        ? " · Cập nhật: " +
                          new Date(Number(src.last_updated)).toLocaleString(
                            "vi-VN",
                          )
                        : ""}
                    </p>
                  </div>
                  <span
                    className={
                      "ht-status-dot " + (src.enabled ? "is-ok" : "is-off")
                    }
                  >
                    {src.enabled ? "Đang hoạt động" : "Tạm tắt"}
                  </span>
                </div>

                <div className="ht-kpi-grid">
                  <div
                    className="ht-kpi"
                    onClick={() => onNavigate("catalog2")}
                  >
                    <span>Kho metadata</span>
                    <strong>{format(src.catalog_count || 0)}</strong>
                    <small>
                      {src.catalog_job?.source_pages
                        ? format(src.catalog_job.source_pages) + " trang nguồn"
                        : "Đang đồng bộ"}
                    </small>
                  </div>
                  <div
                    className="ht-kpi"
                    onClick={() => onNavigate("library")}
                  >
                    <span>Đã nhập thư viện</span>
                    <strong>{format(src.imported_count || 0)}</strong>
                    <small>Lưu chương trên Cloudflare R2</small>
                  </div>
                  <div className="ht-kpi">
                    <span>Đã có giới thiệu</span>
                    <strong>{format(src.synopses_count || 0)}</strong>
                    <small>
                      {synPct}% ·{" "}
                      {labels[src.synopsis_job?.state || "ready"] ||
                        src.synopsis_job?.state}
                    </small>
                  </div>
                  <div className="ht-kpi">
                    <span>Ảnh bìa sạch (Shuqi)</span>
                    <strong>{format(src.clean_covers || 0)}</strong>
                    <small>
                      {labels[src.covers_job?.state || "ready"] ||
                        src.covers_job?.state}
                    </small>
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
                      ? "Đang quét trang mới nhất…"
                      : "＋ Quét truyện mới"}
                  </button>
                  <button
                    type="button"
                    disabled={busyKey !== ""}
                    onClick={() =>
                      void runSourceAction(src.id, "update-chapters")
                    }
                  >
                    {busyKey === src.id + ":update-chapters"
                      ? "Đang cập nhật chương mới…"
                      : "↻ Cập nhật chương mới cả nguồn"}
                  </button>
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

          <section className="ht-card ht-sys-card ht-source-placeholder">
            <div className="ht-sys-head">
              <div>
                <h2>Mở rộng thêm nguồn mới</h2>
                <p>
                  Hệ thống đã thiết kế theo kiến trúc đa nguồn — sau này bạn có
                  thể bổ sung thêm nguồn mới (như Shuqi, Fanqie, TruyenFull,
                  MetruyenCV…) mà dùng chung kho lưu trữ Cloudflare R2 và giao
                  diện quản trị này.
                </p>
              </div>
              <span className="ht-badge">Sẵn sàng mở rộng</span>
            </div>
          </section>
        </div>
      )}
    </div>
  );
}
