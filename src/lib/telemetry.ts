import { base, demo, sessionToken } from "./api";

// Ultra-lightweight, privacy-first, first-party observability beacon (~1.2 KB gzip).
// - Zero cookies, zero PII, zero chapter text, zero third-party requests.
// - Never runs on /thanhtung admin routes.
// - Deferred via requestIdleCallback + navigator.sendBeacon so 0ms impact on LCP/FCP/TBT!

type BeaconPayload = {
  v: string;
  t: "pv" | "hb" | "vitals" | "err" | "translate";
  p: string;
  r?: string;
  d: "mobile" | "desktop" | "tablet";
  l: string;
  u: number;
  nid?: number;
  lcp?: number;
  fcp?: number;
  cls?: number;
  ttfb?: number;
  inp?: number;
  err?: string;
};

let initialized = false;
let lastTrackedPath = "";
let errCountSession = 0;
let lastTranslatePing = 0;
let vitalsSent = false;

const vitalsState = {
  lcp: 0,
  fcp: 0,
  cls: 0,
  ttfb: 0,
  inp: 0,
};

function getVisitorId(): string {
  try {
    let id = sessionStorage.getItem("tt_vid");
    if (!id) {
      const rand =
        typeof crypto !== "undefined" && typeof crypto.getRandomValues === "function"
          ? Array.from(crypto.getRandomValues(new Uint8Array(6)), (b) =>
              b.toString(16).padStart(2, "0"),
            ).join("")
          : Math.random().toString(36).slice(2, 12);
      id = rand + Date.now().toString(36).slice(-4);
      sessionStorage.setItem("tt_vid", id);
    }
    return id;
  } catch {
    return "anon" + Math.random().toString(36).slice(2, 10);
  }
}

function detectDevice(): "mobile" | "desktop" | "tablet" {
  const w = window.innerWidth || 1024;
  const ua = navigator.userAgent || "";
  if (/iPad|Tablet/i.test(ua) || (w >= 768 && w <= 1024 && "ontouchstart" in window)) {
    return "tablet";
  }
  if (w < 768 || /Mobile|Android|iPhone/i.test(ua)) {
    return "mobile";
  }
  return "desktop";
}

function detectLang(): string {
  try {
    const stored = localStorage.getItem("thongtha-lang") || document.documentElement.lang || "vi";
    if (stored.startsWith("en")) return "en";
    if (stored.startsWith("zh")) return "zh";
  } catch {
    // ignore
  }
  return "vi";
}

function extractNovelId(pathname: string): number | undefined {
  const m = pathname.match(/^\/truyen\/(\d+)/);
  if (!m) return undefined;
  const n = Number(m[1]);
  return Number.isFinite(n) && n > 0 ? n : undefined;
}

function referrerHost(): string {
  try {
    if (!document.referrer) return "";
    const u = new URL(document.referrer);
    if (u.hostname === window.location.hostname) return "";
    return u.hostname.replace(/^www\./, "").slice(0, 64);
  } catch {
    return "";
  }
}

function isAdminPath(pathname: string): boolean {
  return pathname === "/thanhtung" || pathname.startsWith("/thanhtung/");
}

function send(payload: BeaconPayload) {
  if (demo || typeof window === "undefined") return;
  if (isAdminPath(payload.p)) return;
  const url = base + "/api/t";
  const body = JSON.stringify(payload);
  try {
    if (typeof navigator.sendBeacon === "function") {
      const blob = new Blob([body], { type: "application/json" });
      if (navigator.sendBeacon(url, blob)) return;
    }
    void fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body,
      keepalive: true,
    }).catch(() => {});
  } catch {
    // Never affect user experience
  }
}

function basePayload(t: BeaconPayload["t"], pathname?: string): BeaconPayload {
  const p = pathname || window.location.pathname || "/";
  return {
    v: getVisitorId(),
    t,
    p: p.slice(0, 96),
    d: detectDevice(),
    l: detectLang(),
    u: sessionToken() ? 1 : 0,
    nid: extractNovelId(p),
  };
}

export function trackPageview(pathname?: string) {
  if (typeof window === "undefined") return;
  const p = pathname || window.location.pathname || "/";
  if (isAdminPath(p)) return;
  if (p === lastTrackedPath) return;
  lastTrackedPath = p;
  const payload = basePayload("pv", p);
  const ref = referrerHost();
  if (ref) payload.r = ref;
  send(payload);
}

