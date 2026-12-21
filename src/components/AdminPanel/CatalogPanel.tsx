import { useEffect, useState } from "react";
import { request, type Job, errorMessage, labels } from "./client";
import { format } from "../../lib/api";
type Row = {
  source_id: string;
  title: string;
  author: string;
  original_title: string;
  section: string;
  status: string;
  cover_url: string;
  source_url: string;
  file_size: string;
  source_date: string;
  story?: number;
};
type Result = {
  items: Row[];
  page: number;
  pages: number;
  total: number;
  sections: Record<string, string>;
  progress?: { next_page: number; source_pages: number; state: string };
  counts: { n: number; covers: number; txt_mb: number };
  synopses?: { saved: number };
};
export function CatalogPanel({
  job,
  command,
}: {
  job?: Job;
  command: (action: string, values: unknown) => Promise<void>;
}) {
  const [page, turn] = useState(1),
    [section, select] = useState("all"),
    [limit, size] = useState(50),
    [query, search] = useState(""),
    [status, filter] = useState(""),
    [reload, refresh] = useState(0);
  const [result, set] = useState<Result>(),
    [error, report] = useState("");
  useEffect(() => {
    let live = true;
    const timer = setTimeout(() => {
      report("");
      request<Result>("catalog2/list", { page, limit, query, section, status })
        .then((data) => {
          if (live) set(data);
        })
        .catch((e) => {
          if (live) report(errorMessage(e));
        });
    }, 260);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [page, limit, query, section, status, reload, job?.imported]);
  const counts = result?.counts,
    progress = result?.progress;

  return (
    <>
      <div id="catalog2">
        <div className="c2-title">
          <div>
            <span className="c2-kicker">QUẢN LÝ NỘI DUNG / TXT80</span>
            <h1>Nhập truyện 2</h1>
            <p>Kho danh mục trên EC2. Chưa tải TXT hay đăng truyện.</p>
          </div>
          <button
            type="button"
            id="c2Reload"
            onClick={() => refresh(reload + 1)}
          >
            Làm mới
          </button>
        </div>
        <div className="c2-summary" aria-label="Thống kê kho">
          <div>
            <span>Đã lưu metadata</span>
            <strong id="c2Count">{format(counts?.n || 0)}</strong>
          </div>
          <div>
            <span>Có URL bìa</span>
            <strong id="c2Covers">{format(counts?.covers || 0)}</strong>
          </div>
          <div>
            <span>Tiến độ theo trang</span>
            <strong id="c2Progress">
              {(progress?.next_page || 1) -
                1 +
                " / " +
                (progress?.source_pages || 0)}
            </strong>
          </div>
          <div>
            <span>Trạng thái</span>
            <strong id="c2State">{labels[progress?.state || "ready"]}</strong>
          </div>
          <div>
            <span>Tổng dung lượng TXT</span>
            <strong id="c2Size">
              {format(Math.round(counts?.txt_mb || 0)) + " MB"}
            </strong>
            <small id="c2SizeNote">Theo nguồn · Chưa tải</small>
          </div>
        </div>
        <section className="c2-panel" aria-label="Bảng danh mục trên EC2">
          <div className="c2-controls">
            <input
              type="search"
              id="c2Query"
              onChange={(e) => {
                turn(1);
                search(e.target.value);
              }}
              aria-label="Tìm toàn bộ kho"
              placeholder="Tìm tên, tác giả, chữ Hán hoặc mã TXT…"
            />
            <select
              id="c2Section"
              onChange={(e) => {
                turn(1);
                select(e.target.value);
              }}
              aria-label="Thể loại"
            >
              {Object.entries(
                result?.sections || { all: "Tất cả thể loại" },
              ).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
            <select
              id="c2Status"
              onChange={(e) => {
                turn(1);
                filter(e.target.value);
              }}
              aria-label="Tình trạng"
            >
              <option value="">Mọi tình trạng</option>
              <option>Đang ra</option>
              <option>Hoàn thành</option>
              <option>Nguồn ghi: trọn bộ</option>
              <option>Chưa rõ</option>
            </select>
            <select
              id="c2Limit"
              onChange={(e) => {
                turn(1);
                size(+e.target.value);
              }}
              defaultValue="50"
              aria-label="Số hàng"
            >
              <option value="25">25 hàng</option>
              <option value="50">50 hàng</option>
              <option value="100">100 hàng</option>
            </select>
          </div>
          {(() => {
            const latestFail = job?.items?.find((x) => x.outcome === "failed");
            const latestSaved = job?.items?.find(
              (x) => x.outcome === "saved" || x.outcome === "review",
            );
            const hasErr =
              !!error || job?.state === "paused" || (!!latestFail && !job?.busy && (job?.failed || 0) > 0);
            const alertText = error
              ? error
              : job?.busy
                ? (job.title ? job.title + " · " : "") + (job.stage || "Đang nhập…")
                : hasErr && latestFail
                  ? `Lỗi nhập ${latestFail.source_id}: ${latestFail.note || job?.stage || "Không rõ nguyên nhân"}`
                  : hasErr
                    ? job?.stage || "Đã xảy ra lỗi"
                    : latestSaved && job?.state === "finished"
                      ? `Đã nhập xong: ${latestSaved.title} (${format(latestSaved.chapters)} chương)`
                      : job?.stage && job.stage !== "Sẵn sàng"
                        ? job.stage
                        : "";
            return (
              <div className="c2-status-bar">
                <p id="c2Message" className="c2-message" role="status">
                  {result
                    ? format(result.total) +
                      " truyện · " +
                      format(result.synopses?.saved || 0) +
                      " giới thiệu"
                    : "Đang đọc danh mục…"}
                </p>
                {alertText && (
                  <div
                    className={
                      "c2-alert" +
                      (hasErr
                        ? " is-error"
                        : job?.busy
                          ? " is-running"
                          : "")
                    }
                    role="alert"
                  >
                    <span>{alertText}</span>
                    {job?.state === "paused" && (
                      <button
                        type="button"
                        className="c2-alert-btn"
                        onClick={() => void command("resume", {})}
                      >
                        Thử lại
                      </button>
                    )}
                  </div>
                )}
              </div>
            );
          })()}
          <div
            className="c2-scroller"
            tabIndex={0}
            aria-label="Danh sách truyện"
          >
            <table className="c2-table">
              <thead>
                <tr>
                  <th scope="col">Bìa</th>
                  <th scope="col">Tên truyện</th>
                  <th scope="col">Tác giả</th>
                  <th scope="col">Thể loại</th>
                  <th scope="col">Tình trạng</th>
                  <th scope="col">Dung lượng</th>
                  <th scope="col">Ngày nguồn</th>
                  <th scope="col">Thư viện</th>
                </tr>
              </thead>
              <tbody id="c2Rows">
                {result?.items.map((b) => (
                  <tr key={b.source_id}>
                    <td className="c2-thumb">
                      {/^https:\/\/(img|www)\.txt80\.cc\//.test(
                        b.cover_url,
                      ) && (
                        <img
                          src={b.cover_url}
                          loading="lazy"
                          referrerPolicy="no-referrer"
                          alt=""
                        />
                      )}
                    </td>
                    <td className="c2-book">
                      <a
                        href={
                          /^https:\/\/(www\.)?txt80\.cc\//.test(b.source_url)
                            ? b.source_url
                            : undefined
                        }
                        target="_blank"
                        rel="noreferrer"
                      >
                        {b.title}
                      </a>
                      <small>{b.original_title}</small>
                    </td>
                    <td className="c2-author">{b.author}</td>
                    <td>{result.sections[b.section]}</td>
                    <td>
                      <span className="c2-badge">{b.status}</span>
                    </td>
                    <td>{b.file_size}</td>
                    <td>{b.source_date}</td>
                    <td>
                      {b.story ? (
                        <a href={"/truyen/" + b.story}>Đã lưu</a>
                      ) : (
                        <button
                          type="button"
                          className="primary"
                          disabled={job?.busy}
                          onClick={() => {
                            void command("start", {
                              links: b.source_url,
                              rights: true,
                              priority: true,
                            });
                          }}
                        >
                          {job?.busy && job.title === b.source_id
                            ? "Đang nhập…"
                            : "Nhập truyện"}
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="c2-controls c2-pager">
            <span id="c2PageInfo">
              {(result?.page || 1) + " / " + (result?.pages || 1)}
            </span>
            <button
              id="c2Prev"
              type="button"
              disabled={page <= 1}
              onClick={() => turn(page - 1)}
            >
              Trước
            </button>
            <button
              id="c2Next"
              type="button"
              disabled={!result || page >= result.pages}
              onClick={() => turn(page + 1)}
            >
              Sau
            </button>
          </div>
        </section>
      </div>
    </>
  );
}
