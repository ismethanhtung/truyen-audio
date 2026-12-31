import { useEffect, useState } from "react";
import { request, errorMessage, labels } from "./client";
import { format } from "../../lib/api";

type SyncJob = {
  job_key: string;
  state: string;
  inserted: number;
  note: string;
  updated_at: number;
};

type Overview = {
  stories: number;
  chapters: number;
  chapters_r2: number;
  chapters_mysql: number;
  catalog: number;
  sources?: number;
  synopses: number;
  covers_clean: number;
  covers_checked: number;
  users: number;
  assets: number;
  assets_bytes: number;
  db_bytes: number;
  wal_bytes?: number;
  db_driver?: string;
  zero_storage?: boolean;
  allow_stream?: boolean;
  disk_total: number;
  disk_free: number;
  disk_used: number;
  mem_alloc: number;
  mem_sys: number;
  goroutines: number;
  uptime_sec: number;
  r2_enabled: boolean;
  r2_bucket?: string;
  r2_bundle_size?: number;
  r2_cache_bundles?: number;
  sync_jobs?: SyncJob[];
};

const fmtMB = (b?: number) => ((b || 0) / 1024 ** 2).toFixed(1) + " MB";
const fmtGB = (b?: number) => ((b || 0) / 1024 ** 3).toFixed(1) + " GiB";
const fmtUptime = (sec?: number) => {
  const s = sec || 0;
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  return (d ? d + " ngày " : "") + (h ? h + " giờ " : "") + m + " phút";
};

