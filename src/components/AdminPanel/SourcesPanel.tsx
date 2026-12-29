import { useEffect, useRef, useState } from "react";
import { request, errorMessage } from "./client";
import { format } from "../../lib/api";

type SourceItem = {
  id: string;
  name: string;
  host: string;
  kind?: string;
  note?: string;
  enabled: boolean;
  pull_supported?: boolean;
  crawl_supported?: boolean;
  done?: boolean;
  default_health?: string;
  estimated_total?: number;
  catalog_count: number;
  mirrors_count?: number;
  active_mirrors?: number;
  dead_mirrors?: number;
  with_author?: number;
  with_genre?: number;
  with_chapters?: number;
  with_words?: number;
  with_views?: number;
  with_likes?: number;
  with_toc?: number;
  crawl_job?: {
    state: string;
    next_page: number;
    inserted: number;
    note: string;
  };
  delta_job?: {
    state: string;
    next_page: number;
    inserted: number;
    note: string;
    updated_at?: number;
  };
};

type DeltaAllStatus = {
  state: string;
  running?: boolean;
  next_page?: number;
  inserted?: number;
  note?: string;
  updated_at?: number;
};

// Known parser capabilities for quick at-a-glance visibility
const CAPABILITIES: Record<
  string,
  {
    author: boolean;
    genre: boolean;
    chaptersAtCrawl: "est" | "lazy";
    words: boolean;
    views: boolean;
    likes: boolean;
    stream: "ok" | "vip";
  }
> = {
  qimao: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  ptwxz: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  tadu: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  shuhaige: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  uukanshu: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: true,
    likes: false,
    stream: "ok",
  },
  twkan: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  trxs: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  quanben: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  czbooks: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: false,
    views: true,
    likes: true,
    stream: "ok",
  },
  biquge365: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  sto55: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  ihuaben: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: true,
    likes: false,
    stream: "ok",
  },
  hjwzw: {
    author: false,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  shucang: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  ttshu8: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: true,
    likes: true,
    stream: "ok",
  },
  quanben5: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  qb5: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  "3ywx": {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  gutenberg: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: true,
    likes: false,
    stream: "ok",
  },
  zhwikisource: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  viwikisource: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  ctext: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
  "17k": {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: true,
    views: false,
    likes: false,
    stream: "ok",
  },
  jjwxc: {
    author: true,
    genre: true,
    chaptersAtCrawl: "lazy",
    words: false,
    views: false,
    likes: false,
    stream: "vip",
  },
  zongheng: {
    author: true,
    genre: true,
    chaptersAtCrawl: "est",
    words: false,
    views: false,
    likes: false,
    stream: "ok",
  },
};

function pctBadge(
  count: number,
  total: number,
  fallbackOk: boolean,
  lazyLabel?: string,
) {
  if (total === 0) {
    return (
      <span style={{ fontSize: 12, color: fallbackOk ? "#0e7a48" : "#6b7280" }}>
        {lazyLabel || (fallbackOk ? "✓ Hỗ trợ" : "—")}
      </span>
    );
  }
  const pct = Math.round((count / total) * 100);
  const color = pct >= 70 ? "#0e7a48" : pct > 0 ? "#b45309" : "#9ca3af";
  return (
    <span
      style={{ fontSize: 12, fontWeight: 600, color }}
      title={`${format(count)} / ${format(total)} truyện`}
    >
      {pct > 0 ? `✓ ${pct}%` : lazyLabel || "0%"}
    </span>
  );
}

