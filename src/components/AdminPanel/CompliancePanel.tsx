import { useEffect, useState } from "react";
import { request, errorMessage } from "./client";
import { format } from "../../lib/api";

type KeywordRow = {
  id: number;
  category: "sovereignty" | "adult" | "category";
  keyword: string;
  created_at: number;
};

type BlacklistRow = {
  id: number;
  novel_id: number;
  original_title: string;
  title: string;
  rights_holder: string;
  reason: string;
  official_url: string;
  status: string;
  created_at: number;
};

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

type Summary = {
  keywords: KeywordRow[];
  blacklist: BlacklistRow[];
  takedowns: TakedownRow[];
  stats: { total: number; sovereignty: number; adult: number; category: number; rights: number };
  builtinCounts: { sovereignty: number; adult: number; category: number };
  streamAllowed: boolean;
};

const CAT_LABELS: Record<string, string> = {
  sovereignty: "Chủ quyền / Đường lưỡi bò",
  adult: "18+ / Đồi trụy",
  category: "Thể loại cấm",
};

export function CompliancePanel() {
  const [data, setData] = useState<Summary | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  // Add keyword form
  const [kwCat, setKwCat] = useState<"sovereignty" | "adult" | "category">("sovereignty");
  const [kwText, setKwText] = useState("");

  // Add blacklist form
  const [blNovelId, setBlNovelId] = useState("");
  const [blOrigTitle, setBlOrigTitle] = useState("");
  const [blTitle, setBlTitle] = useState("");
  const [blHolder, setBlHolder] = useState("");
  const [blUrl, setBlUrl] = useState("");

  const load = (silent = false) => {
    if (!silent) setLoading(true);
    setError("");
    request<Summary>("compliance/summary", {})
      .then(setData)
      .catch((e) => setError(errorMessage(e)))
      .finally(() => {
        if (!silent) setLoading(false);
      });
  };

  useEffect(() => {
    load();
  }, []);

  async function handleRescan() {
    if (busy) return;
    setBusy("rescan");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("compliance/rescan", {});
      setNotice(res.message);
      load(true);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy("");
    }
  }

  async function handleAddKeyword(e: React.FormEvent) {
    e.preventDefault();
    if (!kwText.trim() || busy) return;
    setBusy("add-kw");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("compliance/keyword/add", {
        section: kwCat,
        query: kwText.trim(),
      });
      setKwText("");
      setNotice(res.message);
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleDeleteKeyword(id: number | string) {
    if (busy) return;
    const numId = Number(id);
    if (!numId) return;
    setBusy("del-kw-" + numId);
    setError("");
    try {
      await request("compliance/keyword/delete", { id: numId });
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleAddBlacklist(e: React.FormEvent) {
    e.preventDefault();
    if (busy) return;
    setBusy("add-bl");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("compliance/blacklist/add", {
        id: blNovelId && /^\d+$/.test(blNovelId) ? Number(blNovelId) : 0,
        originalTitle: blOrigTitle.trim(),
        title: blTitle.trim(),
        author: blHolder.trim(),
        links: blUrl.trim(),
        status: "vn_copyright",
      });
      setBlNovelId("");
      setBlOrigTitle("");
      setBlTitle("");
      setBlHolder("");
      setBlUrl("");
      setNotice(res.message);
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleDeleteBlacklist(id: number | string) {
    if (busy) return;
    const numId = Number(id);
    if (!numId) return;
    setBusy("del-bl-" + numId);
    setError("");
    try {
      await request("compliance/blacklist/delete", { id: numId });
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">TUÂN THỦ PHÁP LÝ · BỘ LỌC 3 TẦNG</span>
          <h1>Kiểm soát An toàn &amp; Bản quyền</h1>
          <p>
            Quản lý danh sách từ khóa cấm động (Chủ quyền, 18+, Thể loại), danh sách đen bản quyền Việt Nam
            và quét rà soát lại toàn bộ kho truyện bất cứ lúc nào.
          </p>
        </div>
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
          <button
            type="button"
            className="primary"
            onClick={() => void handleRescan()}
            disabled={busy !== ""}
          >
            {busy === "rescan" ? "Đang quét toàn bộ kho…" : "🔍 Quét lại toàn bộ kho truyện"}
          </button>
          <button type="button" onClick={() => load()} disabled={loading}>
            Làm mới
          </button>
        </div>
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

      {data && (
        <div
          style={{
            display: "grid",
            gridTemplateColumns: "repeat(auto-fit, minmax(170px, 1fr))",
            gap: 12,
            marginBottom: 18,
          }}
        >
          <div className="ht-card" style={{ padding: 14 }}>
            <div style={{ fontSize: 12, color: "#666" }}>Tổng đã tự động chặn</div>
            <strong style={{ fontSize: 22, color: "#b91c1c" }}>{format(data.stats.total || 0)}</strong>
          </div>
          <div className="ht-card" style={{ padding: 14 }}>
            <div style={{ fontSize: 12, color: "#666" }}>Chủ quyền / Chính trị</div>
            <strong style={{ fontSize: 22 }}>{format(data.stats.sovereignty || 0)}</strong>
          </div>
          <div className="ht-card" style={{ padding: 14 }}>
            <div style={{ fontSize: 12, color: "#666" }}>18+ / Đồi trụy</div>
            <strong style={{ fontSize: 22 }}>{format(data.stats.adult || 0)}</strong>
          </div>
          <div className="ht-card" style={{ padding: 14 }}>
            <div style={{ fontSize: 12, color: "#666" }}>Thể loại cấm</div>
            <strong style={{ fontSize: 22 }}>{format(data.stats.category || 0)}</strong>
          </div>
          <div className="ht-card" style={{ padding: 14 }}>
            <div style={{ fontSize: 12, color: "#666" }}>Bản quyền VN / Blacklist</div>
            <strong style={{ fontSize: 22 }}>{format(data.blacklist?.length || 0)}</strong>
          </div>
        </div>
      )}

      {/* 1. Dynamic Safety Keywords */}
      <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
        <div className="ht-sys-head" style={{ marginBottom: 12 }}>
          <div>
            <h2>1. Từ khóa cấm động (Bổ sung ngoài {data ? data.builtinCounts.sovereignty + data.builtinCounts.adult + data.builtinCounts.category : 50}+ từ khóa gốc)</h2>
            <p>
              Sau khi thêm từ khóa mới, bấm <b>“🔍 Quét lại toàn bộ kho truyện”</b> ở góc trên để đẩy ngay các truyện dính từ khóa vào danh sách đen.
            </p>
          </div>
        </div>
        <form onSubmit={(e) => void handleAddKeyword(e)} style={{ display: "flex", gap: 8, flexWrap: "wrap", marginBottom: 14 }}>
          <select
            value={kwCat}
            onChange={(e) => setKwCat(e.target.value as "sovereignty" | "adult" | "category")}
            style={{ padding: "8px 10px", borderRadius: 7, border: "1px solid #d6d3cd", background: "#fff" }}
          >
            <option value="sovereignty">Chủ quyền / Đường lưỡi bò</option>
            <option value="adult">18+ / Đồi trụy</option>
            <option value="category">Thể loại cấm</option>
          </select>
          <input
            type="text"
            value={kwText}
            onChange={(e) => setKwText(e.target.value)}
            placeholder="Nhập từ khóa tiếng Trung hoặc tiếng Việt cần chặn..."
            style={{ flex: "1 1 280px", padding: "8px 12px", borderRadius: 7, border: "1px solid #d6d3cd" }}
          />
          <button type="submit" className="primary" disabled={!kwText.trim() || busy !== ""}>
            ＋ Thêm từ khóa
          </button>
        </form>

        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
          {(data?.keywords || []).length === 0 ? (
            <span className="ht-muted">Chưa có từ khóa động bổ sung (đang dùng bộ từ khóa chuẩn cài sẵn trong backend).</span>
          ) : (
            (data?.keywords || []).map((k) => (
              <span
                key={k.id}
                style={{
                  display: "inline-flex",
                  alignItems: "center",
                  gap: 6,
                  padding: "4px 10px",
                  borderRadius: 999,
                  background: "#fff2ec",
                  border: "1px solid #f4c9b8",
                  fontSize: 13,
                }}
              >
                <b>[{CAT_LABELS[k.category] || k.category}]</b> {k.keyword}
                <button
                  type="button"
                  onClick={() => void handleDeleteKeyword(k.id)}
                  style={{ border: 0, background: "transparent", color: "#b91c1c", cursor: "pointer", fontWeight: 700 }}
                  title="Xóa từ khóa"
                >
                  ×
                </button>
              </span>
            ))
          )}
        </div>
      </section>

      {/* 2. Rights Blacklist */}
      <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
        <div className="ht-sys-head" style={{ marginBottom: 12 }}>
          <div>
            <h2>2. Danh sách đen Bản quyền &amp; Vi phạm ({data?.blacklist?.length || 0})</h2>
            <p>Các tác phẩm trong danh sách này bị chặn truy cập ngay lập tức (HTTP 451).</p>
          </div>
        </div>
        <form onSubmit={(e) => void handleAddBlacklist(e)} style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))", gap: 8, marginBottom: 14 }}>
          <input
            type="text"
            value={blNovelId}
            onChange={(e) => setBlNovelId(e.target.value)}
            placeholder="ID truyện (tùy chọn)"
            style={{ padding: "8px 10px", borderRadius: 7, border: "1px solid #d6d3cd" }}
          />
          <input
            type="text"
            value={blOrigTitle}
            onChange={(e) => setBlOrigTitle(e.target.value)}
            placeholder="Tên gốc chữ Hán"
            style={{ padding: "8px 10px", borderRadius: 7, border: "1px solid #d6d3cd" }}
          />
          <input
            type="text"
            value={blTitle}
            onChange={(e) => setBlTitle(e.target.value)}
            placeholder="Tên tiếng Việt"
            style={{ padding: "8px 10px", borderRadius: 7, border: "1px solid #d6d3cd" }}
          />
          <input
            type="text"
            value={blHolder}
            onChange={(e) => setBlHolder(e.target.value)}
            placeholder="Đơn vị nắm bản quyền (VD: Waka, NXB...)"
            style={{ padding: "8px 10px", borderRadius: 7, border: "1px solid #d6d3cd" }}
          />
          <input
            type="url"
            value={blUrl}
            onChange={(e) => setBlUrl(e.target.value)}
            placeholder="Link phát hành chính thức"
            style={{ padding: "8px 10px", borderRadius: 7, border: "1px solid #d6d3cd" }}
          />
          <button type="submit" className="primary" disabled={busy !== ""}>
            ＋ Đưa vào Blacklist
          </button>
        </form>

        {(data?.blacklist || []).length === 0 ? (
          <p className="ht-muted">Danh sách đen đang trống.</p>
        ) : (
          <div style={{ overflowX: "auto" }}>
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
              <thead>
                <tr style={{ textAlign: "left", borderBottom: "1px solid #e5e2dc" }}>
                  <th style={{ padding: 8 }}>ID</th>
                  <th style={{ padding: 8 }}>Tên truyện / Gốc</th>
                  <th style={{ padding: 8 }}>Lý do / Đơn vị</th>
                  <th style={{ padding: 8 }}>Trạng thái</th>
                  <th style={{ padding: 8 }}>Thao tác</th>
                </tr>
              </thead>
              <tbody>
                {(data?.blacklist || []).map((b) => (
                  <tr key={b.id} style={{ borderBottom: "1px solid #f0ede7" }}>
                    <td style={{ padding: 8 }}>#{b.novel_id || "—"}</td>
                    <td style={{ padding: 8 }}>
                      <strong>{b.title || "—"}</strong>
                      {b.original_title && <div style={{ color: "#666", fontSize: 12 }}>{b.original_title}</div>}
                    </td>
                    <td style={{ padding: 8 }}>
                      <div>{b.rights_holder || "—"}</div>
                      <small style={{ color: "#888" }}>{b.reason}</small>
                    </td>
                    <td style={{ padding: 8 }}>{b.status}</td>
                    <td style={{ padding: 8 }}>
                      <button type="button" onClick={() => void handleDeleteBlacklist(b.id)} disabled={busy !== ""}>
                        Gỡ chặn
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {/* 3. Takedown Requests */}
      <section className="ht-card ht-sys-card">
        <div className="ht-sys-head" style={{ marginBottom: 10 }}>
          <div>
            <h2>3. Hồ sơ Yêu cầu Gỡ bỏ Bản quyền từ /ban-quyen ({data?.takedowns?.length || 0})</h2>
          </div>
        </div>
        {(data?.takedowns || []).length === 0 ? (
          <p className="ht-muted">Chưa có yêu cầu gỡ bỏ bản quyền nào.</p>
        ) : (
          <div style={{ overflowX: "auto" }}>
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
              <thead>
                <tr style={{ textAlign: "left", borderBottom: "1px solid #e5e2dc" }}>
                  <th style={{ padding: 8 }}>Mã</th>
                  <th style={{ padding: 8 }}>Người gửi / Tổ chức</th>
                  <th style={{ padding: 8 }}>Mục tiêu</th>
                  <th style={{ padding: 8 }}>Căn cứ</th>
                </tr>
              </thead>
              <tbody>
                {(data?.takedowns || []).map((t) => (
                  <tr key={t.id} style={{ borderBottom: "1px solid #f0ede7" }}>
                    <td style={{ padding: 8 }}>#{t.id}</td>
                    <td style={{ padding: 8 }}>
                      <strong>{t.claimant_name}</strong> ({t.claimant_email})
                      {t.organization && <div style={{ color: "#666" }}>{t.organization}</div>}
                    </td>
                    <td style={{ padding: 8 }}>{t.target_url || (t.novel_id ? `/truyen/${t.novel_id}` : "—")}</td>
                    <td style={{ padding: 8 }}>{t.proof_note}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
