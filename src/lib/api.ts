import { useEffect, useState } from "react";
export type NovelSource = {
  id: number;
  provider: string;
  name: string;
  externalId: string;
  sourceUrl: string;
  chapterCount: number;
  health: "active" | "vip_only" | "blocked" | "dead" | "mismatch" | string;
  healthNote?: string;
  pullable?: boolean;
  tocFetchedAt?: number;
};
export type Chapter = {
  id: number;
  page: string;
  title: string;
  audio?: number;
  body: string;
  quality?: string;
  source_number?: string;
  engine?: string;
  sourceId?: number;
  provider?: string;
  cached?: boolean;
  note?: string;
  tokens?: [string, string][][];
};
export type BlockedStats = {
  total: number;
  sovereignty: number;
  adult: number;
  category: number;
  rights: number;
};
export type SystemPolicy = {
  allowServerStream: boolean;
  zeroStorage: boolean;
  r2ChapterCache: boolean;
  clientTranslationOnly: boolean;
  audioEnabled: boolean;
  textOnlyCatalog: boolean;
  coverImagesEnabled: boolean;
  copiedSynopsisEnabled: boolean;
  publicEmbedEnabled: boolean;
  socialFeaturesEnabled: boolean;
  commercialPaywall: boolean;
  safetyFirewallEnabled: boolean;
  takedownSlaHours: number;
  contactEmail: string;
  blockedStats?: BlockedStats;
  legalFramework: string[];
};
export type TakedownPayload = {
  novelId?: number;
  targetUrl?: string;
  title?: string;
  claimantName: string;
  claimantEmail: string;
  organization?: string;
  officialUrl?: string;
  proofNote: string;
};
export type TakedownResponse = {
  id: number;
  status: string;
  novelId?: number;
  contactEmail: string;
  message: string;
};
export type Book = {
  id: number | string;
  title: string;
  author: string;
  originalTitle?: string;
  hanvietTitle?: string;
  genre?: string;
  status?: string;
  description?: string;
  ephemeralDescription?: string;
  hasCover?: number;
  cover?: string;
  total: number;
  bestTotal?: number;
  audioCount: number;
  reads: number;
  sourceCount?: number;
  qualityScore?: number;
  trendScore?: number;
  classicScore?: number;
  rankBadges?: string;
  sources?: NovelSource[];
  activeSourceId?: number;
  activeSource?: {
    id: number;
    provider: string;
    name: string;
    health: string;
    healthNote?: string;
    tocFetchedAt?: number;
    tocError?: string;
  };
  latest?: string;
  updated_at?: number;
  pending?: boolean;
  canonicalId?: number;
  chapters?: Chapter[];
  rightsBlocked?: boolean;
  rightsHolder?: string;
  officialUrl?: string;
  streamAllowed?: boolean;
};
export type Position = {
  story: number;
  page?: string;
  seq?: number;
  seconds?: number;
  paragraph?: number;
  saved?: boolean | number;
  updated?: number;
};
export type Session = {
  email?: string;
  clientId?: string;
  disabled?: boolean;
  items: Position[];
};
const flags =
  typeof document === "undefined" ? {} : document.documentElement.dataset;
export const accountsAvailable =
  flags.public !== "true" || flags.accounts === "true";
export const demo = flags.api === "demo";
export const base = demo ? "" : flags.api || "";
export function sessionToken() {
  try {
    return accountsAvailable ? sessionStorage.getItem("session") : null;
  } catch {
    return null;
  }
}
export function local<T>(key: string, initial: T): T {
  try {
    return JSON.parse(localStorage.getItem(key) || "null") ?? initial;
  } catch {
    return initial;
  }
}
export const norm = (s: string) =>
  s.toLowerCase().normalize("NFD").replace(/\p{M}/gu, "").replaceAll("đ", "d");
export const format = (n: number) => n.toLocaleString("vi-VN");
export const formatCh = (n?: number | null) =>
  n && n > 0 ? format(n) : "??";
