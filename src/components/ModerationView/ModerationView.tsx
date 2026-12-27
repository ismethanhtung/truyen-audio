import { useEffect, useState } from "react";
import { InfoNav } from "../InfoNav";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { fetchModerationLog, format, type ModerationResponse } from "../../lib/api";
import "../CopyrightView/copyright.css";
import "./ModerationView.css";

const REASON_META: Record<string, { label: string; cls: string }> = {
  sovereignty: { label: "Chủ quyền VN", cls: "sovereignty" },
  adult: { label: "18+ / Nhạy cảm", cls: "adult" },
  category: { label: "Thể loại cấm", cls: "category" },
  rights: { label: "Bản quyền / Takedown", cls: "rights" },
};

function formatDate(ts?: number) {
  if (!ts) return "—";
  try {
    const ms = ts > 1e12 ? ts : ts * 1000;
    return new Date(ms).toLocaleDateString("vi-VN", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    });
  } catch {
    return "—";
  }
}

export function ModerationView() {
  const [reason, setReason] = useState<string>("all");
  const [query, setQuery] = useState<string>("");
  const [page, setPage] = useState<number>(1);
  const [data, setData] = useState<ModerationResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string>("");

  useEffect(() => {
    document.title = "Nhật ký Kiểm duyệt · Thong Thả";
  }, []);

  useEffect(() => {
    let alive = true;
    setLoading(true);
    setError("");
    const timer = window.setTimeout(() => {
      fetchModerationLog(reason, query, page)
        .then((res) => {
          if (alive) setData(res);
        })
        .catch(() => {
          if (alive) setError("Không tải được nhật ký kiểm duyệt. Vui lòng thử lại.");
        })
        .finally(() => {
          if (alive) setLoading(false);
        });
    }, query ? 220 : 0);
    return () => {
      alive = false;
      window.clearTimeout(timer);
    };
  }, [reason, query, page]);

  const stats = data?.stats;
  const totalBlocked = Number(stats?.total || 0);
  const sovCount = Number(stats?.sovereignty || 0);
  const adultCount = Number(stats?.adult || 0);
  const catCount = Number(stats?.category || 0);
  const rightsCount = Math.max(Number(stats?.rights || 0), Number(data?.blacklistCount || 0));

  const pickReason = (next: string) => {
    setReason(next);
    setPage(1);
  };

  return (
    <div className="cr-page">
      <Topbar page="moderation" active="copyright" />
      <div className="cr-layout">
        <InfoNav />
        <main className="cr-main mod-main" id="main">
          <header className="cr-hero">
            <span className="cr-kicker">THONG THẢ / 07</span>
            <h1>Nhật ký kiểm duyệt</h1>
            <p className="cr-lead">
              Danh sách các tác phẩm đã bị chặn bởi bộ lọc an toàn 3 tầng (chủ quyền Việt Nam,
              18+, thể loại cấm và yêu cầu bản quyền). Trang này chỉ ghi tên tác phẩm làm bằng
              chứng minh bạch — không lưu nội dung và không cung cấp liên kết đọc.
            </p>
          </header>

          <section className="mod-stats" aria-label="Thống kê chặn theo nhóm">
            <button
              type="button"
              className={`mod-stat-card ${reason === "all" ? "is-active" : ""}`}
              onClick={() => pickReason("all")}
            >
              <span>Tất cả đã chặn</span>
              <strong>{format(totalBlocked)}</strong>
            </button>
            <button
              type="button"
              className={`mod-stat-card is-red ${reason === "sovereignty" ? "is-active" : ""}`}
              onClick={() => pickReason("sovereignty")}
            >
              <span>Chủ quyền VN</span>
              <strong>{format(sovCount)}</strong>
            </button>
            <button
              type="button"
              className={`mod-stat-card is-amber ${reason === "adult" ? "is-active" : ""}`}
              onClick={() => pickReason("adult")}
            >
              <span>Nội dung 18+</span>
              <strong>{format(adultCount)}</strong>
            </button>
            <button
              type="button"
              className={`mod-stat-card is-amber ${reason === "category" ? "is-active" : ""}`}
              onClick={() => pickReason("category")}
            >
              <span>Thể loại cấm</span>
              <strong>{format(catCount)}</strong>
            </button>
            <button
              type="button"
              className={`mod-stat-card is-indigo ${reason === "rights" ? "is-active" : ""}`}
              onClick={() => pickReason("rights")}
            >
              <span>Bản quyền VN</span>
              <strong>{format(rightsCount)}</strong>
            </button>
          </section>

          <section className="mod-card" aria-label="Danh sách tác phẩm đã bị chặn">
            <div className="mod-toolbar">
              <input
                type="search"
                className="mod-search"
                value={query}
                onChange={(e) => {
                  setQuery(e.target.value);
                  setPage(1);
                }}
                placeholder="Tìm tên truyện (Việt / Hán) hoặc tác giả…"
                aria-label="Tìm trong nhật ký kiểm duyệt"
              />
              <span className="mod-meta-note">
                <strong>{format(Number(data?.loggedTotal || 0))}</strong> bản ghi chi tiết ·{" "}
                <strong>{format(totalBlocked)}</strong> tổng lượt chặn
              </span>
            </div>

            {error && <div className="mod-err">{error}</div>}

            <div className="mod-table-wrap">
              <table className="mod-table">
                <thead>
                  <tr>
                    <th>Tác phẩm</th>
                    <th>Tác giả</th>
                    <th>Nhóm</th>
                    <th>Quy tắc</th>
                    <th>Nguồn</th>
                    <th>Ngày</th>
                  </tr>
                </thead>
                <tbody>
                  {loading && !data ? (
                    <tr>
                      <td colSpan={6} className="mod-empty">
                        Đang tải nhật ký kiểm duyệt…
                      </td>
                    </tr>
                  ) : !data?.items?.length ? (
                    <tr>
                      <td colSpan={6} className="mod-empty">
                        Chưa có bản ghi nào khớp bộ lọc này.
                      </td>
                    </tr>
                  ) : (
                    data.items.map((item) => {
                      const meta = REASON_META[item.reason] || {
                        label: item.reason,
                        cls: "category",
                      };
                      return (
                        <tr key={`${item.reason}-${item.id}`}>
                          <td className="mod-col-title">
                            <span className="mod-title-vi">
                              {item.title || item.original_title}
                            </span>
                            {item.original_title && item.title !== item.original_title && (
                              <span className="mod-title-zh"> · {item.original_title}</span>
                            )}
                          </td>
                          <td className="mod-col-muted">{item.author || "—"}</td>
                          <td>
                            <span className={`mod-badge ${meta.cls}`}>{meta.label}</span>
                          </td>
                          <td className="mod-col-muted">{item.matched_rule || "—"}</td>
                          <td className="mod-col-muted">{item.provider || "—"}</td>
                          <td className="mod-col-date">{formatDate(item.created_at)}</td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>

            <div className="mod-pager">
              <span>
                Trang {data?.page || 1}/{data?.pages || 1} ({format(Number(data?.total || 0))} mục)
              </span>
              <div className="mod-pager-btns">
                <button
                  type="button"
                  disabled={(data?.page || 1) <= 1}
                  onClick={() => setPage((p) => Math.max(1, p - 1))}
                >
                  ‹ Trước
                </button>
                <button
                  type="button"
                  disabled={!data || data.page >= data.pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Sau ›
                </button>
              </div>
            </div>
          </section>

          <p className="mod-foot-note">
            Phát hiện tác phẩm vi phạm chưa có trong danh sách?{" "}
            <a href="/lien-he">Gửi yêu cầu gỡ bỏ tại đây →</a>
          </p>
        </main>
      </div>
      <Footer />
    </div>
  );
}
