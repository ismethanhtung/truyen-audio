import { Footer } from "../Footer/Footer";
import { Topbar } from "../Topbar/Topbar";
import { useI18n } from "../../lib/i18n";
import { useEffect, useMemo, useState } from "react";
import {
  type Book,
  type HomeShelves,
  type SystemPolicy,
  base,
  demo,
  useData,
  local,
  fetchPolicy,
  submitTakedown,
  format,
  formatCh,
  formatChLong,
  genre,
  useBooks,
  useHomeShelves,
  usePositions,
} from "../../lib/api";
import type { PageProps } from "../../App";
import { BookCover } from "../BookCover/BookCover";
import { SiteIcon } from "../SiteIcon";
import { UserMenu } from "../UserMenu/UserMenu";
import { MobileHome } from "./MobileHome";
import "./styles.css";

function useIsMobileViewport(breakpoint = 768) {
  const [isMobile, setIsMobile] = useState(() =>
    typeof window !== "undefined"
      ? window.matchMedia(`(max-width: ${breakpoint}px)`).matches
      : false,
  );
  useEffect(() => {
    if (typeof window === "undefined") return;
    const mq = window.matchMedia(`(max-width: ${breakpoint}px)`);
    const onChange = (e: MediaQueryListEvent) => setIsMobile(e.matches);
    setIsMobile(mq.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, [breakpoint]);
  return isMobile;
}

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
  "fantasy", "immortals", "city", "romance", "scifi", "history", "fandom",
]);

function genreBackdrop(label: string, id: string | number) {
  for (const part of label.toLocaleLowerCase("vi").split(/[,;/]/)) {
    const art = heroArtByGenre[part.trim()];
    if (art) {
      const variant = alternateBackdrops.has(art) && Number(id) % 2 === 1 ? "-2" : "";
      return "/banners/genres/" + art + variant + ".jpg";
    }
  }
  return "/banners/thu-phong.jpg";
}

const GENRE_SIDEBAR = [
  {
    icon: "dragon" as const,
    name: "Huyền huyễn",
    slug: "Huyền huyễn",
  },
  {
    icon: "heart" as const,
    name: "Ngôn tình",
    slug: "Ngôn tình",
  },
  {
    icon: "sword" as const,
    name: "Tiên hiệp",
    slug: "Võ hiệp, tiên hiệp",
  },
  {
    icon: "planet" as const,
    name: "Khoa huyễn",
    slug: "Khoa học viễn tưởng",
  },
  {
    icon: "game-controller" as const,
    name: "Võng du",
    slug: "Võng du",
  },
  {
    icon: "buildings" as const,
    name: "Đô thị",
    slug: "Đô thị",
  },
  {
    icon: "users" as const,
    name: "Đồng nhân",
    slug: "Đồng nhân",
  },
  {
    icon: "dots-three-circle" as const,
    name: "Khác",
    slug: "Khác",
  },
  {
    icon: "check-circle" as const,
    name: "Hoàn thành",
    href: "/thu-vien?status=completed",
  },
  {
    icon: "squares-four" as const,
    name: "Tất cả",
    href: "/thu-vien",
  },
];

function CompactGenre({ label }: { label: string }) {
  const genreIcon = GENRE_SIDEBAR.find(
    (item) => item.slug === label || item.name === label,
  );
  return (
    <span className="qd-side-genre" role="img" aria-label={label} title={label}>
      <SiteIcon name={genreIcon?.icon ?? "dots-three-circle"} size={15} />
    </span>
  );
}

const GENRE_PAIR_BLOCKS = [
  { title: "Huyền huyễn", match: "Huyền huyễn" },
  { title: "Võ hiệp · Tiên hiệp", match: "Võ hiệp, tiên hiệp" },
  { title: "Đô thị", match: "Đô thị" },
  { title: "Đồng nhân", match: "Đồng nhân" },
  { title: "Võng du · Khoa huyễn", match: "Khoa học viễn tưởng" },
  { title: "Ngôn tình · Văn học", match: "Ngôn tình" },
];

function BookThumb({
  book,
  className,
  priority = false,
}: {
  book: Book;
  className: string;
  priority?: boolean;
}) {
  return (
    <div className={className}>
      <BookCover
        title={book.title}
        author={book.author}
        genre={book.genre}
        coverUrl={book.cover}
        priority={priority}
      />
    </div>
  );
}

function useLastLibraryCount(scope: string, live: number | undefined) {
  const key = JSON.stringify(["homepage-count", demo ? "demo" : base, scope]);
  const [previous] = useState(() => local<number | null>(key, null));
  useEffect(() => {
    if (live === undefined) return;
    try {
      localStorage.setItem(key, JSON.stringify(live));
    } catch {
      // The current count still displays when browser storage is unavailable.
    }
  }, [key, live]);
  return live ?? (typeof previous === "number" ? previous : undefined);
}

