import { Fragment, useEffect, useState } from "react";
import { request, type Job, errorMessage } from "./client";
import { format } from "../../lib/api";

type Row = {
  id: number;
  source_id: string;
  provider?: string;
  providers?: string[];
  source_count?: number;
  title: string;
  author: string;
  original_title: string;
  original_author?: string;
  genre?: string;
  section: string;
  status: string;
  cover_url: string;
  source_url: string;
  source_date: string;
  updated_at?: number;
  story?: number;
  legacy_story_id?: number | null;
  txt_source_url?: string;
  chapters?: number;
  word_count?: number;
  source_views?: number;
  source_likes?: number;
  source_popularity?: number;
  rating?: number;
  hot_score?: number;
  read_count?: number;
  created_at?: number;
  has_description?: boolean;
};

type Result = {
  items: Row[];
  page: number;
  pages: number;
  total: number;
  sections: Record<string, string>;
  counts?: {
    n: number;
    covers: number;
    sources?: number;
    ready?: number;
    synopses?: number;
  };
  synopses?: { saved: number };
};

function formatCount(value?: number) {
  return value == null ? "—" : format(value);
}

const providerLabels: Record<string, string> = {
  ptwxz: "PTWXZ",
  qimao: "Qimao",
  tadu: "Tadu",
  shuhaige: "Shuhaige",
  uukanshu: "UUkanshu",
  twkan: "TWKan",
  xbanxia: "XBanxia",
  trxs: "TRXS",
  quanben: "Quanben",
  czbooks: "CZBooks",
  jjwxc: "JJWXC",
  zongheng: "Zongheng",
  txt80: "TXT80",
  txt520: "TXT520",
  zxcs: "ZXCS",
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
  const [expandedId, setExpandedId] = useState<number | null>(null);
  const [updatingAll, setUpdatingAll] = useState(false);
  const [selected, setSelected] = useState<Record<string, string>>({});

  const pendingOnPage = (result?.items || []).filter((b) => Boolean(b.txt_source_url));
  const selectedUrls = Object.values(selected);
  const showCheckCol = pendingOnPage.length > 0 || selectedUrls.length > 0;
  const allPageSelected =
    pendingOnPage.length > 0 &&
    pendingOnPage.every((b) => Boolean(selected[b.source_id]));

  function toggleOne(b: Row) {
    if (!b.txt_source_url) return;
    const url = b.txt_source_url;
    setSelected((prev) => {
      const next = { ...prev };
      if (next[b.source_id]) delete next[b.source_id];
      else next[b.source_id] = url;
      return next;
    });
  }

  function toggleAllPage() {
    setSelected((prev) => {
      const next = { ...prev };
      if (allPageSelected) {
        for (const b of pendingOnPage) delete next[b.source_id];
      } else {
        for (const b of pendingOnPage) {
          if (b.txt_source_url) next[b.source_id] = b.txt_source_url;
        }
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
    const targetId = b.story || b.id;
    if (!targetId) return;
    setUpdatingId(targetId);
    report("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("update", { id: targetId });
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
    const targetId = b.story || b.id;
    if (!targetId) return;
    if (
      !confirm(
        `Xóa truyện "${b.title}" khỏi kho đa nguồn (bao gồm liên kết nguồn và chương đã lưu nếu có)?`,
      )
    ) {
      return;
    }
    setDeletingId(targetId);
    report("");
    try {
      await request("delete", { id: targetId });
      refresh((n) => n + 1);
      onChanged?.();
    } catch (e) {
      report(errorMessage(e));
    } finally {
      setDeletingId(null);
    }
  }

  const counts = result?.counts;
  const legacyBackend = result !== undefined && counts?.sources == null;
  const synopses = counts?.synopses ?? result?.synopses?.saved;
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
          <span className="ht-kicker">QUẢN LÝ TRUYỆN / ĐA NGUỒN</span>
          <h1>Kho nguồn truyện</h1>
          <p>
            Nhấp tên tiếng Việt để mở truyện · Nhấp chữ Hán để mở trang nguồn
            gốc · Nhấp tác giả để lọc nhanh.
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

      {legacyBackend && (
        <div className="ht-alert is-error" role="alert">
          <span>
            Backend Go tại <code>API_TARGET</code> đang chạy phiên bản cũ, chưa
            trả về <code>counts.sources</code>. Hãy chạy <code>npm run deploy</code>{" "}
            để cập nhật backend Go, sau đó nhấn “Làm mới” để xem thống kê đa nguồn.
          </span>
        </div>
      )}

      <div className="c2-summary" aria-label="Thống kê kho">
        <div>
          <span>Tổng đầu truyện</span>
          <strong id="c2Count">{formatCount(counts?.n)}</strong>
        </div>
        <div>
          <span>Có ảnh bìa</span>
          <strong id="c2Covers">{formatCount(counts?.covers)}</strong>
        </div>
        <div>
          <span>Liên kết nguồn</span>
          <strong id="c2Sources">{formatCount(counts?.sources)}</strong>
        </div>
        <div>
          <span>Sẵn sàng đọc</span>
          <strong id="c2Ready">{formatCount(counts?.ready)}</strong>
        </div>
        <div>
          <span>Có giới thiệu</span>
          <strong id="c2Synopses">{formatCount(synopses)}</strong>
        </div>
      </div>

      <section className="ht-card c2-panel" aria-label="Bảng danh mục đa nguồn">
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
            placeholder="Tìm tên, tác giả, chữ Hán hoặc mã nguồn…"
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
            <option value="qimao">Qimao</option>
            <option value="shuhaige">Shuhaige</option>
            <option value="uukanshu">UUkanshu.cc</option>
            <option value="twkan">TWKan</option>
            <option value="xbanxia">XBanxia</option>
            <option value="trxs">TRXS</option>
            <option value="quanben">Quanben.io</option>
            <option value="czbooks">CZBooks</option>
            <option value="jjwxc">JJWXC</option>
            <option value="zongheng">Zongheng</option>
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
            <option value="all">
              {result?.sections?.all || "Tất cả thể loại"}
            </option>
            {Object.entries(result?.sections || {})
              .filter(([k]) => k !== "all")
              .sort((a, b) => a[1].localeCompare(b[1], "vi"))
              .map(([k, v]) => (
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
              ? formatCount(result.total) +
                " truyện · " +
                formatCount(synopses) +
                " giới thiệu"
              : error ? "Không tải được danh mục." : "Đang đọc danh mục…"}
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
                {showCheckCol && (
                  <th scope="col" className="col-check">
                    <input
                      type="checkbox"
                      checked={allPageSelected}
                      disabled={pendingOnPage.length === 0}
                      onChange={toggleAllPage}
                      aria-label="Chọn tất cả truyện TXT chưa nhập trên trang"
                    />
                  </th>
                )}
                <th scope="col" className="col-thumb">Bìa</th>
                <th scope="col" className="col-title">Tên truyện (Việt / Hán)</th>
                <th scope="col" className="col-author">Tác giả</th>
                <th scope="col" className="col-section">Thể loại</th>
                <th scope="col" className="col-status">Tình trạng</th>
                <th scope="col" className="col-source">Nguồn</th>
                <th scope="col" className="col-date">Cập nhật</th>
                <th scope="col" className="col-action">Thao tác</th>
              </tr>
            </thead>
            <tbody id="c2Rows">
              {result?.items?.map((b) => {
                const novelId = b.story || b.id;
                const sourceHref = /^https?:\/\//.test(b.source_url || "")
                  ? b.source_url
                  : undefined;
                const localHref = "/truyen/" + novelId;
                const genreLabel =
                  b.genre || result.sections?.[b.section] || b.section || "Khác";
                const primaryProv = b.provider || "";
                const provLabel =
                  providerLabels[primaryProv] || primaryProv || "Nội bộ";
                const srcCount = b.source_count || b.providers?.length || 0;
                const provTitle =
                  b.providers && b.providers.length > 0
                    ? b.providers
                        .map((p) => providerLabels[p] || p)
                        .join(", ")
                    : provLabel;
                const hasCover = /^(https:\/\/|\/api\/books\/\d+\/cover$)/.test(
                  b.cover_url || "",
                );
                const isExpanded = expandedId === novelId;
                return (
                  <Fragment key={b.id || b.source_id}>
                  <tr>
                    {showCheckCol && (
                      <td className="col-check">
                        {b.txt_source_url && (
                          <input
                            type="checkbox"
                            checked={Boolean(selected[b.source_id])}
                            onChange={() => toggleOne(b)}
                            aria-label={"Chọn " + b.title}
                          />
                        )}
                      </td>
                    )}
                    <td className="c2-thumb">
                      {hasCover ? (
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
                        {b.original_title &&
                          (sourceHref ? (
                            <a
                              className="c2-title-zh"
                              href={sourceHref}
                              target="_blank"
                              rel="noreferrer"
                              title={"Mở nguồn gốc: " + b.original_title}
                            >
                              {b.original_title}
                            </a>
                          ) : (
                            <span className="c2-title-zh">
                              {b.original_title}
                            </span>
                          ))}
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
                    <td className="c2-cell-nowrap" title={genreLabel}>
                      {genreLabel}
                    </td>
                    <td className="c2-cell-nowrap">
                      <span className="ht-badge" title={b.status}>
                        {b.status}
                      </span>
                    </td>
                    <td className="c2-cell-nowrap" title={provTitle}>
                      <span className="ht-badge">{provLabel}</span>
                      {srcCount > 1 && (
                        <span
                          className="ht-muted"
                          style={{ marginLeft: 4, fontSize: 11 }}
                        >
                          +{srcCount - 1}
                        </span>
                      )}
                    </td>
                    <td className="c2-cell-nowrap ht-muted">{b.source_date}</td>
                    <td className="c2-actions-cell">
                      <div className="c2-row-btns">
                        <a
                          className="ht-link-pill"
                          href={localHref}
                          target="_blank"
                          rel="noreferrer"
                          title="Mở trang truyện"
                        >
                          {b.chapters ? format(b.chapters) + " ch." : "Mở đọc"}
                        </a>
                        <button
                          type="button"
                          className="ht-icon-btn"
                          title="Xem thêm thông tin (số chữ, lượt xem, lượt thích, điểm hot…)"
                          onClick={() =>
                            setExpandedId(isExpanded ? null : novelId)
                          }
                          style={
                            isExpanded
                              ? { background: "#eef2ff", borderColor: "#93c5fd", color: "#1d4ed8", fontWeight: 700 }
                              : { fontWeight: 700, fontFamily: "Georgia, serif" }
                          }
                        >
                          i
                        </button>
                        <button
                          type="button"
                          className="ht-icon-btn"
                          disabled={updatingId === novelId}
                          title="Làm mới mục lục / cập nhật chương mới"
                          onClick={() => void handleUpdate(b)}
                        >
                          {updatingId === novelId ? "…" : "↻"}
                        </button>
                        <button
                          type="button"
                          className="ht-icon-btn is-danger"
                          disabled={deletingId === novelId}
                          title="Xóa truyện khỏi kho đa nguồn"
                          onClick={() => void handleDelete(b)}
                        >
                          {deletingId === novelId ? "…" : "✕"}
                        </button>
                      </div>
                    </td>
                  </tr>
                  {isExpanded && (
                    <tr style={{ background: "#f8fafc" }}>
                      <td
                        colSpan={showCheckCol ? 9 : 8}
                        style={{ padding: "10px 14px", fontSize: 12.5, borderBottom: "1px solid #e2e8f0" }}
                      >
                        <div style={{ display: "flex", flexWrap: "wrap", gap: "8px 20px", alignItems: "center" }}>
                          <span><strong>ID:</strong> #{novelId}</span>
                          <span><strong>Số chương:</strong> {format(Number(b.chapters || 0))}</span>
                          <span><strong>Số chữ:</strong> {Number(b.word_count || 0) > 0 ? format(Number(b.word_count)) : "—"}</span>
                          <span><strong>Lượt xem (nguồn):</strong> {Number(b.source_views || 0) > 0 ? format(Number(b.source_views)) : "—"}</span>
                          <span><strong>Lượt thích (nguồn):</strong> {Number(b.source_likes || 0) > 0 ? format(Number(b.source_likes)) : "—"}</span>
                          <span><strong>Nhân khí (nguồn):</strong> {Number(b.source_popularity || 0) > 0 ? format(Number(b.source_popularity)) : "—"}</span>
                          <span><strong>Điểm đánh giá:</strong> {Number(b.rating || 0) > 0 ? Number(b.rating).toFixed(1) : "—"}</span>
                          <span><strong>Điểm hot:</strong> {Number(b.hot_score || 0) > 0 ? format(Number(b.hot_score)) : "—"}</span>
                          <span><strong>Lượt đọc web:</strong> {format(Number(b.read_count || 0))}</span>
                          {b.original_author && (
                            <span><strong>Tác giả gốc:</strong> {b.original_author}</span>
                          )}
                          <span><strong>Tất cả nguồn ({srcCount}):</strong> {provTitle || "—"}</span>
                        </div>
                      </td>
                    </tr>
                  )}
                  </Fragment>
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
