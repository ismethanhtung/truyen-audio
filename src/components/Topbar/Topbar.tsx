import { useEffect, useState } from "react";
import { getSession, sessionToken } from "../../lib/api";

export function Topbar({ page, active }: { page: string; active?: string }) {
  const [signed, set] = useState<boolean | null>(null);
  useEffect(() => {
    if (page === "auth") return;
    function check() {
      if (!sessionToken()) {
        set(false);
        return;
      }
      getSession({ refresh: true })
        .then((me) => set(!!me.email))
        .catch(() => set(true));
    }
    check();
    window.addEventListener("pageshow", check);
    return () => window.removeEventListener("pageshow", check);
  }, [page]);

  const current = active || page;
  const searchId =
    page === "library"
      ? "libSearchForm"
      : page === "rank"
        ? "rankSearchForm"
        : "topbarSearch";

  return (
    <header id="siteHeader" className="qd-sub-header" data-page={page}>
      <div className="qd-sub-inner">
        <a className="qd-sub-brand" href="/" aria-label="Thong Thả, trang chủ">
          <span className="qd-sub-mark" aria-hidden="true">
            T
          </span>
          <span>Thong Thả</span>
        </a>

        <nav className="qd-sub-nav" aria-label="Điều hướng chính">
          <a
            data-tab="home"
            aria-current={current === "home" ? "page" : undefined}
            href="/"
          >
            Trang chủ
          </a>
          <a
            data-tab="library"
            aria-current={current === "library" ? "page" : undefined}
            href="/thu-vien"
          >
            Tất cả truyện
          </a>
          <a
            data-tab="rank"
            aria-current={current === "rank" ? "page" : undefined}
            href="/bang-xep-hang"
          >
            Bảng xếp hạng
          </a>
          <a
            data-tab="shelf"
            aria-current={current === "shelf" ? "page" : undefined}
            href="/tu-truyen"
          >
            Tủ truyện
          </a>
          <a className="qd-sub-extra" href="/thu-vien?format=audio">
            Truyện Audio
          </a>
          <a
            className="qd-sub-extra"
            data-tab="search"
            aria-current={current === "search" ? "page" : undefined}
            href="/tim-kiem"
          >
            Nhúng link
          </a>
        </nav>

        <form
          className="qd-sub-search"
          id={searchId}
          action="/tim-kiem"
          role="search"
        >
          <input
            type="search"
            id="searchInput"
            name="q"
            autoComplete="off"
            placeholder="Tìm truyện hoặc dán link Trung…"
            aria-label="Tìm truyện hoặc dán link Trung"
            required
          />
          <button type="submit" aria-label="Tìm kiếm">
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              aria-hidden="true"
            >
              <circle cx="10.5" cy="10.5" r="6.5" />
              <path d="m16 16 4 4" />
            </svg>
          </button>
        </form>

        <div className="qd-sub-auth">
          {signed === false && (
            <>
              <a
                className="qd-sub-login"
                data-tab="login"
                aria-current={current === "login" ? "page" : undefined}
                href="/dang-nhap"
              >
                Đăng nhập
              </a>
              <a
                className="qd-sub-reg"
                data-tab="register"
                aria-current={current === "register" ? "page" : undefined}
                href="/dang-ky"
              >
                Đăng ký
              </a>
            </>
          )}
          {signed && (
            <a
              className="qd-sub-user"
              data-tab="account"
              aria-current={current === "account" ? "page" : undefined}
              href="/tai-khoan"
            >
              Tài khoản
            </a>
          )}
        </div>
      </div>
    </header>
  );
}