export function LandingPage(_props: PageProps) {
  const isMobile = useIsMobileViewport();
  const { t, tGenre } = useI18n();
  const { data: homeData, error: homeError } = useHomeShelves();
  // Only fetch fallback /api/books in demo mode or if /api/home failed (saves 1 redundant API request on every visit!)
  const needFallbackBooks = demo || Boolean(homeError);
  const { data: loadedBooks, error: fallbackError } = useData<Book[]>(
    needFallbackBooks ? (demo ? "/stories.json" : base + "/api/books") : "",
  );
  const home: HomeShelves | undefined = homeData;
  const booksError = home?.featured?.length ? undefined : (fallbackError || homeError);
  const books =
    home?.featured && home.featured.length > 0
      ? home.featured
      : (loadedBooks ?? []);
  // /api/home already embeds stats; only call /api/stats separately if missing!
  const fallbackStats = useData<{
    total: number;
    multiSource: number;
    completed: number;
    genres: Record<string, number>;
  }>(!demo && home && !home.stats ? base + "/api/stats" : !demo && homeError ? base + "/api/stats" : "");
  const statsData = home?.stats ?? fallbackStats.data;
  const libraryTotal = useLastLibraryCount(
    "all",
    demo ? loadedBooks?.length : statsData?.total,
  );
  const genreCounts = statsData?.genres ?? {};
  const totals: Record<string, number | undefined> = {
    "Tất cả": libraryTotal,
    "Đa nguồn": statsData?.multiSource,
    "Hoàn thành": statsData?.completed,
  };
  for (const item of GENRE_SIDEBAR) {
    if (item.slug) {
      totals[item.name] = genreCounts[item.slug];
    }
  }
  const { items: positions, signed } = usePositions();
  const [searchText, setSearchText] = useState("");
  const [heroIdx, setHeroIdx] = useState(0);
  const [edIdx, setEdIdx] = useState(0);
  const [policy, setPolicy] = useState<SystemPolicy | null>(null);

  useEffect(() => {
    // Defer non-critical footer compliance counter until browser idle so Hero LCP gets 100% bandwidth
    const run = () => {
      fetchPolicy()
        .then(setPolicy)
        .catch(() => {});
    };
    const w = window as Window & {
      requestIdleCallback?: (cb: () => void, opts?: { timeout: number }) => number;
      cancelIdleCallback?: (id: number) => void;
    };
    if (typeof w.requestIdleCallback === "function") {
      const id = w.requestIdleCallback(run, { timeout: 1500 });
      return () => w.cancelIdleCallback?.(id);
    }
    const timer = window.setTimeout(run, 800);
    return () => clearTimeout(timer);
  }, []);

  const heroBooks = useMemo(
    () => (home?.hero && home.hero.length > 0 ? home.hero : books.slice(0, 5)),
    [home, books],
  );
  const edCarousel = useMemo(
    () =>
      home?.featured && home.featured.length > 0
        ? home.featured.slice(0, 5)
        : books.slice(0, 5),
    [home, books],
  );

  useEffect(() => {
    if (heroBooks.length < 2) return;
    const t = window.setInterval(
      () => setHeroIdx((i) => (i + 1) % heroBooks.length),
      5000,
    );
    return () => clearInterval(t);
  }, [heroBooks.length]);

  const savedCount = positions.filter((p) => p.saved).length;
  const recentPos = positions.find((p) => p.seq && p.story);
  const recentBook = recentPos
    ? books.find((b) => Number(b.id) === Number(recentPos.story))
    : undefined;

  const byReads = useMemo(
    () =>
      home?.trending && home.trending.length > 0
        ? home.trending
        : [...books].sort((a, b) => (b.reads || 0) - (a.reads || 0)),
    [home, books],
  );
  const byChapters = useMemo(
    () =>
      home?.byChapters && home.byChapters.length > 0
        ? home.byChapters
        : [...books].sort((a, b) => (b.total || 0) - (a.total || 0)),
    [home, books],
  );
  const bySources = useMemo(
    () =>
      home?.classic && home.classic.length > 0
        ? home.classic
        : [...books].sort(
            (a, b) =>
              (b.sourceCount || 0) - (a.sourceCount || 0) ||
              (b.total || 0) - (a.total || 0),
          ),
    [home, books],
  );
  const byNewest = useMemo(
    () =>
      home?.newHot && home.newHot.length > 0
        ? home.newHot
        : [...books].sort((a, b) => Number(b.id) - Number(a.id)),
    [home, books],
  );

  const rankColumns = [
    {
      title: "Đang Thịnh Hành",
      href: "/thu-vien?sort=trending",
      list: byReads.slice(0, 10),
      metric: (b: Book) => `${formatCh(b.total)} chương`,
      shortVal: (b: Book) => `${b.sourceCount || 1} ng.`,
    },
    {
      title: "Tân Thư Nổi Bật",
      href: "/thu-vien?sort=new",
      list: byNewest.slice(0, 10),
      metric: (b: Book) => `${formatCh(b.total)} chương`,
      shortVal: (b: Book) => formatCh(b.total),
    },
    {
      title: "Kinh Điển Full",
      href: "/thu-vien?sort=classic",
      list: bySources.slice(0, 10),
      metric: (b: Book) => `${formatCh(b.total)} chương`,
      shortVal: (b: Book) => "Full",
    },
    {
      title: "Đề Cử Chọn Lọc",
      href: "/thu-vien?sort=pick",
      list: books.slice(0, 10),
      metric: (b: Book) => `${b.sourceCount || 1} nguồn`,
      shortVal: (b: Book) => `${b.sourceCount || 1} ng.`,
    },
    {
      title: "Trường Thiên Hay",
      href: "/thu-vien?sort=chapters",
      list: byChapters.slice(0, 10),
      metric: (b: Book) => `${formatCh(b.total)} chương`,
      shortVal: (b: Book) => formatCh(b.total),
    },
  ];

  const activeHero = heroBooks[heroIdx] || books[0];
  const activeEd = edCarousel[edIdx] || books[0];

  const featuredAuthors = useMemo(() => {
    if (home?.topAuthors && home.topAuthors.length > 0) {
      return home.topAuthors.map((a) => ({
        name: a.name,
        topBook: a.topBook,
        bookCount: a.bookCount,
        totalChapters: a.totalChapters,
        primaryGenre: genre(a.topBook).split(",")[0].trim() || "Tiểu thuyết",
      }));
    }
    const byAuthor = new Map<
      string,
      {
        name: string;
        topBook: Book;
        bookCount: number;
        totalChapters: number;
        primaryGenre: string;
      }
    >();
    for (const b of books) {
      const name = (b.author || "").trim();
      if (!name) continue;
      const key = name.toLocaleLowerCase("vi");
      const cur = byAuthor.get(key);
      if (!cur) {
        byAuthor.set(key, {
          name,
          topBook: b,
          bookCount: 1,
          totalChapters: b.total || 0,
          primaryGenre: genre(b).split(",")[0].trim() || "Tiểu thuyết",
        });
      } else {
        cur.bookCount += 1;
        cur.totalChapters += b.total || 0;
        if ((b.total || 0) > (cur.topBook.total || 0)) {
          cur.topBook = b;
        }
      }
    }
    return Array.from(byAuthor.values()).slice(0, 8);
  }, [books]);

function AuthorPortrait({ name }: { name: string }) {
  let h = 0;
  for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) >>> 0;
  const idx = (h % 4) + 1;

  return (
    <img
      src={`/avatars/author-${idx}.jpg`}
      alt=""
      loading="lazy"
      decoding="async"
    />
  );
}

  const [reportType, setReportType] = useState("Nội dung 18+ / Phản cảm");
  const [reportTarget, setReportTarget] = useState("");
  const [reportName, setReportName] = useState("");
  const [reportEmail, setReportEmail] = useState("");
  const [reportNote, setReportNote] = useState("");
  const [reportBusy, setReportBusy] = useState(false);
  const [reportError, setReportError] = useState("");
  const [reportSuccess, setReportSuccess] = useState("");

  async function handleQuickReport(e: React.FormEvent) {
    e.preventDefault();
    setReportError("");
    setReportSuccess("");
    const target = reportTarget.trim();
    const name = reportName.trim();
    const email = reportEmail.trim();
    const note = reportNote.trim();
    if (!target) {
      setReportError("Vui lòng nhập tên truyện hoặc liên kết cần báo cáo.");
      return;
    }
    if (!name || !email) {
      setReportError("Vui lòng nhập họ tên và email liên hệ.");
      return;
    }
    if (!note) {
      setReportError("Vui lòng nhập lý do báo cáo hoặc căn cứ gỡ bỏ.");
      return;
    }
    setReportBusy(true);
    try {
      const isUrl = /^https?:\/\//i.test(target) || target.startsWith("/truyen/");
      const res = await submitTakedown({
        title: isUrl ? undefined : target,
        targetUrl: isUrl ? target : undefined,
        claimantName: name,
        claimantEmail: email,
        organization: reportType,
        proofNote: `[${reportType}] ${note}`,
      });
      setReportSuccess(
        res.message ||
          `Đã tiếp nhận yêu cầu (Mã #${res.id}). Cảm ơn bạn đã đóng góp!`,
      );
      setReportTarget("");
      setReportNote("");
    } catch (err) {
      setReportError(
        err instanceof Error
          ? err.message
          : "Không thể gửi yêu cầu lúc này. Vui lòng thử lại.",
      );
    } finally {
      setReportBusy(false);
    }
  }

  function handleSearch(e: React.FormEvent) {
    e.preventDefault();
    const q = searchText.trim();
    location.href = q ? "/tim-kiem?q=" + encodeURIComponent(q) : "/tim-kiem";
  }

  if (isMobile) {
    return (
      <MobileHome
        home={home}
        books={books}
        booksError={booksError}
        policy={policy}
        positions={positions}
        signed={signed}
        libraryTotal={libraryTotal}
      />
    );
  }

  return (
    <div className="qd-page" id="top">
      <Topbar page="home" />

      <main className="qd-center">
        {booksError && books.length === 0 && (
          <div className="qd-load-err" role="alert">
            <span>Không tải được danh mục truyện ({booksError}).</span>
            <button type="button" onClick={() => location.reload()}>
              Thử tải lại
            </button>
          </div>
        )}
        {/* 4. First Fold: 2-Col Genre Sidebar + Hero Carousel + Notice Panel */}
        <section className="qd-focus-wrap" aria-label="Nổi bật">
          <div className="qd-classify-col">
            <aside className="qd-classify qd-classify-tall" aria-label="Thể loại">
              {GENRE_SIDEBAR.map((g, i) => (
                <a
                  key={g.name}
                  href={
                    g.href ||
                    "/thu-vien?genre=" + encodeURIComponent(g.slug || "")
                  }
                  className={Math.floor(i / 2) % 2 === 1 ? "is-even" : ""}
                >
                  <SiteIcon name={g.icon} className="qd-classify-ico" />
                  <span className="qd-classify-info">
                    <strong>{g.name}</strong>
                    <span>
                      {totals[g.name] != null ? format(totals[g.name]!) : "—"}
                    </span>
                  </span>
                </a>
              ))}
            </aside>
            <div className="qd-quick-box qd-side-quick">
              <div>
                <strong>Đọc tệp .TXT cục bộ</strong>
                <p>Mở tệp .txt trên máy hoặc dán văn bản để dịch VietPhrase ngoại tuyến.</p>
              </div>
              <a href="/truyen/1/chuong/1?local=1" className="qd-red-btn">
                Mở trình đọc .TXT →
              </a>
            </div>
          </div>

          <div className="qd-focus-center">
            <div className="qd-carousel">
              {activeHero ? (
                <a
                  href={"/truyen/" + activeHero.id}
                  className="qd-slide"
                  style={{ backgroundImage: `linear-gradient(90deg, #111419de, #111419ad 45%, #10131819 78%), url("${genreBackdrop(genre(activeHero), activeHero.id)}")` }}
                >
                  <div className="qd-slide-copy">
                    <h2>{activeHero.title}</h2>
                    <p>
                      {`${activeHero.author} · ${genre(activeHero)} · ${formatChLong(activeHero.total)} · Không lưu trữ trên máy chủ, dịch cục bộ trên thiết bị.`}
                    </p>
                    <div className="qd-slide-meta">
                      {activeHero.author} · {formatChLong(activeHero.total)}
                    </div>
                  </div>
                  <BookThumb book={activeHero} className="qd-slide-cover" priority />
                </a>
              ) : (
                <div className="qd-sk-hero" aria-hidden="true">
                  <div className="qd-sk-hero-copy">
                    <span className="qd-sk qd-sk-pill" />
                    <span className="qd-sk qd-sk-h2" />
                    <span className="qd-sk qd-sk-line" />
                    <span className="qd-sk qd-sk-line is-short" />
                  </div>
                  <div className="qd-sk qd-sk-cover-lg" />
                </div>
              )}
              {heroBooks.length > 0 && (
                <div className="qd-carousel-tabs" role="tablist">
                  {heroBooks.map((hb, idx) => (
                    <button
                      key={hb.id}
                      type="button"
                      role="tab"
                      aria-selected={idx === heroIdx}
                      className={idx === heroIdx ? "is-active" : ""}
                      onMouseEnter={() => setHeroIdx(idx)}
                      onClick={() => setHeroIdx(idx)}
                    >
                      {hb.title}
                    </button>
                  ))}
                </div>
              )}
            </div>

            <div className="qd-focus-promos">
              {books.length > 0
                ? books.slice(1, 4).map((pb, idx) => (
                    <a
                      key={pb.id}
                      href={"/truyen/" + pb.id}
                      className="qd-promo-card"
                    >
                      <span className="qd-promo-tag">
                        {["Siêu phẩm hot", "Đọc nhiều", "Đề cử mới"][idx]}
                      </span>
                      <div className="qd-promo-copy">
                        <strong>{pb.title}</strong>
                        <span>
                          {pb.author} · {formatCh(pb.total)} ch.
                        </span>
                      </div>
                      <BookThumb book={pb} className="qd-promo-cover" />
                    </a>
                  ))
                : Array.from({ length: 3 }).map((_, idx) => (
                    <div key={idx} className="qd-promo-card" aria-hidden="true">
                      <div className="qd-promo-copy" style={{ gap: 8 }}>
                        <span className="qd-sk qd-sk-line" style={{ width: "80%" }} />
                        <span className="qd-sk qd-sk-line is-short" />
                      </div>
                      <div className="qd-sk qd-promo-cover" />
                    </div>
                  ))}
            </div>
          </div>

          <aside className="qd-notice-col">
            <div className="qd-notice-box">
              <h3>Bảng tin Thong Thả</h3>
              <ul className="qd-notice-list">
                <li>
                  <a href="/truyen/47" className="is-hot">
                    <span className="qd-notice-title">
                      Kiếm Lai đã có 20 nguồn (1.298 ch.)
                    </span>
                  </a>
                </li>
                <li>
                  <a href="/ban-quyen">
                    <span className="qd-notice-title">
                      Kiến trúc Không Lưu trữ 7 Lớp
                    </span>
                  </a>
                </li>
                <li>
                  <a href="/thu-vien">
                    <span className="qd-notice-title">
                      Chỉ hiển thị dữ kiện thuần chữ
                    </span>
                  </a>
                </li>
                <li>
                  <a href="/bang-xep-hang">
                    <span className="qd-notice-title">
                      Cập nhật bảng xếp hạng tuần
                    </span>
                  </a>
                </li>
                <li>
                  <a href="/lien-he">
                    <span className="qd-notice-title">
                      Kênh tiếp nhận &amp; gỡ bỏ bản quyền
                    </span>
                  </a>
                </li>
                <li>
                  <a href="/kiem-duyet">
                    <span className="qd-notice-title">
                      Đã chặn{" "}
                      <strong>
                        {format(policy?.blockedStats?.total || 0)}
                      </strong>{" "}
                      mục vi phạm (chủ quyền / 18+ / bản quyền VN)
                    </span>
                  </a>
                </li>
                <li>
                  <a href="/dich-cuc-bo">
                    <span className="qd-notice-title">
                      Dịch cục bộ trên trình duyệt
                    </span>
                  </a>
                </li>
              </ul>
              <div className="qd-notice-foot">Từ điển 2tr mục</div>
            </div>

            <div className="qd-quick-box">
              {recentPos && recentBook ? (
                <>
                  <div>
                    <strong>Đang đọc dở</strong>
                    <p>
                      {recentBook.title} · Chương {recentPos.seq}
                    </p>
                  </div>
                  <a
                    href={`/truyen/${recentBook.id}/chuong/${recentPos.seq}`}
                    className="qd-red-btn"
                  >
                    Đọc tiếp ngay
                  </a>
                </>
              ) : (
                <>
                  <div>
                    <strong>Tủ truyện &amp; Tìm nhanh</strong>
                    <p>
                      Tra cứu theo tên truyện, tác giả hoặc lưu vào tủ truyện cá
                      nhân để đọc tiếp mọi lúc.
                    </p>
                  </div>
                  <a href="/tu-truyen" className="qd-red-btn">
                    Mở tủ truyện →
                  </a>
                </>
              )}
            </div>
          </aside>
        </section>

        {/* 5. Editor's Pick 3-Column Band */}
        <section className="qd-index-two" aria-label="Đề cử của biên tập viên">
          {/* Left: Weekly Picks */}
          <div>
            <div className="qd-sec-head">
              <h3>Đề cử tuần này</h3>
              <a href="/thu-vien" className="qd-more">
                Xem thêm ›
              </a>
            </div>
            <ul className="qd-side-list">
              {books.length > 0
                ? books.slice(0, 15).map((b) => (
                    <li key={b.id}>
                      <CompactGenre label={genre(b)} />
                      <a
                        href={"/truyen/" + b.id}
                        className="qd-side-title"
                        title={b.title}
                      >
                        {b.title}
                      </a>
                    </li>
                  ))
                : Array.from({ length: 14 }).map((_, i) => (
                    <li key={i} aria-hidden="true">
                      <span className="qd-sk qd-sk-row-sm" />
                    </li>
                  ))}
            </ul>
          </div>

          {/* Center: Editor's Pick 3D Carousel + 3x3 Grid */}
          <div>
            <div className="qd-sec-head">
              <h3>Biên tập đề cử</h3>
              <a href="/bang-xep-hang" className="qd-more">
                Xem thêm ›
              </a>
            </div>

            {activeEd ? (
              <div className="qd-ed-stage">
                <div>
                  <div className="qd-ed-covers">
                    {edCarousel.map((cb, idx) => {
                      const diff =
                        ((idx - edIdx + edCarousel.length + 2) %
                          edCarousel.length) -
                        2;
                      return (
                        <button
                          key={cb.id}
                          type="button"
                          className={`qd-ed-cover-btn pos-${diff}`}
                          onClick={() => setEdIdx(idx)}
                          aria-label={cb.title}
                        >
                          <BookCover
                            title={cb.title}
                            author={cb.author}
                            genre={cb.genre}
                            coverUrl={cb.cover}
                          />
                        </button>
                      );
                    })}
                  </div>
                  <div className="qd-ed-dots">
                    {edCarousel.map((cb, idx) => (
                      <button
                        key={cb.id}
                        type="button"
                        className={idx === edIdx ? "is-active" : ""}
                        onClick={() => setEdIdx(idx)}
                        aria-label={`Chọn ${cb.title}`}
                      />
                    ))}
                  </div>
                </div>
                <div className="qd-ed-info">
                  <h4>
                    <a href={"/truyen/" + activeEd.id}>{activeEd.title}</a>
                  </h4>
                  <p>
                    {activeEd.description ||
                      "Tác phẩm được biên tập viên đề cử nổi bật tuần này trên Thong Thả."}
                  </p>
                  <a href={"/truyen/" + activeEd.id} className="qd-red-btn">
                    Chi tiết truyện
                  </a>
                </div>
              </div>
            ) : (
              <div className="qd-sk-ed-stage" aria-hidden="true">
                <div className="qd-sk qd-sk-ed-cover" />
                <div className="qd-sk-hero-copy">
                  <span className="qd-sk qd-sk-h2" />
                  <span className="qd-sk qd-sk-line" />
                  <span className="qd-sk qd-sk-line is-short" />
                  <span className="qd-sk qd-sk-btn" />
                </div>
              </div>
            )}

            <div className="qd-ed-grid">
              {books.length > 0
                ? books.slice(0, 9).map((b) => (
                    <div key={b.id} className="qd-ed-item">
                      <h4>
                        <a href={"/truyen/" + b.id}>{b.title}</a>
                      </h4>
                      <div className="qd-ed-stat">
                        {formatCh(b.total)}{" "}
                        <span>chương · {genre(b).split(",")[0]}</span>
                      </div>
                      <p>{b.description || `${b.author}`}</p>
                    </div>
                  ))
                : Array.from({ length: 9 }).map((_, i) => (
                    <div key={i} className="qd-ed-item qd-sk-ed-item" aria-hidden="true">
                      <span className="qd-sk qd-sk-line" style={{ width: "85%" }} />
                      <span className="qd-sk qd-sk-line is-short" style={{ width: "60%" }} />
                      <span className="qd-sk qd-sk-line" style={{ width: "95%" }} />
                    </div>
                  ))}
            </div>

          </div>

          {/* Right: Rising New Works */}
          <div>
            <div className="qd-sec-head">
              <h3>Truyện mới lên kệ</h3>
              <a href="/thu-vien?sort=chapters" className="qd-more">
                Xem thêm ›
              </a>
            </div>
            <ul className="qd-side-list">
              {byNewest.length > 0
                ? byNewest.slice(0, 15).map((b, idx) => (
                    <li key={b.id}>
                      <CompactGenre label={genre(b)} />
                      <a
                        href={"/truyen/" + b.id}
                        className="qd-side-title"
                        title={b.title}
                      >
                        {b.title}
                      </a>
                      {idx < 3 && <span className="qd-notice-badge">HOT</span>}
                    </li>
                  ))
                : Array.from({ length: 14 }).map((_, i) => (
                    <li key={i} aria-hidden="true">
                      <span className="qd-sk qd-sk-row-sm" />
                    </li>
                  ))}
            </ul>
          </div>
        </section>

        {/* Mid Full-Width Promo Banner */}
        <div className="qd-mid-banner">
          <div>
            <strong>
              Thong Thả · Đọc nguyên văn, dịch trên thiết bị
            </strong>
            <span>
              Danh mục thuần chữ. Nội dung chương không được lưu trên máy chủ.
              Bạn chủ động dịch ngay trong trình duyệt.
            </span>
          </div>
          <a href="/ban-quyen" className="qd-mid-banner-cta">
            Xem chính sách bản quyền →
          </a>
        </div>

        {/* 6. Multi-Column Rankings (5 columns) */}
        <section className="qd-rank-grid" aria-label="Bảng xếp hạng">
          {rankColumns.map((col) => {
            const top1 = col.list[0];
            return (
              <div key={col.title}>
                <div className="qd-sec-head">
                  <h3>{col.title}</h3>
                  <a href={col.href} className="qd-more">
                    Xem thêm ›
                  </a>
                </div>
                {top1 ? (
                  <div className="qd-rank-top">
                    <div style={{ minWidth: 0 }}>
                      <span className="qd-no1-badge">NO.1</span>
                      <a
                        href={"/truyen/" + top1.id}
                        className="qd-rank-top-title"
                      >
                        {top1.title}
                      </a>
                      <div className="qd-rank-top-metric">
                        {col.metric(top1)}
                      </div>
                      <div className="qd-rank-top-meta">
                        {genre(top1).split(",")[0]} · {top1.author}
                      </div>
                    </div>
                    <a href={"/truyen/" + top1.id}>
                      <BookThumb book={top1} className="qd-rank-top-cover" />
                    </a>
                  </div>
                ) : (
                  <div className="qd-rank-top" aria-hidden="true">
                    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
                      <span className="qd-sk qd-sk-pill" style={{ width: 42 }} />
                      <span className="qd-sk qd-sk-line" />
                      <span className="qd-sk qd-sk-line is-short" />
                    </div>
                    <div className="qd-sk qd-rank-top-cover" />
                  </div>
                )}
                <ol className="qd-rank-rows">
                  {col.list.length > 1
                    ? col.list.slice(1, 10).map((b, i) => {
                        const rank = i + 2;
                        return (
                          <li key={b.id}>
                            <span
                              className={
                                "qd-rank-num" +
                                (rank === 2 ? " n2" : rank === 3 ? " n3" : "")
                              }
                            >
                              {rank}
                            </span>
                            <a href={"/truyen/" + b.id} className="qd-rank-name">
                              {b.title}
                            </a>
                            <span className="qd-rank-val">{col.shortVal(b)}</span>
                          </li>
                        );
                      })
                    : Array.from({ length: 9 }).map((_, i) => (
                        <li key={i} aria-hidden="true">
                          <span className="qd-sk qd-sk-row-sm" />
                        </li>
                      ))}
                </ol>
              </div>
            );
          })}
        </section>

        {/* 7. Hot Works & 6 Paired Genre Blocks */}
        <section
          className="qd-hot-wrap"
          aria-label="Tác phẩm nổi bật theo thể loại"
        >
          <div className="qd-hot-left">
            <h3>Tác phẩm nổi bật</h3>
            {byChapters[0] ? (
              <>
                <a href={"/truyen/" + byChapters[0].id}>
                  <BookThumb book={byChapters[0]} className="qd-hot-cover" />
                </a>
                <strong>
                  <a href={"/truyen/" + byChapters[0].id}>
                    {byChapters[0].title}
                  </a>
                </strong>
                <small>
                  {byChapters[0].author} · {formatCh(byChapters[0].total)}{" "}
                  ch.
                </small>
                <p>
                  {byChapters[0].description ||
                    "Bộ truyện dài kỳ được độc giả yêu thích nhất trên Thong Thả."}
                </p>
                <a href={"/truyen/" + byChapters[0].id} className="qd-red-btn">
                  Đọc ngay
                </a>
              </>
            ) : (
              <div className="qd-sk-hot" aria-hidden="true">
                <div className="qd-sk qd-hot-cover" />
                <span className="qd-sk qd-sk-line" style={{ width: "80%" }} />
                <span className="qd-sk qd-sk-line is-short" style={{ width: "60%" }} />
                <span className="qd-sk qd-sk-btn" />
              </div>
            )}
          </div>

          <div className="qd-genre-blocks">
            {GENRE_PAIR_BLOCKS.map((gb) => {
              const fromHome = home?.byGenre?.[gb.match];
              const matched =
                fromHome && fromHome.length >= 3
                  ? fromHome
                  : books.filter((b) => genre(b) === gb.match);
              const list = (matched.length >= 3 ? matched : books).slice(0, 5);
              return (
                <div key={gb.title} className="qd-genre-block">
                  <h4>
                    <span>{gb.title}</span>
                    <a
                      href={"/thu-vien?genre=" + encodeURIComponent(gb.match)}
                      className="qd-more"
                    >
                      Thêm ›
                    </a>
                  </h4>
                  <ul>
                    {list.length > 0
                      ? list.map((b) => (
                          <li key={b.id}>
                            <a href={"/truyen/" + b.id}>
                              <strong>{b.title}</strong>
                              <span style={{ color: "#999", fontSize: 12 }}>
                                {" "}
                                · {b.author}
                              </span>
                            </a>
                          </li>
                        ))
                      : Array.from({ length: 5 }).map((_, i) => (
                          <li key={i} aria-hidden="true">
                            <span className="qd-sk qd-sk-row-sm" />
                          </li>
                        ))}
                  </ul>
                </div>
              );
            })}
          </div>
        </section>

        {/* 8. Rights Banner & Full-Width Featured Authors */}
        <aside className="qd-mid-banner qd-rights-banner" aria-label="Bản quyền và tiêu chuẩn nội dung">
          <div>
            <strong>{t("home.rightsBannerTitle")}</strong>
            <span>Chúng tôi lọc nội dung 18+ và nội dung vi phạm chủ quyền Việt Nam.
              Nếu phát hiện tác phẩm vi phạm, bạn có thể gửi báo cáo và yêu cầu gỡ bỏ.</span>
          </div>
          <a href="#bao-cao-go-truyen" className="qd-mid-banner-cta">Báo cáo và yêu cầu gỡ →</a>
        </aside>

        <section className="qd-featured-authors" aria-label="Tác giả tiêu biểu">
          <div className="qd-sec-head is-lg">
            <h3>{t("home.topAuthors")}</h3>
          </div>
          {featuredAuthors.length > 0 ? (
            <div className="qd-authors-grid">
              {featuredAuthors.map((a) => (
                <a
                  key={a.name}
                  href={"/tim-kiem?q=" + encodeURIComponent(a.name)}
                  className="qd-author-card"
                >
                  <div className="qd-author-avatar">
                    <AuthorPortrait name={a.name} />
                  </div>
                  <strong className="qd-author-name">{a.name}</strong>
                  <span className="qd-author-meta">
                    {a.bookCount} tác phẩm · {formatChLong(a.totalChapters)}
                  </span>
                  <span className="qd-author-work" title={a.topBook.title}>
                    {a.topBook.title}
                  </span>
                </a>
              ))}
            </div>
          ) : (
            <div className="qd-sk-authors" aria-hidden="true">
              {Array.from({ length: 8 }).map((_, i) => (
                <div key={i} className="qd-sk-author-item">
                  <span className="qd-sk qd-sk-circle" />
                  <span className="qd-sk qd-sk-line" style={{ width: "76%" }} />
                  <span className="qd-sk qd-sk-line is-short" style={{ width: "60%" }} />
                </div>
              ))}
            </div>
          )}
        </section>

        {/* 9. Recently Updated Table + Report & Takedown Form */}
        <section className="qd-update-wrap" aria-label="Cập nhật gần đây">
          <div className="qd-update-side">
            <h3>Mới lên sóng</h3>
            {byNewest.length > 0
              ? byNewest.slice(0, 4).map((b) => (
                  <a key={b.id} href={"/truyen/" + b.id} className="qd-mini-card">
                    <BookThumb book={b} className="qd-mini-cover" />
                    <div style={{ minWidth: 0 }}>
                      <strong>{b.title}</strong>
                      <span>{b.author}</span>
                      <span style={{ color: "#bf2c24", marginTop: 4 }}>
                        {formatCh(b.total)} chương
                      </span>
                    </div>
                  </a>
                ))
              : Array.from({ length: 4 }).map((_, i) => (
                  <div key={i} className="qd-mini-card" aria-hidden="true">
                    <div className="qd-sk qd-mini-cover" />
                    <div style={{ display: "flex", flexDirection: "column", gap: 6, justifyContent: "center" }}>
                      <span className="qd-sk qd-sk-line" />
                      <span className="qd-sk qd-sk-line is-short" />
                    </div>
                  </div>
                ))}
          </div>

          <div>
            <div className="qd-sec-head is-lg">
              <h3>Cập nhật gần đây</h3>
              <a href="/thu-vien" className="qd-more">
                Xem tất cả ›
              </a>
            </div>
            {books.length > 0 ? (
              <table className="qd-update-table">
                <tbody>
                  {books.slice(0, 14).map((b) => (
                    <tr key={b.id}>
                      <td className="col-genre">「{genre(b).split(",")[0]}」</td>
                      <td className="col-title">
                        <a href={"/truyen/" + b.id}>{b.title}</a>
                      </td>
                      <td className="col-ch">
                        <a href={"/truyen/" + b.id}>
                          {b.latest || formatChLong(b.total)}
                        </a>
                      </td>
                      <td className="col-author">{b.author}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : (
              <div aria-hidden="true">
                {Array.from({ length: 12 }).map((_, i) => (
                  <span key={i} className="qd-sk qd-sk-table-row" />
                ))}
              </div>
            )}
          </div>

          <div className="qd-update-side qd-report-box" id="bao-cao-go-truyen">
            <div className="qd-report-head">
              <h3>Báo cáo &amp; Yêu cầu gỡ</h3>
              <p>Phát hiện truyện 18+, vi phạm chủ quyền hoặc bản quyền? Gửi yêu cầu để hệ thống tạm ẩn ngay.</p>
            </div>
            <form className="qd-report-form" onSubmit={handleQuickReport}>
              <label className="qd-report-field">
                <span>Phân loại</span>
                <select
                  value={reportType}
                  onChange={(e) => setReportType(e.target.value)}
                >
                  <option value="Nội dung 18+ / Phản cảm">Nội dung 18+ / Phản cảm</option>
                  <option value="Vi phạm chủ quyền VN">Vi phạm chủ quyền VN</option>
                  <option value="Vi phạm bản quyền">Vi phạm bản quyền</option>
                  <option value="Yêu cầu gỡ bỏ khác">Yêu cầu gỡ bỏ khác</option>
                </select>
              </label>

              <label className="qd-report-field">
                <span>Tên truyện hoặc link *</span>
                <input
                  type="text"
                  value={reportTarget}
                  onChange={(e) => setReportTarget(e.target.value)}
                  placeholder="Tên truyện hoặc /truyen/..."
                  required
                />
              </label>

              <label className="qd-report-field">
                <span>Họ tên / Tổ chức *</span>
                <input
                  type="text"
                  value={reportName}
                  onChange={(e) => setReportName(e.target.value)}
                  placeholder="Tên của bạn"
                  required
                />
              </label>

              <label className="qd-report-field">
                <span>Email liên hệ *</span>
                <input
                  type="email"
                  value={reportEmail}
                  onChange={(e) => setReportEmail(e.target.value)}
                  placeholder="email@domain.com"
                  required
                />
              </label>

              <label className="qd-report-field">
                <span>Lý do / Căn cứ gỡ bỏ *</span>
                <textarea
                  rows={3}
                  value={reportNote}
                  onChange={(e) => setReportNote(e.target.value)}
                  placeholder="Mô tả ngắn nội dung vi phạm hoặc căn cứ bản quyền..."
                  required
                />
              </label>

              {reportError && (
                <div className="qd-report-msg is-err" role="alert">
                  {reportError}
                </div>
              )}
              {reportSuccess && (
                <div className="qd-report-msg is-ok" role="status">
                  {reportSuccess}
                </div>
              )}

              <button
                type="submit"
                className="qd-report-submit"
                disabled={reportBusy}
              >
                {reportBusy ? "Đang gửi yêu cầu..." : "Gửi báo cáo & Yêu cầu gỡ"}
              </button>

              <a href="/ban-quyen" className="qd-report-more">
                Quy trình xử lý &lt; 24h tại trang Bản quyền ›
              </a>
            </form>
          </div>
        </section>
      </main>

      {/* 9. Quick Filter Strip */}
      <section className="qd-filter-bar" aria-label={t("home.filterQuestion")}>
        <div className="qd-center">
          <strong>{t("home.filterQuestion")}</strong>
          <form action="/thu-vien" className="qd-find-books">
            <select name="genre" aria-label={t("catalog.genre")}>
              <option value="">{t("catalog.genre")}</option>
              {GENRE_SIDEBAR.filter(g => g.slug).map(g => (
                <option key={g.name} value={g.slug}>{tGenre(g.name)}</option>
              ))}
            </select>
            <select name="format" aria-label={t("catalog.format")}>
              <option value="all">{t("catalog.format")}</option>
              <option value="ready">{t("catalog.readNow")}</option>
              <option value="text">{t("catalog.textOnly")}</option>
            </select>
            <select name="size" aria-label={t("catalog.chapters")}>
              <option value="all">{t("catalog.chapters")}</option>
              <option value="short">&lt; 10</option>
              <option value="mid">10–100</option>
              <option value="long">100+</option>
            </select>
            <select name="sort" aria-label={t("catalog.sort")}>
              <option value="pick">{t("catalog.sortPick")}</option>
              <option value="chapters">{t("catalog.sortChapters")}</option>
              <option value="az">{t("catalog.sortTitle")}</option>
            </select>
            <input name="q" aria-label={t("home.namePlaceholder")} placeholder={t("home.namePlaceholder")} />
            <button type="submit">{t("home.findBtn")}</button>
          </form>
          <div className="qd-suggestions">
            <span>{t("home.suggest")}</span>
            <a href="/thu-vien?genre=Huyền+huyễn&amp;size=long">{t("home.suggest1")}</a>
            <a href="/thu-vien?genre=Đô+thị&amp;format=ready">{t("home.suggest2")}</a>
          </div>
        </div>
      </section>

      <Footer />

      {/* Fixed Right Dock */}
      <nav className="qd-fixed-dock" aria-label="Quick links">
        <a href="/tu-truyen">
          <SiteIcon name="bookshelf" />
          <span>{t("nav.shelf")}</span>
        </a>
        <a href="/thu-vien">
          <SiteIcon name="library" />
          <span>{t("nav.library")}</span>
        </a>
        <button
          type="button"
          onClick={() => window.scrollTo({ top: 0, behavior: "smooth" })}
        >
          <SiteIcon name="back-to-top" />
          <span>{t("home.backToTop")}</span>
        </button>
      </nav>
    </div>
  );
}
