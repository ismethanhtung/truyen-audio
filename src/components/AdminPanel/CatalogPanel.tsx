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
  chapters?: number;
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
  onChanged,
}: {
  job?: Job;
  command: (action: string, values: unknown) => Promise<void>;
  onChanged?: () => void;
}) {
  const [page, turn] = useState(1);
  const [provider, setProvider] = useState("all");
  const [section, select] = useState("all");
  const [limit, size] = useState(50);
  const [query, search] = useState("");
  const [status, filter] = useState("");
  const [reload, refresh] = useState(0);
  const [result, set] = useState<Result>();
  const [error, report] = useState("");
  const [notice, setNotice] = useState("");
  const [deletingId, setDeletingId] = useState<number | null>(null);
  const [updatingId, setUpdatingId] = useState<number | null>(null);
  const [updatingAll, setUpdatingAll] = useState(false);
  const [selected, setSelected] = useState<Record<string, string>>({});

  const pendingOnPage = (result?.items || []).filter((b) => !b.story);
  const selectedUrls = Object.values(selected);
  const allPageSelected =
    pendingOnPage.length > 0 &&
    pendingOnPage.every((b) => Boolean(selected[b.source_id]));

  function toggleOne(b: Row) {
    setSelected((prev) => {
      const next = { ...prev };
      if (next[b.source_id]) delete next[b.source_id];
      else next[b.source_id] = b.source_url;
      return next;
    });
  }

  function toggleAllPage() {
    setSelected((prev) => {
      const next = { ...prev };
      if (allPageSelected) {
        for (const b of pendingOnPage) delete next[b.source_id];
      } else {
        for (const b of pendingOnPage) next[b.source_id] = b.source_url;
      }
      return next;
    });
  }

  async function importSelected() {
    if (selectedUrls.length === 0) return;
    const links = selectedUrls.slice(0, 200).join("\n");
    setSelected({});
    await command("start", { links, rights: true, priority: true });
  }

  useEffect(() => {
    let live = true;
    const timer = setTimeout(() => {
      report("");
      request<Result>("catalog2/list", {
        page,
        limit,
        query,
        section,
        status,
        filter: provider,
      })
        .then((data) => {
          if (live) set(data);
        })
        .catch((e) => {
          if (live) report(errorMessage(e));
        });
    }, 220);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [page, limit, query, provider, section, status, reload, job?.imported]);

  async function handleUpdate(b: Row) {
    if (!b.story) return;
    setUpdatingId(b.story);
    report("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("update", { id: b.story });
      setNotice(`${b.title}: ${res.message}`);
      refresh((n) => n + 1);
      onChanged?.();
    } catch (e) {
      report(errorMessage(e));
    } finally {
      setUpdatingId(null);
    }
  }

  async function handleUpdateOngoing() {
    setUpdatingAll(true);
    report("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("update/ongoing", {});
      setNotice(res.message);
      refresh((n) => n + 1);
      onChanged?.();
    } catch (e) {
      report(errorMessage(e));
    } finally {
      setUpdatingAll(false);
    }
  }

  async function handleDelete(b: Row) {
    if (!b.story) return;
    if (
      !confirm(
        `Xóa sạch truyện "${b.title}" (bao gồm toàn bộ chương, ảnh bìa và tệp đính kèm)? Kho nguồn vẫn giữ metadata để nhập lại sau.`,
      )
    ) {
      return;
    }
    setDeletingId(b.story);
    report("");
    try {
      await request("delete", { id: b.story });
      refresh((n) => n + 1);
      onChanged?.();
    } catch (e) {
      report(errorMessage(e));
    } finally {
      setDeletingId(null);
    }
  }

  const counts = result?.counts;
  const progress = result?.progress;
  const latestFail = job?.items?.find((x) => x.outcome === "failed");
  const latestSaved = job?.items?.find(
    (x) => x.outcome === "saved" || x.outcome === "review",
  );
  const hasErr =
    !!error ||
    job?.state === "paused" ||
    (!!latestFail && !job?.busy && (job?.failed || 0) > 0);
  const alertText = error
    ? error
    : notice
      ? notice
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
    <div id="catalog2" className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">QUẢN LÝ TRUYỆN / TXT80</span>
          <h1>Kho nguồn truyện</h1>
          <p>
            Nhấp tên tiếng Việt để mở truyện · Nhấp chữ Hán để mở nguồn TXT80 ·
            Nhấp tác giả để lọc nhanh.
          </p>
        </div>
        <div className="c2-head-actions">
          <button
            type="button"
            disabled={updatingAll}
            onClick={() => void handleUpdateOngoing()}
            title="Kiểm tra nhanh và cập nhật chương mới cho tất cả truyện đang ra"
          >
            {updatingAll ? "Đang kiểm tra…" : "↻ Cập nhật đang ra"}
          </button>
          <button
            type="button"
            id="c2Reload"
            onClick={() => refresh((n) => n + 1)}
          >
            Làm mới
          </button>
        </div>
      </div>

      <div className="c2-summary" aria-label="Thống kê kho">
        <div>
          <span>Metadata đã lưu</span>
          <strong id="c2Count">{format(counts?.n || 0)}</strong>
        </div>
        <div>
          <span>Có URL bìa</span>
          <strong id="c2Covers">{format(counts?.covers || 0)}</strong>
        </div>
        <div>
          <span>Tiến độ trang</span>
          <strong id="c2Progress">
            {(progress?.next_page || 1) - 1 + " / " + (progress?.source_pages || 0)}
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
        </div>
      </div>

      <section className="ht-card c2-panel" aria-label="Bảng danh mục trên EC2">
        <div className="c2-controls">
          <input
            type="search"
            id="c2Query"
            value={query}
            onChange={(e) => {
              turn(1);
              search(e.target.value);
            }}
            aria-label="Tìm toàn bộ kho"
            placeholder="Tìm tên, tác giả, chữ Hán hoặc mã TXT…"
          />
          {query && (
            <button
              type="button"
              onClick={() => {
                turn(1);
                search("");
              }}
            >
              Xóa lọc
            </button>
          )}
          <select
            id="c2Provider"
            value={provider}
            onChange={(e) => {
              turn(1);
              setProvider(e.target.value);
            }}
            aria-label="Nguồn"
          >
            <option value="all">Mọi nguồn</option>
            <option value="txt80">TXT80</option>
            <option value="txt520">TXT520</option>
            <option value="zxcs">ZXCS</option>
            <option value="tadu">Tadu</option>
            <option value="ptwxz">PTWXZ</option>
          </select>
          <select
            id="c2Section"
            value={section}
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
            value={status}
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
            value={limit}
            onChange={(e) => {
              turn(1);
              size(+e.target.value);
            }}
            aria-label="Số hàng"
          >
            <option value="25">25 hàng</option>
            <option value="50">50 hàng</option>
            <option value="100">100 hàng</option>
          </select>
          {selectedUrls.length > 0 && (
            <button
              type="button"
              className="primary"
              disabled={job?.busy}
              onClick={() => void importSelected()}
            >
              Nhập {selectedUrls.length} truyện đã chọn
            </button>
          )}
        </div>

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
                "ht-alert" +
                (hasErr
                  ? " is-error"
                  : job?.busy
                    ? " is-running"
                    : " is-success")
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

        <div className="c2-scroller" tabIndex={0} aria-label="Danh sách truyện">
          <table className="c2-table">
            <thead>
              <tr>
                <th scope="col" className="col-check">
                  <input
                    type="checkbox"
                    checked={allPageSelected}
                    disabled={pendingOnPage.length === 0}
                    onChange={toggleAllPage}
                    aria-label="Chọn tất cả truyện chưa nhập trên trang"
                  />
                </th>
                <th scope="col" className="col-thumb">Bìa</th>
                <th scope="col" className="col-title">Tên truyện (Việt / Hán)</th>
                <th scope="col" className="col-author">Tác giả</th>
                <th scope="col" className="col-section">Thể loại</th>
                <th scope="col" className="col-status">Tình trạng</th>
                <th scope="col" className="col-size">Dung lượng</th>
                <th scope="col" className="col-date">Ngày</th>
                <th scope="col" className="col-action">Thao tác</th>
              </tr>
            </thead>
            <tbody id="c2Rows">
              {result?.items.map((b) => {
                const sourceHref = /^https:\/\/(www\.)?txt80\.cc\//.test(
                  b.source_url,
                )
                  ? b.source_url
                  : undefined;
                const localHref = b.story
                  ? "/truyen/" + b.story
                  : "/truyen/" + b.source_id;
                return (
                  <tr key={b.source_id}>
                    <td className="col-check">
                      {!b.story && (
                        <input
                          type="checkbox"
                          checked={Boolean(selected[b.source_id])}
                          onChange={() => toggleOne(b)}
                          aria-label={"Chọn " + b.title}
                        />
                      )}
                    </td>
                    <td className="c2-thumb">
                      {/^https:\/\/(img\.txt80\.cc|www\.txt80\.cc|img-tailor\.11222\.cn|www\.zxcs\.click|media3\.tadu\.com)\//.test(b.cover_url) ? (
                        <img
                          src={b.cover_url}
                          loading="lazy"
                          referrerPolicy="no-referrer"
                          alt=""
                        />
                      ) : (
                        <span className="c2-thumb-empty" />
                      )}
                    </td>
                    <td className="c2-book">
                      <div className="c2-title-line">
                        <a
                          className="c2-title-vi"
                          href={localHref}
                          target="_blank"
                          rel="noreferrer"
                          title={b.title}
                        >
                          {b.title}
                        </a>
                        {b.original_title && (
                          <a
                            className="c2-title-zh"
                            href={sourceHref}
                            target="_blank"
                            rel="noreferrer"
                            title={"Mở nguồn gốc: " + b.original_title}
                          >
                            {b.original_title}
                          </a>
                        )}
                      </div>
                    </td>
                    <td className="c2-author">
                      <button
                        type="button"
                        className="c2-author-btn"
                        title={"Lọc theo tác giả: " + b.author}
                        onClick={() => {
                          turn(1);
                          search(b.author);
                        }}
                      >
                        {b.author}
                      </button>
                    </td>
                    <td className="c2-cell-nowrap" title={result.sections[b.section]}>
                      {result.sections[b.section]}
                    </td>
                    <td className="c2-cell-nowrap">
                      <span className="ht-badge" title={b.status}>
                        {b.status}
                      </span>
                    </td>
                    <td className="c2-cell-nowrap ht-num">{b.file_size}</td>
                    <td className="c2-cell-nowrap ht-muted">{b.source_date}</td>
                    <td className="c2-actions-cell">
                      {b.story ? (
                        <div className="c2-row-btns">
                          <a
                            className="ht-link-pill"
                            href={"/truyen/" + b.story}
                            target="_blank"
                            rel="noreferrer"
                            title="Mở trang truyện"
                          >
                            {b.chapters ? format(b.chapters) + " ch." : "Đã lưu"}
                          </a>
                          <button
                            type="button"
                            className="ht-icon-btn"
                            disabled={updatingId === b.story}
                            title="Cập nhật chương mới / sửa lỗi (chỉ ghi gói R2 thay đổi)"
                            onClick={() => void handleUpdate(b)}
                          >
                            {updatingId === b.story ? "…" : "↻"}
                          </button>
                          <button
                            type="button"
                            className="ht-icon-btn is-danger"
                            disabled={deletingId === b.story}
                            title="Xóa sạch truyện (giữ lại metadata trên kho nguồn)"
                            onClick={() => void handleDelete(b)}
                          >
                            {deletingId === b.story ? "…" : "✕"}
                          </button>
                        </div>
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
                            : "Nhập"}
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>

        <div className="c2-controls c2-pager">
          <span id="c2PageInfo">
            Trang {(result?.page || 1) + " / " + (result?.pages || 1)}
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
  );
}
