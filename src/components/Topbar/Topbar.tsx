import { useEffect, useState } from "react";
import { base, demo, local, useData, usePositions } from "../../lib/api";
import { LOCALES, useI18n } from "../../lib/i18n";
import { useSiteTheme } from "../../lib/theme";
import { SiteIcon } from "../SiteIcon";
import { UserMenu } from "../UserMenu/UserMenu";

function formatShortCount(n: number | undefined): string {
  if (n == null) return "";
  return n >= 1000 ? ` ${Math.floor(n / 1000)}k+` : ` ${n}`;
}

function ThemeAndLangControls() {
  const { locale, setLocale, t } = useI18n();
  const { isDark, toggleTheme } = useSiteTheme();

  return (
    <div className="tt-top-controls">
      <div className="tt-lang-switch" role="group" aria-label="Language">
        {LOCALES.map((item) => (
          <button
            key={item.code}
            type="button"
            className={locale === item.code ? "is-active" : undefined}
            aria-pressed={locale === item.code}
            title={item.label}
            onClick={() => setLocale(item.code)}
          >
            {item.short}
          </button>
        ))}
      </div>
      <button
        type="button"
        className="tt-theme-btn"
        onClick={toggleTheme}
        aria-pressed={isDark}
        title={isDark ? t("theme.toLight") : t("theme.toDark")}
      >
        {isDark ? (
          <svg
            viewBox="0 0 24 24"
            width="13"
            height="13"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            aria-hidden="true"
          >
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41" />
          </svg>
        ) : (
          <svg
            viewBox="0 0 24 24"
            width="13"
            height="13"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
          </svg>
        )}
        <span>{isDark ? t("theme.light") : t("theme.dark")}</span>
      </button>
    </div>
  );
}

export function Topbar({
  page,
  active,
  utilityOnly,
}: {
  page: string;
  active?: string;
  utilityOnly?: boolean;
}) {
  const isAuth = page === "auth";
  const current = active || page;
  const { t } = useI18n();

  const { signed } = usePositions();

  const stats = useData<{ total: number }>(
    demo || isAuth ? "" : base + "/api/stats",
  );
  const [cachedTotal] = useState<number | undefined>(() => {
    const v = local<number | null>("libraryCount:all", null);
    return typeof v === "number" ? v : undefined;
  });
  useEffect(() => {
    if (stats.data?.total == null) return;
    try {
      localStorage.setItem("libraryCount:all", JSON.stringify(stats.data.total));
    } catch {
      // ignore storage quota errors
    }
  }, [stats.data?.total]);

  const libraryTotal = stats.data?.total ?? cachedTotal;

  const [searchText, setSearchText] = useState(() => {
    if (typeof window === "undefined") return "";
    return new URLSearchParams(window.location.search).get("q") || "";
  });

  if (isAuth) {
    return (
      <header className="tt-auth-bar" aria-label={t("nav.myAccount")}>
        <a href="/" className="tt-auth-brand">
          <img src="/icons/thong-tha-flag.svg" alt="" />
          <span>{t("brand.name")}</span>
        </a>
        <nav className="tt-auth-nav">
          <a href="/">{t("nav.home")}</a>
          <a href="/thu-vien">{t("nav.library")}</a>
          <a href="/ban-quyen">{t("nav.copyright")}</a>
          <ThemeAndLangControls />
        </nav>
      </header>
    );
  }

  const searchId =
    page === "library"
      ? "libSearchForm"
      : page === "rank"
        ? "rankSearchForm"
        : "topbarSearch";

  function handleSearch(e: React.FormEvent) {
    e.preventDefault();
    const q = searchText.trim();
    location.href = q ? "/tim-kiem?q=" + encodeURIComponent(q) : "/tim-kiem";
  }

  return (
    <div className="tt-unified-top" data-page={page}>
      {/* 1. Top Utility Bar */}
      <div className="qd-top-nav">
        <div className="qd-center">
          <div className="qd-top-links">
            <a href="/" className={current === "home" ? "is-active" : undefined}>
              {t("brand.name")}
            </a>
            <a
              href="/thu-vien"
              className={current === "library" ? "is-active" : undefined}
            >
              {t("nav.library")}
              {formatShortCount(libraryTotal)}
            </a>
            <em>|</em>
            <a
              href="/bang-xep-hang"
              className={current === "rank" ? "is-active" : undefined}
            >
              {t("nav.rank")}
            </a>
            <em>|</em>
            <a
              href="/ban-quyen"
              className={current === "copyright" ? "is-active" : undefined}
            >
              {t("nav.copyright")}
            </a>
          </div>
          <div className="qd-top-auth">
            <ThemeAndLangControls />
            {signed ? (
              <UserMenu label={t("nav.myAccount")} />
            ) : (
              <>
                <a href="/dang-nhap" className="qd-login-pill">
                  {t("nav.login")}
                </a>
                <span>|</span>
                <a href="/dang-ky">{t("nav.register")}</a>
              </>
            )}
          </div>
        </div>
      </div>

      {!utilityOnly && (
        <>
          {/* 2. Logo + Search Header */}
          <header className="qd-header">
            <div className="qd-center">
              <a href="/" className="qd-brand">
                <img
                  className="qd-brand-mark"
                  src="/icons/thong-tha-flag.svg"
                  alt=""
                />
                <span className="qd-brand-text">
                  <strong>{t("brand.name")}</strong>
                  <span>{t("brand.tagline")}</span>
                </span>
              </a>

              <form
                className="qd-search"
                id={searchId}
                action="/tim-kiem"
                role="search"
                onSubmit={handleSearch}
              >
                <input
                  type="search"
                  id="searchInput"
                  name="q"
                  value={searchText}
                  onChange={(e) => setSearchText(e.target.value)}
                  autoComplete="off"
                  placeholder={t("search.placeholder")}
                  aria-label={t("search.aria")}
                />
                <button type="submit" aria-label={t("nav.search")}>
                  <SiteIcon name="search" size={18} />
                </button>
              </form>
            </div>
          </header>

          {/* 3. Main Dark Navigation Bar */}
          <nav className="qd-main-nav" aria-label={t("nav.categories")}>
            <div className="qd-center">
              <a href="/thu-vien" className="qd-nav-cat">
                <SiteIcon name="menu" size={16} />
                <span>{t("nav.categories")}</span>
              </a>
              <div className="qd-nav-list">
                <a
                  href="/thu-vien"
                  aria-current={current === "library" ? "page" : undefined}
                >
                  {t("nav.allBooks")}
                </a>
                <a
                  href="/bang-xep-hang"
                  aria-current={current === "rank" ? "page" : undefined}
                >
                  {t("nav.rank")}
                </a>
                <a href="/thu-vien?sort=chapters">{t("nav.completed")}</a>
                <a
                  href="/donate"
                  aria-current={current === "donate" ? "page" : undefined}
                >
                  {t("nav.donate")}
                </a>
                <a
                  href="/gop-y"
                  aria-current={current === "feedback" ? "page" : undefined}
                >
                  {t("nav.feedback")}
                </a>
                <a
                  href="/ban-quyen"
                  aria-current={current === "copyright" ? "page" : undefined}
                >
                  {t("nav.copyright")}
                </a>
                <a
                  href="/tim-kiem"
                  aria-current={current === "search" ? "page" : undefined}
                >
                  {t("nav.search")}
                </a>
                <a
                  href="/tu-truyen"
                  aria-current={current === "shelf" ? "page" : undefined}
                >
                  {t("nav.shelf")}
                </a>
              </div>
            </div>
          </nav>
        </>
      )}
    </div>
  );
}
