import { Icon } from "./Icon";
import { useEffect, useState } from "react";
import { norm } from "../../lib/api";
import { request, type Job, errorMessage, labels } from "./client";
type Source = {
  key: string;
  title: string;
  originalTitle: string;
  author: string;
  genre: string;
  cover: string;
  url: string;
  status: string;
  fileSize: string;
  date: string;
  savedStory?: number;
  needsReview: boolean;
};
type Catalog = { items: Source[]; page: number; pages: number; total: number };
export function ImportPanel({
  active,
  job,
  command,
  setFilter,
}: {
  active: boolean;
  job?: Job;
  command: (action: string, values?: unknown) => Promise<void>;
  setFilter: (filter: string) => void;
}) {
  const [direct, mode] = useState(false),
    [rights, allow] = useState(false),
    [links, edit] = useState(""),
    [section, select] = useState("all"),
    [page, turn] = useState(1),
    [jump, setJump] = useState("1");
  const [query, search] = useState(""),
    [data, set] = useState<Catalog>(),
    [error, report] = useState(""),
    [reload, refresh] = useState(0);
  const [chosen, choose] = useState<string[]>([]);
  const running = job?.state === "running" || job?.busy,
    paused = job?.state === "paused";
  const count = (job?.imported || 0) + (job?.failed || 0) + (job?.skipped || 0);
  useEffect(() => {
    if (!active || direct || !job) return;
    let live = true;
    set(undefined);
    report("");
    setJump(String(page));
    request<Catalog>("import/catalog", { section, page })
      .then((value) => {
        if (live) set(value);
      })
      .catch((e) => {
        if (live) report(errorMessage(e));
      });
    return () => {
      live = false;
    };
  }, [active, direct, !!job, page, section, reload, job?.imported]);
  return (
    <>
      <div id="importer">
        <div className="bar">
          <div>
            <h1>Nhập truyện</h1>
            <p>
              Tải từ TXT80 vào thư viện. Bạn có thể đóng trang khi máy chủ đang
              chạy.
            </p>
          </div>
          <span className="badge" id="state">
            {labels[job?.state || "idle"]}
          </span>
        </div>
        <div id="metrics">
          <article>
            <Icon name="check" />
            Đã nhập<b id="imported">{job?.imported || 0}</b>
          </article>
          <article>
            <Icon name="alert" />
            Cần kiểm tra<b id="review">{job?.review || 0}</b>
          </article>
          <article>
            <Icon name="copy" />
            Bỏ qua trùng<b id="skipped">{job?.skipped || 0}</b>
          </article>
          <article>
            <Icon name="error" />
            Thất bại<b id="failed">{job?.failed || 0}</b>
          </article>
        </div>
        <section className="setup">
          <div className="settings">
            <h2>Nguồn truyện</h2>
            <div className="switch">
              <button
                type="button"
                id="category"
                onClick={() => mode(false)}
                aria-pressed={!direct}
              >
                Duyệt danh mục
              </button>
              <button
                type="button"
                id="direct"
                onClick={() => mode(true)}
                aria-pressed={direct}
              >
                Nhập liên kết
              </button>
            </div>
            <fieldset id="inputs" disabled={running}>
              <div id="urls" hidden={!direct}>
                <label htmlFor="links">Liên kết truyện TXT80</label>
                <textarea
                  spellCheck="false"
                  id="links"
                  value={links}
                  onChange={(e) => edit(e.target.value)}
                  rows={3}
                  placeholder="Dán liên kết trang truyện…"
                />
                <p>Mỗi dòng một liên kết, tối đa 200 truyện.</p>
              </div>
              <div id="options" hidden={direct}>
                <label htmlFor="section">Thể loại</label>
                <select
                  id="section"
                  value={section}
                  onChange={(e) => {
                    select(e.target.value);
                    turn(1);
                  }}
                >
                  {Object.entries(job?.sections || {}).map(([k, v]) => (
                    <option key={k} value={k}>
                      {v}
                    </option>
                  ))}
                </select>
                <p className="tip">
                  Duyệt theo trang, tick truyện muốn nhập. Đổi trang không mất
                  lựa chọn.
                </p>
                <p id="selectionCount" role="status">
                  Đã chọn {chosen.length} truyện.
                </p>
              </div>
              <label className="rights">
                <input
                  type="checkbox"
                  id="rights"
                  checked={rights}
                  onChange={(e) => allow(e.target.checked)}
                />{" "}
                Tôi có quyền nhập và đăng các truyện đã chọn.
              </label>
            </fieldset>
            <p className="tip">
              Truyện được chọn sẽ nhập vào MySQL trên EC2, không lưu vào máy
              anh.
            </p>
          </div>
          <div className="monitor">
            <div className="bar">
              <h2>Tiến độ lô</h2>
              <b id="progress">
                {count} / {job?.limit || 0}
              </b>
            </div>
            <p id="label">{job?.label || "Chưa có lô nào"}</p>
            <progress max={job?.limit || 1} value={count} />
            <div className="bar">
              <span id="summary">{job?.chapters || 0} chương</span>
              <span id="size">{Math.round((job?.bytes || 0) / 1024)} KB</span>
            </div>
            <div id="stage" role="status">
              {job?.title} {job?.stage}
            </div>
            <div className="actions">
              <button
                className="primary"
                id="start"
                disabled={
                  running || !rights || !(direct ? links.trim() : chosen.length)
                }
                onClick={() =>
                  command("start", {
                    rights,
                    links: direct ? links : chosen.join("\n"),
                  })
                }
              >
                <Icon name="play" />
                Bắt đầu
              </button>
              <button
                id="stop"
                disabled={!running}
                onClick={() => command("stop")}
              >
                <Icon name="stop" />
                Dừng
              </button>
              <button
                id="resume"
                className="primary"
                hidden={!paused}
                disabled={running}
                onClick={() => command("resume")}
              >
                Tiếp tục
              </button>
            </div>
            <p id="hint">Chọn truyện bên dưới trước khi bắt đầu.</p>
          </div>
        </section>
        <section
          id="sourceCatalog"
          hidden={direct}
          aria-labelledby="sourceHeading"
        >
          <div className="tools">
            <div>
              <h2 id="sourceHeading">Danh mục TXT80</h2>
              <p>
                Duyệt toàn bộ danh mục theo trang. Bản VietPhrase giúp đọc tên
                và tác giả.
              </p>
            </div>
            <input
              id="sourceQuery"
              onChange={(e) => search(e.target.value)}
              type="search"
              aria-label="Lọc truyện trên trang này"
              placeholder="Lọc tên hoặc tác giả trên trang này"
            />
          </div>
          <p id="catalogStatus" className="catalog-status" role="status">
            {error ||
              (data
                ? "Trang " +
                  data.page +
                  " / " +
                  data.pages +
                  " · " +
                  data.total +
                  " truyện"
                : "Đang tải danh mục…")}
          </p>
          <div id="catalogGrid">
            {data?.items
              .filter((b) =>
                norm([b.title, b.originalTitle, b.author].join(" ")).includes(
                  norm(query),
                ),
              )
              .map((b) => (
                <div className="source-book" key={b.key}>
                  <a
                    className="source-cover"
                    href={b.url}
                    target="_blank"
                    rel="noreferrer"
                  >
                    <span>{b.title[0]}</span>
                    {b.cover && (
                      <img
                        src={b.cover}
                        referrerPolicy="no-referrer"
                        alt=""
                        loading="lazy"
                      />
                    )}
                  </a>
                  <div className="source-info">
                    <a
                      className="source-title"
                      href={b.url}
                      target="_blank"
                      rel="noreferrer"
                    >
                      {b.title}
                    </a>
                    <p className="source-original">{b.originalTitle}</p>
                    <p className="source-author">
                      {b.author} · {b.genre}
                    </p>
                    <div className="source-meta">
                      <span className="source-status">{b.status}</span>
                      <small>
                        {b.fileSize} · {b.date}
                      </small>
                    </div>
                  </div>
                  <div className="source-choice">
                    {b.savedStory ? (
                      <a href={"/truyen/" + b.savedStory}>
                        {b.needsReview ? "Cần kiểm tra" : "Đã lưu"}
                      </a>
                    ) : (
                      <label>
                        <input
                          type="checkbox"
                          checked={chosen.includes(b.url)}
                          disabled={
                            running ||
                            (chosen.length >= 200 && !chosen.includes(b.url))
                          }
                          onChange={(e) =>
                            choose(
                              e.target.checked
                                ? [...chosen, b.url]
                                : chosen.filter((url) => url !== b.url),
                            )
                          }
                        />
                        Chọn
                      </label>
                    )}
                  </div>
                </div>
              ))}
          </div>
          <div className="tools catalog-pager">
            <button
              id="sourcePrev"
              disabled={page <= 1}
              onClick={() => turn(page - 1)}
            >
              Trước
            </button>
            <form
              id="sourceJump"
              onSubmit={(e) => {
                e.preventDefault();
                turn(+jump);
              }}
            >
              <label htmlFor="sourcePage">Trang</label>
              <input
                type="number"
                min="1"
                max={data?.pages || 10000}
                id="sourcePage"
                required
                value={jump}
                onChange={(e) => setJump(e.target.value)}
              />
              <button>Đi</button>
            </form>
            <button
              id="sourceNext"
              disabled={!data || page >= data.pages}
              onClick={() => turn(page + 1)}
            >
              Sau
            </button>
            <button id="sourceReload" onClick={() => refresh(reload + 1)}>
              Tải lại
            </button>
            <button id="sourceClear" onClick={() => choose([])}>
              Bỏ chọn
            </button>
          </div>
        </section>
        <output id="notice" role="alert" />
        <section>
          <div className="tools">
            <h2>Nhật ký nhập</h2>
            <button
              id="retry"
              hidden={running || !job?.failed}
              onClick={() => command("retry")}
            >
              Thử lại truyện lỗi
            </button>
            <select
              id="filter"
              onChange={(e) => setFilter(e.target.value)}
              aria-label="Lọc kết quả"
            >
              <option value="">Tất cả kết quả</option>
              <option value="saved">Qua kiểm tra</option>
              <option value="review">Cần kiểm tra</option>
              <option value="failed">Thất bại</option>
              <option value="skipped">Trùng</option>
            </select>
          </div>
          <div className="log head">
            <span>Truyện</span>
            <span>Chương</span>
            <span>Kết quả</span>
            <span>Ghi chú</span>
          </div>
          <div id="items">
            {job?.items?.map((item) => (
              <div key={item.source_id} className="log">
                <a href={item.url} target="_blank" rel="noreferrer">
                  {item.title}
                </a>
                <span>{item.chapters}</span>
                <b className={item.outcome}>{labels[item.outcome]}</b>
                <span>{item.note}</span>
              </div>
            ))}
          </div>
          <p className="foot">
            100 kết quả gần nhất của lô. Kiểm tra số thứ tự chương và dung lượng
            chỉ giúp phát hiện dấu hiệu thiếu nội dung.
          </p>
        </section>
      </div>
    </>
  );
}
