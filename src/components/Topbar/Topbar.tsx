import { useEffect, useState } from "react";
import { getSession, sessionToken } from "../../lib/api";
export function Topbar({ page, active }: { page: string; active?: string }) {
  const [signed, set] = useState<boolean | null>(null);
  const [scrolled, scroll] = useState(false);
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
    const move = () => scroll(window.scrollY > 40);
    check();
    move();
    window.addEventListener("pageshow", check);
    window.addEventListener("scroll", move);
    return () => {
      window.removeEventListener("pageshow", check);
      window.removeEventListener("scroll", move);
    };
  }, [page]);
  const current = active || page;
  const searchId =
    page === "library"
      ? "libSearchForm"
      : page === "rank"
        ? "rankSearchForm"
        : "topbarSearch";
  return (
    <header
      id="siteHeader"
      className={"thongtha-topbar" + (scrolled ? " scrolled" : "")}
      data-page={page}
    >
      <div className="tt-topbar-inner">
        <a className="tt-brand" href="/" aria-label="Thong Thả, trang chủ">
          <span className="tt-app-icon" aria-hidden="true">
            <img
              src="/fanqie/assets/img/logo-header.png"
              alt=""
              width="445"
              height="84"
            />
          </span>
          <span>Thong Thả</span>
        </a>
        <span className="tt-auth-label">Tài khoản</span>
        <nav className="tt-auth-nav" aria-label="Điều hướng tài khoản">
          <a href="/">Trang chủ</a>
          <a href="/thu-vien">Thư viện</a>
          <a href="/tu-truyen">Tủ truyện</a>
        </nav>
        <nav className="tt-nav" aria-label="Điều hướng chính">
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
            Thư viện
          </a>
          <a
            data-tab="shelf"
            aria-current={current === "shelf" ? "page" : undefined}
            href="/tu-truyen"
          >
            Tủ truyện
          </a>
          <a
            data-tab="rank"
            aria-current={current === "rank" ? "page" : undefined}
            href="/bang-xep-hang"
          >
            Bảng xếp hạng
          </a>
          <a className="tt-extra" href="/thu-vien?format=audio">
            Truyện audio
          </a>
          <a className="tt-extra" href="/tim-kiem">
            Tìm kiếm
          </a>
        </nav>
        <form
          className="tt-search"
          id={searchId}
          action="/tim-kiem"
          role="search"
        >
          <input
            type="search"
            id="searchInput"
            name="q"
            autoComplete="off"
            placeholder="Nhập tên truyện hoặc tác giả"
            aria-label="Nhập tên truyện hoặc tác giả"
            required
          />
          <button type="submit" aria-label="Tìm kiếm">
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.7"
              aria-hidden="true"
            >
              <circle cx="10.5" cy="10.5" r="6.5" />
              <path d="m16 16 4 4" />
            </svg>
          </button>
        </form>
        <div className="tt-account">
          <div className="tt-guest-links" hidden={signed !== false}>
            <a
              data-tab="login"
              aria-current={current === "login" ? "page" : undefined}
              href="/dang-nhap"
            >
              Đăng nhập
            </a>
            <a
              data-tab="register"
              aria-current={current === "register" ? "page" : undefined}
              href="/dang-ky"
            >
              Đăng ký
            </a>
          </div>
          <a
            className="tt-avatar"
            data-tab="account"
            aria-current={current === "account" ? "page" : undefined}
            href="/tai-khoan"
            aria-label="Tài khoản"
            title="Tài khoản"
            hidden={!signed}
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.6"
              aria-hidden="true"
            >
              <circle cx="12" cy="8" r="3.2" />
              <path
                d="M5 20v-1.4a5 5 0 0 1 5-5h4a5 5 0 0 1 5 5V20"
                strokeLinecap="round"
              />
            </svg>
          </a>
        </div>
      </div>
    </header>
  );
}
