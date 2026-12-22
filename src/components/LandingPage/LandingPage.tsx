import { useEffect, useMemo, useState } from "react";
import {
  type Book,
  cover,
  format,
  genre,
  useBooks,
  usePositions,
} from "../../lib/api";
import type { PageProps } from "../../App";
import "./styles.css";

const GENRE_SIDEBAR = [
  { name: "Huyền huyễn", count: "24.812", slug: "Huyền huyễn" },
  { name: "Tiên hiệp", count: "14.230", slug: "Võ hiệp, tiên hiệp" },
  { name: "Đô thị", count: "18.640", slug: "Đô thị" },
  { name: "Lịch sử", count: "5.410", slug: "Quân sự, lịch sử" },
  { name: "Võng du", count: "4.920", slug: "Võng du" },
  { name: "Khoa huyễn", count: "6.185", slug: "Khoa học viễn tưởng" },
  { name: "Ngôn tình", count: "9.840", slug: "Ngôn tình" },
  { name: "Đồng nhân", count: "3.760", slug: "Đam mỹ, đồng nhân" },
  { name: "Văn học", count: "1.420", slug: "Văn học" },
  { name: "Truyện ngắn", count: "890", slug: "Truyện ngắn" },
  { name: "Đa nguồn", count: "85.961", href: "/thu-vien?sort=pick" },
  { name: "Hoàn thành", count: "62.100", href: "/thu-vien?sort=chapters" },
];

const GENRE_PAIR_BLOCKS = [
  { title: "Huyền huyễn", match: "Huyền huyễn" },
  { title: "Võ hiệp · Tiên hiệp", match: "Võ hiệp, tiên hiệp" },
  { title: "Đô thị", match: "Đô thị" },
  { title: "Quân sự · Lịch sử", match: "Quân sự, lịch sử" },
  { title: "Võng du · Khoa huyễn", match: "Khoa học viễn tưởng" },
  { title: "Ngôn tình · Đồng nhân", match: "Ngôn tình" },
];

function BookThumb({ book, className }: { book: Book; className: string }) {
  const [broken, setBroken] = useState(false);
  const src = broken ? "" : cover(book);
  return (
    <div className={className}>
      {src ? (
        <img
          src={src}
          alt={book.title}
          loading="lazy"
          referrerPolicy="no-referrer"
          onError={() => setBroken(true)}
        />
      ) : (
        <span>{book.title?.[0] || "T"}</span>
      )}
    </div>
  );
}

