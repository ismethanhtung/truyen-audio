import { useEffect, useRef, useState } from "react";
import { usePositions } from "../../lib/api";
import { LOCALES, useI18n } from "../../lib/i18n";
import { navigateBack } from "../../lib/mobileNav";
import { useSiteTheme } from "../../lib/theme";

type MobileSubHeaderProps = {
  title: string;
  showSearch?: boolean;
  backHref?: string;
};

type DrawerKind =
  | "home"
  | "lib"
  | "done"
  | "rank"
  | "search"
  | "shelf"
  | "donate"
  | "rights";

function DrawerIcon({ kind }: { kind: DrawerKind }) {
  switch (kind) {
    case "home":
      return (
        <span className="qmi-dr-ico is-rose" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-home" x1="6" y1="6" x2="26" y2="26" gradientUnits="userSpaceOnUse">
                <stop stopColor="#FF7585" />
                <stop offset="1" stopColor="#EE3E54" />
              </linearGradient>
            </defs>
            <path
              d="M6.5 14.5 15.1 7.2a1.4 1.4 0 0 1 1.8 0l8.6 7.3a1 1 0 0 1-.65 1.76H23v8.2a1.5 1.5 0 0 1-1.5 1.5h-11A1.5 1.5 0 0 1 9 24.46v-8.2H7.15a1 1 0 0 1-.65-1.76Z"
              fill="url(#qmi-dg-home)"
            />
            <rect x="13.8" y="18.2" width="4.4" height="7.8" rx="1.6" fill="#fff" opacity="0.9" />
          </svg>
        </span>
      );
    case "lib":
      return (
        <span className="qmi-dr-ico is-coral" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-lib" x1="6" y1="8" x2="26" y2="25" gradientUnits="userSpaceOnUse">
                <stop stopColor="#FF8A75" />
                <stop offset="1" stopColor="#F25244" />
              </linearGradient>
            </defs>
            <rect x="8" y="7" width="16" height="4" rx="2" fill="#FF9D8A" />
            <rect x="5.5" y="10.5" width="21" height="14.5" rx="4.5" fill="url(#qmi-dg-lib)" />
            <rect x="11.5" y="16.5" width="9" height="2.4" rx="1.2" fill="#fff" opacity="0.9" />
          </svg>
        </span>
      );
    case "done":
      return (
        <span className="qmi-dr-ico is-green" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-done" x1="6" y1="6" x2="26" y2="26" gradientUnits="userSpaceOnUse">
                <stop stopColor="#65DF8E" />
                <stop offset="1" stopColor="#26B865" />
              </linearGradient>
            </defs>
            <circle cx="16" cy="16" r="10" fill="url(#qmi-dg-done)" />
            <path d="m11.5 16.2 3.1 3.1 6-6.2" stroke="#fff" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        </span>
      );
    case "rank":
      return (
        <span className="qmi-dr-ico is-purple" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-rank" x1="8" y1="6" x2="24" y2="26" gradientUnits="userSpaceOnUse">
                <stop stopColor="#AC96FF" />
                <stop offset="1" stopColor="#6D50F5" />
              </linearGradient>
            </defs>
            <rect x="6.5" y="13.5" width="5.2" height="12" rx="2.2" fill="#B9A6FF" />
            <rect x="13.4" y="7" width="5.2" height="18.5" rx="2.2" fill="url(#qmi-dg-rank)" />
            <rect x="20.3" y="16.5" width="5.2" height="9" rx="2.2" fill="#C7B8FF" />
          </svg>
        </span>
      );
    case "search":
      return (
        <span className="qmi-dr-ico is-blue" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-search" x1="7" y1="5" x2="24" y2="27" gradientUnits="userSpaceOnUse">
                <stop stopColor="#6EB4FF" />
                <stop offset="1" stopColor="#3B7DF5" />
              </linearGradient>
            </defs>
            <path
              d="M17.8 5.5 8.5 17.2h6.8l-1.5 9.3 9.7-12h-6.8l1.1-9Z"
              fill="url(#qmi-dg-search)"
            />
          </svg>
        </span>
      );
    case "shelf":
      return (
        <span className="qmi-dr-ico is-teal" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-shelf" x1="6" y1="6" x2="26" y2="26" gradientUnits="userSpaceOnUse">
                <stop stopColor="#5CD8CE" />
                <stop offset="1" stopColor="#1EA8A8" />
              </linearGradient>
            </defs>
            <rect x="7.5" y="6.5" width="13.5" height="19" rx="3.2" fill="url(#qmi-dg-shelf)" />
            <rect x="19" y="8.5" width="5.5" height="16.5" rx="2.2" fill="#8AE3DC" />
            <path d="M12 6.5v6.5l2.2-1.6 2.2 1.6V6.5" fill="#fff" opacity="0.92" />
          </svg>
        </span>
      );
    case "donate":
      return (
        <span className="qmi-dr-ico is-magenta" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-donate" x1="6" y1="7" x2="26" y2="25" gradientUnits="userSpaceOnUse">
                <stop stopColor="#FF7EB3" />
                <stop offset="1" stopColor="#D9388A" />
              </linearGradient>
            </defs>
            <path
              d="M16 25.2s-8.8-5.3-8.8-11.8a5 5 0 0 1 8.8-3.2 5 5 0 0 1 8.8 3.2c0 6.5-8.8 11.8-8.8 11.8Z"
              fill="url(#qmi-dg-donate)"
            />
          </svg>
        </span>
      );
    case "rights":
      return (
        <span className="qmi-dr-ico is-amber" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <defs>
              <linearGradient id="qmi-dg-rights" x1="7" y1="6" x2="25" y2="26" gradientUnits="userSpaceOnUse">
                <stop stopColor="#FFD26A" />
                <stop offset="1" stopColor="#F59B23" />
              </linearGradient>
            </defs>
            <path
              d="M16 5.5 7.5 9v6.6c0 5.4 3.6 9.6 8.5 11.2 4.9-1.6 8.5-5.8 8.5-11.2V9L16 5.5Z"
              fill="url(#qmi-dg-rights)"
            />
            <path d="m12.5 16.2 2.4 2.4 4.8-4.8" stroke="#fff" strokeWidth="2.3" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        </span>
      );
  }
}

