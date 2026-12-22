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
export type Book = {
  id: number | string;
  title: string;
  author: string;
  originalTitle?: string;
  genre?: string;
  status?: string;
  description?: string;
  hasCover?: number;
  cover?: string;
  total: number;
  bestTotal?: number;
  audioCount: number;
  reads: number;
  sourceCount?: number;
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
export const genre = (b: Book) =>
  b.genre ||
  (b.id === 2
    ? "Tiên hiệp"
    : Number(b.id) <= 4
      ? "Truyện ngắn"
      : "Chưa phân loại");
export const cover = (b: Book) =>
  (b.cover || b.hasCover) && /^\d+$/.test(String(b.id))
    ? base + "/api/books/" + b.id + "/cover"
    : b.cover || (b.id === 2 ? "/kiem.png" : "");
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
let session: Promise<Session> | undefined, checked: string | null;
export function getSession({ refresh = false } = {}): Promise<Session> {
  if (!accountsAvailable) return Promise.resolve({ disabled: true, items: [] });
  const token = sessionToken();
  if (!session || checked !== token || refresh) {
    checked = token;
    session = json<Session>("/api/me", {
      headers: token ? { Authorization: "Bearer " + token } : {},
    }).catch((e) => {
      session = undefined;
      throw e;
    });
  }
  return session;
}
export async function savePosition(item: Position, keepalive = false) {
  const token = sessionToken();
  if (token) {
    const response = await json<Session>("/api/shelf", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: "Bearer " + token,
      },
      body: JSON.stringify(item),
      keepalive,
    });
    session = Promise.resolve(response);
    return response.items;
  }
  const list = local<Position[]>("guestShelf", []);
  const next = [
    {
      ...list.find((x) => x.story === item.story),
      ...item,
      updated: Date.now(),
    },
    ...list.filter((x) => x.story !== item.story),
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
    json<T>(url, { signal: controller.signal })
      .then((data) => set({ url, data }))
      .catch((e) => {
        if (!controller.signal.aborted) set({ url, error: e.message });
      });
    return () => controller.abort();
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
export function useBooks() {
  return useData<Book[]>(demo ? "/stories.json" : base + "/api/books");
}
export function usePositions() {
  const [items, set] = useState<Position[]>([]);
  const [ready, mark] = useState(false);
  const [error, report] = useState("");
  const [signed, sign] = useState(false);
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
