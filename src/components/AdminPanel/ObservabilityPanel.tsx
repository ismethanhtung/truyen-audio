import { Fragment, useCallback, useEffect, useMemo, useState } from "react";
import { errorMessage, labels, request } from "./client";
import { format } from "../../lib/api";

type TimeRange = "60m" | "24h" | "7d" | "30d";
type SubTab = "traffic" | "metrics" | "traces" | "logs" | "infra";
type ChartMode = "traffic" | "reading" | "latency" | "errors";

type AlertItem = {
  severity: "ok" | "warn" | "crit";
  code: string;
  title: string;
  detail: string;
};

type NameCount = { name: string; count: number };
type KeyCount = { key: string; count: number };

type TSPoint = {
  ts: number;
  label: string;
  pageviews: number;
  unique: number;
  requests: number;
  bots: number;
  chapters: number;
  bookOpens: number;
  searches: number;
  translations: number;
  errors4xx: number;
  errors5xx: number;
  rateLimited: number;
  bytesOut: number;
  avgMs: number;
  p95Ms: number;
};

type RouteRow = {
  route: string;
  requests: number;
  s2xx: number;
  s4xx: number;
  s429: number;
  s451: number;
  s5xx: number;
  errRate: number;
  bytesOut: number;
  avgMs: number;
  p50Ms: number;
  p90Ms: number;
  p95Ms: number;
  p99Ms: number;
  maxMs: number;
  apdex: number;
  lastAt: number;
};

type VitalBucket = { count: number; p50: number; p75: number; p95: number };
type VitalGroup = {
  lcp: VitalBucket;
  fcp: VitalBucket;
  cls: VitalBucket;
  ttfb: VitalBucket;
  inp: VitalBucket;
};

type ProviderRow = {
  provider: string;
  name: string;
  requests: number;
  success: number;
  errors: number;
  vip: number;
  failovers: number;
  successRate: number;
  avgMs: number;
  p95Ms: number;
  maxMs: number;
  tocCalls: number;
  chapterCalls: number;
  metaCalls: number;
  deltaCalls: number;
  lastError: string;
  lastErrAt: number;
  lastOkAt: number;
  dbTotal: number;
  dbActive: number;
  dbVip: number;
  dbDead: number;
};

type NovelLiveRow = {
  id: number;
  title: string;
  author: string;
  genre: string;
  chapters: number;
  sources: number;
  bookOpens: number;
  chapterReads: number;
  lastAt: number;
};

type NovelAllRow = {
  id: number;
  title: string;
  author: string;
  genre: string;
  chapters: number;
  reads: number;
  sources: number;
};

type SearchRow = {
  query: string;
  count: number;
  zeroCount: number;
  avgTotal: number;
  avgMs: number;
  lastAt: number;
};

type ClientErrRow = {
  key: string;
  message: string;
  page: string;
  device: string;
  count: number;
  lastAt: number;
};

type SysSample = {
  ts: number;
  cpuPct: number;
  heapMb: number;
  containerMb: number;
  goroutines: number;
  dbOpenConns: number;
  reqPerMin: number;
  onlineNow: number;
};

type ObsSummary = {
  generatedAt: number;
  range: TimeRange;
  uptimeSec: number;
  alerts: AlertItem[];
  online: {
    now: number;
    active5m: number;
    active15m: number;
    loggedIn: number;
    bots5m: number;
    beaconVerified: number;
    inFlight: number;
    peakInFlight: number;
    byPage: NameCount[];
    byDevice: Record<string, number>;
    byLang: Record<string, number>;
    byCountry: NameCount[];
  };
  totals: {
    rangePageviews: number;
    rangeUnique: number;
    rangeRequests: number;
    rangeBots: number;
    rangeChapters: number;
    rangeBookOpens: number;
    rangeSearches: number;
    rangeTranslations: number;
    rangeErrors4xx: number;
    rangeErrors5xx: number;
    rangeRateLimited: number;
    rangeBytesOut: number;
    rangeMaxP95Ms: number;
    globalApiP95Ms: number;
    globalApiP50Ms: number;
    globalApiAvgMs: number;
    bootRequests: number;
    bootPageviews: number;
    bootChapters: number;
    bootSearches: number;
    bootTranslations: number;
    bootErrors5xx: number;
    bootBytesOut: number;
  };
  series: TSPoint[];
  latencyBuckets: { label: string; count: number }[];
  routes: RouteRow[];
  rum: { mobile: VitalGroup; desktop: VitalGroup };
  providers: ProviderRow[];
  topNovelsLive: NovelLiveRow[];
  topNovelsAll: NovelAllRow[];
  topSearches: SearchRow[];
  zeroSearches: { query: string; zeroCount: number; lastAt: number }[];
  topReferrers: KeyCount[];
  clientErrors: ClientErrRow[];
  users: {
    total: number;
    google: number;
    email: number;
    activeSessions: number;
    dau: number;
    wau: number;
    mau: number;
    shelfSaved: number;
    historyEntries: number;
    accountsEnabled: boolean;
  };
  catalog: {
    novels: number;
    multiSource: number;
    completed: number;
    sources: number;
    tocChapters: number;
    externalRanks: number;
  };
  infra: {
    cpuPct: number;
    procCpuPct: number;
    cpuCores: number;
    load1: number;
    load5: number;
    load15: number;
    hostMemTotal: number;
    hostMemAvail: number;
    cgroupMemUsed: number;
    cgroupFileCache?: number;
    cgroupMemMax: number;
    heapAlloc: number;
    heapInuse: number;
    heapIdle: number;
    stackInuse: number;
    memSys: number;
    nextGC: number;
    numGC: number;
    lastGCPauseMs: number;
    gcCpuPct: number;
    goroutines: number;
    openFDs: number;
    maxFDs: number;
    goVersion: string;
    goos: string;
    diskTotal: number;
    diskFree: number;
    diskUsed: number;
    db: {
      maxOpen: number;
      open: number;
      inUse: number;
      idle: number;
      waitCount: number;
      waitMs: number;
      driver: string;
      dbBytes: number;
      walBytes: number;
      shmBytes: number;
    };
    sysSeries: SysSample[];
  };
  caches: {
    searchMeta: { loaded: boolean; blocks: number; ramMb: number; hanvietIndex: boolean };
    ftsCache: { entries: number; max: number; hits: number; misses: number; hitRate: number };
    homeCache: { ageSec: number; hits: number; stale: number; misses: number; hitRate: number };
    booksCache: { ageSec: number; hits: number; stale: number; misses: number; hitRate: number };
    statsCache: { ageSec: number; hits: number; stale: number; misses: number; hitRate: number };
    tocTitleCache: { entries: number; max: number; hits: number; misses: number; hitRate: number };
  };
  security: {
    rateLimitChecks: number;
    rateLimitBlocks: number;
    activeBuckets: number;
    blocksByKey: Record<string, number>;
    topBlockedIPs: KeyCount[];
    compliance: Record<string, number>;
    takedownPending: number;
    takedownOldestH: number;
    feedbackNew: number;
    zeroStorage: boolean;
    allowStream: boolean;
  };
  jobs: {
    deltaSync?: { state?: string; running?: boolean; note?: string; updated_at?: number; inserted?: number };
    syncJobs?: { job_key: string; state: string; next_page: number; inserted: number; note: string; updated_at: number }[];
  };
};

type ObsSpan = {
  name: string;
  category: string;
  detail?: string;
  startMs: number;
  durationMs: number;
  status: string;
};

type ObsTrace = {
  traceId: string;
  ts: number;
  method: string;
  route: string;
  path: string;
  status: number;
  durationMs: number;
  bytesOut: number;
  clientType: string;
  ipMasked: string;
  country: string;
  device: string;
  uaShort: string;
  error?: string;
  spans?: ObsSpan[];
};

type ObsLog = {
  id: number;
  ts: number;
  level: string;
  source: string;
  traceId?: string;
  message: string;
  meta?: Record<string, unknown>;
};

const fmtBytes = (b?: number) => {
  const n = b || 0;
  if (n >= 1024 ** 3) return (n / 1024 ** 3).toFixed(2) + " GiB";
  if (n >= 1024 ** 2) return (n / 1024 ** 2).toFixed(1) + " MB";
  if (n >= 1024) return (n / 1024).toFixed(1) + " KB";
  return n + " B";
};

const fmtMs = (ms?: number) => {
  const v = ms || 0;
  if (v >= 1000) return (v / 1000).toFixed(2) + "s";
  return v.toFixed(v < 10 ? 1 : 0) + " ms";
};

const fmtUptime = (sec?: number) => {
  const s = sec || 0;
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  return (d ? d + " ngày " : "") + (h ? h + " giờ " : "") + m + " phút";
};

const fmtTime = (ms?: number) => {
  if (!ms) return "—";
  const d = new Date(ms);
  return d.toLocaleTimeString("vi-VN", { hour12: false });
};

const fmtAgo = (ms?: number) => {
  if (!ms) return "—";
  const diff = Math.max(0, Math.floor((Date.now() - ms) / 1000));
  if (diff < 60) return diff + "s trước";
  if (diff < 3600) return Math.floor(diff / 60) + "p trước";
  if (diff < 86400) return Math.floor(diff / 3600) + "g trước";
  return Math.floor(diff / 86400) + " ngày trước";
};

