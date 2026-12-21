import { Icon } from "./Icon";
import type { Job } from "./client";

const NAV_ITEMS = [
  { id: "importer", label: "Nhập tự động", icon: "download" },
  { id: "catalog2", label: "Kho nguồn (63k+)", icon: "copy" },
  { id: "library", label: "Thư viện truyện", icon: "book", showCount: true },
  { id: "editor", label: "Thêm thủ công", icon: "plus" },
] as const;

export function StudioNav({
  view,
  tab,
  job,
}: {
  view: (id: string) => void;
  tab: string;
  job?: Job;
}) {
  return (
    <aside className="admin-sidebar">
      <div className="admin-sidebar-top">
        <div className="admin-brand">
          <span className="admin-logo">
            <Icon name="book" />
          </span>
          <div>
            <strong>Thong Thả</strong>
            <span className="admin-role">Admin Studio</span>
          </div>
        </div>

        <div className="admin-nav-group">
          <div className="admin-nav-label">QUẢN LÝ NỘI DUNG</div>
          {NAV_ITEMS.map((item) => (
            <button
              key={item.id}
              type="button"
              data-view={item.id}
              className={"admin-nav-btn" + (tab === item.id ? " active" : "")}
              onClick={() => view(item.id)}
            >
              <Icon name={item.icon} />
              <span>{item.label}</span>
              {"showCount" in item && item.showCount && (
                <b className="admin-pill" id="total">
                  {job?.total ?? "–"}
                </b>
              )}
            </button>
          ))}
        </div>
      </div>

      <div className="admin-sidebar-bottom">
        <div className="admin-disk">
          <Icon name="disk" />
          <div>
            <div className="admin-disk-label">Ổ lưu trữ</div>
            <b id="disk">
              {job
                ? "Còn " + (job.free / 1024 ** 3).toFixed(1) + " GiB"
                : "Đang cập nhật..."}
            </b>
          </div>
        </div>
        <a className="admin-home-link" href="/">
          ← Về trang chủ
        </a>
      </div>
    </aside>
  );
}