export function LandingPage(_props: PageProps) {
  const { data: books = [] } = useBooks();
  const { items: positions, signed } = usePositions();
  const [searchText, setSearchText] = useState("");
  const [heroIdx, setHeroIdx] = useState(0);
  const [edIdx, setEdIdx] = useState(0);

  const heroBooks = useMemo(() => books.slice(0, 5), [books]);
  const edCarousel = useMemo(() => books.slice(0, 5), [books]);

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
        (a, b) => (b.sourceCount || 0) - (a.sourceCount || 0) || (b.total || 0) - (a.total || 0),
      ),
    [books],
  );
  const byNewest = useMemo(
    () => [...books].sort((a, b) => Number(b.id) - Number(a.id)),
    [books],
  );

  const rankColumns = [
    {
      title: "Bảng Lượt Đọc",
      href: "/bang-xep-hang?board=reads",
      list: byReads.slice(0, 10),
      metric: (b: Book) => `${format(b.reads || 0)} đọc`,
      shortVal: (b: Book) => format(b.reads || 0),
    },
    {
      title: "Bảng Nhiều Chương",
      href: "/bang-xep-hang?board=chapters",
      list: byChapters.slice(0, 10),
      metric: (b: Book) => `${format(b.total || 0)} chương`,
      shortVal: (b: Book) => format(b.total || 0),
    },
    {
      title: "Bảng Đa Nguồn",
      href: "/thu-vien?sort=pick",
      list: bySources.slice(0, 10),
      metric: (b: Book) => `${b.sourceCount || 1} nguồn`,
      shortVal: (b: Book) => `${b.sourceCount || 1} ng.`,
    },
    {
      title: "Bảng Đề Cử",
      href: "/bang-xep-hang?board=pick",
      list: books.slice(0, 10),
      metric: (b: Book) => `${format(b.total || 0)} chương`,
      shortVal: (b: Book) => format(b.total || 0),
    },
    {
      title: "Truyện Mới Nhập",
      href: "/thu-vien",
      list: byNewest.slice(0, 10),
      metric: (b: Book) => `${format(b.total || 0)} chương`,
      shortVal: (b: Book) => format(b.total || 0),
    },
  ];

  const activeHero = heroBooks[heroIdx] || books[0];
  const activeEd = edCarousel[edIdx] || books[0];

  function handleSearch(e: React.FormEvent) {
    e.preventDefault();
    const q = searchText.trim();
    location.href = q ? "/tim-kiem?q=" + encodeURIComponent(q) : "/tim-kiem";
  }

  return (
    <div className="qd-page" id="top">
      {/* 1. Top Utility Bar */}
      <div className="qd-top-nav">
        <div className="qd-center">
          <div className="qd-top-links">
            <a href="/" className="is-active">
              Thong Thả
            </a>
            <a href="/thu-vien">Thư viện 84k+</a>
            <em>|</em>
            <a href="/bang-xep-hang">Bảng xếp hạng</a>
            <em>|</em>
            <a href="/tim-kiem">Nhúng link truyện</a>
          </div>
          <div className="qd-top-auth">
            {signed ? (
              <a href="/tai-khoan">Tài khoản của tôi</a>
            ) : (
              <>
                <a href="/dang-nhap" className="qd-login-pill">
                  Đăng nhập
                </a>
                <span>|</span>
                <a href="/dang-ky">Đăng ký</a>
              </>
            )}
          </div>
        </div>
      </div>

      {/* 2. Logo + Search + Bookshelf Header */}
      <header className="qd-header">
        <div className="qd-center">
          <a href="/" className="qd-brand">
            <span className="qd-brand-mark" aria-hidden="true">
              T
            </span>
            <span className="qd-brand-text">
              <strong>Thong Thả</strong>
              <span>Kho Truyện Đa Nguồn &amp; Audio</span>
            </span>
          </a>

          <form className="qd-search" role="search" onSubmit={handleSearch}>
            <input
              type="search"
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              placeholder="Tìm Kiếm Lai, Đế Bá hoặc dán link PTWXZ, Qimao..."
              aria-label="Tìm truyện"
            />
            <button type="submit" aria-label="Tìm kiếm">
              <svg
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2.2"
              >
                <circle cx="11" cy="11" r="7" />
                <path d="m20 20-3.5-3.5" />
              </svg>
            </button>
          </form>

          <a href="/tu-truyen" className="qd-shelf-btn">
            <svg
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.9"
            >
              <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
              <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z" />
            </svg>
            <span>Tủ truyện</span>
            {savedCount > 0 && (
              <span className="qd-shelf-count">{savedCount}</span>
            )}
          </a>
        </div>
      </header>

      {/* 3. Main Dark Navigation Bar */}
      <nav className="qd-main-nav" aria-label="Điều hướng chính">
        <div className="qd-center">
          <div className="qd-nav-cat">
            <svg
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M4 6h16M4 12h16M4 18h16" />
            </svg>
            <span>Phân loại tác phẩm</span>
          </div>
          <div className="qd-nav-list">
            <a href="/thu-vien">Tất cả truyện</a>
            <a href="/bang-xep-hang">Bảng xếp hạng</a>
            <a href="/thu-vien?sort=chapters">Hoàn thành</a>
            <a href="/thu-vien?format=ready">Đọc miễn phí</a>
            <a href="/thu-vien?format=audio">Truyện Audio</a>
            <a href="/tim-kiem">Tìm kiếm</a>
            <a href="/tu-truyen">Tủ truyện</a>
          </div>
        </div>
      </nav>

      <main className="qd-center">
        {/* 4. First Fold: 2-Col Genre Sidebar + Hero Carousel + Notice Panel */}
        <section className="qd-focus-wrap" aria-label="Nổi bật">
          <aside className="qd-classify" aria-label="Thể loại">
            {GENRE_SIDEBAR.map((g, i) => (
              <a
                key={g.name}
                href={
                  g.href || "/thu-vien?genre=" + encodeURIComponent(g.slug || "")
                }
                className={Math.floor(i / 2) % 2 === 1 ? "is-even" : ""}
              >
                <svg
                  className="qd-classify-ico"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.6"
                >
                  <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z" />
                </svg>
                <span className="qd-classify-info">
                  <strong>{g.name}</strong>
                  <span>{g.count}</span>
                </span>
              </a>
            ))}
          </aside>

          <div className="qd-focus-center">
            <div className="qd-carousel">
              {activeHero && (
                <a
                  href={"/truyen/" + activeHero.id}
                  className={`qd-slide theme-${heroIdx % 5}`}
                >
                  <div className="qd-slide-copy">
                    <span className="qd-slide-kicker">
                      {genre(activeHero)}
                      {(activeHero.sourceCount || 0) > 1
                        ? ` · ${activeHero.sourceCount} nguồn`
                        : ""}
                    </span>
                    <h2>{activeHero.title}</h2>
                    <p>
                      {activeHero.description ||
                        "Đọc mượt bản dịch VietPhrase 1,38 triệu mục, hỗ trợ tra từ gốc chữ Hán và nghe Audio TTS."}
                    </p>
                    <div className="qd-slide-meta">
                      {activeHero.author} · {format(activeHero.total || 0)} chương
                    </div>
                  </div>
                  <BookThumb book={activeHero} className="qd-slide-cover" />
                </a>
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
              {books.slice(1, 4).map((pb, idx) => (
                <a
                  key={pb.id}
                  href={"/truyen/" + pb.id}
                  className="qd-promo-card"
                >
                  <div className="qd-promo-copy">
                    <span className="qd-promo-tag">
                      {idx === 0
                        ? "Siêu phẩm hot"
                        : idx === 1
                          ? "Đọc nhiều"
                          : "Đề cử mới"}
                    </span>
                    <strong>{pb.title}</strong>
                    <span>
                      {pb.author} · {format(pb.total || 0)} ch.
                    </span>
                  </div>
                  <BookThumb book={pb} className="qd-promo-cover" />
                </a>
              ))}
            </div>
          </div>

          <aside className="qd-notice-col">
            <div className="qd-notice-box">
              <h3>Bảng tin Thong Thả</h3>
              <ul className="qd-notice-list">
                <li>
                  <a href="/truyen/47" className="is-hot">
                    <span className="qd-notice-badge">HOT</span>
                    Kiếm Lai đã có 20 nguồn (1.298 ch.)
                  </a>
                </li>
                <li>
                  <a href="/tim-kiem">
                    「Mới」 Dán link PTWXZ, Qimao để nhúng
                  </a>
                </li>
                <li>
                  <a href="/thu-vien">
                    「Kho」 Hơn 84.600 đầu truyện đa nguồn
                  </a>
                </li>
                <li>
                  <a href="/bang-xep-hang">
                    「BXH」 Cập nhật bảng xếp hạng tuần
                  </a>
                </li>
                <li>
                  <a href="/thu-vien?format=ready">
                    <span className="qd-notice-badge">Mới</span>
                    Đọc trực tiếp + nghe Audio TTS
                  </a>
                </li>
              </ul>
              <div className="qd-notice-foot">
                Từ điển 1,38 triệu mục · Dịch nóng 1ms
              </div>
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
                    <strong>Nhúng truyện tức thì</strong>
                    <p>
                      Dán link truyện Trung bất kỳ từ PTWXZ, Qimao, Tadu,
                      Zongheng để đọc ngay.
                    </p>
                  </div>
                  <a href="/tim-kiem" className="qd-red-btn">
                    Thử nhúng link →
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
              {books.slice(0, 15).map((b) => (
                <li key={b.id}>
                  <span className="qd-side-genre">「{genre(b).split(",")[0]}」</span>
                  <a href={"/truyen/" + b.id} className="qd-side-title">
                    {b.title}
                  </a>
                  <span className="qd-side-author">{b.author}</span>
                </li>
              ))}
            </ul>
          </div>

          {/* Center: Editor's Pick 3D Carousel + 3x2 Grid + 2 Bottom Cards */}
          <div>
            <div className="qd-sec-head">
              <h3>Biên tập đề cử</h3>
              <a href="/bang-xep-hang" className="qd-more">
                Xem thêm ›
              </a>
            </div>

            {activeEd && (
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
                          {cover(cb) ? (
                            <img
                              src={cover(cb)}
                              alt={cb.title}
                              referrerPolicy="no-referrer"
                            />
                          ) : (
                            <span>{cb.title?.[0]}</span>
                          )}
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
            )}

            <div className="qd-ed-grid">
              {books.slice(0, 6).map((b) => (
                <div key={b.id} className="qd-ed-item">
                  <h4>
                    <a href={"/truyen/" + b.id}>{b.title}</a>
                  </h4>
                  <div className="qd-ed-stat">
                    {format(b.total || 0)} <span>chương · {genre(b).split(",")[0]}</span>
                  </div>
                  <p>
                    {b.description || `${b.author} · Bản dịch VietPhrase mượt mà.`}
                  </p>
                </div>
              ))}
            </div>

            <div className="qd-ed-bottom">
              {books.slice(0, 2).map((b, i) => (
                <a
                  key={b.id}
                  href={"/truyen/" + b.id}
                  className={"qd-ed-card" + (i === 1 ? " is-blue" : "")}
                >
                  <div>
                    <strong>{b.title}</strong>
                    <p>
                      {b.description ||
                        `${b.author} · ${format(b.total || 0)} chương đã sẵn sàng.`}
                    </p>
                  </div>
                  <BookThumb book={b} className="qd-ed-card-cover" />
                </a>
              ))}
            </div>
          </div>

          {/* Right: Rising New Works */}
          <div>
            <div className="qd-sec-head">
              <h3>Tân phong mạng văn</h3>
              <a href="/thu-vien?sort=chapters" className="qd-more">
                Xem thêm ›
              </a>
            </div>
            <ul className="qd-side-list">
              {byNewest.slice(0, 15).map((b, idx) => (
                <li key={b.id}>
                  <span className="qd-side-genre">「{genre(b).split(",")[0]}」</span>
                  <a href={"/truyen/" + b.id} className="qd-side-title">
                    {b.title}
                  </a>
                  {idx < 3 && <span className="qd-hot-tag">HOT</span>}
                  <span className="qd-side-author">{b.author}</span>
                </li>
              ))}
            </ul>
          </div>
        </section>

        {/* Mid Full-Width Promo Banner */}
        <div className="qd-mid-banner">
          <div>
            <strong>Thong Thả · Kiến Trúc Đa Nguồn 3 Tầng</strong>
            <span>
              Tự động gom nguồn theo tên chữ Hán · Đọc Pull-on-Read không chờ đợi ·
              Nghe Audio TTS miễn phí
            </span>
          </div>
          <a href="/thu-vien" className="qd-mid-banner-cta">
            Khám phá 84.661 truyện →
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
                {top1 && (
                  <div className="qd-rank-top">
                    <div style={{ minWidth: 0 }}>
                      <span className="qd-no1-badge">NO.1</span>
                      <a href={"/truyen/" + top1.id} className="qd-rank-top-title">
                        {top1.title}
                      </a>
                      <div className="qd-rank-top-metric">{col.metric(top1)}</div>
                      <div className="qd-rank-top-meta">
                        {genre(top1).split(",")[0]} · {top1.author}
                      </div>
                    </div>
                    <a href={"/truyen/" + top1.id}>
                      <BookThumb book={top1} className="qd-rank-top-cover" />
                    </a>
                  </div>
                )}
                <ol className="qd-rank-rows">
                  {col.list.slice(1, 10).map((b, i) => {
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
                  })}
                </ol>
              </div>
            );
          })}
        </section>

        {/* 7. Hot Works & 6 Paired Genre Blocks */}
        <section className="qd-hot-wrap" aria-label="Tác phẩm nổi bật theo thể loại">
          <div className="qd-hot-left">
            <h3>Tác phẩm nổi bật</h3>
            {byChapters[0] && (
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
                  {byChapters[0].author} · {format(byChapters[0].total || 0)} ch.
                </small>
                <p>
                  {byChapters[0].description ||
                    "Bộ truyện dài kỳ được độc giả yêu thích nhất trên Thong Thả."}
                </p>
                <a href={"/truyen/" + byChapters[0].id} className="qd-red-btn">
                  Đọc ngay
                </a>
              </>
            )}
          </div>

          <div className="qd-genre-blocks">
            {GENRE_PAIR_BLOCKS.map((gb) => {
              const matched = books.filter((b) => genre(b) === gb.match);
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
                    {list.map((b) => (
                      <li key={b.id}>
                        <a href={"/truyen/" + b.id}>
                          <strong>{b.title}</strong>
                          <span style={{ color: "#999", fontSize: 12 }}>
                            {" "}
                            · {b.author}
                          </span>
                        </a>
                      </li>
                    ))}
                  </ul>
                </div>
              );
            })}
          </div>
        </section>

        {/* 8. Recently Updated Table */}
        <section className="qd-update-wrap" aria-label="Cập nhật gần đây">
          <div className="qd-update-side">
            <h3>Mới lên sóng</h3>
            {byNewest.slice(0, 4).map((b) => (
              <a key={b.id} href={"/truyen/" + b.id} className="qd-mini-card">
                <BookThumb book={b} className="qd-mini-cover" />
                <div style={{ minWidth: 0 }}>
                  <strong>{b.title}</strong>
                  <span>{b.author}</span>
                  <span style={{ color: "#bf2c24", marginTop: 4 }}>
                    {format(b.total || 0)} chương
                  </span>
                </div>
              </a>
            ))}
          </div>

          <div>
            <div className="qd-sec-head is-lg">
              <h3>Cập nhật gần đây</h3>
              <a href="/thu-vien" className="qd-more">
                Xem tất cả ›
              </a>
            </div>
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
                        {b.latest || `${format(b.total || 0)} chương`}
                      </a>
                    </td>
                    <td className="col-author">{b.author}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <div className="qd-update-side">
            <h3>Tác giả tiêu biểu</h3>
            {books.slice(0, 4).map((b) => (
              <a
                key={b.id}
                href={"/tim-kiem?q=" + encodeURIComponent(b.author || "")}
                className="qd-mini-card"
              >
                <BookThumb book={b} className="qd-mini-cover" />
                <div style={{ minWidth: 0 }}>
                  <strong>{b.author}</strong>
                  <span>Tác phẩm: {b.title}</span>
                  <span style={{ color: "#3f5a93", marginTop: 4 }}>
                    Xem truyện ›
                  </span>
                </div>
              </a>
            ))}
          </div>
        </section>
      </main>

      {/* 9. Quick Filter Strip */}
      <section className="qd-filter-bar" aria-label="Lọc nhanh">
        <div className="qd-center">
          <strong>Chưa tìm thấy truyện ưng ý? Thử lọc nhanh:</strong>
          <div className="qd-filter-pills">
            {GENRE_SIDEBAR.slice(0, 8).map((g) => (
              <a
                key={g.name}
                href={"/thu-vien?genre=" + encodeURIComponent(g.slug || "")}
              >
                {g.name}
              </a>
            ))}
          </div>
        </div>
      </section>

      {/* 10. Footer */}
      <footer className="qd-footer">
        <div className="qd-center">
          <div className="qd-footer-links">
            <a href="/">Trang chủ</a>
            <a href="/thu-vien">Thư viện truyện</a>
            <a href="/bang-xep-hang">Bảng xếp hạng</a>
            <a href="/tim-kiem">Tìm kiếm &amp; Nhúng link</a>
            <a href="/tu-truyen">Tủ truyện</a>
          </div>
          <p>
            Thong Thả · Đọc &amp; Nghe Truyện Chữ Đa Nguồn · Từ điển VietPhrase
            1,38 triệu mục · Bản giao diện lấy cảm hứng từ Qidian
          </p>
        </div>
      </footer>

      {/* Fixed Right Dock */}
      <nav className="qd-fixed-dock" aria-label="Lối tắt nhanh">
        <a href="/tu-truyen">
          <span>📚</span>
          <span>Tủ truyện</span>
        </a>
        <a href="/thu-vien">
          <span>📖</span>
          <span>Thư viện</span>
        </a>
        <button
          type="button"
          onClick={() => window.scrollTo({ top: 0, behavior: "smooth" })}
        >
          <span>↑</span>
          <span>Lên đầu</span>
        </button>
      </nav>
    </div>
  );
}