// Crisp bespoke pure-SVG Dual-Series Area/Line Chart (zero external chart libs!)
function TrafficSVGChart({
  series,
  mode,
}: {
  series: TSPoint[];
  mode: ChartMode;
}) {
  const [hoverIdx, setHoverIdx] = useState<number | null>(null);
  const W = 760;
  const H = 220;
  const padL = 46;
  const padR = 14;
  const padT = 16;
  const padB = 28;
  const innerW = W - padL - padR;
  const innerH = H - padT - padB;

  const config = useMemo(() => {
    switch (mode) {
      case "reading":
        return {
          aLabel: "Đọc chương",
          bLabel: "Tìm kiếm",
          aColor: "#395953",
          bColor: "#D97706",
          getA: (p: TSPoint) => p.chapters,
          getB: (p: TSPoint) => p.searches,
          unit: "",
        };
      case "latency":
        return {
          aLabel: "P95 (ms)",
          bLabel: "Trung bình (ms)",
          aColor: "#B91C1C",
          bColor: "#4B726B",
          getA: (p: TSPoint) => p.p95Ms,
          getB: (p: TSPoint) => p.avgMs,
          unit: " ms",
        };
      case "errors":
        return {
          aLabel: "Lỗi 4xx / 429",
          bLabel: "Lỗi 5xx",
          aColor: "#D97706",
          bColor: "#B91C1C",
          getA: (p: TSPoint) => p.errors4xx,
          getB: (p: TSPoint) => p.errors5xx,
          unit: "",
        };
      default:
        return {
          aLabel: "API Requests",
          bLabel: "Lượt xem trang (PV)",
          aColor: "#395953",
          bColor: "#059669",
          getA: (p: TSPoint) => p.requests,
          getB: (p: TSPoint) => p.pageviews,
          unit: "",
        };
    }
  }, [mode]);

  if (!series || series.length === 0) {
    return <div className="obs-empty-chart">Chưa có dữ liệu trong khoảng thời gian này.</div>;
  }

  let maxVal = 1;
  for (const p of series) {
    maxVal = Math.max(maxVal, config.getA(p), config.getB(p));
  }
  // Nice rounded ceiling
  const mag = Math.pow(10, Math.floor(Math.log10(maxVal)));
  const niceMax = Math.ceil(maxVal / mag) * mag || 1;

  const xOf = (i: number) =>
    series.length <= 1 ? padL + innerW / 2 : padL + (i / (series.length - 1)) * innerW;
  const yOf = (v: number) => padT + innerH - (Math.min(v, niceMax) / niceMax) * innerH;

  const lineA = series.map((p, i) => `${i === 0 ? "M" : "L"}${xOf(i).toFixed(1)},${yOf(config.getA(p)).toFixed(1)}`).join(" ");
  const areaA = `${lineA} L${xOf(series.length - 1).toFixed(1)},${(padT + innerH).toFixed(1)} L${xOf(0).toFixed(1)},${(padT + innerH).toFixed(1)} Z`;
  const lineB = series.map((p, i) => `${i === 0 ? "M" : "L"}${xOf(i).toFixed(1)},${yOf(config.getB(p)).toFixed(1)}`).join(" ");

  const yTicks = [0, 0.25, 0.5, 0.75, 1];
  const xStep = Math.max(1, Math.floor(series.length / 8));
  const hovered = hoverIdx !== null && series[hoverIdx] ? series[hoverIdx] : null;

  return (
    <div className="obs-chart-box">
      <div className="obs-chart-legend">
        <span>
          <i style={{ background: config.aColor }} />
          {config.aLabel}
        </span>
        <span>
          <i style={{ background: config.bColor }} />
          {config.bLabel}
        </span>
        {hovered && (
          <div className="obs-chart-hover-readout">
            <b>{hovered.label}</b> · {config.aLabel}:{" "}
            <strong>
              {format(Math.round(config.getA(hovered) * 10) / 10)}
              {config.unit}
            </strong>{" "}
            · {config.bLabel}:{" "}
            <strong>
              {format(Math.round(config.getB(hovered) * 10) / 10)}
              {config.unit}
            </strong>
            {mode === "traffic" && hovered.bots > 0 && ` · Bot: ${format(hovered.bots)}`}
            {mode === "reading" && hovered.translations > 0 && ` · Dịch: ${format(hovered.translations)}`}
          </div>
        )}
      </div>
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="obs-svg-chart"
        onMouseLeave={() => setHoverIdx(null)}
        onMouseMove={(ev) => {
          const rect = ev.currentTarget.getBoundingClientRect();
          const relX = ((ev.clientX - rect.left) / rect.width) * W;
          const frac = (relX - padL) / innerW;
          const idx = Math.max(0, Math.min(series.length - 1, Math.round(frac * (series.length - 1))));
          setHoverIdx(idx);
        }}
      >
        <defs>
          <linearGradient id={`obsGrad-${mode}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor={config.aColor} stopOpacity="0.22" />
            <stop offset="100%" stopColor={config.aColor} stopOpacity="0.01" />
          </linearGradient>
        </defs>
        {yTicks.map((t) => {
          const y = padT + innerH * (1 - t);
          const v = Math.round(niceMax * t);
          return (
            <g key={t}>
              <line x1={padL} y1={y} x2={W - padR} y2={y} stroke="#E8EFEA" strokeWidth="1" />
              <text x={padL - 8} y={y + 3.5} textAnchor="end" fontSize="10" fill="#7E938D">
                {v >= 1000 ? (v / 1000).toFixed(1) + "k" : v}
              </text>
            </g>
          );
        })}
        {series.map((p, i) => {
          if (i % xStep !== 0 && i !== series.length - 1) return null;
          return (
            <text key={p.ts} x={xOf(i)} y={H - 7} textAnchor="middle" fontSize="10" fill="#7E938D">
              {p.label}
            </text>
          );
        })}
        <path d={areaA} fill={`url(#obsGrad-${mode})`} />
        <path d={lineA} fill="none" stroke={config.aColor} strokeWidth="2.1" strokeLinejoin="round" />
        <path d={lineB} fill="none" stroke={config.bColor} strokeWidth="1.9" strokeDasharray="4 2.5" strokeLinejoin="round" />
        {hoverIdx !== null && hovered && (
          <g>
            <line
              x1={xOf(hoverIdx)}
              y1={padT}
              x2={xOf(hoverIdx)}
              y2={padT + innerH}
              stroke="#88BDA4"
              strokeWidth="1"
              strokeDasharray="3 3"
            />
            <circle cx={xOf(hoverIdx)} cy={yOf(config.getA(hovered))} r="4" fill={config.aColor} stroke="#fff" strokeWidth="1.5" />
            <circle cx={xOf(hoverIdx)} cy={yOf(config.getB(hovered))} r="3.5" fill={config.bColor} stroke="#fff" strokeWidth="1.5" />
          </g>
        )}
      </svg>
    </div>
  );
}

// Compact 60m Sparkline SVG for Infrastructure cards
function MiniSparkline({
  values,
  color,
  unit = "",
}: {
  values: number[];
  color: string;
  unit?: string;
}) {
  if (!values || values.length < 2) {
    return <div className="obs-spark-empty">Đang thu mẫu (60s/điểm)…</div>;
  }
  const W = 220;
  const H = 44;
  const maxV = Math.max(1, ...values);
  const minV = Math.min(0, ...values);
  const span = Math.max(1e-6, maxV - minV);
  const pts = values
    .map((v, i) => {
      const x = (i / (values.length - 1)) * W;
      const y = H - 4 - ((v - minV) / span) * (H - 8);
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
  return (
    <div className="obs-spark-wrap">
      <svg viewBox={`0 0 ${W} ${H}`} className="obs-spark-svg">
        <polyline fill="none" stroke={color} strokeWidth="2" points={pts} strokeLinejoin="round" />
      </svg>
      <div className="obs-spark-meta">
        <span>Đỉnh 60p: {maxV.toFixed(maxV < 10 ? 1 : 0)}{unit}</span>
        <span>Hiện tại: {values[values.length - 1].toFixed(values[values.length - 1] < 10 ? 1 : 0)}{unit}</span>
      </div>
    </div>
  );
}

export function ObservabilityPanel({
  onNavigate,
}: {
  onNavigate: (tab: string) => void;
}) {
  const [subTab, setSubTab] = useState<SubTab>("traffic");
  const [range, setRange] = useState<TimeRange>("60m");
  const [chartMode, setChartMode] = useState<ChartMode>("traffic");
  const [autoSec, setAutoSec] = useState<number>(5);
  const [novelMode, setNovelMode] = useState<"live" | "all">("live");

  const [data, setData] = useState<ObsSummary>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // Traces tab state
  const [traceFilter, setTraceFilter] = useState("all");
  const [traceQuery, setTraceQuery] = useState("");
  const [traces, setTraces] = useState<ObsTrace[]>([]);
  const [tracesTotal, setTracesTotal] = useState(0);
  const [expandedTrace, setExpandedTrace] = useState<string>("");

  // Logs tab state
  const [logLevel, setLogLevel] = useState("ALL");
  const [logSource, setLogSource] = useState("all");
  const [logQuery, setLogQuery] = useState("");
  const [logs, setLogs] = useState<ObsLog[]>([]);
  const [logsTotal, setLogsTotal] = useState(0);
  const [logsPaused, setLogsPaused] = useState(false);

  // Route sort state
  const [routeSort, setRouteSort] = useState<"requests" | "p95Ms" | "errRate" | "bytesOut">("requests");

  const loadSummary = useCallback(async () => {
    try {
      const res = await request<ObsSummary>("observability/summary", { filter: range });
      setData(res);
      setError("");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }, [range]);

  const loadTraces = useCallback(async () => {
    try {
      const res = await request<{ total: number; items: ObsTrace[] }>("observability/traces", {
        filter: traceFilter,
        query: traceQuery,
      });
      setTraces(res.items || []);
      setTracesTotal(res.total || 0);
    } catch {
      // keep previous list on transient hiccup
    }
  }, [traceFilter, traceQuery]);

  const loadLogs = useCallback(async () => {
    try {
      const res = await request<{ total: number; items: ObsLog[] }>("observability/logs", {
        filter: logLevel,
        section: logSource,
        query: logQuery,
      });
      setLogs(res.items || []);
      setLogsTotal(res.total || 0);
    } catch {
      // keep previous logs
    }
  }, [logLevel, logSource, logQuery]);

  useEffect(() => {
    void loadSummary();
  }, [loadSummary]);

  useEffect(() => {
    if (subTab === "traces") void loadTraces();
  }, [subTab, loadTraces]);

  useEffect(() => {
    if (subTab === "logs") void loadLogs();
  }, [subTab, loadLogs]);

  // Auto-refresh polling (paused when tab is hidden so 0 wasted load!)
  useEffect(() => {
    if (autoSec <= 0) return;
    const id = window.setInterval(() => {
      if (document.visibilityState !== "visible") return;
      void loadSummary();
      if (subTab === "traces") void loadTraces();
      if (subTab === "logs" && !logsPaused) void loadLogs();
    }, autoSec * 1000);
    return () => window.clearInterval(id);
  }, [autoSec, subTab, logsPaused, loadSummary, loadTraces, loadLogs]);

  const sortedRoutes = useMemo(() => {
    const arr = [...(data?.routes || [])];
    arr.sort((a, b) => (b[routeSort] || 0) - (a[routeSort] || 0));
    return arr;
  }, [data?.routes, routeSort]);

  function exportSnapshotJSON() {
    if (!data) return;
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `thongtha-observability-${range}-${new Date().toISOString().slice(0, 19).replace(/[:T]/g, "-")}.json`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function exportLogsNDJSON() {
    const lines = logs.map((l) => JSON.stringify(l)).join("\n");
    const blob = new Blob([lines], { type: "application/x-ndjson" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `thongtha-logs-${new Date().toISOString().slice(0, 19).replace(/[:T]/g, "-")}.ndjson`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function jumpToTrace(traceId: string) {
    setTraceFilter("all");
    setTraceQuery(traceId);
    setExpandedTrace(traceId);
    setSubTab("traces");
  }

  const botPct =
    data && data.totals.rangeRequests > 0
      ? Math.round((data.totals.rangeBots / data.totals.rangeRequests) * 100)
      : 0;
  const searchRoute = data?.routes?.find((r) => r.route === "GET /api/library?q=");

  const cgroupPct =
    data && data.infra.cgroupMemMax > 0
      ? Math.min(100, Math.round((data.infra.cgroupMemUsed / data.infra.cgroupMemMax) * 100))
      : 0;
  const diskPct =
    data && data.infra.diskTotal > 0
      ? Math.min(100, Math.round((data.infra.diskUsed / data.infra.diskTotal) * 100))
      : 0;

  const deviceTotal = data
    ? (data.online.byDevice.mobile || 0) + (data.online.byDevice.desktop || 0) + (data.online.byDevice.tablet || 0)
    : 0;

  const vitalGrade = (metric: "lcp" | "fcp" | "cls" | "ttfb" | "inp", val: number, count: number) => {
    if (count === 0) return "is-muted";
    const limits: Record<typeof metric, [number, number]> = {
      lcp: [2500, 4000],
      fcp: [1800, 3000],
      cls: [0.1, 0.25],
      ttfb: [800, 1800],
      inp: [200, 500],
    };
    const [good, warn] = limits[metric];
    if (val <= good) return "is-ok";
    if (val <= warn) return "is-warn";
    return "is-err";
  };

  return (
    <div className="ht-page obs-page">
      {/* Executive Header */}
      <div className="ht-page-head obs-head">
        <div>
          <div className="obs-title-row">
            <span className="ht-kicker">OBSERVABILITY · METRICS · TRACES · LOGS</span>
            <span className="obs-live-pill" title="Người đọc thật hoạt động trong 2 phút gần nhất">
              <i className="obs-pulse-dot" />
              LIVE · {format(data?.online.now || 0)} đang online
            </span>
            {data && (
              <span className="obs-meta-chip">
                In-flight: {data.online.inFlight} (đỉnh {data.online.peakInFlight}) · Uptime {fmtUptime(data.uptimeSec)}
              </span>
            )}
          </div>
          <h1>Trung tâm Thống kê &amp; Quan sát Hệ thống</h1>
          <p>
            Theo dõi người dùng thực, lưu lượng, độ trễ P50–P99, Web Vitals, Trace Waterfall, Nhật ký sống &amp; Hạ tầng
            EC2 với chi phí RAM &lt; 2,5 MB.
          </p>
        </div>

        <div className="obs-head-controls">
          <div className="obs-seg" role="group" aria-label="Khoảng thời gian">
            {(["60m", "24h", "7d", "30d"] as TimeRange[]).map((r) => (
              <button
                key={r}
                type="button"
                className={range === r ? "is-active" : ""}
                onClick={() => setRange(r)}
              >
                {r === "60m" ? "60 phút" : r === "24h" ? "24 giờ" : r === "7d" ? "7 ngày" : "30 ngày"}
              </button>
            ))}
          </div>
          <select
            aria-label="Tự động cập nhật"
            value={autoSec}
            onChange={(e) => setAutoSec(Number(e.target.value))}
          >
            <option value={5}>Tự động: 5s</option>
            <option value={15}>Tự động: 15s</option>
            <option value={30}>Tự động: 30s</option>
            <option value={0}>Tạm dừng auto</option>
          </select>
          <button type="button" onClick={exportSnapshotJSON} disabled={!data}>
            Xuất JSON
          </button>
          <a className="obs-prom-link" href="/thanhtung/metrics" target="_blank" rel="noreferrer">
            Metrics ↗
          </a>
          <button
            type="button"
            className="primary"
            onClick={() => {
              void loadSummary();
              if (subTab === "traces") void loadTraces();
              if (subTab === "logs") void loadLogs();
            }}
          >
            Làm mới
          </button>
        </div>
      </div>

      {error && (
        <div className="ht-alert is-error" style={{ marginBottom: 12 }}>
          {error}
        </div>
      )}

      {/* Smart SLO Health Alert Strip */}
      {data?.alerts && data.alerts.length > 0 && (
        <div className="obs-alerts-strip">
          {data.alerts.map((a) => (
            <div key={a.code} className={`obs-alert-chip is-${a.severity}`}>
              <span className="obs-alert-dot" />
              <strong>{a.title}</strong>
              <span>{a.detail}</span>
            </div>
          ))}
        </div>
      )}

      {/* Sub-Navigation Pills */}
      <div className="obs-subtabs" role="tablist">
        {(
          [
            ["traffic", "Tổng quan & Lưu lượng"],
            ["metrics", "API & Hiệu năng (Metrics)"],
            ["traces", `Truy vết (Traces${tracesTotal ? ` · ${tracesTotal}` : ""})`],
            ["logs", `Nhật ký sống (Logs${logsTotal ? ` · ${logsTotal}` : ""})`],
            ["infra", "Hạ tầng, Caches & Nguồn"],
          ] as [SubTab, string][]
        ).map(([id, label]) => (
          <button
            key={id}
            type="button"
            role="tab"
            aria-selected={subTab === id}
            className={"obs-subtab" + (subTab === id ? " is-active" : "")}
            onClick={() => setSubTab(id)}
          >
            {label}
          </button>
        ))}
      </div>

      {loading && !data && <div className="ht-card obs-loading">Đang tải dữ liệu quan sát hệ thống…</div>}

      {/* =================================================================== */}
      {/* SUB-TAB 1: TỔNG QUAN & LƯU LƯỢNG (TRAFFIC + USERS + CONTENT)        */}
      {/* =================================================================== */}
      {data && subTab === "traffic" && (
        <>
          <div className="obs-kpi-grid">
            <div className="obs-kpi is-live">
              <div className="obs-kpi-top">
                <span>Đang Online (2 phút)</span>
                <span className="obs-tag is-ok">Live</span>
              </div>
              <strong>{format(data.online.now)}</strong>
              <small>
                5p: <b>{format(data.online.active5m)}</b> · 15p: <b>{format(data.online.active15m)}</b> · Đăng nhập:{" "}
                <b>{format(data.online.loggedIn)}</b> · Bot: {format(data.online.bots5m)}
              </small>
            </div>

            <div className="obs-kpi">
              <div className="obs-kpi-top">
                <span>Lượt xem &amp; Truy cập ({range})</span>
                <span className="obs-tag">{botPct}% bot</span>
              </div>
              <strong>{format(data.totals.rangePageviews)} PV</strong>
              <small>
                Khách duy nhất: <b>{format(data.totals.rangeUnique)}</b> · API:{" "}
                <b>{format(data.totals.rangeRequests)}</b> req
              </small>
            </div>

            <div className="obs-kpi">
              <div className="obs-kpi-top">
                <span>Đọc chương &amp; Dịch cục bộ</span>
                <span className="obs-tag">Zero-Storage</span>
              </div>
              <strong>{format(data.totals.rangeChapters)} ch.</strong>
              <small>
                Mở truyện: <b>{format(data.totals.rangeBookOpens)}</b> · Dịch trình duyệt:{" "}
                <b>{format(data.totals.rangeTranslations)}</b>
              </small>
            </div>

            <div className="obs-kpi">
              <div className="obs-kpi-top">
                <span>Tìm kiếm FTS5 ({range})</span>
                <span className="obs-tag">
                  P95 {fmtMs(searchRoute?.p95Ms || 0)}
                </span>
              </div>
              <strong>{format(data.totals.rangeSearches)}</strong>
              <small>
                Băng thông ra: <b>{fmtBytes(data.totals.rangeBytesOut)}</b> · Từ lúc khởi động:{" "}
                {format(data.totals.bootSearches)}
              </small>
            </div>

            <div className="obs-kpi is-clickable" onClick={() => onNavigate("users")}>
              <div className="obs-kpi-top">
                <span>Người dùng &amp; Tủ truyện</span>
                <span className="obs-tag">DAU {format(data.users.dau)}</span>
              </div>
              <strong>{format(data.users.total)}</strong>
              <small>
                WAU: <b>{format(data.users.wau)}</b> · MAU: <b>{format(data.users.mau)}</b> · Phiên:{" "}
                <b>{format(data.users.activeSessions)}</b> · Lưu tủ: {format(data.users.shelfSaved)}
              </small>
            </div>

            <div className="obs-kpi">
              <div className="obs-kpi-top">
                <span>Độ trễ &amp; Lỗi API</span>
                <span
                  className={
                    "obs-tag " +
                    (data.totals.rangeErrors5xx > 0
                      ? "is-err"
                      : data.totals.globalApiP95Ms > 500
                        ? "is-warn"
                        : "is-ok")
                  }
                >
                  P95 {fmtMs(data.totals.globalApiP95Ms)}
                </span>
              </div>
              <strong>{fmtMs(data.totals.globalApiP50Ms)}</strong>
              <small>
                5xx: <b>{format(data.totals.rangeErrors5xx)}</b> · 4xx: <b>{format(data.totals.rangeErrors4xx)}</b> ·
                429: <b>{format(data.totals.rangeRateLimited)}</b>
              </small>
            </div>
          </div>

          {/* Interactive Main Time-Series Chart */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Biểu đồ Lưu lượng &amp; Hiệu năng theo thời gian</h2>
                <p>Di chuột qua biểu đồ để xem số liệu chính xác từng mốc ({range === "60m" ? "mỗi phút" : range === "24h" ? "mỗi giờ" : "mỗi ngày"})</p>
              </div>
              <div className="obs-seg">
                {(
                  [
                    ["traffic", "API & Pageviews"],
                    ["reading", "Đọc & Tìm kiếm"],
                    ["latency", "Độ trễ P95/Avg"],
                    ["errors", "Lỗi 4xx/5xx"],
                  ] as [ChartMode, string][]
                ).map(([m, lbl]) => (
                  <button
                    key={m}
                    type="button"
                    className={chartMode === m ? "is-active" : ""}
                    onClick={() => setChartMode(m)}
                  >
                    {lbl}
                  </button>
                ))}
              </div>
            </div>
            <TrafficSVGChart series={data.series} mode={chartMode} />
          </section>

          {/* Audience & Live Breakdown 3-column Grid */}
          <div className="obs-grid-3">
            {/* Active Pages */}
            <section className="ht-card obs-panel">
              <h2>Độc giả đang xem gì? (5 phút qua)</h2>
              {data.online.byPage.length === 0 ? (
                <p className="ht-muted">Chưa có độc giả hoạt động trong 5 phút gần nhất.</p>
              ) : (
                <div className="obs-bars">
                  {data.online.byPage.map((item) => {
                    const maxC = Math.max(1, data.online.byPage[0].count);
                    const pct = Math.round((item.count / maxC) * 100);
                    return (
                      <div key={item.name} className="obs-bar-row">
                        <div className="obs-bar-lbl">
                          <span>{item.name}</span>
                          <b>{format(item.count)}</b>
                        </div>
                        <div className="ht-bar-track">
                          <div className="ht-bar-fill" style={{ width: pct + "%" }} />
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </section>

            {/* Devices, Languages, Geo */}
            <section className="ht-card obs-panel">
              <h2>Thiết bị, Ngôn ngữ &amp; Khu vực</h2>
              <div className="obs-split-bar" title="Tỷ lệ Mobile / Desktop / Tablet">
                {deviceTotal > 0 ? (
                  <>
                    <div
                      className="obs-split-seg is-mob"
                      style={{ width: `${((data.online.byDevice.mobile || 0) / deviceTotal) * 100}%` }}
                    />
                    <div
                      className="obs-split-seg is-desk"
                      style={{ width: `${((data.online.byDevice.desktop || 0) / deviceTotal) * 100}%` }}
                    />
                    <div
                      className="obs-split-seg is-tab"
                      style={{ width: `${((data.online.byDevice.tablet || 0) / deviceTotal) * 100}%` }}
                    />
                  </>
                ) : (
                  <div className="obs-split-seg is-empty" style={{ width: "100%" }} />
                )}
              </div>
              <div className="obs-mini-pills">
                <span>📱 Mobile: <b>{data.online.byDevice.mobile || 0}</b></span>
                <span>💻 Desktop: <b>{data.online.byDevice.desktop || 0}</b></span>
                <span>📲 Tablet: <b>{data.online.byDevice.tablet || 0}</b></span>
              </div>

              <div className="ht-stat-list" style={{ marginTop: 12 }}>
                <div>
                  <span>Ngôn ngữ giao diện</span>
                  <b>
                    VI {data.online.byLang.vi || 0} · EN {data.online.byLang.en || 0} · 中文{" "}
                    {data.online.byLang.zh || 0}
                  </b>
                </div>
                <div>
                  <span>Trình duyệt xác thực (Beacon)</span>
                  <b>{format(data.online.beaconVerified)} / {format(data.online.active5m)}</b>
                </div>
                <div>
                  <span>Khu vực (Edge Header)</span>
                  <b>
                    {data.online.byCountry.length > 0
                      ? data.online.byCountry.slice(0, 4).map((c) => `${c.name}(${c.count})`).join(" · ")
                      : "Trực tiếp / Local"}
                  </b>
                </div>
              </div>
            </section>

            {/* Users, Referrers & Catalog Scale */}
            <section className="ht-card obs-panel">
              <h2>Tăng trưởng &amp; Nguồn giới thiệu</h2>
              <div className="ht-stat-list">
                <div>
                  <span>Tài khoản (Google / Email)</span>
                  <b>
                    {format(data.users.google)} / {format(data.users.email)}
                  </b>
                </div>
                <div>
                  <span>Lịch sử đọc đã đồng bộ</span>
                  <b>{format(data.users.historyEntries)} chương</b>
                </div>
                <div>
                  <span>Kho danh mục 1,28M+</span>
                  <b>
                    {format(data.catalog.novels)} truyện · {format(data.catalog.sources)} nguồn
                  </b>
                </div>
                <div>
                  <span>Mục lục đã index / BXH ngoài</span>
                  <b>
                    {format(data.catalog.tocChapters)} ch. / {format(data.catalog.externalRanks)} mốc
                  </b>
                </div>
              </div>
              {data.topReferrers.length > 0 && (
                <div className="obs-ref-list">
                  <span className="obs-sub-label">Nguồn truy cập (24h):</span>
                  <div className="obs-tag-cloud">
                    {data.topReferrers.slice(0, 6).map((r) => (
                      <span key={r.key} className="ht-badge">
                        {r.key} ({format(r.count)})
                      </span>
                    ))}
                  </div>
                </div>
              )}
            </section>
          </div>

          {/* Hot Content & Search Intelligence 2-column Grid */}
          <div className="ht-sys-grid">
            {/* Top Hot Novels */}
            <section className="ht-card obs-panel">
              <div className="obs-panel-head">
                <div>
                  <h2>Truyện được quan tâm nhất</h2>
                  <p>Số lượt mở trang truyện &amp; đọc chương trực tiếp</p>
                </div>
                <div className="obs-seg">
                  <button
                    type="button"
                    className={novelMode === "live" ? "is-active" : ""}
                    onClick={() => setNovelMode("live")}
                  >
                    Nóng 24h ({data.topNovelsLive.length})
                  </button>
                  <button
                    type="button"
                    className={novelMode === "all" ? "is-active" : ""}
                    onClick={() => setNovelMode("all")}
                  >
                    Toàn thời gian
                  </button>
                </div>
              </div>
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th>Truyện</th>
                      <th>Thể loại</th>
                      <th className="ht-right">{novelMode === "live" ? "Đọc ch." : "Tổng đọc"}</th>
                      <th className="ht-right">{novelMode === "live" ? "Mở trang" : "Số ch."}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {novelMode === "live" ? (
                      data.topNovelsLive.length === 0 ? (
                        <tr>
                          <td colSpan={4} className="ht-empty">
                            Chưa có lượt mở truyện kể từ lần khởi động gần nhất.
                          </td>
                        </tr>
                      ) : (
                        data.topNovelsLive.map((n) => (
                          <tr key={n.id}>
                            <td>
                              <a href={`/truyen/${n.id}`} target="_blank" rel="noreferrer" className="obs-ellipsis-link">
                                {n.title}
                              </a>
                              <div className="ht-muted" style={{ fontSize: 11 }}>{n.author}</div>
                            </td>
                            <td><span className="ht-badge">{n.genre || "Khác"}</span></td>
                            <td className="ht-right ht-num ht-cell-strong">{format(n.chapterReads)}</td>
                            <td className="ht-right ht-num">{format(n.bookOpens)}</td>
                          </tr>
                        ))
                      )
                    ) : data.topNovelsAll.length === 0 ? (
                      <tr>
                        <td colSpan={4} className="ht-empty">Chưa có dữ liệu đọc.</td>
                      </tr>
                    ) : (
                      data.topNovelsAll.map((n) => (
                        <tr key={n.id}>
                          <td>
                            <a href={`/truyen/${n.id}`} target="_blank" rel="noreferrer" className="obs-ellipsis-link">
                              {n.title}
                            </a>
                            <div className="ht-muted" style={{ fontSize: 11 }}>{n.author}</div>
                          </td>
                          <td><span className="ht-badge">{n.genre || "Khác"}</span></td>
                          <td className="ht-right ht-num ht-cell-strong">{format(n.reads)}</td>
                          <td className="ht-right ht-num">{format(n.chapters)}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </section>

            {/* Top Search Queries & Zero-Result */}
            <section className="ht-card obs-panel">
              <div className="obs-panel-head">
                <div>
                  <h2>Từ khóa tìm kiếm (24h)</h2>
                  <p>Biết chính xác độc giả đang tìm gì &amp; bộ nào chưa có trong kho</p>
                </div>
              </div>
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th>Từ khóa</th>
                      <th className="ht-right">Lượt tìm</th>
                      <th className="ht-right">KQ trung bình</th>
                      <th className="ht-right">Tốc độ</th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.topSearches.length === 0 ? (
                      <tr>
                        <td colSpan={4} className="ht-empty">Chưa có lượt tìm kiếm FTS5 trong 24h qua.</td>
                      </tr>
                    ) : (
                      data.topSearches.map((s) => (
                        <tr key={s.query}>
                          <td className="ht-cell-strong">{s.query}</td>
                          <td className="ht-right ht-num">{format(s.count)}</td>
                          <td className="ht-right ht-num">
                            {s.avgTotal === 0 ? <span className="obs-tag is-warn">0 KQ</span> : format(s.avgTotal)}
                          </td>
                          <td className="ht-right ht-num">{fmtMs(s.avgMs)}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>

              {data.zeroSearches.length > 0 && (
                <div className="obs-zero-box">
                  <span className="obs-sub-label">Từ khóa không ra kết quả (cần kiểm tra/bổ sung):</span>
                  <div className="obs-tag-cloud">
                    {data.zeroSearches.map((z) => (
                      <span key={z.query} className="obs-tag is-warn">
                        “{z.query}” ×{z.zeroCount}
                      </span>
                    ))}
                  </div>
                </div>
              )}
            </section>
          </div>
        </>
      )}

      {/* =================================================================== */}
      {/* SUB-TAB 2: API & HIỆU NĂNG (RED METRICS + RUM WEB VITALS)           */}
      {/* =================================================================== */}
      {data && subTab === "metrics" && (
        <>
          {/* Real User Web Vitals (RUM) */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Real User Web Vitals (RUM — Đo trên máy người đọc thật)</h2>
                <p>P75 thực tế từ trình duyệt (Google chuẩn: LCP ≤ 2,5s · FCP ≤ 1,8s · CLS ≤ 0,10 · TTFB ≤ 800ms · INP ≤ 200ms)</p>
              </div>
            </div>
            <div className="obs-rum-grid">
              {(
                [
                  ["lcp", "LCP (Nội dung chính)", "ms"],
                  ["fcp", "FCP (Vẽ đầu tiên)", "ms"],
                  ["cls", "CLS (Nhảy bố cục)", ""],
                  ["ttfb", "TTFB (Byte đầu tiên)", "ms"],
                  ["inp", "INP (Phản hồi bấm)", "ms"],
                ] as ["lcp" | "fcp" | "cls" | "ttfb" | "inp", string, string][]
              ).map(([key, title, unit]) => {
                const mob = data.rum.mobile[key];
                const desk = data.rum.desktop[key];
                const fmtV = (v: number, c: number) =>
                  c === 0 ? "—" : key === "cls" ? v.toFixed(3) : unit === "ms" ? fmtMs(v) : String(v);
                return (
                  <div key={key} className="obs-rum-card">
                    <span className="obs-rum-title">{title}</span>
                    <div className="obs-rum-row">
                      <span>📱 Mobile P75</span>
                      <b className={`obs-grade ${vitalGrade(key, mob.p75, mob.count)}`}>
                        {fmtV(mob.p75, mob.count)}
                      </b>
                    </div>
                    <div className="obs-rum-row">
                      <span>💻 Desktop P75</span>
                      <b className={`obs-grade ${vitalGrade(key, desk.p75, desk.count)}`}>
                        {fmtV(desk.p75, desk.count)}
                      </b>
                    </div>
                    <small className="ht-muted">
                      Mẫu: {format(mob.count)} mob · {format(desk.count)} desk
                    </small>
                  </div>
                );
              })}
            </div>
          </section>

          {/* Latency Distribution Histogram */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Phân bố Độ trễ API (Latency Histogram)</h2>
                <p>
                  P50: <b>{fmtMs(data.totals.globalApiP50Ms)}</b> · Trung bình:{" "}
                  <b>{fmtMs(data.totals.globalApiAvgMs)}</b> · P95: <b>{fmtMs(data.totals.globalApiP95Ms)}</b>
                </p>
              </div>
            </div>
            <div className="obs-hist-grid">
              {data.latencyBuckets.map((b) => {
                const maxC = Math.max(1, ...data.latencyBuckets.map((x) => x.count));
                const hPct = Math.max(b.count > 0 ? 6 : 0, Math.round((b.count / maxC) * 100));
                return (
                  <div key={b.label} className="obs-hist-col">
                    <span className="obs-hist-cnt">{b.count > 0 ? format(b.count) : ""}</span>
                    <div className="obs-hist-track">
                      <div
                        className={
                          "obs-hist-bar" +
                          (b.label.includes("s") && !b.label.includes("ms") ? " is-slow" : "")
                        }
                        style={{ height: hPct + "%" }}
                      />
                    </div>
                    <span className="obs-hist-lbl">{b.label}</span>
                  </div>
                );
              })}
            </div>
          </section>

          {/* RED Per-Route Table */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Bảng RED Metrics theo từng Endpoint</h2>
                <p>Apdex tính theo ngưỡng hài lòng T = 200 ms (≥ 0,94 Xuất sắc · ≥ 0,85 Tốt)</p>
              </div>
              <div className="obs-seg">
                {(
                  [
                    ["requests", "Nhiều req"],
                    ["p95Ms", "P95 chậm nhất"],
                    ["errRate", "Tỷ lệ lỗi"],
                    ["bytesOut", "Băng thông"],
                  ] as [typeof routeSort, string][]
                ).map(([k, lbl]) => (
                  <button
                    key={k}
                    type="button"
                    className={routeSort === k ? "is-active" : ""}
                    onClick={() => setRouteSort(k)}
                  >
                    {lbl}
                  </button>
                ))}
              </div>
            </div>
            <div className="ht-table-wrap">
              <table className="ht-table obs-mono-table">
                <thead>
                  <tr>
                    <th>Endpoint</th>
                    <th className="ht-right">Reqs</th>
                    <th className="ht-right">2xx</th>
                    <th className="ht-right">4xx / 429 / 451</th>
                    <th className="ht-right">5xx</th>
                    <th className="ht-right">P50</th>
                    <th className="ht-right">P95</th>
                    <th className="ht-right">P99</th>
                    <th className="ht-right">Max</th>
                    <th className="ht-right">Out</th>
                    <th className="ht-right">Apdex</th>
                  </tr>
                </thead>
                <tbody>
                  {sortedRoutes.length === 0 ? (
                    <tr>
                      <td colSpan={11} className="ht-empty">Chưa có request nào được ghi nhận.</td>
                    </tr>
                  ) : (
                    sortedRoutes.map((r) => (
                      <tr key={r.route}>
                        <td className="obs-route-cell">{r.route}</td>
                        <td className="ht-right ht-num ht-cell-strong">{format(r.requests)}</td>
                        <td className="ht-right ht-num">{format(r.s2xx)}</td>
                        <td className="ht-right ht-num">
                          {r.s4xx > 0 ? (
                            <span className="obs-tag is-warn">
                              {r.s4xx}
                              {r.s429 > 0 ? ` (${r.s429}·429)` : ""}
                              {r.s451 > 0 ? ` (${r.s451}·451)` : ""}
                            </span>
                          ) : (
                            "0"
                          )}
                        </td>
                        <td className="ht-right ht-num">
                          {r.s5xx > 0 ? <span className="obs-tag is-err">{r.s5xx}</span> : "0"}
                        </td>
                        <td className="ht-right ht-num">{fmtMs(r.p50Ms)}</td>
                        <td className="ht-right ht-num">
                          <span className={r.p95Ms > 500 ? "obs-txt-warn" : ""}>{fmtMs(r.p95Ms)}</span>
                        </td>
                        <td className="ht-right ht-num">{fmtMs(r.p99Ms)}</td>
                        <td className="ht-right ht-num ht-muted">{fmtMs(r.maxMs)}</td>
                        <td className="ht-right ht-num ht-muted">{fmtBytes(r.bytesOut)}</td>
                        <td className="ht-right ht-num">
                          <span
                            className={
                              "obs-tag " +
                              (r.apdex >= 0.94 ? "is-ok" : r.apdex >= 0.8 ? "is-warn" : "is-err")
                            }
                          >
                            {r.apdex.toFixed(2)}
                          </span>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </section>
        </>
      )}

      {/* =================================================================== */}
      {/* SUB-TAB 3: TRUY VẾT PHÂN TÁN (TRACES & SPAN WATERFALL)              */}
      {/* =================================================================== */}
      {subTab === "traces" && (
        <section className="ht-card">
          <div className="ht-toolbar">
            <div className="obs-seg">
              {(
                [
                  ["all", "Tất cả"],
                  ["slow", "Chậm (≥200ms)"],
                  ["error", "Lỗi (4xx/5xx)"],
                  ["chapter", "Đọc chương"],
                  ["book", "Trang truyện"],
                  ["search", "Tìm kiếm"],
                ] as [string, string][]
              ).map(([f, lbl]) => (
                <button
                  key={f}
                  type="button"
                  className={traceFilter === f ? "is-active" : ""}
                  onClick={() => setTraceFilter(f)}
                >
                  {lbl}
                </button>
              ))}
            </div>
            <input
              type="text"
              className="ht-search-input"
              value={traceQuery}
              onChange={(e) => setTraceQuery(e.target.value)}
              placeholder="Lọc theo Trace ID, đường dẫn (/api/books/...) hoặc lỗi..."
            />
            <button type="button" onClick={() => void loadTraces()}>
              Cập nhật ({traces.length}/{tracesTotal})
            </button>
          </div>

          <div className="ht-table-wrap">
            <table className="ht-table">
              <thead>
                <tr>
                  <th>Thời gian</th>
                  <th>Trace ID</th>
                  <th>Request</th>
                  <th>Status</th>
                  <th className="ht-right">Tổng thời lượng</th>
                  <th className="ht-right">Wire</th>
                  <th>Khách / IP ẩn</th>
                  <th className="ht-right">Spans</th>
                </tr>
              </thead>
              <tbody>
                {traces.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="ht-empty">
                      Chưa có trace khớp bộ lọc. Hãy mở vài trang truyện/chương hoặc tìm kiếm rồi bấm Cập nhật.
                    </td>
                  </tr>
                ) : (
                  traces.map((tr) => {
                    const isOpen = expandedTrace === tr.traceId;
                    const statusCls =
                      tr.status >= 500 ? "is-err" : tr.status >= 400 ? "is-warn" : "is-ok";
                    const totalMs = Math.max(0.5, tr.durationMs);
                    return (
                      <Fragment key={tr.traceId}>
                        <tr
                          className={"obs-trace-row" + (isOpen ? " is-open" : "")}
                          onClick={() => setExpandedTrace(isOpen ? "" : tr.traceId)}
                        >
                          <td className="ht-muted ht-num" style={{ whiteSpace: "nowrap" }}>
                            {fmtTime(tr.ts)}
                          </td>
                          <td>
                            <code className="obs-code">{tr.traceId}</code>
                          </td>
                          <td>
                            <div className="obs-trace-path">
                              <span className="obs-method">{tr.method}</span>
                              <span>{tr.path}</span>
                            </div>
                            {tr.error && <div className="obs-txt-err" style={{ fontSize: 11 }}>{tr.error}</div>}
                          </td>
                          <td>
                            <span className={`obs-tag ${statusCls}`}>{tr.status}</span>
                          </td>
                          <td className="ht-right ht-num ht-cell-strong">
                            <span className={tr.durationMs >= 500 ? "obs-txt-warn" : ""}>
                              {fmtMs(tr.durationMs)}
                            </span>
                          </td>
                          <td className="ht-right ht-num ht-muted">{fmtBytes(tr.bytesOut)}</td>
                          <td className="ht-muted" style={{ fontSize: 11.5 }}>
                            {tr.clientType === "bot" ? "🤖 " : ""}
                            {tr.uaShort} · {tr.country} · {tr.ipMasked}
                          </td>
                          <td className="ht-right ht-num">
                            <span className="ht-badge">{tr.spans?.length || 0}</span>
                          </td>
                        </tr>
                        {isOpen && (
                          <tr key={tr.traceId + "-wf"} className="obs-wf-row">
                            <td colSpan={8}>
                              <div className="obs-waterfall">
                                <div className="obs-wf-head">
                                  <strong>Waterfall · Trace {tr.traceId}</strong>
                                  <span>
                                    {tr.route} · Tổng {fmtMs(tr.durationMs)} · {fmtBytes(tr.bytesOut)}
                                  </span>
                                </div>
                                {/* Root HTTP span */}
                                <div className="obs-wf-line">
                                  <div className="obs-wf-name">
                                    <span className="obs-cat is-http">http</span>
                                    <b>{tr.route}</b>
                                  </div>
                                  <div className="obs-wf-bar-wrap">
                                    <div className="obs-wf-bar is-http" style={{ left: "0%", width: "100%" }} />
                                  </div>
                                  <div className="obs-wf-ms">{fmtMs(tr.durationMs)}</div>
                                </div>

                                {tr.spans && tr.spans.length > 0 ? (
                                  tr.spans.map((sp, idx) => {
                                    const leftPct = Math.min(96, Math.max(0, (sp.startMs / totalMs) * 100));
                                    const widthPct = Math.max(2, Math.min(100 - leftPct, (sp.durationMs / totalMs) * 100));
                                    return (
                                      <div key={idx} className="obs-wf-line">
                                        <div className="obs-wf-name">
                                          <span className={`obs-cat is-${sp.category}`}>{sp.category}</span>
                                          <span>{sp.name}</span>
                                          {sp.detail && <small className="ht-muted">({sp.detail})</small>}
                                          <span className={`obs-sp-st is-${sp.status}`}>{sp.status}</span>
                                        </div>
                                        <div className="obs-wf-bar-wrap">
                                          <div
                                            className={`obs-wf-bar is-${sp.category}`}
                                            style={{ left: `${leftPct}%`, width: `${widthPct}%` }}
                                          />
                                        </div>
                                        <div className="obs-wf-ms">
                                          +{sp.startMs.toFixed(1)} → {fmtMs(sp.durationMs)}
                                        </div>
                                      </div>
                                    );
                                  })
                                ) : (
                                  <div className="ht-muted" style={{ padding: "6px 0 2px" }}>
                                    Request xử lý trực tiếp không phát sinh sub-span (hoặc phục vụ từ fast-path).
                                  </div>
                                )}
                              </div>
                            </td>
                          </tr>
                        )}
                      </Fragment>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        </section>
      )}

      {/* =================================================================== */}
      {/* SUB-TAB 4: NHẬT KÝ SỐNG (STRUCTURED LIVE LOGS & JS ERRORS)          */}
      {/* =================================================================== */}
      {subTab === "logs" && (
        <>
          <section className="ht-card">
            <div className="ht-toolbar">
              <div className="obs-seg">
                {["ALL", "ERROR", "WARN", "AUDIT", "INFO"].map((lvl) => (
                  <button
                    key={lvl}
                    type="button"
                    className={logLevel === lvl ? "is-active" : ""}
                    onClick={() => setLogLevel(lvl)}
                  >
                    {lvl}
                  </button>
                ))}
              </div>
              <select value={logSource} onChange={(e) => setLogSource(e.target.value)} aria-label="Nguồn log">
                <option value="all">Mọi nguồn</option>
                <option value="http">HTTP API</option>
                <option value="provider">Nguồn truyện ngoài</option>
                <option value="search">Tìm kiếm / SearchMeta</option>
                <option value="delta">DeltaSync</option>
                <option value="rank">RankSeeder</option>
                <option value="crawler">Crawler</option>
                <option value="safety">An toàn / Pháp lý</option>
                <option value="client">Lỗi trình duyệt (JS)</option>
                <option value="system">Hệ thống</option>
              </select>
              <input
                type="text"
                className="ht-search-input"
                value={logQuery}
                onChange={(e) => setLogQuery(e.target.value)}
                placeholder="Tìm trong nhật ký hoặc theo Trace ID..."
              />
              <button type="button" onClick={() => setLogsPaused((p) => !p)}>
                {logsPaused ? "▶ Tiếp tục" : "⏸ Tạm dừng"}
              </button>
              <button type="button" onClick={exportLogsNDJSON} disabled={logs.length === 0}>
                Xuất NDJSON
              </button>
            </div>

            <div className="obs-log-console">
              {logs.length === 0 ? (
                <div className="obs-log-empty">Không có dòng nhật ký nào khớp bộ lọc.</div>
              ) : (
                logs.map((lg) => (
                  <div key={lg.id} className={`obs-log-line is-${lg.level.toLowerCase()}`}>
                    <span className="obs-log-ts">{fmtTime(lg.ts)}</span>
                    <span className={`obs-log-lvl is-${lg.level.toLowerCase()}`}>{lg.level}</span>
                    <span className="obs-log-src">{lg.source}</span>
                    {lg.traceId && (
                      <button
                        type="button"
                        className="obs-log-trace"
                        onClick={() => jumpToTrace(lg.traceId!)}
                        title="Xem Span Waterfall của Trace này"
                      >
                        {lg.traceId}
                      </button>
                    )}
                    <span className="obs-log-msg">{lg.message}</span>
                  </div>
                ))
              )}
            </div>
            <div className="foot">
              Hiển thị {logs.length} / {logsTotal} bản ghi gần nhất trong bộ đệm vòng 500 dòng (~220 KB RAM · tuyệt đối không ghi nội dung chương hay mật khẩu).
            </div>
          </section>

          {/* Frontend Client JS Errors */}
          {data && (
            <section className="ht-card obs-panel">
              <h2>Lỗi JavaScript trên trình duyệt người đọc (24h)</h2>
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th>Thông báo lỗi</th>
                      <th>Trang</th>
                      <th>Thiết bị</th>
                      <th className="ht-right">Số lần</th>
                      <th className="ht-right">Gần nhất</th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.clientErrors.length === 0 ? (
                      <tr>
                        <td colSpan={5} className="ht-empty">
                          Tuyệt vời — 0 lỗi JavaScript trên trình duyệt người dùng!
                        </td>
                      </tr>
                    ) : (
                      data.clientErrors.map((ce) => (
                        <tr key={ce.key}>
                          <td className="obs-txt-err">{ce.message}</td>
                          <td><code>{ce.page}</code></td>
                          <td>{ce.device}</td>
                          <td className="ht-right ht-num ht-cell-strong">{format(ce.count)}</td>
                          <td className="ht-right ht-muted">{fmtAgo(ce.lastAt)}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </section>
          )}
        </>
      )}

      {/* =================================================================== */}
      {/* SUB-TAB 5: HẠ TẦNG, CACHES, NGUỒN TRUYỆN & BẢO MẬT                  */}
      {/* =================================================================== */}
      {data && subTab === "infra" && (
        <>
          <div className="ht-sys-grid">
            {/* CPU & System Load */}
            <section className="ht-card ht-sys-card">
              <div className="ht-sys-head">
                <div>
                  <h2>CPU &amp; Tải máy chủ EC2</h2>
                  <p>
                    {data.infra.goos} · {data.infra.goVersion} · {data.infra.cpuCores} vCPU
                  </p>
                </div>
                <span className={"ht-status-dot " + (data.infra.cpuPct > 80 ? "is-off" : "is-ok")}>
                  CPU {data.infra.cpuPct.toFixed(1)}%
                </span>
              </div>
              <div className="ht-stat-list">
                <div>
                  <span>Host CPU / Go Process CPU</span>
                  <b>
                    {data.infra.cpuPct.toFixed(1)}% / {data.infra.procCpuPct.toFixed(1)}%
                  </b>
                </div>
                <div>
                  <span>Load Average (1m / 5m / 15m)</span>
                  <b>
                    {data.infra.load1.toFixed(2)} / {data.infra.load5.toFixed(2)} / {data.infra.load15.toFixed(2)}
                  </b>
                </div>
                <div>
                  <span>File Descriptors (FDs mở)</span>
                  <b>
                    {data.infra.openFDs > 0 ? `${format(data.infra.openFDs)} / ${format(data.infra.maxFDs)}` : "— (macOS dev)"}
                  </b>
                </div>
                <div>
                  <span>Goroutines đang chạy</span>
                  <b>{format(data.infra.goroutines)}</b>
                </div>
              </div>
              <MiniSparkline
                values={data.infra.sysSeries.map((s) => s.cpuPct)}
                color="#395953"
                unit="%"
              />
            </section>

            {/* RAM & GC Health */}
            <section className="ht-card ht-sys-card">
              <div className="ht-sys-head">
                <div>
                  <h2>RAM Container &amp; Go Garbage Collector</h2>
                  <p>
                    {data.infra.cgroupMemMax > 0
                      ? `Giới hạn Docker: ${fmtBytes(data.infra.cgroupMemMax)}`
                      : "Chế độ chạy trực tiếp (không cgroup)"}
                  </p>
                </div>
                <span className={"ht-status-dot " + (cgroupPct >= 80 ? "is-off" : "is-ok")}>
                  {data.infra.cgroupMemMax > 0 ? `${cgroupPct}% limit` : fmtBytes(data.infra.heapAlloc)}
                </span>
              </div>
              <div className="ht-stat-list">
                <div>
                  <span>Container Working RAM / Limit</span>
                  <b>
                    {data.infra.cgroupMemUsed > 0
                      ? `${fmtBytes(data.infra.cgroupMemUsed)} / ${fmtBytes(data.infra.cgroupMemMax)}`
                      : `${fmtBytes(data.infra.memSys)} (Go Sys)`}
                  </b>
                </div>
                {(data.infra.cgroupFileCache || 0) > 0 && (
                  <div>
                    <span>OS Page Cache (SQLite mmap · tự thu hồi)</span>
                    <b>{fmtBytes(data.infra.cgroupFileCache)}</b>
                  </div>
                )}
                <div>
                  <span>Go Heap Alloc / Inuse / Sys</span>
                  <b>
                    {fmtBytes(data.infra.heapAlloc)} / {fmtBytes(data.infra.heapInuse)} / {fmtBytes(data.infra.memSys)}
                  </b>
                </div>
                <div>
                  <span>GC Pause gần nhất / Số vòng GC</span>
                  <b>
                    {data.infra.lastGCPauseMs.toFixed(2)} ms · {format(data.infra.numGC)} vòng ({data.infra.gcCpuPct}% CPU)
                  </b>
                </div>
                {data.infra.hostMemTotal > 0 && (
                  <div>
                    <span>Host EC2 RAM khả dụng</span>
                    <b>
                      Còn {fmtBytes(data.infra.hostMemAvail)} / {fmtBytes(data.infra.hostMemTotal)}
                    </b>
                  </div>
                )}
              </div>
              {data.infra.cgroupMemMax > 0 && (
                <div className="ht-bar-track">
                  <div className={"ht-bar-fill" + (cgroupPct >= 80 ? " is-warn" : "")} style={{ width: cgroupPct + "%" }} />
                </div>
              )}
              <MiniSparkline
                values={data.infra.sysSeries.map((s) => s.containerMb)}
                color="#047857"
                unit=" MB"
              />
            </section>

            {/* SQLite WAL + Disk + Connection Pool */}
            <section className="ht-card ht-sys-card">
              <div className="ht-sys-head">
                <div>
                  <h2>Cơ sở dữ liệu &amp; Ổ lưu trữ EC2</h2>
                  <p>{data.infra.db.driver || "SQLite WAL + FTS5"}</p>
                </div>
                <span className={"ht-status-dot " + (diskPct > 80 ? "is-off" : "is-ok")}>
                  Ổ đĩa {diskPct}%
                </span>
              </div>
              <div className="ht-stat-list">
                <div>
                  <span>Tệp DB chính (.db)</span>
                  <b>{fmtBytes(data.infra.db.dbBytes)}</b>
                </div>
                <div>
                  <span>Tệp Write-Ahead Log (-wal / -shm)</span>
                  <b>
                    {fmtBytes(data.infra.db.walBytes)} / {fmtBytes(data.infra.db.shmBytes)}
                  </b>
                </div>
                <div>
                  <span>SQL Pool (Open / InUse / Idle / Max)</span>
                  <b>
                    {data.infra.db.open} / {data.infra.db.inUse} / {data.infra.db.idle} / {data.infra.db.maxOpen}
                  </b>
                </div>
                <div>
                  <span>Hàng đợi SQL (WaitCount / WaitMs)</span>
                  <b>
                    {format(data.infra.db.waitCount)} lần · {format(data.infra.db.waitMs)} ms
                  </b>
                </div>
                <div>
                  <span>Ổ đĩa EC2 (Đã dùng / Còn trống)</span>
                  <b>
                    {fmtBytes(data.infra.diskUsed)} / còn {fmtBytes(data.infra.diskFree)}
                  </b>
                </div>
              </div>
              <div className="ht-bar-track">
                <div className={"ht-bar-fill" + (diskPct > 80 ? " is-warn" : "")} style={{ width: diskPct + "%" }} />
              </div>
            </section>

            {/* Security, Rate-Limiter & Compliance */}
            <section className="ht-card ht-sys-card">
              <div className="ht-sys-head">
                <div>
                  <h2>Bảo mật, Rate-Limit &amp; Tuân thủ Pháp lý</h2>
                  <p>Zero-Storage · Tường lửa 3 tầng · SLA gỡ bản quyền &lt; 24h</p>
                </div>
                <span className="ht-status-dot is-ok">
                  {data.security.allowStream ? "RAM Stream ON" : "Kill-Switch OFF"}
                </span>
              </div>
              <div className="ht-stat-list">
                <div>
                  <span>Kiểm tra / Chặn Rate-Limit (429)</span>
                  <b>
                    {format(data.security.rateLimitChecks)} /{" "}
                    <span className={data.security.rateLimitBlocks > 0 ? "obs-txt-warn" : ""}>
                      {format(data.security.rateLimitBlocks)} chặn
                    </span>{" "}
                    ({data.security.activeBuckets} bucket)
                  </b>
                </div>
                <div>
                  <span>Tường lửa chặn (Chủ quyền / 18+ / Thể loại / BQ)</span>
                  <b>
                    {format(data.security.compliance.blocked_sovereignty || 0)} /{" "}
                    {format(data.security.compliance.blocked_adult || 0)} /{" "}
                    {format(data.security.compliance.blocked_category || 0)} /{" "}
                    {format(data.security.compliance.blocked_rights || 0)}
                  </b>
                </div>
                <div>
                  <span>Yêu cầu gỡ bản quyền chờ xử lý</span>
                  <b>
                    {format(data.security.takedownPending)}
                    {data.security.takedownPending > 0 ? ` (lâu nhất ${data.security.takedownOldestH}g)` : " (Sạch)"}
                  </b>
                </div>
                <div>
                  <span>Góp ý mới chưa đọc</span>
                  <b>{format(data.security.feedbackNew)}</b>
                </div>
              </div>
              {data.security.topBlockedIPs.length > 0 && (
                <div className="obs-zero-box">
                  <span className="obs-sub-label">Top IP bị chạm Rate-Limit (đã ẩn 2 octet cuối):</span>
                  <div className="obs-tag-cloud">
                    {data.security.topBlockedIPs.map((x) => (
                      <span key={x.key} className="obs-tag is-warn">
                        {x.key} ×{format(x.count)}
                      </span>
                    ))}
                  </div>
                </div>
              )}
            </section>
          </div>

          {/* 6 In-RAM Caches Telemetry */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Hiệu suất 6 Bộ nhớ đệm RAM nội bộ (In-Memory Caches)</h2>
                <p>Đảm bảo Trang chủ &lt; 15ms, Tìm kiếm toàn kho &lt; 35ms, Mở truyện &lt; 25ms</p>
              </div>
            </div>
            <div className="obs-cache-grid">
              <div className="obs-cache-card">
                <div className="obs-cache-top">
                  <strong>SearchMeta (1,28M truyện)</strong>
                  <span className={"obs-tag " + (data.caches.searchMeta.loaded ? "is-ok" : "is-warn")}>
                    {data.caches.searchMeta.loaded ? "Đã nạp 100%" : "Đang nạp"}
                  </span>
                </div>
                <div className="obs-cache-val">{data.caches.searchMeta.ramMb} MB RAM</div>
                <small>
                  {format(data.caches.searchMeta.blocks)} paged blocks · Index Hán-Việt:{" "}
                  {data.caches.searchMeta.hanvietIndex ? "Bật ✓" : "Chưa"}
                </small>
              </div>

              {(
                [
                  ["FTS5 LRU Cache", `${data.caches.ftsCache.entries}/${data.caches.ftsCache.max} mục`, data.caches.ftsCache.hitRate, data.caches.ftsCache.hits, 0, data.caches.ftsCache.misses],
                  ["Home Shelves SWR", data.caches.homeCache.ageSec >= 0 ? `Tuổi ${data.caches.homeCache.ageSec}s` : "Chưa nạp", data.caches.homeCache.hitRate, data.caches.homeCache.hits, data.caches.homeCache.stale, data.caches.homeCache.misses],
                  ["Featured Books SWR", data.caches.booksCache.ageSec >= 0 ? `Tuổi ${data.caches.booksCache.ageSec}s` : "Chưa nạp", data.caches.booksCache.hitRate, data.caches.booksCache.hits, data.caches.booksCache.stale, data.caches.booksCache.misses],
                  ["Library Stats SWR", data.caches.statsCache.ageSec >= 0 ? `Tuổi ${data.caches.statsCache.ageSec}s` : "Chưa nạp", data.caches.statsCache.hitRate, data.caches.statsCache.hits, data.caches.statsCache.stale, data.caches.statsCache.misses],
                  ["TOC Titles Cache", `${data.caches.tocTitleCache.entries}/${data.caches.tocTitleCache.max} nguồn`, data.caches.tocTitleCache.hitRate, data.caches.tocTitleCache.hits, 0, data.caches.tocTitleCache.misses],
                ] as [string, string, number, number, number, number][]
              ).map(([name, meta, rate, hits, stale, misses]) => (
                <div key={name} className="obs-cache-card">
                  <div className="obs-cache-top">
                    <strong>{name}</strong>
                    <span className="obs-tag is-ok">{rate}% HIT</span>
                  </div>
                  <div className="obs-cache-val">{meta}</div>
                  <div className="ht-bar-track" style={{ margin: "6px 0" }}>
                    <div className="ht-bar-fill" style={{ width: rate + "%" }} />
                  </div>
                  <small>
                    Hit {format(hits)} · {stale > 0 ? `Stale ${format(stale)} · ` : ""}Miss {format(misses)}
                  </small>
                </div>
              ))}
            </div>
          </section>

          {/* Upstream Chinese Novel Providers Live Matrix */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Sức khỏe &amp; Độ trễ 18+ Nguồn truyện đầu vào (Upstream Providers)</h2>
                <p>Đo trực tiếp thời gian phản hồi tải chương, mục lục, văn án &amp; DeltaSync của từng nguồn</p>
              </div>
              <button type="button" onClick={() => onNavigate("sources")}>
                Quản lý nguồn →
              </button>
            </div>
            <div className="ht-table-wrap">
              <table className="ht-table">
                <thead>
                  <tr>
                    <th>Nguồn</th>
                    <th className="ht-right">Kho DB (Active / Tổng)</th>
                    <th className="ht-right">Gọi sống</th>
                    <th className="ht-right">Thành công</th>
                    <th className="ht-right">Lỗi / VIP / Failover</th>
                    <th className="ht-right">Avg</th>
                    <th className="ht-right">P95</th>
                    <th>Ghi chú gần nhất</th>
                  </tr>
                </thead>
                <tbody>
                  {data.providers.map((p) => (
                    <tr key={p.provider}>
                      <td>
                        <div className="ht-cell-strong">{p.name}</div>
                        <div className="ht-muted" style={{ fontSize: 11 }}>{p.provider}</div>
                      </td>
                      <td className="ht-right ht-num">
                        <b>{format(p.dbActive)}</b> / {format(p.dbTotal)}
                        {p.dbVip > 0 && <div className="ht-muted" style={{ fontSize: 10.5 }}>VIP: {format(p.dbVip)}</div>}
                      </td>
                      <td className="ht-right ht-num">
                        {format(p.requests)}
                        {p.requests > 0 && (
                          <div className="ht-muted" style={{ fontSize: 10.5 }}>
                            Ch:{p.chapterCalls} · TOC:{p.tocCalls} · D:{p.deltaCalls}
                          </div>
                        )}
                      </td>
                      <td className="ht-right ht-num">
                        {p.requests > 0 ? (
                          <span
                            className={
                              "obs-tag " +
                              (p.successRate >= 90 ? "is-ok" : p.successRate >= 60 ? "is-warn" : "is-err")
                            }
                          >
                            {p.successRate}%
                          </span>
                        ) : (
                          <span className="ht-muted">—</span>
                        )}
                      </td>
                      <td className="ht-right ht-num">
                        {p.errors > 0 ? <span className="obs-txt-err">{p.errors}</span> : "0"} / {p.vip} /{" "}
                        {p.failovers}
                      </td>
                      <td className="ht-right ht-num">{p.requests > 0 ? fmtMs(p.avgMs) : "—"}</td>
                      <td className="ht-right ht-num">{p.requests > 0 ? fmtMs(p.p95Ms) : "—"}</td>
                      <td style={{ maxWidth: 220, fontSize: 11.5 }} className="ht-muted">
                        {p.lastError ? (
                          <span className="obs-txt-err" title={p.lastError}>
                            {p.lastError.slice(0, 52)} ({fmtAgo(p.lastErrAt)})
                          </span>
                        ) : p.lastOkAt ? (
                          `OK · ${fmtAgo(p.lastOkAt)}`
                        ) : (
                          "Chưa gọi từ khi khởi động"
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>

          {/* Background Jobs & Schedulers */}
          <section className="ht-card obs-panel">
            <div className="obs-panel-head">
              <div>
                <h2>Lịch đồng bộ nền (DeltaSync 15p/60p · RankSeeder 2h · Full Crawlers)</h2>
                <p>{data.jobs.deltaSync?.note || "Tự động đồng bộ chương mới và điểm xếp hạng 3 trục"}</p>
              </div>
              <span
                className={
                  "ht-status-dot " +
                  (data.jobs.deltaSync?.running ? "is-off" : "is-ok")
                }
              >
                DeltaSync: {data.jobs.deltaSync?.running ? "Đang quét" : labels[data.jobs.deltaSync?.state || "idle"] || "Sẵn sàng"}
              </span>
            </div>
            <div className="ht-table-wrap">
              <table className="ht-table">
                <thead>
                  <tr>
                    <th>Tác vụ</th>
                    <th>Trạng thái</th>
                    <th className="ht-right">Trang / Đã cập nhật</th>
                    <th>Ghi chú</th>
                    <th className="ht-right">Cập nhật</th>
                  </tr>
                </thead>
                <tbody>
                  {(data.jobs.syncJobs || []).map((j) => (
                    <tr key={j.job_key}>
                      <td className="ht-cell-strong"><code>{j.job_key}</code></td>
                      <td>
                        <span className={"obs-tag " + (j.state === "running" ? "is-warn" : j.state === "failed" ? "is-err" : "is-ok")}>
                          {labels[j.state] || j.state}
                        </span>
                      </td>
                      <td className="ht-right ht-num">
                        {format(j.next_page)} / +{format(j.inserted)}
                      </td>
                      <td style={{ fontSize: 12 }} className="ht-muted">{j.note || "—"}</td>
                      <td className="ht-right ht-muted">{fmtAgo(j.updated_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        </>
      )}
    </div>
  );
}
