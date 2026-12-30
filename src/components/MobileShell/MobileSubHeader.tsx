import { useEffect, useRef, useState } from "react";
import { usePositions } from "../../lib/api";
import { LOCALES, useI18n } from "../../lib/i18n";
import { useSiteTheme } from "../../lib/theme";

type MobileSubHeaderProps = {
  title: string;
  showSearch?: boolean;
  backHref?: string;
};

export function MobileSubHeader({
  title,
  showSearch = true,
  backHref = "/",
}: MobileSubHeaderProps) {
  const { locale, setLocale } = useI18n();
  const { isDark, toggleTheme } = useSiteTheme();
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
    if (
      typeof window !== "undefined" &&
      document.referrer &&
      document.referrer.startsWith(window.location.origin) &&
      window.history.length > 1
    ) {
      e.preventDefault();
      window.history.back();
    }
  }

  return (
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
        <button
          type="button"
          className="qmi-icon-btn"
          aria-label="Menu điều hướng"
          aria-expanded={menuOpen}
          onClick={() => setMenuOpen((v) => !v)}
        >
          <svg
            viewBox="0 0 24 24"
            width="21"
            height="21"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            aria-hidden="true"
          >
            <path d="M4 7h16M4 12h16M4 17h16" />
          </svg>
          {signed && <span className="qmi-dot" aria-hidden="true" />}
        </button>
      </div>

      {menuOpen && (
        <div className="qmi-drawer" role="menu">
          <div className="qmi-drawer-grid">
            <a href="/" onClick={() => setMenuOpen(false)}>
              Trang chủ
            </a>
            <a href="/thu-vien" onClick={() => setMenuOpen(false)}>
              Thư viện
            </a>
            <a
              href="/thu-vien?status=completed"
              onClick={() => setMenuOpen(false)}
            >
              Hoàn thành
            </a>
            <a href="/bang-xep-hang" onClick={() => setMenuOpen(false)}>
              Xếp hạng
            </a>
            <a href="/tim-kiem" onClick={() => setMenuOpen(false)}>
              Tìm nhanh
            </a>
            <a href="/tu-truyen" onClick={() => setMenuOpen(false)}>
              Tủ truyện
            </a>
            <a href="/donate" onClick={() => setMenuOpen(false)}>
              Donate
            </a>
            <a href="/ban-quyen" onClick={() => setMenuOpen(false)}>
              Bản quyền
            </a>
          </div>
          <div className="qmi-drawer-bar">
            <a
              href={signed ? "/tai-khoan" : "/dang-nhap"}
              className="qmi-drawer-account"
              onClick={() => setMenuOpen(false)}
            >
              {signed ? "Tài khoản của tôi" : "Đăng nhập / Đăng ký"}
            </a>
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
              <button
                type="button"
                className="qmi-theme-btn"
                onClick={toggleTheme}
              >
                {isDark ? "Sáng" : "Tối"}
              </button>
            </div>
          </div>
        </div>
      )}
    </header>
  );
}
