import { useEffect, useState, useRef } from "react";
import { artwork } from "../../constants/home";
import { useBooks, usePositions, cover, genre, format } from "../../lib/api";
import { Topbar } from "../Topbar/Topbar";
import type { PageProps } from "../../App";
import "./styles.css";
export function LandingPage({ active }: PageProps) {
  const { data: books = [], error } = useBooks();
  const { items: positions } = usePositions();
  const resumeList = positions
    .filter((p) => p.seq && p.seq > 0)
    .slice(0, 4)
    .map((p) => ({ pos: p, book: books.find((b) => b.id === p.story) }))
    .filter((x): x is { pos: (typeof positions)[number]; book: (typeof books)[number] } => !!x.book);
  const [slide, show] = useState(2),
    [page, turn] = useState(0),
    [offset, move] = useState(0),
    [flipped, flip] = useState(false),
    [selected, pick] = useState(0);
  const [reveal, display] = useState(false),
    wall = useRef<HTMLDivElement>(null);
  const pages = Math.max(1, Math.ceil(books.length / 9));
  const genres = ["Tất cả", ...new Set(books.map(genre))];
  const ranked = books.filter(
    (b) => !selected || genre(b) === genres[selected],
  );
  const authors = books.filter(
    (b, i) => books.findIndex((x) => x.author === b.author) === i,
  );
  const latest = [...books].sort(
    (a, b) => (b.updated_at || 0) - (a.updated_at || 0),
  );
  useEffect(() => {
    const timer = setInterval(() => {
      if (!document.hidden) show((i) => (i + 1) % artwork.banners.length);
    }, 5000);
    const sync = () => {
      const box = wall.current?.getBoundingClientRect();
      display(!!box && box.top <= 0 && box.bottom >= innerHeight * 0.55);
    };
    window.addEventListener("scroll", sync);
    return () => {
      clearInterval(timer);
      window.removeEventListener("scroll", sync);
    };
  }, []);
  return (
    <>
      <Topbar page="home" active={active} />

        <div className="muye">
          <div className="muye-home-wrapper">
            <div
              className="muye-home-banner"
              id="banner"
              aria-label="Banner nổi bật"
            >
              <div className="banner-slides" id="bannerSlides">
                {artwork.banners.map((b, i) => (
                  <a
                    key={i}
                    href="/thu-vien"
                    className={"banner-slide" + (slide === i ? " active" : "")}
                  >
                    <img src={b.img} alt={"Khám phá thư viện " + (i + 1)} />
                  </a>
                ))}
              </div>
              <ul className="banner-indicators" id="bannerIndicators">
                {artwork.banners.map((_, i) => (
                  <li
                    key={i}
                    role="button"
                    tabIndex={0}
                    aria-label={"Banner " + (i + 1)}
                    className={i === slide ? "active" : ""}
                    onClick={() => show(i)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") show(i);
                    }}
                  />
                ))}
              </ul>
            </div>

            <div className="muye-home-notice-container">
              <div className="muye-home-notice" id="noticeBar">
                {[
                  ["Thư viện", "Lọc theo thể loại và số chương", "/thu-vien"],
                  ["Tủ truyện", "Đọc tiếp chương đang dở", "/tu-truyen"],
                  [
                    "Bảng xếp hạng",
                    "Những truyện được đọc nhiều",
                    "/bang-xep-hang",
                  ],
                  ["Truyện nói", "Nghe từng chương", "/thu-vien?format=audio"],
                ].map(([title, desc, href]) => (
                  <a key={href} className="home-link-item" href={href}>
                    <div className="home-link-item-container">
                      <div className="home-link-item-left">
                        <div className="home-link-item-left-text">
                          <div className="home-link-item-left-text-title">
                            {title}
                          </div>
                          <div className="home-link-item-left-text-content">
                            {desc}
                          </div>
                        </div>
                      </div>
                      <div className="home-link-item-right">›</div>
                    </div>
                  </a>
                ))}
              </div>
            </div>

            <div className="muye-home">
              {resumeList.length > 0 && (
                <section
                  style={{
                    margin: "0 0 28px",
                    padding: "18px 20px",
                    borderRadius: 12,
                    background: "#fff",
                    boxShadow: "0 2px 14px rgba(0,0,0,.04)",
                  }}
                  aria-label="Đọc tiếp gần đây"
                >
                  <div
                    style={{
                      display: "flex",
                      justifyContent: "space-between",
                      alignItems: "center",
                      marginBottom: 12,
                    }}
                  >
                    <h2 style={{ margin: 0, fontSize: 18, fontWeight: 700 }}>
                      Đọc tiếp gần đây
                    </h2>
                    <a
                      href="/tu-truyen"
                      style={{ fontSize: 13, color: "#ed642a", fontWeight: 600 }}
                    >
                      Mở tủ truyện ›
                    </a>
                  </div>
                  <div
                    style={{
                      display: "grid",
                      gridTemplateColumns: "repeat(auto-fill, minmax(240px, 1fr))",
                      gap: 12,
                    }}
                  >
                    {resumeList.map(({ pos, book }) => {
                      const pct =
                        book.total > 0
                          ? Math.min(100, Math.round(((pos.seq || 1) / book.total) * 100))
                          : 0;
                      return (
                        <a
                          key={book.id}
                          href={
                            "/truyen/" +
                            book.id +
                            "/chuong/" +
                            pos.seq +
                            (pos.paragraph ? "?p=" + pos.paragraph : "")
                          }
                          style={{
                            display: "flex",
                            gap: 12,
                            padding: 10,
                            borderRadius: 10,
                            border: "1px solid #f0ece4",
                            background: "#fcfbf8",
                            textDecoration: "none",
                            color: "inherit",
                          }}
                        >
                          <div
                            style={{
                              width: 48,
                              height: 64,
                              borderRadius: 6,
                              overflow: "hidden",
                              background: "#ece8df",
                              flex: "none",
                              display: "grid",
                              placeItems: "center",
                              fontWeight: 700,
                              color: "#6b6459",
                            }}
                          >
                            {cover(book) ? (
                              <img
                                src={cover(book)}
                                alt=""
                                style={{ width: "100%", height: "100%", objectFit: "cover" }}
                              />
                            ) : (
                              book.title[0]
                            )}
                          </div>
                          <div style={{ minWidth: 0, flex: 1 }}>
                            <div
                              style={{
                                fontWeight: 600,
                                fontSize: 14,
                                overflow: "hidden",
                                textOverflow: "ellipsis",
                                whiteSpace: "nowrap",
                              }}
                            >
                              {book.title}
                            </div>
                            <div style={{ fontSize: 12, color: "#ed642a", marginTop: 4 }}>
                              Đọc tiếp · Chương {format(pos.seq || 1)}
                              {book.total > 0 ? ` / ${format(book.total)}` : ""}
                            </div>
                            {book.total > 0 && (
                              <div
                                style={{
                                  marginTop: 6,
                                  height: 4,
                                  borderRadius: 99,
                                  background: "#e7e2d8",
                                  overflow: "hidden",
                                }}
                              >
                                <div
                                  style={{
                                    width: pct + "%",
                                    height: "100%",
                                    background: "#2f6f5e",
                                  }}
                                />
                              </div>
                            )}
                          </div>
                        </a>
                      );
                    })}
                  </div>
                </section>
              )}
              <div className="muye-home-recommend-block">
                <div className="muye-home-block muye-home-top-rank">
                  <h2 className="muye-home-block-title muye-home-top-rank-title">
                    Bảng Đỉnh Phong
                  </h2>
                  <p className="muye-home-top-rank-desc">
                    Những bộ truyện nổi bật và mới cập nhật trong thư viện.
                  </p>
                  <div className="muye-home-top-rank-list" id="topRankList">
                    <div className="tr-viewport">
                      <div className="tr-track" id="topRankTrack">
                        <div className="muye-home-top-rank-list-wrap">
                          {error ||
                            books.slice(page * 9, page * 9 + 9).map((b, i) => (
                              <a
                                key={b.id}
                                href={"/truyen/" + b.id}
                                className={
                                  "muye-home-top-rank-list-item muye-home-top-rank-list-item-" +
                                  (page * 9 + i + 1)
                                }
                              >
                                <div className="muye-home-top-rank-list-item-content">
                                  <span className="muye-home-top-rank-list-item-idx">
                                    {String(page * 9 + i + 1).padStart(2, "0")}
                                  </span>
                                  <div className="muye-home-top-rank-list-item-info">
                                    <div className="muye-home-top-rank-list-item-info-name">
                                      {b.title}
                                    </div>
                                    <p className="muye-home-top-rank-list-item-info-cate">
                                      {format(b.total || 0)} chương · {b.author}
                                    </p>
                                  </div>
                                  <div className="muye-home-top-rank-list-item-cover">
                                    {cover(b) ? (
                                      <img src={cover(b)} alt="" />
                                    ) : (
                                      <span className="book-initial">
                                        {b.title[0]}
                                      </span>
                                    )}
                                  </div>
                                </div>
                              </a>
                            ))}
                        </div>
                      </div>
                    </div>
                    <button
                      className="muye-home-top-rank-list-arrow muye-home-top-rank-list-arrow-left"
                      id="topRankPrev"
                      onClick={() => turn((page + pages - 1) % pages)}
                      type="button"
                      aria-label="Trang trước"
                    />
                    <button
                      className="muye-home-top-rank-list-arrow muye-home-top-rank-list-arrow-right"
                      id="topRankNext"
                      onClick={() => turn((page + 1) % pages)}
                      type="button"
                      aria-label="Trang sau"
                    />
                    <ul className="tr-indicators" id="topRankIndicators">
                      {Array.from({ length: pages }, (_, i) => (
                        <li
                          key={i}
                          onClick={() => turn(i)}
                          className={page === i ? "active" : ""}
                        />
                      ))}
                    </ul>
                  </div>
                </div>

                <div className="muye-home-news-block">
                  <h2 className="muye-home-block-title news home-title-icon-wrap">
                    Vừa cập nhật
                  </h2>
                  <div className="muye-home-news-content">
                    <div className="muye-home-news-content-list" id="newsList">
                      {latest.slice(0, 6).map((b) => (
                        <a
                          className="muye-home-news-content-item"
                          key={b.id}
                          href={"/truyen/" + b.id}
                        >
                          <div className="muye-home-news-content-item-text">
                            <div className="muye-home-news-content-item-text-title">
                              {b.title} · {b.latest || b.author}
                            </div>
                          </div>
                        </a>
                      ))}
                    </div>
                    <a
                      className="more-icon-wrap muye-home-news-content-more"
                      href="/thu-vien"
                    >
                      Xem thêm
                      <i className="more-icon" />
                    </a>
                  </div>
                </div>
              </div>

              <div className="muye-home-write-block">
                <div className="writer-list-current" id="writerList">
                  <h2 className="muye-home-block-title home-title-icon-wrap">
                    Tác giả tiêu biểu
                    <a
                      className="muye-home-block-title become-writer"
                      href="#writer"
                    >
                      Trở thành tác giả
                      <i className="muyeicon muyeicon-enter" />
                    </a>
                  </h2>
                  <div className="fix-wrapper">
                    <div
                      className={"absolute-btn " + (flipped ? "next" : "pre")}
                      id="authorPrev"
                      onClick={() => move(Math.max(0, offset - 7))}
                      role="button"
                      aria-label="Tác giả trước"
                    >
                      <i />
                    </div>
                    <div
                      className="absolute-btn next"
                      id="authorNext"
                      onClick={() =>
                        move(
                          Math.min(Math.max(0, authors.length - 7), offset + 7),
                        )
                      }
                      role="button"
                      aria-label="Tác giả sau"
                    >
                      <i />
                    </div>
                    <div
                      className="fix-mask fix-mask-left"
                      id="authorMaskLeft"
                    />
                    <div className="fix-mask fix-mask-right" />
                    <div
                      className="author-wrapper"
                      id="authorWrapper"
                      style={{
                        transform: "translateX(-" + offset * 175 + "px)",
                      }}
                    >
                      {authors.map((b) => (
                        <a
                          className="wrapper-item wrapper-item-jinfan"
                          key={b.id}
                          href={"/tim-kiem?q=" + encodeURIComponent(b.author)}
                        >
                          <div className="avatar">
                            {cover(b) ? (
                              <img src={cover(b)} alt="" />
                            ) : (
                              <strong>{b.author[0]}</strong>
                            )}
                          </div>
                          <div className="bottom">
                            <div className="title">{b.author}</div>
                            <div className="level">{genre(b)}</div>
                            <div className="desc">{b.title}</div>
                          </div>
                        </a>
                      ))}
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div className="muye-bottom">
              <div className="muye-bottom-choiceness-block">
                <div
                  className={
                    "muye-bottom-choiceness " +
                    (flipped ? "left-collapse" : "left-expand")
                  }
                  id="choiceness"
                >
                  <div className="muye-bottom-choiceness-bg">
                    <div className="male" />
                    <div className="female" />
                  </div>
                  <div className="muye-bottom-choiceness-content">
                    <div className="wrapper" id="choiceContent">
                      {["male", "female"].map((side, i) => (
                        <div
                          key={side}
                          className={"muye-bottom-choiceness-main " + side}
                        >
                          <h2
                            className={"muye-bottom-choiceness-title " + side}
                          >
                            {i ? "Truyện mới" : "Đọc nhiều"}
                          </h2>
                          <div className="muye-bottom-choiceness-list">
                            {(i
                              ? latest
                              : [...books].sort((a, b) => b.reads - a.reads)
                            )
                              .slice(0, 5)
                              .map((b) => (
                                <a
                                  key={b.id}
                                  href={"/truyen/" + b.id}
                                  className="muye-bottom-choiceness-item"
                                >
                                  <div className="muye-bottom-choiceness-cover">
                                    {cover(b) && <img src={cover(b)} alt="" />}
                                  </div>
                                  <div className="gender-text book-text">
                                    <h3 className="title">{b.title}</h3>
                                    <h4 className="author">{b.author}</h4>
                                  </div>
                                </a>
                              ))}
                          </div>
                        </div>
                      ))}
                    </div>
                    <div
                      className={"absolute-btn " + (flipped ? "next" : "pre")}
                      id="choiceToggle"
                      onClick={() => flip(!flipped)}
                      role="button"
                      aria-label="Mở rộng / Thu gọn"
                    >
                      <i />
                    </div>
                  </div>
                </div>
              </div>

              <div className="muye-bottom-rank-block" id="rank">
                <div className="muye-bottom-rank-wrapper">
                  <div className="muye-bottom-rank-header" id="rankTabs">
                    <a className="muye-tab-item selected" href="/bang-xep-hang">
                      Bảng xếp hạng
                    </a>
                  </div>
                  <div className="muye-bottom-rank-category">
                    <div className="rank-pills" id="rankPills">
                      {genres.map((g, i) => (
                        <button
                          key={g}
                          className={
                            "muye-category-item" +
                            (selected === i ? " selected" : "")
                          }
                          onClick={() => pick(i)}
                        >
                          {g}
                        </button>
                      ))}
                    </div>
                  </div>
                  <div className="muye-bottom-rank-content">
                    <button
                      className="absolute-btn pre disabled"
                      id="rankPrev"
                      onClick={() => pick(Math.max(0, selected - 1))}
                      type="button"
                      aria-label="Thể loại trước"
                    >
                      <i />
                    </button>
                    <button
                      className="absolute-btn next"
                      id="rankNext"
                      onClick={() =>
                        pick(Math.min(genres.length - 1, selected + 1))
                      }
                      type="button"
                      aria-label="Thể loại sau"
                    >
                      <i />
                    </button>
                    <div className="muye-bottom-rank-content-mask mask-left" />
                    <div className="muye-bottom-rank-content-mask mask-right" />
                    <div className="muye-bottom-rank-view">
                      <div
                        className="muye-bottom-rank-view-wrap"
                        id="rankTrack"
                      >
                        <div className="muye-bottom-rank-view-item">
                          {["reads", "total"].map((key, i) => (
                            <div
                              key={key}
                              className={
                                "muye-bottom-rank-content-block " +
                                (i ? "new" : "read")
                              }
                            >
                              <div className="muye-bottom-rank-content-header">
                                <a
                                  href={
                                    "/bang-xep-hang?board=" +
                                    (i ? "chapters" : "reads")
                                  }
                                >
                                  {i ? "Nhiều chương" : "Lượt đọc"}
                                </a>
                              </div>
                              <div className="muye-bottom-rank-content-main rank-main">
                                {[...ranked]
                                  .sort(
                                    (a, b) =>
                                      b[key as "reads" | "total"] -
                                      a[key as "reads" | "total"],
                                  )
                                  .slice(0, 10)
                                  .map((b, j) => (
                                    <a
                                      href={"/truyen/" + b.id}
                                      key={b.id}
                                      className={
                                        "rank-item has-border" +
                                        (!j ? " rank-item-active" : "")
                                      }
                                    >
                                      <div
                                        className={
                                          "rank-index order-0" + (j + 1)
                                        }
                                      >
                                        {String(j + 1).padStart(2, "0")}
                                      </div>
                                      <div className="rank-text">
                                        <h3 className="title">{b.title}</h3>
                                        {!j && (
                                          <div className="author">
                                            {b.author}
                                          </div>
                                        )}
                                      </div>
                                    </a>
                                  ))}
                              </div>
                            </div>
                          ))}
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <div className="home-copyright" id="copyright">
                <div className="home-copyright-container">
                  <div className="home-copyright-text">
                    <div className="home-copyright-text-title">
                      <img
                        className="title-svg"
                        src="/fanqie/assets/img/copyright-title.svg"
                        alt="Chuyển thể bản quyền"
                      />
                      <img
                        className="title-icon"
                        src="/fanqie/assets/img/copyright-icon.png"
                        alt=""
                      />
                    </div>
                    <div className="home-copyright-text-content">
                      Anime và phim chuyển thể nổi bật
                      <div className="home-copyright-text-content-line" />
                      Theo dõi nguyên tác chất lượng cao tại Thong Thả
                    </div>
                    <a className="home-copyright-text-button" href="#copyright">
                      Xem tất cả
                      <svg
                        width="7"
                        height="12"
                        viewBox="0 0 7 12"
                        fill="none"
                        xmlns="http://www.w3.org/2000/svg"
                      >
                        <path
                          d="M1 1L6 6.00031L1 11"
                          stroke="black"
                          strokeOpacity="0.8"
                          strokeWidth="1.5"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                        />
                      </svg>
                    </a>
                  </div>
                  <div className="home-copyright-list-mask">
                    <div className="home-copyright-list" id="copyrightList">
                      {[...artwork.copyright, ...artwork.copyright].map(
                        (src, i) => (
                          <div className="home-copyright-list-item" key={i}>
                            <img src={src} alt="" loading="lazy" />
                          </div>
                        ),
                      )}
                    </div>
                  </div>
                </div>
              </div>

              <div
                ref={wall}
                className={"home-publish" + (reveal ? " show-books" : "")}
                id="publishSection"
              >
                <div className="home-publish-text" id="publishText">
                  <div className="home-publish-text-bg" />
                  <div className="home-publish-text-title">
                    <div className="home-publish-text-title-main">
                      <img
                        src="/fanqie/assets/img/publish-title-main.svg"
                        alt="Tác phẩm xuất bản"
                      />
                    </div>
                    <div className="home-publish-text-title-second">
                      <img
                        src="/fanqie/assets/img/publish-title-second.svg"
                        alt="Bản gốc · Xuất bản chọn lọc"
                      />
                    </div>
                  </div>
                  <div className="home-publish-text-footer">
                    <img
                      src="/fanqie/assets/img/publish-title-footer.svg"
                      alt="THONG THA PUBLISH WORKS"
                    />
                  </div>
                </div>
                <div className="home-publish-list-container">
                  <div className="pub-grid" id="pubGrid">
                    {artwork.publish.map((src, i) => (
                      <div
                        key={i}
                        className="pub-item"
                        style={{
                          left: -242 + (i % 6) * 312,
                          top:
                            42 +
                            Math.floor(i / 6) * 372 +
                            [-189, -45, -165, 0, -144, -232][i % 6],
                        }}
                      >
                        <div className="pub-item-content">
                          <img loading="lazy" src={src} alt="" />
                        </div>
                      </div>
                    ))}
                  </div>
                </div>
                <button
                  className="home-publish-list-button"
                  id="publishBtn"
                  onClick={() => location.assign("/thu-vien")}
                  type="button"
                >
                  Xem tất cả
                  <svg
                    width="7"
                    height="12"
                    viewBox="0 0 7 12"
                    fill="none"
                    xmlns="http://www.w3.org/2000/svg"
                  >
                    <path
                      d="M1 1L6 6.00031L1 11"
                      stroke="black"
                      strokeOpacity="0.8"
                      strokeWidth="1.5"
                      strokeLinecap="round"
                      strokeLinejoin="round"
                    />
                  </svg>
                </button>
              </div>

              <div className="muye-bottom-update">
                <h2 className="update-item-title home-title-icon-wrap">
                  Cập nhật gần đây
                </h2>
                <table className="update-item-list" id="updateTable">
                  <thead className="update-list-header">
                    <tr>
                      {[
                        "Thể loại",
                        "Tên truyện",
                        "Chương mới nhất",
                        "Tác giả",
                        "Ngày cập nhật",
                      ].map((h) => (
                        <th className="update-item" key={h}>
                          {h}
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {latest.map((b) => (
                      <tr key={b.id} className="update-list-item has-border">
                        <td className="update-item">{genre(b)}</td>
                        <td className="update-item book-name">
                          <a href={"/truyen/" + b.id}>{b.title}</a>
                        </td>
                        <td className="update-item chapter-name">
                          <a href={"/truyen/" + b.id + "/chuong/" + b.total}>
                            {b.latest}
                          </a>
                        </td>
                        <td className="update-item">{b.author}</td>
                        <td className="update-item">
                          {b.updated_at
                            ? new Date(b.updated_at).toLocaleDateString("vi-VN")
                            : "—"}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <footer className="zone-footer">
          <div className="zone-footer-ctn">
            <div className="zone-footer-ctn-left">
              <div className="zone-footer-ctn-left-left">
                <div className="zone-footer-logo">
                  <img
                    src="/fanqie/assets/img/logo-footer.png"
                    alt="Thong Thả"
                  />
                </div>
                <a href="#terms">Điều khoản sử dụng</a>
                <a href="#privacy">Chính sách bảo mật</a>
                <p>© 2026 Thong Thả</p>
              </div>
              <div className="zone-footer-ctn-left-right">
                <a href="/thu-vien">Thư viện truyện</a>
                <a href="/tu-truyen">Tủ truyện của tôi</a>
                <a href="/bang-xep-hang">Bảng xếp hạng</a>
                <div className="zone-footer-ctn-left-licence">
                  <a href="#writer">Khu vực tác giả</a>
                  <a href="#copyright">Chuyển thể bản quyền</a>
                  <a href="#help">Trung tâm trợ giúp</a>
                </div>
                <div className="zone-footer-ctn-left-right-msg">
                  <p>Liên hệ góp ý &amp; bản quyền qua trang chủ Thong Thả</p>
                  <a href="#links">Liên kết hữu ích</a>
                </div>
              </div>
            </div>
            <div className="zone-footer-ctn-right">
              <div className="zone-footer-ctn-right-wechat">
                <img src="/fanqie/assets/img/qr-1.jpg" alt="Mã QR cộng đồng" />
                <div className="zone-footer-ctn-right-wechat-desc">
                  Quét mã QR để theo dõi cộng đồng
                </div>
              </div>
              <div className="zone-footer-ctn-right-tiktok">
                <img
                  src="/fanqie/assets/img/qr-2.jpg"
                  alt="Mã QR kênh chính thức"
                />
                <div className="zone-footer-ctn-right-tiktok-desc">
                  Quét mã QR để theo dõi kênh chính thức
                </div>
              </div>
            </div>
          </div>
        </footer>

        <div className="float-wrapper" id="floatBar">
          <a href="/">
            <div className="float-wrapper-item float-wrapper-tomato">
              <i className="muyeicon muyeicon-tomato float-wrapper-item-icon" />
              <div>Thong Thả</div>
            </div>
          </a>
          <a href="#help">
            <div className="float-wrapper-item float-wrapper-help-center">
              <i className="muyeicon muyeicon-question-circle float-wrapper-item-icon" />
              <div>Trợ giúp</div>
            </div>
          </a>
          <a href="#writer">
            <div className="float-wrapper-item float-wrapper-helper">
              <i className="muyeicon muyeicon-helper float-wrapper-item-icon" />
              <div>Tác giả</div>
            </div>
          </a>
        </div>
    </>
  );
}
