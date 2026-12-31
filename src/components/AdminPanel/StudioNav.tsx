import { useState, type ComponentProps } from "react";
import { Icon } from "./Icon";
import type { Job } from "./client";

type NavItem = {
  id: string;
  label: string;
  icon: ComponentProps<typeof Icon>["name"];
  keywords: string;
  showCount?: boolean;
};

const GROUPS: { title: string; items: NavItem[] }[] = [
  {
    title: "QUẢN LÝ CHUNG",
    items: [
      { id: "observability", label: "Thống kê & Observability", icon: "activity", keywords: "thong ke observability online user truy cap metrics traces logs hieu nang cpu ram" },
      { id: "overview", label: "Tổng quan hệ thống", icon: "disk", keywords: "tong quan he thong o dia sqlite" },
      { id: "takedowns", label: "Báo cáo & Yêu cầu gỡ", icon: "copy", keywords: "bao cao yeu cau go truyen khieu nai takedown vi pham" },
      { id: "feedback", label: "Góp ý độc giả", icon: "copy", keywords: "gop y feedback phan hoi doc gia" },
      { id: "compliance", label: "An toàn & Bản quyền", icon: "copy", keywords: "an toan ban quyen tu khoa chu quyen 18 blacklist quet" },
      { id: "users", label: "Quản lý người dùng", icon: "user", keywords: "nguoi dung user tai khoan" },
    ],
  },
  {
    title: "QUẢN LÝ TRUYỆN",
    items: [
      { id: "sources", label: "Quản lý nguồn", icon: "disk", keywords: "quan ly nguon source txt80 dong bo quet moi" },
      { id: "translation", label: "Dịch thuật", icon: "book", keywords: "dich thuat vietphrase tu dien luat nhan loi chu han" },
      { id: "catalog2", label: "Kho nguồn đa nguồn", icon: "copy", keywords: "kho nguon da nguon txt80 nhap truyen 2" },
      { id: "library", label: "Thư viện truyện", icon: "book", keywords: "thu vien danh sach truyen", showCount: true },
      { id: "importer", label: "Nhập tự động", icon: "download", keywords: "nhap tu dong hang loat" },
      { id: "editor", label: "Thêm thủ công", icon: "plus", keywords: "them thu cong upload txt" },
    ],
  },
];

export function StudioNav({
  view,
  tab,
  job,
}: {
  view: (id: string) => void;
  tab: string;
  job?: Job;
}) {
  const [q, setQ] = useState("");
  const needle = q.trim().toLowerCase();

  return (
    <aside className="ht-sidebar">
      <div className="ht-sidebar-top">
        <div className="ht-sidebar-header">
          <div className="ht-brand">
            <img className="ht-logo" src="/icons/thong-tha-flag.svg" alt="" />
            <div>
              <strong>Thong Thả</strong>
              <span>Trang Quản Trị</span>
            </div>
          </div>
          <div className="ht-sidebar-search">
            <input
              type="text"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder="Tìm cài đặt..."
              aria-label="Tìm mục quản trị"
            />
          </div>
        </div>

        <nav className="ht-nav">
          {GROUPS.map((g) => {
            const visible = g.items.filter(
              (item) =>
                !needle ||
                item.label.toLowerCase().includes(needle) ||
                item.keywords.includes(needle),
            );
            if (visible.length === 0) return null;
            return (
              <div className="ht-nav-group" key={g.title}>
                <div className="ht-nav-heading">
                  <span>{g.title}</span>
                  <span className="ht-chev">⌄</span>
                </div>
                {visible.map((item) => (
                  <button
                    key={item.id}
                    type="button"
                    data-view={item.id}
                    className={"ht-nav-item" + (tab === item.id ? " active" : "")}
                    onClick={() => view(item.id)}
                  >
                    <Icon name={item.icon} />
                    <span>{item.label}</span>
                    {item.showCount && (
                      <b className="ht-pill" id="total">
                        {job?.total ?? "–"}
                      </b>
                    )}
                  </button>
                ))}
              </div>
            );
          })}
        </nav>
      </div>

      <div className="ht-sidebar-footer">
        <div className="ht-disk">
          <Icon name="disk" />
          <div>
            <span>Ổ lưu trữ</span>
            <b id="disk">
              {job
                ? "Còn " + (job.free / 1024 ** 3).toFixed(1) + " GiB"
                : "Đang cập nhật"}
            </b>
          </div>
        </div>
        <a className="ht-home-btn" href="/">
          ← Về trang chủ
        </a>
      </div>
    </aside>
  );
}