export function MobileMenuButton({
  open,
  signed,
  onToggle,
  className = "qmi-icon-btn",
}: {
  open: boolean;
  signed: boolean;
  onToggle: () => void;
  className?: string;
}) {
  return (
    <button
      type="button"
      className={`${className} qmi-menu-btn${open ? " is-open" : ""}`}
      aria-label={open ? "Đóng menu điều hướng" : "Menu điều hướng"}
      aria-expanded={open}
      onClick={onToggle}
    >
      <span className="qmi-burger" aria-hidden="true">
        <span className="qmi-burger-line" />
        <span className="qmi-burger-line" />
        <span className="qmi-burger-line" />
      </span>
      {signed && !open && <span className="qmi-dot" aria-hidden="true" />}
    </button>
  );
}

export function MobileDrawerBackdrop({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) {
  return (
    <div
      className={`qmi-drawer-backdrop${open ? " is-open" : ""}`}
      aria-hidden="true"
      onClick={onClose}
    />
  );
}

export function MobileNavDrawer({
  open,
  signed,
  onClose,
}: {
  open: boolean;
  signed: boolean;
  onClose: () => void;
}) {
  const { locale, setLocale } = useI18n();
  const { isDark, toggleTheme } = useSiteTheme();

  return (
    <div
      className={`qmi-drawer${open ? " is-open" : ""}`}
      role="menu"
      aria-hidden={!open}
    >
      <div className="qmi-drawer-grid">
        {(
          [
            { href: "/", label: "Trang chủ", kind: "home" },
            { href: "/thu-vien", label: "Thư viện", kind: "lib" },
            {
              href: "/thu-vien?status=completed",
              label: "Hoàn thành",
              kind: "done",
            },
            { href: "/bang-xep-hang", label: "Xếp hạng", kind: "rank" },
            { href: "/tim-kiem", label: "Tìm nhanh", kind: "search" },
            { href: "/tu-truyen", label: "Tủ truyện", kind: "shelf" },
            { href: "/donate", label: "Donate", kind: "donate" },
            { href: "/ban-quyen", label: "Bản quyền", kind: "rights" },
          ] as { href: string; label: string; kind: DrawerKind }[]
        ).map((item, idx) => {
          const curFull =
            typeof window !== "undefined"
              ? window.location.pathname + window.location.search
              : "";
          const curPath =
            typeof window !== "undefined" ? window.location.pathname : "";
          const isActive = item.href.includes("?")
            ? curFull === item.href
            : curPath === item.href &&
              !(
                item.href === "/thu-vien" &&
                curFull.includes("status=completed")
              );
          return (
            <a
              key={item.href}
              href={item.href}
              className={"qmi-drawer-tile" + (isActive ? " is-active" : "")}
              style={{ transitionDelay: open ? `${idx * 16}ms` : "0ms" }}
              onClick={onClose}
            >
              <DrawerIcon kind={item.kind} />
              <span>{item.label}</span>
            </a>
          );
        })}
      </div>
      <div className="qmi-drawer-bar">
        {signed ? (
          <a href="/tai-khoan" className="qmi-login-btn" onClick={onClose}>
            Tài khoản
          </a>
        ) : (
          <div className="qmi-auth-pair">
            <a href="/dang-nhap" className="qmi-login-btn" onClick={onClose}>
              Đăng nhập
            </a>
            <a href="/dang-ky" className="qmi-reg-link" onClick={onClose}>
              Đăng ký
            </a>
          </div>
        )}
        <div className="qmi-drawer-tools">
          <div className="qmi-lang-row" role="group" aria-label="Ngôn ngữ">
            {LOCALES.map((item) => (
              <button
                key={item.code}
                type="button"
                className={locale === item.code ? "is-active" : undefined}
                onClick={() => setLocale(item.code)}
              >
                {item.short}
              </button>
            ))}
          </div>
          <button type="button" className="qmi-theme-btn" onClick={toggleTheme}>
            {isDark ? "Sáng" : "Tối"}
          </button>
        </div>
      </div>
    </div>
  );
}

export function MobileSubHeader({
  title,
  showSearch = true,
  backHref = "/",
}: MobileSubHeaderProps) {
  const { signed } = usePositions();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!menuOpen) return;
    const onDown = (e: MouseEvent | TouchEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("touchstart", onDown);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("touchstart", onDown);
    };
  }, [menuOpen]);

  function handleBack(e: React.MouseEvent) {
    e.preventDefault();
    navigateBack(backHref);
  }

  return (
    <>
      <header className="qmi-header" ref={menuRef}>
      <a
        href={backHref}
        className="qmi-back"
        onClick={handleBack}
        aria-label="Quay lại"
      >
        <svg
          viewBox="0 0 24 24"
          width="20"
          height="20"
          fill="none"
          stroke="currentColor"
          strokeWidth="2.1"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
        >
          <path d="M15 18l-6-6 6-6" />
        </svg>
        <h1 className="qmi-title">{title}</h1>
      </a>

      <div className="qmi-actions">
        {showSearch && (
          <a href="/tim-kiem" className="qmi-icon-btn" aria-label="Tìm nhanh">
            <svg
              viewBox="0 0 24 24"
              width="20"
              height="20"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <circle cx="11" cy="11" r="7" />
              <path d="m20 20-3.5-3.5" />
            </svg>
          </a>
        )}
        <MobileMenuButton
          open={menuOpen}
          signed={signed}
          onToggle={() => setMenuOpen((v) => !v)}
        />
      </div>

      <MobileNavDrawer
        open={menuOpen}
        signed={signed}
        onClose={() => setMenuOpen(false)}
      />
    </header>
      <MobileDrawerBackdrop
        open={menuOpen}
        onClose={() => setMenuOpen(false)}
      />
    </>
  );
}
