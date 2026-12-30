import { useEffect, useMemo, useRef, useState } from "react";
import {
  type Book,
  type Position,
  type SystemPolicy,
  format,
  formatCh,
  formatChLong,
  genre,
} from "../../lib/api";
import { LOCALES, useI18n } from "../../lib/i18n";
import { useSiteTheme } from "../../lib/theme";
import { BookCover } from "../BookCover/BookCover";
import "./mobileHome.css";

type MobileHomeProps = {
  books: Book[];
  booksError?: string;
  policy: SystemPolicy | null;
  positions: Position[];
  signed: boolean;
  libraryTotal?: number;
};

const heroArtByGenre: Record<string, string> = {
  "huyền huyễn": "fantasy",
  "võ hiệp": "immortals",
  "tiên hiệp": "immortals",
  "đô thị": "city",
  "lịch sử": "history",
  "quân sự": "history",
  "võng du": "game",
  "khoa học viễn tưởng": "scifi",
  "khoa huyễn": "scifi",
  "ngôn tình": "romance",
  "đồng nhân": "fandom",
  "văn học": "literature",
  "truyện ngắn": "shorts",
};

const alternateBackdrops = new Set([
  "fantasy",
  "immortals",
  "city",
  "romance",
  "scifi",
  "history",
  "fandom",
]);

function genreBackdrop(label: string, id: string | number) {
  for (const part of label.toLocaleLowerCase("vi").split(/[,;/]/)) {
    const art = heroArtByGenre[part.trim()];
    if (art) {
      const variant =
        alternateBackdrops.has(art) && Number(id) % 2 === 1 ? "-2" : "";
      return "/banners/genres/" + art + variant + ".jpg";
    }
  }
  return "/banners/thu-phong.jpg";
}

function shortGenre(b: Book) {
  return genre(b).split(",")[0].trim() || "Tiểu thuyết";
}

function factualLine(b: Book) {
  const g = genre(b);
  const srcPart =
    b.sourceCount && b.sourceCount > 1
      ? ` · ${b.sourceCount} nguồn mở`
      : " · Danh mục thuần chữ";
  return `${b.author || "Đang cập nhật"} · ${g} · ${formatChLong(b.total)}${srcPart}. Đọc nguyên văn và dịch cục bộ ngay trên thiết bị.`;
}

const CATEGORY_TABS = [
  { label: "Huyền huyễn", match: "Huyền huyễn" },
  { label: "Tiên hiệp", match: "Võ hiệp, tiên hiệp" },
  { label: "Đô thị", match: "Đô thị" },
  { label: "Ngôn tình", match: "Ngôn tình" },
  { label: "Đồng nhân", match: "Đồng nhân" },
  { label: "Khoa huyễn", match: "Khoa học viễn tưởng" },
  { label: "Võng du", match: "Võng du" },
];

const GUESS_REASONS = [
  "Tác phẩm nổi bật bạn có thể thích",
  "Tuyển chọn đa nguồn đọc mượt",
  "Bộ truyện dài kỳ được độc giả quan tâm",
];

