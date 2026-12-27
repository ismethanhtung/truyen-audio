import { useEffect, useMemo, useState } from "react";
import { errorMessage, request } from "./client";

type FeedbackRow = {
  id: number;
  topic: string;
  sender_name: string;
  contact: string;
  message: string;
  status: string;
  created_at: number;
};

const STATUS_META: Record<
  string,
  { label: string; bg: string; fg: string; border: string }
> = {
  new: {
    label: "Mới gửi",
    bg: "#fff7ed",
    fg: "#b45309",
    border: "#fed7aa",
  },
  reviewed: {
    label: "Đã xem",
    bg: "#eff6ff",
    fg: "#1d4ed8",
    border: "#bfdbfe",
  },
  done: {
    label: "Đã xử lý",
    bg: "#ecfdf5",
    fg: "#047857",
    border: "#a7f3d0",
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

export function FeedbackPanel() {
  const [rows, setRows] = useState<FeedbackRow[]>([]);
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
      const res = await request<{ items: FeedbackRow[] }>("feedback/list");
      setRows(res.items || []);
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
      const res = await request<{ items: FeedbackRow[] }>("feedback/status", {
        id: numId,
        status,
      });
      setRows(res.items || []);
      setNotice(`Đã cập nhật góp ý #${id}.`);
    } catch (e) {
      setErr(errorMessage(e));
    } finally {
      setBusyId(null);
    }
  }

  async function removeRow(id: number | string) {
    const numId = Number(id);
    if (!numId) return;
    if (!confirm(`Xóa góp ý #${numId}?`)) return;
    setBusyId(numId);
    setNotice("");
    setErr("");
    try {
      const res = await request<{ items: FeedbackRow[] }>("feedback/delete", {
        id: numId,
      });
      setRows(res.items || []);
      setNotice(`Đã xóa góp ý #${id}.`);
    } catch (e) {
      setErr(errorMessage(e));
    } finally {
      setBusyId(null);
    }
  }

  const counts = useMemo(() => {
    let nNew = 0,
      nReviewed = 0,
      nDone = 0;
    for (const r of rows) {
      if (r.status === "done") nDone++;
      else if (r.status === "reviewed") nReviewed++;
      else nNew++;
    }
    return { all: rows.length, new: nNew, reviewed: nReviewed, done: nDone };
  }, [rows]);

  const filtered = useMemo(() => {
    const needle = q.trim().toLowerCase();
    return rows.filter((r) => {
      if (statusFilter !== "all" && (r.status || "new") !== statusFilter) {
        return false;
      }
      if (!needle) return true;
      return (
        String(r.id).includes(needle) ||
        r.topic.toLowerCase().includes(needle) ||
        r.sender_name.toLowerCase().includes(needle) ||
        r.contact.toLowerCase().includes(needle) ||
        r.message.toLowerCase().includes(needle)
      );
    });
  }, [rows, statusFilter, q]);

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">QUẢN LÝ CHUNG</span>
          <h1>Góp ý độc giả</h1>
          <p>
            Danh sách góp ý riêng tư gửi từ trang <code>/gop-y</code>.
          </p>
        </div>
        <button type="button" onClick={() => void load()} disabled={loading}>
          {loading ? "Đang tải…" : "Làm mới"}
        </button>
      </div>

      {err && <div className="ht-alert is-err">{err}</div>}
      {notice && <div className="ht-alert is-ok">{notice}</div>}

      <div className="ht-card" style={{ marginBottom: 16 }}>
        <div
          style={{
            display: "flex",
            flexWrap: "wrap",
            gap: 8,
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <div style={{ display: "flex", gap: 6, flexWrap: "wrap" }}>
            {(
              [
                ["all", `Tất cả (${counts.all})`],
                ["new", `Mới (${counts.new})`],
                ["reviewed", `Đã xem (${counts.reviewed})`],
                ["done", `Đã xử lý (${counts.done})`],
              ] as const
            ).map(([k, lbl]) => (
              <button
                key={k}
                type="button"
                className={statusFilter === k ? "primary" : ""}
                onClick={() => setStatusFilter(k)}
              >
                {lbl}
              </button>
            ))}
          </div>
          <input
            type="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Tìm theo chủ đề, người gửi, nội dung…"
            style={{ width: 280, maxWidth: "100%" }}
          />
        </div>
      </div>

      <section className="ht-card">
        {loading ? (
          <p>Đang tải danh sách góp ý…</p>
        ) : filtered.length === 0 ? (
          <p>Chưa có góp ý nào phù hợp.</p>
        ) : (
          <div style={{ display: "grid", gap: 12 }}>
            {filtered.map((r) => {
              const meta = STATUS_META[r.status] || STATUS_META.new;
              const busy = busyId === r.id;
              return (
                <div
                  key={r.id}
                  style={{
                    border: "1px solid #e5e7eb",
                    padding: 14,
                    background: "#fff",
                  }}
                >
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      gap: 12,
                      flexWrap: "wrap",
                      marginBottom: 8,
                    }}
                  >
                    <div style={{ display: "flex", alignItems: "center", gap: 8, flexWrap: "wrap" }}>
                      <strong>#{r.id}</strong>
                      <span
                        style={{
                          fontSize: 12,
                          padding: "2px 8px",
                          background: "#f3f4f6",
                          color: "#374151",
                          fontWeight: 600,
                        }}
                      >
                        {r.topic}
                      </span>
                      <span
                        style={{
                          fontSize: 12,
                          padding: "2px 8px",
                          background: meta.bg,
                          color: meta.fg,
                          border: `1px solid ${meta.border}`,
                          fontWeight: 600,
                        }}
                      >
                        {meta.label}
                      </span>
                    </div>
                    <span style={{ fontSize: 12, color: "#6b7280" }}>
                      {fmtTime(r.created_at)}
                    </span>
                  </div>
                  <div style={{ fontSize: 13, color: "#4b5563", marginBottom: 8 }}>
                    Người gửi: <strong>{r.sender_name}</strong>
                    {r.contact ? ` · Liên hệ: ${r.contact}` : ""}
                  </div>
                  <p
                    style={{
                      margin: "0 0 12px",
                      whiteSpace: "pre-wrap",
                      fontSize: 14,
                      lineHeight: 1.6,
                      color: "#1f2937",
                    }}
                  >
                    {r.message}
                  </p>
                  <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                    <button
                      type="button"
                      disabled={busy || r.status === "reviewed"}
                      onClick={() => void updateStatus(r.id, "reviewed")}
                    >
                      Đánh dấu đã xem
                    </button>
                    <button
                      type="button"
                      className="primary"
                      disabled={busy || r.status === "done"}
                      onClick={() => void updateStatus(r.id, "done")}
                    >
                      Đã xử lý
                    </button>
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => void removeRow(r.id)}
                    >
                      Xóa
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </section>
    </div>
  );
}