export function trackClientTranslation() {
  if (typeof window === "undefined") return;
  const now = Date.now();
  if (now - lastTranslatePing < 2000) return;
  lastTranslatePing = now;
  send(basePayload("translate"));
}

function flushVitalsOnce() {
  if (vitalsSent) return;
  if (
    vitalsState.lcp <= 0 &&
    vitalsState.fcp <= 0 &&
    vitalsState.ttfb <= 0 &&
    vitalsState.cls <= 0 &&
    vitalsState.inp <= 0
  ) {
    return;
  }
  vitalsSent = true;
  const payload = basePayload("vitals");
  if (vitalsState.lcp > 0) payload.lcp = Math.round(vitalsState.lcp);
  if (vitalsState.fcp > 0) payload.fcp = Math.round(vitalsState.fcp);
  if (vitalsState.ttfb > 0) payload.ttfb = Math.round(vitalsState.ttfb);
  if (vitalsState.inp > 0) payload.inp = Math.round(vitalsState.inp);
  payload.cls = Math.round(vitalsState.cls * 10000) / 10000;
  send(payload);
}

function observeWebVitals() {
  if (typeof window === "undefined" || typeof PerformanceObserver === "undefined") return;
  try {
    const nav = performance.getEntriesByType("navigation")[0] as PerformanceNavigationTiming | undefined;
    if (nav && nav.responseStart > 0) {
      vitalsState.ttfb = nav.responseStart;
    }
  } catch {
    // ignore
  }
  const observe = (type: string, cb: (list: PerformanceObserverEntryList) => void) => {
    try {
      const po = new PerformanceObserver(cb);
      po.observe({ type, buffered: true } as PerformanceObserverInit);
    } catch {
      // Unsupported entry type in older browsers
    }
  };
  observe("largest-contentful-paint", (list) => {
    const entries = list.getEntries();
    const last = entries[entries.length - 1];
    if (last && last.startTime > 0) vitalsState.lcp = last.startTime;
  });
  observe("paint", (list) => {
    for (const e of list.getEntries()) {
      if (e.name === "first-contentful-paint" && e.startTime > 0) {
        vitalsState.fcp = e.startTime;
      }
    }
  });
  observe("layout-shift", (list) => {
    for (const e of list.getEntries() as Array<PerformanceEntry & { value?: number; hadRecentInput?: boolean }>) {
      if (!e.hadRecentInput && typeof e.value === "number") {
        vitalsState.cls += e.value;
      }
    }
  });
  observe("event", (list) => {
    for (const e of list.getEntries() as Array<PerformanceEntry & { duration?: number; interactionId?: number }>) {
      if (e.interactionId && typeof e.duration === "number" && e.duration > vitalsState.inp) {
        vitalsState.inp = e.duration;
      }
    }
  });

  // Send vitals when user leaves/hides tab OR after 12s steady state
  window.setTimeout(flushVitalsOnce, 12_000);
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") flushVitalsOnce();
  });
  window.addEventListener("pagehide", flushVitalsOnce);
}

export function initTelemetry() {
  if (initialized || typeof window === "undefined" || demo) return;
  if (isAdminPath(window.location.pathname)) return;
  initialized = true;

  const boot = () => {
    trackPageview(window.location.pathname);
    observeWebVitals();
  };
  if (typeof window.requestIdleCallback === "function") {
    window.requestIdleCallback(boot, { timeout: 2500 });
  } else {
    window.setTimeout(boot, 800);
  }

  // Visibility-aware 60s heartbeat (0 traffic when backgrounded)
  window.setInterval(() => {
    if (document.visibilityState !== "visible") return;
    if (isAdminPath(window.location.pathname)) return;
    send(basePayload("hb"));
  }, 60_000);

  // Passive uncaught JS error reporter (max 3 per session)
  const reportErr = (raw: string) => {
    if (errCountSession >= 3 || isAdminPath(window.location.pathname)) return;
    const msg = String(raw || "").trim().slice(0, 180);
    if (!msg) return;
    errCountSession++;
    const payload = basePayload("err");
    payload.err = msg;
    send(payload);
  };
  window.addEventListener("error", (ev) => {
    if (ev.message) reportErr(ev.message);
  });
  window.addEventListener("unhandledrejection", (ev) => {
    const reason = ev.reason;
    reportErr(reason instanceof Error ? reason.message : String(reason || "Unhandled rejection"));
  });
}
