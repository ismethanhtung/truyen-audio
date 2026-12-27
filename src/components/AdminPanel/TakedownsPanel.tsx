import { useEffect, useMemo, useState } from "react";
import { errorMessage, request } from "./client";

type TakedownRow = {
  id: number;
  novel_id: number;
  target_url: string;
  claimant_name: string;
  claimant_email: string;
  organization: string;
  proof_note: string;
  status: string;
  created_at: number;
};

type ComplianceSummary = {
  takedowns: TakedownRow[];
};

const STATUS_META: Record<
  string,
  { label: string; bg: string; fg: string; border: string }
> = {
  quarantined: {
    label: "Đang tạm ẩn",
    bg: "#fff7ed",
    fg: "#b45309",
    border: "#fed7aa",
  },
  resolved: {
    label: "Đã xử lý / Gỡ",
    bg: "#ecfdf5",
    fg: "#047857",
    border: "#a7f3d0",
  },
  rejected: {
    label: "Từ chối",
    bg: "#f3f4f6",
    fg: "#4b5563",
    border: "#d1d5db",
  },
};

function fmtTime(sec: number) {
  if (!sec) return "—";
  try {
    return new Date(sec * 1000).toLocaleString("vi-VN", {
      hour12: false,
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
    });
  } catch {
    return "—";
  }
}