export function SourcesPanel({
  onNavigate,
}: {
  onNavigate: (tab: string) => void;
}) {
  const [sources, setSources] = useState<SourceItem[]>(() => {
    try {
      const raw = sessionStorage.getItem("thongtha_admin_sources_v1");
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed) && parsed.length > 0) return parsed;
      }
    } catch {
      // ignore storage errors
    }
    return [];
  });
  const [loading, setLoading] = useState(() => {
    try {
      const raw = sessionStorage.getItem("thongtha_admin_sources_v1");
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed) && parsed.length > 0) return false;
      }
    } catch {
      // ignore
    }
    return true;
  });
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busyKey, setBusyKey] = useState("");
  const [showPurgeBox, setShowPurgeBox] = useState(false);
  const [purgeConfirm, setPurgeConfirm] = useState("");
  const [embedInput, setEmbedInput] = useState("");
  const [embeddedBook, setEmbeddedBook] = useState<{
    novelId: number;
    title: string;
    provider: string;
    chapters: number;
    url: string;
  } | null>(null);
  const [deltaStatus, setDeltaStatus] = useState<DeltaAllStatus | null>(null);

  const inFlightRef = useRef(false);
  const load = (silent = false) => {
    if (silent && inFlightRef.current) return;
    inFlightRef.current = true;
    if (!silent) setLoading(true);
    setError("");
    Promise.all([
      request<SourceItem[]>("sources"),
      request<DeltaAllStatus>("sources/delta-status").catch(() => null),
    ])
      .then(([next, dStatus]) => {
        setSources(next);
        if (dStatus) setDeltaStatus(dStatus);
        try {
          sessionStorage.setItem(
            "thongtha_admin_sources_v1",
            JSON.stringify(next),
          );
        } catch {
          // ignore storage quota errors
        }
      })
      .catch((e) => setError(errorMessage(e)))
      .finally(() => {
        inFlightRef.current = false;
        if (!silent) setLoading(false);
      });
  };

  useEffect(() => {
    load(sources.length > 0);
  }, []);

  const anyRunning =
    sources.some((s) => s.crawl_job?.state === "running") ||
    Boolean(deltaStatus?.running);
  useEffect(() => {
    if (!anyRunning) return;
    const t = window.setInterval(() => load(true), 3000);
    return () => clearInterval(t);
  }, [anyRunning]);

  async function runSourceAction(
    sourceId: string,
    action: "fetch-new" | "crawl/start" | "crawl/stop",
  ) {
    const key = sourceId + ":" + action;
    setBusyKey(key);
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("sources/" + action, {
        section: sourceId,
      });
      setNotice(res.message);
      load(true);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusyKey("");
    }
  }

  async function handleDeltaAll() {
    if (busyKey) return;
    setBusyKey("delta-all");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("sources/delta-all", {});
      setNotice(res.message);
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyKey("");
    }
  }

  async function handleCrawlAll(stop = false) {
    if (busyKey) return;
    setBusyKey(stop ? "stop-all" : "start-all");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>(
        stop ? "sources/crawl/stop-all" : "sources/crawl/start-all",
        {},
      );
      setNotice(res.message);
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyKey("");
    }
  }

  async function handlePurgeAll(e: React.FormEvent) {
    e.preventDefault();
    if (purgeConfirm.trim() !== "DELETE" || busyKey) return;
    setBusyKey("purge-all");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("sources/purge-all", {
        confirm: "DELETE",
      });
      setNotice(res.message);
      setPurgeConfirm("");
      setShowPurgeBox(false);
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyKey("");
    }
  }

  async function handleEmbed(e: React.FormEvent) {
    e.preventDefault();
    if (!embedInput.trim() || busyKey) return;
    setBusyKey("embed");
    setError("");
    setNotice("");
    setEmbeddedBook(null);
    try {
      const res = await request<{
        novelId: number;
        title: string;
        provider: string;
        chapters: number;
        existed?: boolean;
        url: string;
      }>("sources/embed", { links: embedInput.trim() });
      setEmbeddedBook(res);
      setNotice(
        `${res.existed ? "Đã có sẵn" : "Đã thêm"}: ${res.title} (${res.provider} · ${format(res.chapters)} ch.).`,
      );
      setEmbedInput("");
      load(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusyKey("");
    }
  }

  const liveSources = sources.filter((s) => s.enabled);
  const archivedSources = sources.filter((s) => !s.enabled);
  const totalMirrors = liveSources.reduce(
    (acc, s) => acc + Number(s.mirrors_count || 0),
    0,
  );
  const totalOpenPotential = liveSources
    .filter((s) => s.pull_supported)
    .reduce((acc, s) => acc + Number(s.estimated_total || 0), 0);

  return (
    <div className="ht-page">
      {/* Compact Header */}
      <div className="ht-page-head" style={{ marginBottom: 12 }}>
        <div>
          <span className="ht-kicker">ZERO-STORAGE · LẬP CHỈ MỤC DỮ KIỆN</span>
          <h1 style={{ fontSize: 21, margin: "2px 0 4px" }}>
            Quản lý nguồn ({liveSources.length} nguồn · {format(totalMirrors)}{" "}
            đã lưu / ~{format(totalOpenPotential)} ước tính từ nguồn mở)
          </h1>
          <p style={{ fontSize: 13 }}>
            Chỉ lưu dữ kiện thuần chữ (tên, tác giả, thể loại, mục lục), tự động
            lọc Chủ quyền / 18+ / Quân sự / Đam mỹ.
          </p>
        </div>
        <div
          style={{
            display: "flex",
            gap: 6,
            flexWrap: "wrap",
            alignItems: "center",
          }}
        >
          <button
            type="button"
            className="primary"
            onClick={() => void handleDeltaAll()}
            disabled={busyKey !== "" || Boolean(deltaStatus?.running)}
            title="Quét biên tự dừng (Early-Stop) + Sitemap đuôi để lấy truyện mới & cập nhật số chương mới trong vài chục giây mà không cần cào lại toàn kho"
          >
            {busyKey === "delta-all" || deltaStatus?.running
              ? "🔄 Đang cập nhật mới…"
              : "🔄 Cập nhật mới tất cả"}
          </button>
          <button
            type="button"
            onClick={() => void handleCrawlAll(false)}
            disabled={busyKey !== ""}
          >
            {busyKey === "start-all" ? "Đang bật…" : "▶ Cào tất cả"}
          </button>
          {anyRunning && (
            <button
              type="button"
              className="ht-btn-danger"
              onClick={() => void handleCrawlAll(true)}
              disabled={busyKey !== ""}
            >
              {busyKey === "stop-all" ? "Đang dừng…" : "■ Dừng tất cả"}
            </button>
          )}
          <button type="button" onClick={() => onNavigate("compliance")}>
            Bộ lọc &amp; Blacklist
          </button>
          <button type="button" onClick={() => load()} disabled={loading}>
            ↻ Làm mới
          </button>
          <button
            type="button"
            className="ht-btn-danger"
            onClick={() => {
              setShowPurgeBox((v) => !v);
              setPurgeConfirm("");
            }}
            disabled={busyKey !== ""}
          >
            🗑 Xóa sạch kho
          </button>
        </div>
      </div>

      {/* Danger Zone: Purge All Novels with DELETE Confirmation */}
      {showPurgeBox && (
        <form
          onSubmit={(e) => void handlePurgeAll(e)}
          className="ht-card"
          style={{
            padding: "12px 14px",
            marginBottom: 12,
            border: "1px solid #fca5a5",
            background: "#fef2f2",
            display: "flex",
            flexDirection: "column",
            gap: 8,
          }}
        >
          <div style={{ fontSize: 13, color: "#991b1b", fontWeight: 600 }}>
            ⚠ CẢNH BÁO: Thao tác này sẽ DỪNG toàn bộ trình cào và XÓA SẠCH lập
            tức tất cả đầu truyện, liên kết nguồn và mục lục (kể cả hàng trăm
            nghìn truyện). Tài khoản người dùng, danh sách đen bản quyền và bộ
            lọc từ khóa được giữ nguyên DELETE.
          </div>
          <div
            style={{
              display: "flex",
              gap: 8,
              alignItems: "center",
              flexWrap: "wrap",
            }}
          >
            <input
              type="text"
              value={purgeConfirm}
              onChange={(e) => setPurgeConfirm(e.target.value)}
              placeholder="Nhập chính xác DELETE để xác nhận"
              autoComplete="off"
              style={{
                width: 260,
                padding: "6px 10px",
                fontSize: 13,
                borderRadius: 6,
                border: "1px solid #f87171",
                background: "#fff",
              }}
            />
            <button
              type="submit"
              className="ht-btn-danger"
              disabled={purgeConfirm.trim() !== "DELETE" || busyKey !== ""}
              style={{ padding: "6px 12px", fontSize: 13 }}
            >
              {busyKey === "purge-all" ? "Đang xóa sạch…" : "Xác nhận xóa sạch"}
            </button>
            <button
              type="button"
              onClick={() => {
                setShowPurgeBox(false);
                setPurgeConfirm("");
              }}
              style={{ padding: "6px 10px", fontSize: 13 }}
            >
              Hủy
            </button>
          </div>
        </form>
      )}

      {/* Compact 1-line Admin Embed Bar */}
      <form
        onSubmit={(e) => void handleEmbed(e)}
        className="ht-card"
        style={{
          padding: "10px 14px",
          marginBottom: 12,
          display: "flex",
          gap: 8,
          alignItems: "center",
          flexWrap: "wrap",
        }}
      >
        <strong style={{ fontSize: 13, whiteSpace: "nowrap" }}>
          ＋ Nhúng nhanh (Admin):
        </strong>
        <input
          type="url"
          value={embedInput}
          onChange={(e) => setEmbedInput(e.target.value)}
          placeholder="Dán link Qimao, PTWXZ, Tadu, TWKan, UUkanshu, Shuhaige, TRXS, Quanben, CZBooks..."
          style={{
            flex: "1 1 300px",
            padding: "6px 10px",
            fontSize: 13,
            borderRadius: 6,
            border: "1px solid #d6d3cd",
            background: "#fff",
          }}
        />
        <button
          type="submit"
          className="primary"
          style={{ padding: "6px 12px", fontSize: 13 }}
          disabled={!embedInput.trim() || busyKey !== ""}
        >
          {busyKey === "embed" ? "Đang lấy…" : "Thêm"}
        </button>
        {embeddedBook && (
          <a
            href={embeddedBook.url}
            target="_blank"
            rel="noreferrer"
            style={{
              fontSize: 12.5,
              color: "#1f5e4d",
              fontWeight: 600,
              textDecoration: "underline",
            }}
          >
            Mở {embeddedBook.title} →
          </a>
        )}
      </form>

      {deltaStatus?.note && (
        <div
          className="ht-card"
          style={{
            marginBottom: 10,
            padding: "8px 12px",
            fontSize: 12.5,
            background: deltaStatus.running ? "#eff6ff" : "#f8fafc",
            border: deltaStatus.running
              ? "1px solid #93c5fd"
              : "1px solid #e2e8f0",
            color: "#1e3a8a",
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            gap: 8,
            flexWrap: "wrap",
          }}
        >
          <span>
            <strong>Smart Delta Sync:</strong> {deltaStatus.note}
          </span>
          <span style={{ fontSize: 11.5, color: "#64748b" }}>
            Tự động 2 tầng: 12 nguồn nhanh mỗi 20p · đủ 15 nguồn mỗi 60p (Early-Stop + Sitemap đuôi)
          </span>
        </div>
      )}

      {error && (
        <div
          className="ht-alert is-error"
          style={{ marginBottom: 10, padding: "8px 12px", fontSize: 13 }}
        >
          {error}
        </div>
      )}
      {notice && (
        <div
          className="ht-alert is-success"
          style={{ marginBottom: 10, padding: "8px 12px", fontSize: 13 }}
        >
          {notice}
        </div>
      )}

      {/* Compact Capability & Live Data Table */}
      <section className="ht-card" style={{ padding: 0, overflow: "hidden" }}>
        {loading && sources.length === 0 ? (
          <p className="ht-muted" style={{ padding: 16 }}>
            Đang tải danh sách nguồn…
          </p>
        ) : (
          <div style={{ overflowX: "auto" }}>
            <table
              style={{
                width: "100%",
                borderCollapse: "collapse",
                fontSize: 13,
              }}
            >
              <thead>
                <tr
                  style={{
                    background: "#f8f7f4",
                    borderBottom: "1px solid #e6e3dc",
                    textAlign: "left",
                    fontSize: 11.5,
                    textTransform: "uppercase",
                    color: "#5b616b",
                  }}
                >
                  <th style={{ padding: "9px 12px" }}>Nguồn / Domain</th>
                  <th style={{ padding: "9px 10px", textAlign: "right" }}>
                    Đã lưu / Tiềm năng
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Tác giả
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Thể loại
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Số chương
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Số chữ
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Lượt xem
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Lượt thích
                  </th>
                  <th style={{ padding: "9px 10px", textAlign: "center" }}>
                    Đọc RAM
                  </th>
                  <th style={{ padding: "9px 12px" }}>
                    Tiến độ &amp; Thao tác
                  </th>
                </tr>
              </thead>
              <tbody>
                {liveSources.map((src) => {
                  const crawling = src.crawl_job?.state === "running";
                  const total = Number(src.mirrors_count || 0);
                  const cap = CAPABILITIES[src.id] || {
                    author: true,
                    genre: true,
                    chaptersAtCrawl: "lazy" as const,
                    words: false,
                    views: false,
                    likes: false,
                    stream: "ok" as const,
                  };
                  return (
                    <tr
                      key={src.id}
                      style={{
                        borderBottom: "1px solid #f0ede7",
                        background: crawling ? "#f4fbf7" : undefined,
                      }}
                    >
                      <td style={{ padding: "9px 12px" }}>
                        <div
                          style={{
                            fontWeight: 600,
                            color: "#16181d",
                            display: "flex",
                            alignItems: "center",
                            gap: 6,
                            flexWrap: "wrap",
                          }}
                        >
                          <span>{src.name}</span>
                          <code
                            style={{
                              fontSize: 11,
                              color: "#6b7280",
                              fontWeight: 400,
                            }}
                          >
                            {src.id}
                          </code>
                        </div>
                        <div style={{ fontSize: 11.5, color: "#717680" }}>
                          {src.host}
                        </div>
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "right",
                          whiteSpace: "nowrap",
                        }}
                      >
                        <strong style={{ fontSize: 14 }}>
                          {format(total)}
                        </strong>
                        {src.estimated_total ? (
                          <div style={{ fontSize: 11, color: "#6b7280" }}>
                            / ~{format(src.estimated_total)} ước tính
                            {total > 0 && src.estimated_total > 0
                              ? ` (${Math.round((total / src.estimated_total) * 100)}% so với ước tính)`
                              : ""}
                          </div>
                        ) : null}
                        {src.crawl_job?.next_page ? (
                          <div style={{ fontSize: 10.5, color: "#0e7a48" }}>
                            {format(src.crawl_job.next_page)} trang
                          </div>
                        ) : null}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {pctBadge(src.with_author || 0, total, cap.author)}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {pctBadge(src.with_genre || 0, total, cap.genre)}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {pctBadge(
                          src.with_chapters || 0,
                          total,
                          cap.chaptersAtCrawl === "est",
                          cap.chaptersAtCrawl === "est"
                            ? "Từ chương cuối"
                            : "⏳ Tải khi mở",
                        )}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {cap.words ? (
                          pctBadge(src.with_words || 0, total, true, "—")
                        ) : (
                          <span
                            style={{ fontSize: 12, color: "#9ca3af" }}
                            title="Trang danh mục của nguồn này không hiển thị số chữ"
                          >
                            —
                          </span>
                        )}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {cap.views ? (
                          pctBadge(src.with_views || 0, total, true, "—")
                        ) : (
                          <span
                            style={{ fontSize: 12, color: "#9ca3af" }}
                            title="Trang danh mục của nguồn này không hiển thị lượt xem"
                          >
                            —
                          </span>
                        )}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {cap.likes ? (
                          pctBadge(src.with_likes || 0, total, true, "—")
                        ) : (
                          <span
                            style={{ fontSize: 12, color: "#9ca3af" }}
                            title="Trang danh mục của nguồn này không hiển thị lượt thích/sưu tầm"
                          >
                            —
                          </span>
                        )}
                      </td>
                      <td
                        style={{
                          padding: "9px 10px",
                          textAlign: "center",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {cap.stream === "ok" ? (
                          <span
                            style={{
                              fontSize: 12,
                              color: "#0e7a48",
                              fontWeight: 600,
                            }}
                          >
                            ✓ Mở
                          </span>
                        ) : (
                          <span
                            style={{
                              fontSize: 12,
                              color: "#b45309",
                              fontWeight: 600,
                            }}
                          >
                            ⚠ VIP (Free đầu)
                          </span>
                        )}
                      </td>
                      <td style={{ padding: "9px 12px" }}>
                        <div
                          style={{
                            display: "flex",
                            gap: 6,
                            alignItems: "center",
                            flexWrap: "wrap",
                          }}
                        >
                          {src.crawl_supported &&
                            (crawling ? (
                              <button
                                type="button"
                                className="ht-btn-danger"
                                style={{ padding: "4px 9px", fontSize: 12 }}
                                disabled={busyKey !== ""}
                                onClick={() =>
                                  void runSourceAction(src.id, "crawl/stop")
                                }
                              >
                                ⏸ Dừng
                              </button>
                            ) : (
                              <button
                                type="button"
                                className="primary"
                                style={{ padding: "4px 9px", fontSize: 12 }}
                                disabled={busyKey !== ""}
                                onClick={() =>
                                  void runSourceAction(src.id, "crawl/start")
                                }
                              >
                                ▶ Cào
                              </button>
                            ))}
                          {src.crawl_supported && (
                            <button
                              type="button"
                              style={{ padding: "4px 8px", fontSize: 12 }}
                              disabled={busyKey !== ""}
                              title="Cập nhật nhanh truyện mới & chương mới của nguồn này (Early-Stop khi chạm mốc cũ)"
                              onClick={() =>
                                void runSourceAction(src.id, "fetch-new")
                              }
                            >
                              {busyKey === src.id + ":fetch-new"
                                ? "…"
                                : "🔄 Mới"}
                            </button>
                          )}
                          {!src.crawl_supported && (
                            <span style={{ fontSize: 11.5, color: "#888" }}>
                              Chỉ nhúng link
                            </span>
                          )}
                        </div>
                        {src.crawl_job?.state === "partial" && (
                          <strong style={{ color: "#965a0a" }}>Chưa xác minh hết danh mục</strong>
                        )}
                        {src.crawl_job?.note && (
                          <div
                            style={{
                              fontSize: 11.5,
                              marginTop: 4,
                              color: crawling ? "#0e7a48" : "#6b7280",
                            }}
                          >
                            {src.crawl_job.note}
                          </div>
                        )}
                        {src.delta_job?.note && (
                          <div
                            style={{
                              fontSize: 11,
                              marginTop: 3,
                              color: "#2563eb",
                            }}
                          >
                            🔄 {src.delta_job.note}
                          </div>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </section>

      {/* Collapsible Archived / Disabled Sources */}
      {archivedSources.length > 0 && (
        <details
          className="ht-card"
          style={{ marginTop: 14, padding: "10px 14px" }}
        >
          <summary
            style={{
              cursor: "pointer",
              fontWeight: 600,
              fontSize: 13.5,
              color: "#4b515b",
            }}
          >
            Nguồn đã tắt / Chặn bot / Nguồn chết ({archivedSources.length}{" "}
            nguồn)
          </summary>
          <div style={{ overflowX: "auto", marginTop: 10 }}>
            <table
              style={{
                width: "100%",
                borderCollapse: "collapse",
                fontSize: 12.5,
              }}
            >
              <thead>
                <tr
                  style={{
                    borderBottom: "1px solid #e6e3dc",
                    textAlign: "left",
                    color: "#6b7280",
                  }}
                >
                  <th style={{ padding: "6px 8px" }}>Nguồn</th>
                  <th style={{ padding: "6px 8px" }}>Domain</th>
                  <th style={{ padding: "6px 8px" }}>Trạng thái</th>
                  <th style={{ padding: "6px 8px" }}>Lý do</th>
                </tr>
              </thead>
              <tbody>
                {archivedSources.map((s) => (
                  <tr key={s.id} style={{ borderBottom: "1px solid #f2efe9" }}>
                    <td style={{ padding: "6px 8px", fontWeight: 600 }}>
                      {s.name}
                    </td>
                    <td style={{ padding: "6px 8px", color: "#666" }}>
                      {s.host}
                    </td>
                    <td style={{ padding: "6px 8px" }}>
                      {s.default_health || "blocked"}
                    </td>
                    <td style={{ padding: "6px 8px", color: "#666" }}>
                      {s.note}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </details>
      )}
    </div>
  );
}