export function OverviewPanel({
  onNavigate,
}: {
  onNavigate: (tab: string) => void;
}) {
  const [data, setData] = useState<Overview>();
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState<"" | "migrate" | "optimize">("");

  const load = () => {
    setError("");
    request<Overview>("overview")
      .then(setData)
      .catch((e) => setError(errorMessage(e)));
  };

  useEffect(() => {
    load();
  }, []);

  async function runAction(kind: "migrate" | "optimize") {
    setBusy(kind);
    setError("");
    setNotice("");
    try {
      const path = kind === "migrate" ? "system/migrate-r2" : "system/optimize";
      const res = await request<{ message: string }>(path);
      setNotice(res.message);
      load();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy("");
    }
  }

  const diskPct =
    data && data.disk_total > 0
      ? Math.min(100, Math.round((data.disk_used / data.disk_total) * 100))
      : 0;
  const synPct =
    data && data.catalog > 0
      ? Math.min(100, Math.round((data.synopses / data.catalog) * 100))
      : 0;
  const covPct =
    data && data.catalog > 0
      ? Math.min(100, Math.round((data.covers_clean / data.catalog) * 100))
      : 0;
  const r2Pct =
    data && data.chapters > 0
      ? Math.min(100, Math.round((data.chapters_r2 / data.chapters) * 100))
      : 0;

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">QUẢN LÝ CHUNG · HỆ THỐNG</span>
          <h1>Tổng quan EC2 &amp; SQLite Zero-Storage</h1>
          <p>
            Theo dõi dung lượng cơ sở dữ liệu ({data?.db_driver || "SQLite WAL + FTS5"}), tài nguyên EC2 và
            tiến độ đồng bộ nền.
          </p>
        </div>
        <div style={{ display: "flex", gap: 8 }}>
          <button type="button" className="primary" onClick={() => onNavigate("observability")}>
            Mở Observability (Live) →
          </button>
          <button type="button" onClick={load}>
            Làm mới
          </button>
        </div>
      </div>

      {error && <div className="ht-alert is-error" style={{ marginBottom: 14 }}>{error}</div>}
      {notice && <div className="ht-alert is-success" style={{ marginBottom: 14 }}>{notice}</div>}

      <div className="ht-kpi-grid">
        <div className="ht-kpi" onClick={() => onNavigate("library")}>
          <span>Truyện đã đăng</span>
          <strong>{format(data?.stories || 0)}</strong>
          <small>{format(data?.chapters || 0)} chương</small>
        </div>
        <div className="ht-kpi" onClick={() => onNavigate("catalog2")}>
          <span>Kho nguồn đa nguồn</span>
          <strong>{format(data?.catalog || 0)}</strong>
          <small>
            {format(data?.sources || 0)} liên kết · {format(data?.synopses || 0)} giới thiệu ({synPct}%)
          </small>
        </div>
        <div className="ht-kpi" onClick={() => onNavigate("users")}>
          <span>Người dùng</span>
          <strong>{format(data?.users || 0)}</strong>
          <small>Tài khoản đã đăng ký</small>
        </div>
        <div className="ht-kpi">
          <span>Dung lượng DB ({data?.db_driver?.includes("SQLite") ? "SQLite" : "MySQL"})</span>
          <strong>{fmtMB(data?.db_bytes)}</strong>
          <small>
            {data?.wal_bytes ? `WAL: ${fmtMB(data.wal_bytes)} · ` : ""}Zero-Storage: 0 chương lưu đĩa
          </small>
        </div>
      </div>

      <div className="ht-sys-grid">
        {/* Cloudflare R2 Card */}
        <section className="ht-card ht-sys-card">
          <div className="ht-sys-head">
            <div>
              <h2>Cloudflare R2 Storage</h2>
              <p>Đóng gói {data?.r2_bundle_size || 100} chương / 1 tệp .json.gz (tiết kiệm 100× Class A ops)</p>
            </div>
            <span className={"ht-status-dot " + (data?.r2_enabled ? "is-ok" : "is-off")}>
              {data?.r2_enabled ? "Đang bật" : "Chưa cấu hình"}
            </span>
          </div>

          <div className="ht-stat-list">
            <div>
              <span>Bucket</span>
              <b>{data?.r2_bucket || "—"}</b>
            </div>
            <div>
              <span>Chương đã trên R2</span>
              <b>{format(data?.chapters_r2 || 0)} / {format(data?.chapters || 0)} ({r2Pct}%)</b>
            </div>
            <div>
              <span>Chương còn trong MySQL</span>
              <b>{format(data?.chapters_mysql || 0)}</b>
            </div>
            <div>
              <span>RAM cache (gói 100 ch.)</span>
              <b>{format(data?.r2_cache_bundles || 0)} / 24 gói</b>
            </div>
          </div>

          <div className="ht-bar-track">
            <div className="ht-bar-fill" style={{ width: r2Pct + "%" }} />
          </div>

          <div className="ht-sys-actions">
            <button
              type="button"
              className="primary"
              disabled={!data?.r2_enabled || busy !== "" || (data?.chapters_mysql || 0) === 0}
              onClick={() => void runAction("migrate")}
            >
              {busy === "migrate"
                ? "Đang đẩy lên R2…"
                : `Chuyển ${format(data?.chapters_mysql || 0)} chương lên R2`}
            </button>
            <button
              type="button"
              disabled={busy !== ""}
              onClick={() => void runAction("optimize")}
            >
              {busy === "optimize" ? "Đang tối ưu…" : "Thu hồi dung lượng MySQL"}
            </button>
          </div>
        </section>

        {/* EC2 Server Card */}
        <section className="ht-card ht-sys-card">
          <div className="ht-sys-head">
            <div>
              <h2>Máy chủ EC2 & Backend Go</h2>
              <p>Tài nguyên thời gian thực của container API</p>
            </div>
            <span className="ht-status-dot is-ok">Healthy</span>
          </div>

          <div className="ht-stat-list">
            <div>
              <span>Ổ đĩa EC2</span>
              <b>
                Đã dùng {fmtGB(data?.disk_used)} / {fmtGB(data?.disk_total)} (còn {fmtGB(data?.disk_free)})
              </b>
            </div>
            <div>
              <span>RAM Go Heap / Sys</span>
              <b>{fmtMB(data?.mem_alloc)} / {fmtMB(data?.mem_sys)}</b>
            </div>
            <div>
              <span>Goroutines</span>
              <b>{format(data?.goroutines || 0)}</b>
            </div>
            <div>
              <span>Thời gian chạy (Uptime)</span>
              <b>{fmtUptime(data?.uptime_sec)}</b>
            </div>
          </div>

          <div className="ht-bar-track">
            <div
              className={"ht-bar-fill" + (diskPct > 80 ? " is-warn" : "")}
              style={{ width: diskPct + "%" }}
            />
          </div>
          <small className="ht-muted">Sử dụng ổ đĩa: {diskPct}%</small>
        </section>
      </div>

      {/* Background Sync Jobs */}
      <section className="ht-card ht-sys-card" style={{ marginTop: 16 }}>
        <div className="ht-sys-head">
          <div>
            <h2>Tiến độ đồng bộ nền (EC2 Sync Worker)</h2>
            <p>Tự động lấy giới thiệu truyện & đối chiếu ảnh bìa sạch từ Shuqi CDN</p>
          </div>
        </div>
        <div className="ht-sync-grid">
          <div className="ht-sync-item">
            <div className="ht-sync-row">
              <strong>Giới thiệu truyện (Synopses)</strong>
              <span>{format(data?.synopses || 0)} / {format(data?.catalog || 0)} ({synPct}%)</span>
            </div>
            <div className="ht-bar-track">
              <div className="ht-bar-fill" style={{ width: synPct + "%" }} />
            </div>
          </div>
          <div className="ht-sync-item">
            <div className="ht-sync-row">
              <strong>Ảnh bìa đa nguồn</strong>
              <span>
                {format(data?.covers_clean || 0)} / {format(data?.catalog || 0)} ({covPct}%)
              </span>
            </div>
            <div className="ht-bar-track">
              <div className="ht-bar-fill" style={{ width: covPct + "%" }} />
            </div>
          </div>
        </div>
        {data?.sync_jobs && data.sync_jobs.length > 0 && (
          <div className="ht-sync-pills">
            {data.sync_jobs.map((j) => (
              <span key={j.job_key} className="ht-badge">
                {j.job_key}: {labels[j.state] || j.state}
                {j.inserted ? ` (+${format(j.inserted)})` : ""}
              </span>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