function QuickNavIcon({
  kind,
}: {
  kind:
    "category" | "rank" | "new" | "complete" | "author" | "shelf" | "rights";
}) {
  switch (kind) {
    case "category":
      return (
        <span className="qdm-nav-ico is-pink" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <rect
              x="7"
              y="7"
              width="18"
              height="4.5"
              rx="2.25"
              fill="#FF7C8B"
            />
            <rect
              x="5"
              y="10.5"
              width="22"
              height="14.5"
              rx="4.5"
              fill="url(#qdm-g-pink)"
            />
            <rect
              x="10"
              y="16"
              width="12"
              height="2.4"
              rx="1.2"
              fill="#fff"
              fillOpacity=".88"
            />
            <defs>
              <linearGradient
                id="qdm-g-pink"
                x1="5"
                y1="10.5"
                x2="27"
                y2="25"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#FF97A4" />
                <stop offset="1" stopColor="#F2566A" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "rank":
      return (
        <span className="qdm-nav-ico is-purple" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <rect
              x="5"
              y="13"
              width="6.5"
              height="12"
              rx="2.2"
              fill="#B6A8FF"
            />
            <rect
              x="12.75"
              y="7"
              width="6.5"
              height="18"
              rx="2.2"
              fill="url(#qdm-g-purp)"
            />
            <rect
              x="20.5"
              y="16"
              width="6.5"
              height="9"
              rx="2.2"
              fill="#C7BEFF"
            />
            <defs>
              <linearGradient
                id="qdm-g-purp"
                x1="12.75"
                y1="7"
                x2="19.25"
                y2="25"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#8F7DFF" />
                <stop offset="1" stopColor="#6553E8" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "new":
      return (
        <span className="qdm-nav-ico is-green" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <path
              d="M16 15C16 10.5 19.5 7 24 7C24 11.5 20.5 15 16 15Z"
              fill="#7DE69B"
            />
            <path
              d="M16 15C16 10.5 12.5 7 8 7C8 11.5 11.5 15 16 15Z"
              fill="#4FD178"
            />
            <rect
              x="8"
              y="14.5"
              width="16"
              height="10.5"
              rx="4"
              fill="url(#qdm-g-green)"
            />
            <rect
              x="13"
              y="18.8"
              width="6"
              height="2"
              rx="1"
              fill="#fff"
              fillOpacity=".85"
            />
            <defs>
              <linearGradient
                id="qdm-g-green"
                x1="8"
                y1="14.5"
                x2="24"
                y2="25"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#6CE08F" />
                <stop offset="1" stopColor="#32B85E" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "complete":
      return (
        <span className="qdm-nav-ico is-blue" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <rect
              x="11"
              y="7"
              width="14"
              height="18"
              rx="3"
              fill="#9BC3FF"
              transform="rotate(8 18 16)"
            />
            <rect
              x="7"
              y="7"
              width="14.5"
              height="18.5"
              rx="3.2"
              fill="url(#qdm-g-blue)"
            />
            <path d="M11 7v6l2.4-1.6L15.8 13V7" fill="#fff" fillOpacity=".85" />
            <defs>
              <linearGradient
                id="qdm-g-blue"
                x1="7"
                y1="7"
                x2="21.5"
                y2="25.5"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#7BB2FF" />
                <stop offset="1" stopColor="#4A86F0" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "author":
      return (
        <span className="qdm-nav-ico is-gold" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <path
              d="M6.5 11.5L11.5 16L16 8.5L20.5 16L25.5 11.5L23.5 23.5H8.5L6.5 11.5Z"
              fill="url(#qdm-g-gold)"
              strokeLinejoin="round"
            />
            <circle cx="16" cy="18" r="2.2" fill="#fff" fillOpacity=".9" />
            <defs>
              <linearGradient
                id="qdm-g-gold"
                x1="6.5"
                y1="8.5"
                x2="25.5"
                y2="23.5"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#FFD97D" />
                <stop offset="1" stopColor="#F5A623" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "shelf":
      return (
        <span className="qdm-nav-ico is-teal" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <rect
              x="7"
              y="7"
              width="18"
              height="18"
              rx="4"
              fill="url(#qdm-g-teal)"
            />
            <rect
              x="11"
              y="12"
              width="10"
              height="2.2"
              rx="1.1"
              fill="#fff"
              fillOpacity=".9"
            />
            <rect
              x="11"
              y="16.5"
              width="7"
              height="2.2"
              rx="1.1"
              fill="#fff"
              fillOpacity=".78"
            />
            <defs>
              <linearGradient
                id="qdm-g-teal"
                x1="7"
                y1="7"
                x2="25"
                y2="25"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#6CE2CA" />
                <stop offset="1" stopColor="#26B89A" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "rights":
      return (
        <span className="qdm-nav-ico is-coral" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <path
              d="M16 6.5L24.5 10V16.2C24.5 21 20.8 24.4 16 26C11.2 24.4 7.5 21 7.5 16.2V10L16 6.5Z"
              fill="url(#qdm-g-coral)"
            />
            <path
              d="M12.5 16.2L15 18.7L19.8 13.7"
              stroke="#fff"
              strokeWidth="2.3"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
            <defs>
              <linearGradient
                id="qdm-g-coral"
                x1="7.5"
                y1="6.5"
                x2="24.5"
                y2="26"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#FFA477" />
                <stop offset="1" stopColor="#F06449" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
  }
}

function MiddleTileIcon({
  kind,
}: {
  kind: "hot" | "multisrc" | "translate" | "copyright";
}) {
  switch (kind) {
    case "hot":
      return (
        <span className="qdm-mid-ico is-blue" aria-hidden="true">
          <svg viewBox="0 0 28 28" fill="none">
            <rect
              x="6"
              y="4.5"
              width="16"
              height="19"
              rx="3"
              fill="url(#qdm-mt-blue)"
            />
            <path
              d="M10.5 4.5v6.5l2.5-1.7 2.5 1.7V4.5"
              fill="#fff"
              fillOpacity=".88"
            />
            <defs>
              <linearGradient
                id="qdm-mt-blue"
                x1="6"
                y1="4.5"
                x2="22"
                y2="23.5"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#94A9FF" />
                <stop offset="1" stopColor="#607DF5" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "multisrc":
      return (
        <span className="qdm-mid-ico is-mint" aria-hidden="true">
          <svg viewBox="0 0 28 28" fill="none">
            <circle cx="14" cy="14" r="10.5" fill="url(#qdm-mt-mint)" />
            <path
              d="M9.5 11.8c1.5-1 3-.4 4.5.5 1.5-.9 3-1.5 4.5-.5M9.5 15.6c1.5-1 3-.4 4.5.5 1.5-.9 3-1.5 4.5-.5"
              stroke="#fff"
              strokeWidth="1.9"
              strokeLinecap="round"
            />
            <defs>
              <linearGradient
                id="qdm-mt-mint"
                x1="3.5"
                y1="3.5"
                x2="24.5"
                y2="24.5"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#83DFCC" />
                <stop offset="1" stopColor="#4CC1AB" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "translate":
      return (
        <span className="qdm-mid-ico is-rose" aria-hidden="true">
          <svg viewBox="0 0 28 28" fill="none">
            <rect
              x="5"
              y="5"
              width="18"
              height="18"
              rx="4.5"
              fill="url(#qdm-mt-rose)"
            />
            <path
              d="M9.5 11h6M12.5 9v2m2 0c-.6 2.8-2.3 5-4.7 6.3M11.3 13.8c.9 1.3 2 2.4 3.4 3.2M16.5 18.5l2.2-6 2.2 6m-3.6-1.8h2.8"
              stroke="#fff"
              strokeWidth="1.6"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
            <defs>
              <linearGradient
                id="qdm-mt-rose"
                x1="5"
                y1="5"
                x2="23"
                y2="23"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#F58695" />
                <stop offset="1" stopColor="#DE5668" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
    case "copyright":
      return (
        <span className="qdm-mid-ico is-amber" aria-hidden="true">
          <svg viewBox="0 0 28 28" fill="none">
            <circle cx="14" cy="14" r="10.5" fill="url(#qdm-mt-amber)" />
            <path
              d="M14 8.5L19.2 10.6V14.4C19.2 17.4 16.9 19.6 14 20.7C11.1 19.6 8.8 17.4 8.8 14.4V10.6L14 8.5Z"
              stroke="#fff"
              strokeWidth="1.8"
              strokeLinejoin="round"
            />
            <path
              d="M11.8 14.3L13.3 15.8L16.4 12.6"
              stroke="#fff"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
            <defs>
              <linearGradient
                id="qdm-mt-amber"
                x1="3.5"
                y1="3.5"
                x2="24.5"
                y2="24.5"
                gradientUnits="userSpaceOnUse"
              >
                <stop stopColor="#FFC278" />
                <stop offset="1" stopColor="#F3933D" />
              </linearGradient>
            </defs>
          </svg>
        </span>
      );
  }
}

export function MobileHome({
  books,
  booksError,
  policy,
  positions,
  signed,
}: MobileHomeProps) {
  const { locale, setLocale, t } = useI18n();
  const { isDark, toggleTheme } = useSiteTheme();

  const [searchText, setSearchText] = useState("");
  const [heroIdx, setHeroIdx] = useState(0);
  const [mustReadPage, setMustReadPage] = useState(0);
  const [guessPage, setGuessPage] = useState(0);
  const [rankTab, setRankTab] = useState<
    "reads" | "chapters" | "sources" | "newest"
  >("reads");
  const [catIdx, setCatIdx] = useState(0);
  const [scrolled, setScrolled] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);

  const menuRef = useRef<HTMLDivElement>(null);
  const touchStartX = useRef<number | null>(null);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 10);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  useEffect(() => {
    if (!userMenuOpen) return;
    const onDown = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setUserMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onDown);
    return () => document.removeEventListener("mousedown", onDown);
  }, [userMenuOpen]);

  const heroBooks = useMemo(() => books.slice(0, 5), [books]);

  useEffect(() => {
    if (heroBooks.length < 2) return;
    const id = window.setInterval(
      () => setHeroIdx((i) => (i + 1) % heroBooks.length),
      5000,
    );
    return () => clearInterval(id);
  }, [heroBooks.length]);

  const byReads = useMemo(
    () => [...books].sort((a, b) => (b.reads || 0) - (a.reads || 0)),
    [books],
  );
  const byChapters = useMemo(
    () => [...books].sort((a, b) => (b.total || 0) - (a.total || 0)),
    [books],
  );
  const bySources = useMemo(
    () =>
      [...books].sort(
        (a, b) =>
          (b.sourceCount || 0) - (a.sourceCount || 0) ||
          (b.total || 0) - (a.total || 0),
      ),
    [books],
  );
  const byNewest = useMemo(
    () => [...books].sort((a, b) => Number(b.id) - Number(a.id)),
    [books],
  );

  const savedCount = positions.filter((p) => p.saved).length;
  const recentPos = positions.find((p) => p.seq && p.story);
  const recentBook = recentPos
    ? books.find((b) => Number(b.id) === Number(recentPos.story))
    : undefined;

  const mustReadSlice = useMemo(() => {
    if (books.length === 0) return [];
    const perPage = 4;
    const maxPages = Math.max(
      1,
      Math.ceil(Math.min(books.length, 24) / perPage),
    );
    const start = (mustReadPage % maxPages) * perPage;
    const batch = books.slice(start, start + perPage);
    return batch.length === perPage ? batch : books.slice(0, perPage);
  }, [books, mustReadPage]);

  const guessSlice = useMemo(() => {
    const pool = bySources.length > 6 ? bySources.slice(3) : books;
    if (pool.length === 0) return [];
    const perPage = 3;
    const maxPages = Math.max(
      1,
      Math.ceil(Math.min(pool.length, 21) / perPage),
    );
    const start = (guessPage % maxPages) * perPage;
    const batch = pool.slice(start, start + perPage);
    return batch.length === perPage ? batch : pool.slice(0, perPage);
  }, [bySources, books, guessPage]);

  const activeRankList = useMemo(() => {
    if (rankTab === "chapters") return byChapters.slice(0, 10);
    if (rankTab === "sources") return bySources.slice(0, 10);
    if (rankTab === "newest") return byNewest.slice(0, 10);
    return byReads.slice(0, 10);
  }, [rankTab, byReads, byChapters, bySources, byNewest]);

  const activeCategory = CATEGORY_TABS[catIdx] || CATEGORY_TABS[0];
  const categoryShelf = useMemo(() => {
    const matched = books.filter((b) => genre(b) === activeCategory.match);
    return (matched.length >= 4 ? matched : books).slice(0, 10);
  }, [books, activeCategory]);

  const bottomShelf = useMemo(() => {
    const target = "Đồng nhân";
    const matched = books.filter((b) => genre(b) === target);
    return {
      title: "Đồng nhân · Dị giới",
      href: "/thu-vien?genre=" + encodeURIComponent(target),
      list: (matched.length >= 4 ? matched : byReads.slice(4)).slice(0, 10),
    };
  }, [books, byReads]);

  const activeHero = heroBooks[heroIdx] || books[0];

  function handleSearch(e: React.FormEvent) {
    e.preventDefault();
    const q = searchText.trim();
    location.href = q ? "/tim-kiem?q=" + encodeURIComponent(q) : "/tim-kiem";
  }

  return (
    <div className="qdm-page" id="top">
      <div className="qdm-top-wash" aria-hidden="true" />

      {/* 1. Sticky Top Header (Logo | Tủ truyện pill + User Icon) */}
      <header className={`qdm-header ${scrolled ? "is-scrolled" : ""}`}>
        <a href="/" className="qdm-logo" aria-label={t("brand.name")}>
          {t("brand.name")}
        </a>

        <div className="qdm-header-right" ref={menuRef}>
          <a href="/tu-truyen" className="qdm-shelf-pill">
            Tủ truyện{savedCount > 0 ? ` (${savedCount})` : ""}
          </a>

          <button
            type="button"
            className="qdm-user-btn"
            aria-label={signed ? t("nav.myAccount") : t("nav.login")}
            aria-expanded={userMenuOpen}
            onClick={() => setUserMenuOpen((v) => !v)}
          >
            <svg
              viewBox="0 0 24 24"
              width="22"
              height="22"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.9"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <circle cx="12" cy="8" r="4" />
              <path d="M4.5 20c1.4-3.7 4.2-5.5 7.5-5.5s6.1 1.8 7.5 5.5" />
            </svg>
            {signed && <span className="qdm-user-dot" aria-hidden="true" />}
          </button>

          {userMenuOpen && (
            <div className="qdm-user-popover" role="menu">
              <a href={signed ? "/tai-khoan" : "/dang-nhap"} role="menuitem">
                <strong>{signed ? t("nav.myAccount") : t("nav.login")}</strong>
                <span>
                  {signed
                    ? "Quản lý hồ sơ & đồng bộ"
                    : "Lưu vị trí đọc & tủ truyện"}
                </span>
              </a>
              {!signed && (
                <a href="/dang-ky" role="menuitem">
                  <span>{t("nav.register")}</span>
                </a>
              )}
              <a href="/tu-truyen" role="menuitem">
                <span>{t("nav.shelf")}</span>
                {savedCount > 0 && <em>{savedCount}</em>}
              </a>
              <a href="/truyen/1/chuong/1?local=1" role="menuitem">
                <span>Đọc tệp .TXT trên máy</span>
              </a>
              <a href="/ban-quyen" role="menuitem">
                <span>{t("nav.copyright")} &amp; Báo cáo</span>
              </a>
              <div className="qdm-pop-divider" />
              <div className="qdm-pop-controls">
                <button
                  type="button"
                  className="qdm-pop-chip"
                  onClick={toggleTheme}
                >
                  {isDark ? "☀ Chế độ Sáng" : "☾ Chế độ Tối"}
                </button>
                <div
                  className="qdm-pop-langs"
                  role="group"
                  aria-label="Ngôn ngữ"
                >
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
              </div>
            </div>
          )}
        </div>
      </header>

      <main className="qdm-content">
        {booksError && books.length === 0 && (
          <div className="qdm-error" role="alert">
            <span>Không tải được danh mục ({booksError}).</span>
            <button type="button" onClick={() => location.reload()}>
              Tải lại
            </button>
          </div>
        )}

        {/* 2. White Rounded Search Bar */}
        <form
          className="qdm-search-bar"
          action="/tim-kiem"
          role="search"
          onSubmit={handleSearch}
        >
          <svg
            viewBox="0 0 24 24"
            width="17"
            height="17"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <circle cx="11" cy="11" r="7" />
            <path d="m20 20-3.6-3.6" />
          </svg>
          <input
            type="search"
            name="q"
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
            placeholder={
              activeHero ? activeHero.title : "Tìm tên truyện, tác giả..."
            }
            aria-label={t("search.aria")}
            autoComplete="off"
          />
          {searchText && (
            <button
              type="button"
              className="qdm-search-clear"
              aria-label="Xóa từ khóa"
              onClick={() => setSearchText("")}
            >
              ×
            </button>
          )}
        </form>

        {/* 3. Rounded Swipeable Hero Banner Carousel */}
        <section
          className="qdm-hero-wrap"
          aria-label="Truyện nổi bật"
          onTouchStart={(e) => {
            touchStartX.current = e.touches[0]?.clientX ?? null;
          }}
          onTouchEnd={(e) => {
            if (touchStartX.current == null || heroBooks.length < 2) return;
            const dx =
              (e.changedTouches[0]?.clientX ?? 0) - touchStartX.current;
            touchStartX.current = null;
            if (Math.abs(dx) < 36) return;
            setHeroIdx((i) =>
              dx < 0
                ? (i + 1) % heroBooks.length
                : (i - 1 + heroBooks.length) % heroBooks.length,
            );
          }}
        >
          {activeHero ? (
            <a
              href={"/truyen/" + activeHero.id}
              className="qdm-hero-card"
              style={{
                backgroundImage: `linear-gradient(96deg, rgba(16,18,24,0.88) 0%, rgba(16,18,24,0.62) 56%, rgba(16,18,24,0.28) 100%), url("${genreBackdrop(genre(activeHero), activeHero.id)}")`,
              }}
            >
              <div className="qdm-hero-copy">
                <h2>{activeHero.title}</h2>
                <p>
                  {activeHero.author} · {formatChLong(activeHero.total)}
                </p>
              </div>
              <div className="qdm-hero-cover">
                <BookCover
                  title={activeHero.title}
                  author={activeHero.author}
                  genre={activeHero.genre}
                  coverUrl={activeHero.cover}
                />
              </div>
            </a>
          ) : (
            <div className="qdm-hero-card qdm-sk" aria-hidden="true" />
          )}

          {heroBooks.length > 1 && (
            <div
              className="qdm-hero-dots"
              role="tablist"
              aria-label="Chọn banner"
            >
              {heroBooks.map((hb, idx) => (
                <button
                  key={hb.id}
                  type="button"
                  role="tab"
                  aria-selected={idx === heroIdx}
                  aria-label={hb.title}
                  className={idx === heroIdx ? "is-active" : undefined}
                  onClick={() => setHeroIdx(idx)}
                />
              ))}
            </div>
          )}
        </section>

        {/* 4. Quick Icon Strip (Classification, Rankings, New, Complete, Authors, Shelf, Copyright) */}
        <nav className="qdm-card qdm-quick-nav" aria-label="Lối tắt chuyên mục">
          <a href="/thu-vien">
            <QuickNavIcon kind="category" />
            <span>Thể loại</span>
          </a>
          <a href="/bang-xep-hang">
            <QuickNavIcon kind="rank" />
            <span>Xếp hạng</span>
          </a>
          <a href="/thu-vien?sort=pick">
            <QuickNavIcon kind="new" />
            <span>Đề cử</span>
          </a>
          <a href="/thu-vien?sort=chapters">
            <QuickNavIcon kind="complete" />
            <span>Dài kỳ</span>
          </a>
          <a href="/tim-kiem">
            <QuickNavIcon kind="author" />
            <span>Tác giả</span>
          </a>
          <a href="/tu-truyen">
            <QuickNavIcon kind="shelf" />
            <span>Tủ truyện</span>
          </a>
          <a href="/ban-quyen">
            <QuickNavIcon kind="rights" />
            <span>Bản quyền</span>
          </a>
        </nav>

        {/* 5. Smart Utility Strip (Continue Reading OR Local .TXT Reader — NO App Promo) */}
        <section
          className="qdm-card qdm-utility-strip"
          aria-label="Truy cập nhanh"
        >
          <div className="qdm-utility-mark" aria-hidden="true">
            <img src="/icons/thong-tha-flag.svg" alt="" />
          </div>
          {recentPos && recentBook ? (
            <>
              <div className="qdm-utility-copy">
                <strong>Tiếp: {recentBook.title}</strong>
                <span>Chương {recentPos.seq} · Lưu vị trí trên thiết bị</span>
              </div>
              <a
                href={`/truyen/${recentBook.id}/chuong/${recentPos.seq}`}
                className="qdm-utility-cta"
              >
                Đọc tiếp
              </a>
            </>
          ) : (
            <>
              <div className="qdm-utility-copy">
                <strong>Đọc tệp .TXT &amp; Dịch cục bộ</strong>
                <span>Mở truyện ngay trên trình duyệt, không cần cài App</span>
              </div>
              <a href="/truyen/1/chuong/1?local=1" className="qdm-utility-cta">
                Mở .TXT
              </a>
            </>
          )}
        </section>

        {/* 6. Must-Read 4-Column Grid Card ("新人必读" -> "Đề cử nổi bật") */}
        <section className="qdm-card qdm-section" aria-label="Đề cử nổi bật">
          <div className="qdm-sec-head">
            <div className="qdm-sec-title-group">
              <h3>Đề cử nổi bật</h3>
              <span className="qdm-sec-tag">Tuyển chọn Thong Thả</span>
            </div>
            <button
              type="button"
              className="qdm-refresh-btn"
              onClick={() => setMustReadPage((p) => p + 1)}
            >
              <svg
                viewBox="0 0 24 24"
                width="14"
                height="14"
                fill="none"
                stroke="currentColor"
                strokeWidth="2.1"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M21 12a9 9 0 1 1-2.64-6.36" />
                <path d="M21 3v6h-6" />
              </svg>
              <span>Đổi</span>
            </button>
          </div>

          <div className="qdm-grid-4">
            {mustReadSlice.length > 0
              ? mustReadSlice.map((b) => (
                  <a key={b.id} href={"/truyen/" + b.id} className="qdm-book-v">
                    <div className="qdm-cover-v">
                      <BookCover
                        title={b.title}
                        author={b.author}
                        genre={b.genre}
                        coverUrl={b.cover}
                      />
                    </div>
                    <h4>{b.title}</h4>
                    <p>
                      {shortGenre(b)} · {formatCh(b.total)} ch.
                    </p>
                  </a>
                ))
              : Array.from({ length: 4 }).map((_, i) => (
                  <div key={i} className="qdm-book-v" aria-hidden="true">
                    <div className="qdm-cover-v qdm-sk" />
                    <div className="qdm-sk qdm-sk-line" />
                    <div className="qdm-sk qdm-sk-line is-sm" />
                  </div>
                ))}
          </div>
        </section>

        {/* 7. Middle 4-Tile Shortcut Row (No Audio, No Comics) */}
        <nav className="qdm-middle-tiles" aria-label="Khám phá nhanh">
          <a href="/thu-vien" className="qdm-mid-tile">
            <MiddleTileIcon kind="hot" />
            <span>Truyện mới</span>
          </a>
          <a href="/thu-vien?sort=pick" className="qdm-mid-tile">
            <MiddleTileIcon kind="multisrc" />
            <span>Đa nguồn</span>
          </a>
          <a href="/dich-cuc-bo" className="qdm-mid-tile">
            <MiddleTileIcon kind="translate" />
            <span>Dịch cục bộ</span>
          </a>
          <a href="/ban-quyen" className="qdm-mid-tile">
            <MiddleTileIcon kind="copyright" />
            <span>Bản quyền</span>
          </a>
        </nav>

        {/* 8. Featured Vertical List ("畅销精选" -> "Đọc nhiều nhất") */}
        <section className="qdm-card qdm-section" aria-label="Đọc nhiều nhất">
          <div className="qdm-sec-head">
            <div className="qdm-sec-title-group">
              <h3>Đọc nhiều nhất</h3>
            </div>
            <a href="/bang-xep-hang?board=reads" className="qdm-more-link">
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-list-v">
            {byReads.length > 0
              ? byReads.slice(0, 3).map((b) => (
                  <a key={b.id} href={"/truyen/" + b.id} className="qdm-book-h">
                    <div className="qdm-cover-h">
                      <BookCover
                        title={b.title}
                        author={b.author}
                        genre={b.genre}
                        coverUrl={b.cover}
                      />
                    </div>
                    <div className="qdm-book-h-info">
                      <h4>{b.title}</h4>
                      <p className="qdm-book-h-desc">{factualLine(b)}</p>
                      <div className="qdm-book-h-foot">
                        <span className="qdm-book-h-meta">
                          {shortGenre(b)} · {formatCh(b.total)} ch.
                        </span>
                        <div className="qdm-pills">
                          <span>{b.status || "Đang ra"}</span>
                        </div>
                      </div>
                    </div>
                  </a>
                ))
              : Array.from({ length: 3 }).map((_, i) => (
                  <div key={i} className="qdm-book-h" aria-hidden="true">
                    <div className="qdm-cover-h qdm-sk" />
                    <div className="qdm-book-h-info">
                      <div className="qdm-sk qdm-sk-line" />
                      <div className="qdm-sk qdm-sk-line" />
                      <div className="qdm-sk qdm-sk-line is-sm" />
                    </div>
                  </div>
                ))}
          </div>
        </section>

        {/* 9. Curated Guess-You-Like With Reason Lines ("猜你喜欢" -> "Gợi ý cho bạn") */}
        <section className="qdm-card qdm-section" aria-label="Gợi ý cho bạn">
          <div className="qdm-sec-head">
            <div className="qdm-sec-title-group">
              <h3>Gợi ý cho bạn</h3>
              <span className="qdm-sec-tag">Chọn lọc từ kho truyện</span>
            </div>
          </div>

          <div className="qdm-list-v is-reasoned">
            {guessSlice.map((b, idx) => (
              <div key={b.id} className="qdm-reason-block">
                <span className="qdm-reason-label">
                  {GUESS_REASONS[idx % GUESS_REASONS.length]}
                </span>
                <a href={"/truyen/" + b.id} className="qdm-book-h">
                  <div className="qdm-cover-h">
                    <BookCover
                      title={b.title}
                      author={b.author}
                      genre={b.genre}
                      coverUrl={b.cover}
                    />
                  </div>
                  <div className="qdm-book-h-info">
                    <h4>{b.title}</h4>
                    <p className="qdm-book-h-desc">{factualLine(b)}</p>
                    <div className="qdm-book-h-foot">
                      <span className="qdm-book-h-meta">
                        {shortGenre(b)} · {formatChLong(b.total)}
                      </span>
                    </div>
                  </div>
                </a>
              </div>
            ))}
          </div>

          <button
            type="button"
            className="qdm-refresh-center"
            onClick={() => setGuessPage((p) => p + 1)}
          >
            <svg
              viewBox="0 0 24 24"
              width="14"
              height="14"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.1"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <path d="M21 12a9 9 0 1 1-2.64-6.36" />
              <path d="M21 3v6h-6" />
            </svg>
            <span>Đổi lô khác</span>
          </button>
        </section>

        {/* 10. Horizontal Cover Shelf ("限时免费" visual style -> "Đa nguồn chọn lọc") */}
        <section
          className="qdm-card qdm-section qdm-section-scroll"
          aria-label="Đa nguồn chọn lọc"
        >
          <div className="qdm-sec-head qdm-pad-x">
            <div className="qdm-sec-title-group">
              <h3 className="is-italic-accent">Đa nguồn chọn lọc</h3>
              <span className="qdm-count-badge">
                <span>2+</span>
                <em>nguồn</em>
              </span>
            </div>
            <a href="/thu-vien?sort=pick" className="qdm-more-link">
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-shelf-scroll">
            {bySources.slice(0, 10).map((b) => (
              <a
                key={b.id}
                href={"/truyen/" + b.id}
                className="qdm-book-scroll"
              >
                <div className="qdm-cover-v">
                  <BookCover
                    title={b.title}
                    author={b.author}
                    genre={b.genre}
                    coverUrl={b.cover}
                  />
                </div>
                <h4>{b.title}</h4>
                <p>{b.author}</p>
              </a>
            ))}
          </div>
        </section>

        {/* 11. 2-Column Tabbed Rankings ("排行榜" -> "Bảng xếp hạng") */}
        <section
          className="qdm-card qdm-section qdm-rank-card"
          aria-label="Bảng xếp hạng"
        >
          <div className="qdm-sec-head">
            <div className="qdm-sec-title-group">
              <h3>Bảng xếp hạng</h3>
            </div>
            <a href="/bang-xep-hang" className="qdm-more-link">
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-rank-tabs" role="tablist">
            {[
              { id: "reads" as const, label: "Lượt đọc" },
              { id: "chapters" as const, label: "Dài kỳ" },
              { id: "sources" as const, label: "Đa nguồn" },
              { id: "newest" as const, label: "Mới nhập" },
            ].map((tab) => (
              <button
                key={tab.id}
                type="button"
                role="tab"
                aria-selected={rankTab === tab.id}
                className={rankTab === tab.id ? "is-active" : undefined}
                onClick={() => setRankTab(tab.id)}
              >
                {tab.label}
              </button>
            ))}
          </div>

          <ol className="qdm-rank-grid">
            {activeRankList.map((b, i) => {
              const rank = i + 1;
              return (
                <li key={b.id}>
                  <a href={"/truyen/" + b.id} className="qdm-rank-item">
                    <div className="qdm-rank-cover">
                      <BookCover
                        title={b.title}
                        author={b.author}
                        genre={b.genre}
                        coverUrl={b.cover}
                      />
                    </div>
                    <span
                      className={
                        "qdm-rank-num" +
                        (rank === 1
                          ? " is-top1"
                          : rank === 2
                            ? " is-top2"
                            : rank === 3
                              ? " is-top3"
                              : "")
                      }
                    >
                      {rank}
                    </span>
                    <div className="qdm-rank-meta">
                      <h4>{b.title}</h4>
                      <p>{b.author}</p>
                    </div>
                  </a>
                </li>
              );
            })}
          </ol>
        </section>

        {/* 12. Category Tabs + Horizontal Cover Shelf ("分类推荐" -> "Phân loại đề cử") */}
        <section
          className="qdm-card qdm-section qdm-section-scroll"
          aria-label="Phân loại đề cử"
        >
          <div className="qdm-sec-head qdm-pad-x">
            <div className="qdm-sec-title-group">
              <h3>Phân loại đề cử</h3>
              <span className="qdm-sec-tag">Theo thể loại</span>
            </div>
            <a
              href={
                "/thu-vien?genre=" + encodeURIComponent(activeCategory.match)
              }
              className="qdm-more-link"
            >
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-cat-tabs" role="tablist">
            {CATEGORY_TABS.map((cat, idx) => (
              <button
                key={cat.label}
                type="button"
                role="tab"
                aria-selected={catIdx === idx}
                className={catIdx === idx ? "is-active" : undefined}
                onClick={() => setCatIdx(idx)}
              >
                {cat.label}
              </button>
            ))}
          </div>

          <div className="qdm-shelf-scroll">
            {categoryShelf.map((b) => (
              <a
                key={b.id}
                href={"/truyen/" + b.id}
                className="qdm-book-scroll"
              >
                <div className="qdm-cover-v">
                  <BookCover
                    title={b.title}
                    author={b.author}
                    genre={b.genre}
                    coverUrl={b.cover}
                  />
                </div>
                <h4>{b.title}</h4>
                <p>{b.author}</p>
              </a>
            ))}
          </div>
        </section>

        {/* 13. New Books ("新书抢鲜" -> "Mới lên kệ") */}
        <section className="qdm-card qdm-section" aria-label="Mới lên kệ">
          <div className="qdm-sec-head">
            <div className="qdm-sec-title-group">
              <h3>Mới lên kệ</h3>
              <span className="qdm-sec-tag">Cập nhật mới nhất</span>
            </div>
            <a href="/thu-vien" className="qdm-more-link">
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-list-v">
            {byNewest.slice(0, 3).map((b) => (
              <a key={b.id} href={"/truyen/" + b.id} className="qdm-book-h">
                <div className="qdm-cover-h">
                  <BookCover
                    title={b.title}
                    author={b.author}
                    genre={b.genre}
                    coverUrl={b.cover}
                  />
                </div>
                <div className="qdm-book-h-info">
                  <h4>{b.title}</h4>
                  <p className="qdm-book-h-desc">{factualLine(b)}</p>
                  <div className="qdm-book-h-foot">
                    <span className="qdm-book-h-meta">{b.author}</span>
                    <div className="qdm-pills">
                      <span>{shortGenre(b)}</span>
                      <span>{formatCh(b.total)} ch.</span>
                    </div>
                  </div>
                </div>
              </a>
            ))}
          </div>
        </section>

        {/* 14. Completed / Long Series ("畅销完本" -> "Truyện dài kỳ") */}
        <section className="qdm-card qdm-section" aria-label="Truyện dài kỳ">
          <div className="qdm-sec-head">
            <div className="qdm-sec-title-group">
              <h3>Truyện dài kỳ</h3>
              <span className="qdm-sec-tag">Nhiều chương nhất</span>
            </div>
            <a href="/thu-vien?sort=chapters" className="qdm-more-link">
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-list-v">
            {byChapters.slice(0, 3).map((b) => (
              <a key={b.id} href={"/truyen/" + b.id} className="qdm-book-h">
                <div className="qdm-cover-h">
                  <BookCover
                    title={b.title}
                    author={b.author}
                    genre={b.genre}
                    coverUrl={b.cover}
                  />
                </div>
                <div className="qdm-book-h-info">
                  <h4>{b.title}</h4>
                  <p className="qdm-book-h-desc">{factualLine(b)}</p>
                  <div className="qdm-book-h-foot">
                    <span className="qdm-book-h-meta">{b.author}</span>
                    <div className="qdm-pills">
                      <span>{shortGenre(b)}</span>
                      <span>{formatCh(b.total)} ch.</span>
                    </div>
                  </div>
                </div>
              </a>
            ))}
          </div>
        </section>

        {/* 15. Bottom Horizontal Shelf ("轻小说" -> "Đồng nhân · Dị giới" / "Ngôn tình tuyển chọn") */}
        <section
          className="qdm-card qdm-section qdm-section-scroll"
          aria-label={bottomShelf.title}
        >
          <div className="qdm-sec-head qdm-pad-x">
            <div className="qdm-sec-title-group">
              <h3>{bottomShelf.title}</h3>
            </div>
            <a href={bottomShelf.href} className="qdm-more-link">
              Xem thêm ›
            </a>
          </div>

          <div className="qdm-shelf-scroll">
            {bottomShelf.list.map((b) => (
              <a
                key={b.id}
                href={"/truyen/" + b.id}
                className="qdm-book-scroll"
              >
                <div className="qdm-cover-v">
                  <BookCover
                    title={b.title}
                    author={b.author}
                    genre={b.genre}
                    coverUrl={b.cover}
                  />
                </div>
                <h4>{b.title}</h4>
                <p>{b.author}</p>
              </a>
            ))}
          </div>
        </section>

        {/* 16. Transparency & Compliance Card (Mandatory Luồng B #3) */}
        <section
          className="qdm-card qdm-compliance-card"
          aria-label="An toàn và bản quyền"
        >
          <div className="qdm-compliance-top">
            <strong>Danh mục thuần chữ · Không lưu trữ 7 lớp</strong>
            <p>
              Bộ lọc an toàn đã tự động chặn{" "}
              <a href="/kiem-duyet">
                <strong>{format(policy?.blockedStats?.total || 0)}</strong> mục
              </a>{" "}
              vi phạm (chủ quyền VN / 18+ / bản quyền).
            </p>
          </div>
          <div className="qdm-compliance-actions">
            <a href="/ban-quyen" className="qdm-comp-btn">
              Chính sách bản quyền
            </a>
            <a href="/lien-he#bao-cao" className="qdm-comp-btn is-primary">
              Báo cáo &amp; Yêu cầu gỡ
            </a>
          </div>
        </section>
      </main>

      {/* 17. Compact Mobile Footer (No Fixed Bottom Bar) */}
      <footer className="qdm-footer">
        {!signed && (
          <div className="qdm-footer-auth">
            <span>Đăng nhập để đồng bộ tủ truyện?</span>
            <a href="/dang-nhap">Đăng nhập ngay</a>
          </div>
        )}
        <nav className="qdm-footer-links" aria-label="Liên kết nhanh">
          <a href="/thu-vien">Thư viện</a>
          <a href="/bang-xep-hang">Xếp hạng</a>
          <a href="/tu-truyen">Tủ truyện</a>
          <a href="/dich-cuc-bo">Dịch cục bộ</a>
          <a href="/ban-quyen">Bản quyền</a>
          <a href="/donate">Donate</a>
          <a href="/gop-y">Góp ý</a>
        </nav>
        <p className="qdm-footer-copy">
          © 2026 Thong Thả · Trình đọc dịch văn bản cục bộ trên thiết bị
        </p>
      </footer>
    </div>
  );
}