export function TakedownsPanel() {
  const [rows, setRows] = useState<TakedownRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [busyId, setBusyId] = useState<number | null>(null);
  const [notice, setNotice] = useState("");
  const [err, setErr] = useState("");
  const [statusFilter, setStatusFilter] = useState("all");
  const [q, setQ] = useState("");

  async function load() {
    setLoading(true);
    setErr("");
    try {
      const res = await request<ComplianceSummary>("compliance/summary");
      setRows(res.takedowns || []);
    } catch (e) {
      setErr(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    void load();
  }, []);

  async function updateStatus(id: number | string, status: string) {
    const numId = Number(id);
    if (!numId) return;
    setBusyId(numId);
    setNotice("");
    setErr("");
    try {
      const res = await request<ComplianceSummary>("compliance/takedown/status", {
        id: numId,
        status,
      });
      setRows(res.takedowns || []);
      setNotice(`Đã cập nhật trạng thái hồ sơ #${id}.`);
    } catch (e) {
      setErr(errorMessage(e));
    } finally {
      setBusyId(null);
    }
  }

  async function removeRow(id: number | string) {
    const numId = Number(id);
    if (!numId) return;
    if (!window.confirm(`Xóa vĩnh viễn hồ sơ báo cáo #${numId}?`)) return;
    setBusyId(numId);
    setNotice("");
    setErr("");
    try {
      const res = await request<ComplianceSummary>("compliance/takedown/delete", {
        id: numId,
      });
      setRows(res.takedowns || []);
      setNotice(`Đã xóa hồ sơ #${id}.`);
    } catch (e) {
      setErr(errorMessage(e));
    } finally {
      setBusyId(null);
    }
  }

  const counts = useMemo(() => {
    let quarantined = 0;
    let resolved = 0;
    let rejected = 0;
    for (const r of rows) {
      if (r.status === "resolved") resolved++;
      else if (r.status === "rejected") rejected++;
      else quarantined++;
    }
    return { total: rows.length, quarantined, resolved, rejected };
  }, [rows]);

  const filtered = useMemo(() => {
    const needle = q.trim().toLowerCase();
    return rows.filter((r) => {
      if (statusFilter !== "all" && (r.status || "quarantined") !== statusFilter) {
        return false;
      }
      if (!needle) return true;
      return (
        String(r.id).includes(needle) ||
        (r.claimant_name || "").toLowerCase().includes(needle) ||
        (r.claimant_email || "").toLowerCase().includes(needle) ||
        (r.organization || "").toLowerCase().includes(needle) ||
        (r.target_url || "").toLowerCase().includes(needle) ||
        (r.proof_note || "").toLowerCase().includes(needle)
      );
    });
  }, [rows, statusFilter, q]);

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">TIẾP NHẬN &amp; XỬ LÝ VI PHẠM</span>
          <h1>Báo cáo &amp; Yêu cầu gỡ truyện</h1>
          <p>
            Danh sách toàn bộ báo cáo 18+, vi phạm chủ quyền và yêu cầu gỡ bỏ bản quyền do người dùng gửi từ Trang chủ và trang /ban-quyen.
          </p>
        </div>
        <button
          type="button"
          className="secondary"
          onClick={() => void load()}
          disabled={loading}
        >
          ↻ Làm mới
        </button>
      </div>

      {err && (
        <div
          className="ht-card"
          style={{
            marginBottom: 16,
            padding: "12px 16px",
            background: "#fef2f2",
            borderColor: "#fecaca",
            color: "#b91c1c",
          }}
        >
          {err}
        </div>
      )}
      {notice && (
        <div
          className="ht-card"
          style={{
            marginBottom: 16,
            padding: "12px 16px",
            background: "#ecfdf5",
            borderColor: "#a7f3d0",
            color: "#065f46",
          }}
        >
          {notice}
        </div>
      )}

      {/* Summary Stats */}
      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fit, minmax(170px, 1fr))",
          gap: 12,
          marginBottom: 16,
        }}
      >
        <div className="ht-card" style={{ padding: "14px 16px" }}>
          <div style={{ fontSize: 12, color: "#6b7280" }}>Tổng yêu cầu</div>
          <div style={{ fontSize: 24, fontWeight: 700, marginTop: 4 }}>
            {counts.total}
          </div>
        </div>
        <div className="ht-card" style={{ padding: "14px 16px" }}>
          <div style={{ fontSize: 12, color: "#b45309" }}>Đang tạm ẩn</div>
          <div style={{ fontSize: 24, fontWeight: 700, marginTop: 4, color: "#b45309" }}>
            {counts.quarantined}
          </div>
        </div>
        <div className="ht-card" style={{ padding: "14px 16px" }}>
          <div style={{ fontSize: 12, color: "#047857" }}>Đã xử lý / Gỡ</div>
          <div style={{ fontSize: 24, fontWeight: 700, marginTop: 4, color: "#047857" }}>
            {counts.resolved}
          </div>
        </div>
        <div className="ht-card" style={{ padding: "14px 16px" }}>
          <div style={{ fontSize: 12, color: "#4b5563" }}>Đã từ chối</div>
          <div style={{ fontSize: 24, fontWeight: 700, marginTop: 4, color: "#4b5563" }}>
            {counts.rejected}
          </div>
        </div>
      </div>

      {/* Filter Bar + Table */}
      <section className="ht-card ht-sys-card">
        <div
          style={{
            display: "flex",
            flexWrap: "wrap",
            gap: 10,
            alignItems: "center",
            justifyContent: "space-between",
            marginBottom: 14,
          }}
        >
          <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
            {[
              { id: "all", label: `Tất cả (${counts.total})` },
              { id: "quarantined", label: `Đang tạm ẩn (${counts.quarantined})` },
              { id: "resolved", label: `Đã xử lý (${counts.resolved})` },
              { id: "rejected", label: `Từ chối (${counts.rejected})` },
            ].map((f) => (
              <button
                key={f.id}
                type="button"
                className={statusFilter === f.id ? "primary" : "secondary"}
                onClick={() => setStatusFilter(f.id)}
                style={{ fontSize: 12.5, padding: "6px 12px" }}
              >
                {f.label}
              </button>
            ))}
          </div>

          <input
            type="text"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Tìm theo tên truyện, email, lý do..."
            style={{
              minWidth: 240,
              padding: "7px 10px",
              borderRadius: 6,
              border: "1px solid #d6d3cd",
              fontSize: 13,
            }}
          />
        </div>

        {loading ? (
          <p className="ht-muted">Đang tải danh sách báo cáo...</p>
        ) : filtered.length === 0 ? (
          <p className="ht-muted">Không có hồ sơ báo cáo nào phù hợp.</p>
        ) : (
          <div style={{ overflowX: "auto" }}>
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
              <thead>
                <tr style={{ textAlign: "left", borderBottom: "1px solid #e5e2dc" }}>
                  <th style={{ padding: "8px 10px" }}>Mã &amp; Thời gian</th>
                  <th style={{ padding: "8px 10px" }}>Người gửi / Phân loại</th>
                  <th style={{ padding: "8px 10px" }}>Mục tiêu</th>
                  <th style={{ padding: "8px 10px" }}>Lý do / Căn cứ</th>
                  <th style={{ padding: "8px 10px" }}>Trạng thái</th>
                  <th style={{ padding: "8px 10px", textAlign: "right" }}>Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {filtered.map((t) => {
                  const meta = STATUS_META[t.status] || STATUS_META.quarantined;
                  const isBusy = busyId === t.id;
                  return (
                    <tr key={t.id} style={{ borderBottom: "1px solid #f0ede7", verticalAlign: "top" }}>
                      <td style={{ padding: "10px", whiteSpace: "nowrap" }}>
                        <strong>#{t.id}</strong>
                        <div style={{ fontSize: 11.5, color: "#6b7280", marginTop: 2 }}>
                          {fmtTime(t.created_at)}
                        </div>
                      </td>
                      <td style={{ padding: "10px" }}>
                        <strong>{t.claimant_name}</strong>
                        <div style={{ fontSize: 12, color: "#4b5563" }}>{t.claimant_email}</div>
                        {t.organization && (
                          <div
                            style={{
                              display: "inline-block",
                              marginTop: 4,
                              fontSize: 11,
                              padding: "2px 7px",
                              borderRadius: 999,
                              background: "#f3efe6",
                              color: "#6b4f2d",
                            }}
                          >
                            {t.organization}
                          </div>
                        )}
                      </td>
                      <td style={{ padding: "10px", maxWidth: 220, wordBreak: "break-word" }}>
                        {t.novel_id > 0 ? (
                          <a
                            href={`/truyen/${t.novel_id}`}
                            target="_blank"
                            rel="noreferrer"
                            style={{ color: "#2563eb", fontWeight: 600 }}
                          >
                            /truyen/{t.novel_id}
                          </a>
                        ) : null}
                        {t.target_url && (
                          <div style={{ fontSize: 12, color: "#374151" }}>{t.target_url}</div>
                        )}
                        {!t.novel_id && !t.target_url && "—"}
                      </td>
                      <td style={{ padding: "10px", maxWidth: 320, whiteSpace: "pre-wrap" }}>
                        {t.proof_note}
                      </td>
                      <td style={{ padding: "10px", whiteSpace: "nowrap" }}>
                        <span
                          style={{
                            display: "inline-block",
                            padding: "3px 9px",
                            borderRadius: 999,
                            fontSize: 11.5,
                            fontWeight: 600,
                            background: meta.bg,
                            color: meta.fg,
                            border: `1px solid ${meta.border}`,
                          }}
                        >
                          {meta.label}
                        </span>
                      </td>
                      <td style={{ padding: "10px", textAlign: "right", whiteSpace: "nowrap" }}>
                        <div style={{ display: "inline-flex", gap: 6 }}>
                          {t.status !== "resolved" && (
                            <button
                              type="button"
                              className="secondary"
                              disabled={isBusy}
                              onClick={() => void updateStatus(t.id, "resolved")}
                              style={{ fontSize: 12, padding: "4px 8px" }}
                            >
                              Đã xử lý
                            </button>
                          )}
                          {t.status !== "rejected" && (
                            <button
                              type="button"
                              className="secondary"
                              disabled={isBusy}
                              onClick={() => void updateStatus(t.id, "rejected")}
                              style={{ fontSize: 12, padding: "4px 8px" }}
                            >
                              Từ chối
                            </button>
                          )}
                          <button
                            type="button"
                            className="secondary"
                            disabled={isBusy}
                            onClick={() => void removeRow(t.id)}
                            style={{ fontSize: 12, padding: "4px 8px", color: "#b91c1c" }}
                          >
                            Xóa
                          </button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