export const formatChLong = (n?: number | null) =>
  n && n > 0 ? `${format(n)} chương` : "Chưa xác định";
export const genre = (b: Book) =>
  b.genre ||
  (b.id === 2
    ? "Tiên hiệp"
    : Number(b.id) <= 4
      ? "Truyện ngắn"
      : "Chưa phân loại");
// External cover_url metadata (zero server binary storage; falls back to typographic cover if missing/failed).
export const cover = (b: Book) => (b.cover || "").trim();
export const isPrologue = (c: Pick<Chapter, "title">) =>
  /^(mở đầu|lời mở đầu|lời nói đầu|văn án|tiết tử|tự chương|tự|dẫn tử|序章|序言|序幕|序|楔子|引子|简介|前言)/iu.test(
    c.title.trim(),
  );
export const chapterLabel = (c: Chapter) =>
  isPrologue(c) || /^(chương\s*\d|chapter\s*\d|第.+[章节回])/iu.test(c.title.trim())
    ? c.title
    : "Chương " + format(c.id) + " · " + c.title;
export async function json<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, { cache: "no-store", ...options });
  if (!response.ok) {
    const data = await response.json().catch(() => null);
    throw Error(data?.error || "Không tải được dữ liệu. Hãy thử lại.");
  }
  return response.json();
}
export function api(
  path: string,
  data: Record<string, string>,
  token?: string | null,
) {
  if (!accountsAvailable) throw Error("Bản xem công khai chưa mở đăng nhập.");
  return json<{ email?: string; token?: string }>("/api/" + path, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: "Bearer " + token } : {}),
    },
    body: JSON.stringify(data),
  });
}
function normalizeSession(s: Session): Session {
  return {
    ...s,
    items: (s.items || []).map((it) => ({
      ...it,
      story: Number(it.story),
      saved: Boolean(Number(it.saved)),
      seq: it.seq != null ? Number(it.seq) : undefined,
      paragraph: it.paragraph != null ? Number(it.paragraph) : undefined,
      updated: it.updated != null ? Number(it.updated) : undefined,
    })),
  };
}
let session: Promise<Session> | undefined, checked: string | null;
export function getSession({ refresh = false } = {}): Promise<Session> {
  if (!accountsAvailable) return Promise.resolve({ disabled: true, items: [] });
  const token = sessionToken();
  if (!session || checked !== token || refresh) {
    checked = token;
    session = json<Session>("/api/me", {
      headers: token ? { Authorization: "Bearer " + token } : {},
    })
      .then(normalizeSession)
      .catch((e) => {
        session = undefined;
        throw e;
      });
  }
  return session;
}
export async function savePosition(item: Position, keepalive = false) {
  const cleanItem: Position = {
    ...item,
    story: Number(item.story),
    ...(item.seq != null ? { seq: Number(item.seq) } : {}),
    ...(item.paragraph != null ? { paragraph: Number(item.paragraph) } : {}),
    ...(item.seconds != null ? { seconds: Number(item.seconds) } : {}),
  };
  const token = sessionToken();
  if (token) {
    const response = normalizeSession(
      await json<Session>("/api/shelf", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: "Bearer " + token,
        },
        body: JSON.stringify(cleanItem),
        keepalive,
      }),
    );
    session = Promise.resolve(response);
    return response.items;
  }
  const list = local<Position[]>("guestShelf", []);
  const next = [
    {
      ...list.find((x) => Number(x.story) === cleanItem.story),
      ...cleanItem,
      updated: Date.now(),
    },
    ...list.filter((x) => Number(x.story) !== cleanItem.story),
  ];
  localStorage.setItem("guestShelf", JSON.stringify(next));
  return next;
}
export function useData<T>(url: string) {
  const [value, set] = useState<{ url: string; data?: T; error?: string }>({
    url: "",
  });
  useEffect(() => {
    if (!url) return;
    const controller = new AbortController();
    const isPublicCatalog =
      url.endsWith("/api/home") ||
      url.endsWith("/api/books") ||
      url.endsWith("/api/stats") ||
      url.includes("/api/library");
    let timer = 0;

    const load = (attempt: number) => {
      json<T>(url, {
        signal: controller.signal,
        cache: isPublicCatalog ? "default" : "no-store",
      })
        .then((data) => {
          if (!controller.signal.aborted) set({ url, data });
        })
        .catch((e) => {
          if (controller.signal.aborted) return;
          if (attempt < 2) {
            timer = window.setTimeout(() => load(attempt + 1), 1000 * (attempt + 1));
          } else {
            set({ url, error: e.message });
          }
        });
    };

    load(0);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [url]);
  return value.url === url ? value : { url };
}
export const looksLikeNovelUrl = (s: string) =>
  /^(?:https?:\/\/)?(?:www\.|book\.|m\.|b\.)?[a-z0-9.-]+\.(?:com|cn|cc|net|org|tw|click|info|pro|vip)\/\S+/i.test(
    s.trim(),
  );
export function embedNovelUrl(url: string) {
  return json<{
    novelId: number;
    sourceId: number;
    provider: string;
    title: string;
    chapters: number;
    health: string;
    existed?: boolean;
    url: string;
  }>(base + "/api/embed", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ url: url.trim() }),
  });
}
export type ModerationItem = {
  id: number;
  provider: string;
  original_title: string;
  title: string;
  author: string;
  reason: string;
  matched_rule: string;
  created_at: number;
};
export type ModerationResponse = {
  stats: {
    total: number;
    sovereignty: number;
    adult: number;
    category: number;
    rights: number;
  };
  blacklistCount: number;
  loggedTotal: number;
  total: number;
  page: number;
  pages: number;
  items: ModerationItem[];
};
export function fetchPolicy() {
  return json<SystemPolicy>(base + "/api/policy");
}
export function fetchModerationLog(reason = "all", q = "", page = 1) {
  const params = new URLSearchParams();
  if (reason && reason !== "all") params.set("reason", reason);
  if (q.trim()) params.set("q", q.trim());
  if (page > 1) params.set("page", String(page));
  const qs = params.toString();
  return json<ModerationResponse>(base + "/api/moderation" + (qs ? "?" + qs : ""));
}
export function submitTakedown(payload: TakedownPayload) {
  return json<TakedownResponse>(base + "/api/takedown", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
}
export function deleteMyAccount() {
  const token = sessionToken();
  return json<{ deleted: boolean; message: string }>(base + "/api/me/delete", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: "Bearer " + token } : {}),
    },
    body: "{}",
  });
}
export type HomeAuthor = {
  name: string;
  bookCount: number;
  totalChapters: number;
  topBook: Book;
};

