import { useEffect, useState } from "react";
import { request, errorMessage } from "./client";
import { format } from "../../lib/api";

type UserRow = {
  id: number;
  email: string;
  has_google: number;
  saved_books: number;
  read_chapters: number;
  last_active?: number;
};

export function UsersPanel() {
  const [users, setUsers] = useState<UserRow[]>([]);
  const [query, setQuery] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [busyId, setBusyId] = useState<number | null>(null);

  const load = (q = query) => {
    setLoading(true);
    setError("");
    request<UserRow[]>("users", { query: q })
      .then(setUsers)
      .catch((e) => setError(errorMessage(e)))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    const t = setTimeout(() => load(query), 200);
    return () => clearTimeout(t);
  }, [query]);

  async function removeUser(u: UserRow) {
    if (!confirm(`Xóa tài khoản "${u.email}" cùng lịch sử đọc?`)) return;
    setBusyId(u.id);
    try {
      await request("users/delete", { id: u.id });
      setUsers((prev) => prev.filter((x) => x.id !== u.id));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusyId(null);
    }
  }

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">QUẢN LÝ CHUNG</span>
          <h1>Quản lý người dùng</h1>
          <p>Danh sách tài khoản đã đăng ký, tủ truyện và lịch sử đọc.</p>
        </div>
        <button type="button" onClick={() => load()}>
          Làm mới
        </button>
      </div>

      <section className="ht-card">
        <div className="ht-toolbar">
          <input
            type="search"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Tìm theo email người dùng…"
            className="ht-search-input"
          />
          <span className="ht-meta">{format(users.length)} tài khoản</span>
        </div>

        {error && <div className="ht-alert is-error">{error}</div>}

        <div className="ht-table-wrap">
          <table className="ht-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Email</th>
                <th>Đăng nhập</th>
                <th>Truyện đã lưu</th>
                <th>Chương đã đọc</th>
                <th>Hoạt động gần nhất</th>
                <th className="ht-right">Thao tác</th>
              </tr>
            </thead>
            <tbody>
              {loading && users.length === 0 ? (
                <tr>
                  <td colSpan={7} className="ht-empty">
                    Đang tải danh sách người dùng…
                  </td>
                </tr>
              ) : users.length === 0 ? (
                <tr>
                  <td colSpan={7} className="ht-empty">
                    Chưa có người dùng nào.
                  </td>
                </tr>
              ) : (
                users.map((u) => (
                  <tr key={u.id}>
                    <td className="ht-num">#{u.id}</td>
                    <td className="ht-cell-strong">{u.email}</td>
                    <td>
                      <span className="ht-badge">
                        {u.has_google ? "Google" : "Email"}
                      </span>
                    </td>
                    <td className="ht-num">{format(u.saved_books || 0)}</td>
                    <td className="ht-num">{format(u.read_chapters || 0)}</td>
                    <td className="ht-muted">
                      {u.last_active
                        ? new Date(Number(u.last_active)).toLocaleString("vi-VN")
                        : "—"}
                    </td>
                    <td className="ht-right">
                      <button
                        type="button"
                        className="ht-btn-danger"
                        disabled={busyId === u.id}
                        onClick={() => void removeUser(u)}
                      >
                        {busyId === u.id ? "Đang xóa…" : "Xóa"}
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  );
}
