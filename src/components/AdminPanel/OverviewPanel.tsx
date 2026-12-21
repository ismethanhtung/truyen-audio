import { useEffect, useState } from "react";
import { request, errorMessage } from "./client";
import { format } from "../../lib/api";

type Overview = {
  stories: number;
  chapters: number;
  catalog: number;
  synopses: number;
  users: number;
  assets: number;
  assets_bytes: number;
  free_bytes: number;
};

export function OverviewPanel({ onNavigate }: { onNavigate: (tab: string) => void }) {
  const [data, setData] = useState<Overview>();
  const [error, setError] = useState("");

  const load = () => {
    setError("");
    request<Overview>("overview")
      .then(setData)
      .catch((e) => setError(errorMessage(e)));
  };

  useEffect(() => {
    load();
  }, []);

  return (
    <div className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">QUẢN LÝ CHUNG</span>
          <h1>Tổng quan hệ thống</h1>
          <p>Thống kê dữ liệu thực tế từ MySQL EC2 (schema 13 bảng).</p>
        </div>
        <button type="button" onClick={load}>
          Làm mới
        </button>
      </div>

      {error && <div className="ht-alert is-error">{error}</div>}

      <div className="ht-kpi-grid">
        <div className="ht-kpi" onClick={() => onNavigate("library")}>
          <span>Truyện đã đăng</span>
          <strong>{format(data?.stories || 0)}</strong>
          <small>{format(data?.chapters || 0)} chương đã lưu</small>
        </div>
        <div className="ht-kpi" onClick={() => onNavigate("catalog2")}>
          <span>Kho nguồn TXT80</span>
          <strong>{format(data?.catalog || 0)}</strong>
          <small>{format(data?.synopses || 0)} đã có giới thiệu</small>
        </div>
        <div className="ht-kpi" onClick={() => onNavigate("users")}>
          <span>Người dùng</span>
          <strong>{format(data?.users || 0)}</strong>
          <small>Tài khoản đã đăng ký</small>
        </div>
        <div className="ht-kpi">
          <span>Dung lượng lưu trữ</span>
          <strong>
            {data ? (data.free_bytes / 1024 ** 3).toFixed(1) + " GiB" : "—"}
          </strong>
          <small>
            Assets: {data ? (data.assets_bytes / 1024 ** 2).toFixed(1) + " MB" : "—"} ({format(data?.assets || 0)} tệp)
          </small>
        </div>
      </div>
    </div>
  );
}