export type HomeShelves = {
  hero: Book[];
  featured: Book[];
  trending: Book[];
  newHot: Book[];
  classic: Book[];
  byChapters: Book[];
  byGenre: Record<string, Book[]>;
  topAuthors: HomeAuthor[];
  scored?: boolean;
};

export function useHomeShelves() {
  return useData<HomeShelves>(demo ? "" : base + "/api/home");
}

export function useBooks() {
  return useData<Book[]>(demo ? "/stories.json" : base + "/api/books");
}
export function usePositions() {
  const [items, set] = useState<Position[]>([]);
  const [ready, mark] = useState(false);
  const [error, report] = useState("");
  const [signed, sign] = useState(() => Boolean(sessionToken()));
  useEffect(() => {
    const refresh = () => {
      if (!sessionToken()) {
        set(local("guestShelf", []));
        sign(false);
        mark(true);
        return;
      }
      getSession({ refresh: true })
        .then((me) => {
          if (!me.email) {
            sessionStorage.removeItem("session");
            set(local("guestShelf", []));
          } else set(me.items);
          sign(!!me.email);
          mark(true);
        })
        .catch(() => report("Chưa đồng bộ được tủ truyện."));
    };
    refresh();
    window.addEventListener("pageshow", refresh);
    return () => window.removeEventListener("pageshow", refresh);
  }, []);
  return { items, set, ready, error, signed };
}
