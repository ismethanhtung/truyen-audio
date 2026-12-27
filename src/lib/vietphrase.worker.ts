/// <reference lib="webworker" />

// Client-side VietPhrase + HanViet Translation Engine (runs 100% on user's device).
// Mirrors backend/text.go flatDict binary-search architecture with zero GC overhead.

const DB_NAME = "thongtha-dict-v1";
const STORE_NAME = "assets";

const PUNCT: Record<string, string> = {
  "\u3000": " ",
  "，": ", ",
  "。": ". ",
  "！": "! ",
  "？": "? ",
  "：": ": ",
  "；": "; ",
  "、": ", ",
  "（": " (",
  "）": ") ",
  "【": " [",
  "】": "] ",
  "《": " «",
  "》": "» ",
  "「": " “",
  "」": "” ",
  "『": " ‘",
  "』": "’ ",
  "“": " “",
  "”": "” ",
  "‘": " ‘",
  "’": "’ ",
  "……": "… ",
  "—": " — ",
  "－": "-",
  "～": "~",
};

const encoder = new TextEncoder();
const decoder = new TextDecoder("utf-8");

let hanVietMap: Map<string, string> = new Map();
let blacklist: string[] = [];

// Flat sorted dictionary buffer (same layout as backend/text.go flatDict)
let rawBytes: Uint8Array | null = null;
let kOffs: Uint32Array = new Uint32Array(0);
let vOffs: Uint32Array = new Uint32Array(0);
let kLens: Uint16Array = new Uint16Array(0);
let vLens: Uint16Array = new Uint16Array(0);
let entryCount = 0;

let dictStage:
  | "idle"
  | "loading-hanviet"
  | "ready-hanviet"
  | "loading-full"
  | "ready-full"
  | "failed-full" = "idle";
let initPromise: Promise<void> | null = null;
let fullPromise: Promise<void> | null = null;

function broadcastStage(stage: typeof dictStage, progress?: number) {
  dictStage = stage;
  self.postMessage({ type: "stage", stage, progress });
}

function openDB(): Promise<IDBDatabase | null> {
  return new Promise((resolve) => {
    try {
      const req = indexedDB.open(DB_NAME, 1);
      req.onupgradeneeded = () => {
        const db = req.result;
        if (!db.objectStoreNames.contains(STORE_NAME)) {
          db.createObjectStore(STORE_NAME);
        }
      };
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

async function idbGet(key: string): Promise<ArrayBuffer | null> {
  const db = await openDB();
  if (!db) return null;
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE_NAME, "readonly");
      const req = tx.objectStore(STORE_NAME).get(key);
      req.onsuccess = () => resolve((req.result as ArrayBuffer) || null);
      req.onerror = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

async function idbSet(key: string, val: ArrayBuffer): Promise<void> {
  const db = await openDB();
  if (!db) return;
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(STORE_NAME, "readwrite");
      tx.objectStore(STORE_NAME).put(val, key);
      tx.oncomplete = () => resolve();
      tx.onerror = () => resolve();
    } catch {
      resolve();
    }
  });
}

async function fetchCachedBytes(
  apiBase: string,
  path: string,
  cacheKey: string,
  onProgress?: (pct: number) => void,
): Promise<ArrayBuffer | null> {
  const cached = await idbGet(cacheKey);
  if (cached && cached.byteLength > 0) {
    onProgress?.(100);
    return cached;
  }
  try {
    const res = await fetch(apiBase + path);
    if (!res.ok) return null;
    if (onProgress && res.body) {
      const total = Number(res.headers.get("Content-Length") || 0);
      const reader = res.body.getReader();
      const chunks: Uint8Array[] = [];
      let received = 0;
      let lastPct = -1;
      for (;;) {
        const { done, value } = await reader.read();
        if (done) break;
        if (value) {
          chunks.push(value);
          received += value.byteLength;
          if (total > 0) {
            // Note: received is uncompressed bytes if browser decoded gzip; cap smoothly at 99% until done
            const pct = Math.min(99, Math.round((received / Math.max(total, 50_900_000)) * 100));
            if (pct !== lastPct) {
              lastPct = pct;
              onProgress(pct);
            }
          }
        }
      }
      const merged = new Uint8Array(received);
      let offset = 0;
      for (const c of chunks) {
        merged.set(c, offset);
        offset += c.byteLength;
      }
      onProgress(100);
      if (merged.byteLength > 0) {
        void idbSet(cacheKey, merged.buffer);
      }
      return merged.buffer;
    }
    const buf = await res.arrayBuffer();
    if (buf.byteLength > 0) {
      void idbSet(cacheKey, buf);
    }
    return buf;
  } catch {
    return null;
  }
}

function parseHanViet(buf: ArrayBuffer) {
  const text = decoder.decode(buf).replace(/\r\n/g, "\n");
  const map = new Map<string, string>();
  for (const line of text.split("\n")) {
    const eq = line.indexOf("=");
    if (eq <= 0) continue;
    const k = line.slice(0, eq).trim();
    let v = line.slice(eq + 1).trim();
    if (!k || !v) continue;
    const slash = v.search(/[\/|]/);
    if (slash > 0) v = v.slice(0, slash).trim();
    map.set(k, v);
  }
  hanVietMap = map;
}

function parseBlacklist(buf: ArrayBuffer) {
  const text = decoder.decode(buf).replace(/\r\n/g, "\n");
  const list: string[] = [];
  for (const line of text.split("\n")) {
    const t = line.trim();
    if (!t || t.startsWith("#") || t.startsWith("BLACKLIST")) continue;
    list.push(t);
  }
  blacklist = list;
}

function parseFlatBundle(buf: ArrayBuffer) {
  const bytes = new Uint8Array(buf);
  let lines = 1;
  for (let i = 0; i < bytes.length; i++) {
    if (bytes[i] === 10) lines++;
  }
  const ko = new Uint32Array(lines);
  const vo = new Uint32Array(lines);
  const kl = new Uint16Array(lines);
  const vl = new Uint16Array(lines);

  let count = 0;
  let pos = 0;
  const len = bytes.length;
  while (pos < len) {
    let lineEnd = pos;
    while (lineEnd < len && bytes[lineEnd] !== 10) lineEnd++;
    let end = lineEnd;
    if (end > pos && bytes[end - 1] === 13) end--;

    let tab = -1;
    for (let i = pos; i < end; i++) {
      if (bytes[i] === 9) {
        tab = i;
        break;
      }
    }
    if (tab > pos) {
      const kLen = tab - pos;
      const vStart = tab + 1;
      const vLen = end - vStart;
      if (kLen <= 65535 && vLen <= 65535) {
        ko[count] = pos;
        vo[count] = vStart;
        kl[count] = kLen;
        vl[count] = vLen;
        count++;
      }
    }
    pos = lineEnd + 1;
  }
  rawBytes = bytes;
  kOffs = ko;
  vOffs = vo;
  kLens = kl;
  vLens = vl;
  entryCount = count;
}

function compareKey(idx: number, target: Uint8Array): number {
  const bytes = rawBytes!;
  const off = kOffs[idx];
  const kLen = kLens[idx];
  const tLen = target.length;
  const minLen = kLen < tLen ? kLen : tLen;
  for (let i = 0; i < minLen; i++) {
    const diff = bytes[off + i] - target[i];
    if (diff !== 0) return diff;
  }
  return kLen - tLen;
}

function lookupFlat(key: string): string | null {
  if (!rawBytes || entryCount === 0) return null;
  const target = encoder.encode(key);
  let lo = 0;
  let hi = entryCount;
  while (lo < hi) {
    const mid = (lo + hi) >>> 1;
    if (compareKey(mid, target) < 0) lo = mid + 1;
    else hi = mid;
  }
  if (lo < entryCount && compareKey(lo, target) === 0) {
    const vLen = vLens[lo];
    if (vLen === 0) return "";
    const vOff = vOffs[lo];
    const full = decoder.decode(rawBytes.subarray(vOff, vOff + vLen));
    const slash = full.indexOf("/");
    return slash >= 0 ? full.slice(0, slash) : full;
  }
  return null;
}

async function ensureQuickDict(apiBase: string) {
  if (hanVietMap.size > 0) return;
  if (!initPromise) {
    initPromise = (async () => {
      broadcastStage("loading-hanviet");
      const [hvBuf, blBuf] = await Promise.all([
        fetchCachedBytes(apiBase, "/api/dict/hanviet", "hanviet-v1"),
        fetchCachedBytes(apiBase, "/api/dict/blacklist", "blacklist-v1"),
      ]);
      if (hvBuf) parseHanViet(hvBuf);
      if (blBuf) parseBlacklist(blBuf);
      broadcastStage(entryCount > 0 ? "ready-full" : "ready-hanviet");
    })();
  }
  await initPromise;
}

async function ensureFullDict(apiBase: string) {
  if (entryCount > 0) return;
  if (!fullPromise) {
    fullPromise = (async () => {
      await ensureQuickDict(apiBase);
      broadcastStage("loading-full", 0);
      const buf = await fetchCachedBytes(apiBase, "/api/dict/bundle", "bundle-v1", (pct) => {
        broadcastStage("loading-full", pct);
      });
      if (buf) {
        parseFlatBundle(buf);
        broadcastStage("ready-full", 100);
      } else {
        fullPromise = null;
        broadcastStage("failed-full", 0);
      }
    })();
  }
  await fullPromise;
}

function isCJKOrDigit(ch: string): boolean {
  const code = ch.charCodeAt(0);
  return code >= 0x3400 || (code >= 48 && code <= 57);
}

function isDigit(ch: string): boolean {
  const code = ch.charCodeAt(0);
  return code >= 48 && code <= 57;
}

function cleanupVietnamese(raw: string): string {
  let result = raw
    .replace(/[ \t\r]+/g, " ")
    .replace(/\n[ \t]+/g, "\n")
    .replace(/[ \t]+\n/g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .replace(/\{([^{}:]+):[^{}]*\}/g, "$1")
    .replace(/ +([,.;:!?…\)\]])/g, "$1")
    .replace(/([\(\[“‘«]) +/g, "$1")
    .replace(/(\d)([A-Za-zÀ-ỹ])/g, "$1 $2")
    .replace(/([A-Za-zÀ-ỹ])(\d)/g, "$1 $2")
    .trim();

  let upper = true;
  let out = "";
  for (const ch of result) {
    if ("\n.!?…“‘".includes(ch)) {
      upper = true;
      out += ch;
    } else if (/[\p{L}\p{N}]/u.test(ch)) {
      out += upper ? ch.toUpperCase() : ch;
      upper = false;
    } else {
      out += ch;
    }
  }
  return out;
}

function translateText(
  text: string,
  storyOv: Record<string, string>,
  globalOv: Record<string, string>,
): string {
  if (!text) return "";
  let clean = text;
  for (const b of blacklist) {
    if (b && clean.includes(b)) {
      clean = clean.split(b).join("");
    }
  }

  const runes = Array.from(clean);
  const n = runes.length;
  const hasStory = Object.keys(storyOv).length > 0;
  const hasGlobal = Object.keys(globalOv).length > 0;
  const useFull = entryCount > 0;
  let out = "";

  for (let i = 0; i < n; ) {
    const c = runes[i];
    const punct = PUNCT[c];
    if (punct !== undefined) {
      out += punct;
      i++;
      continue;
    }
    if (isCJKOrDigit(c)) {
      let matched = false;
      const maxJ = Math.min(i + 16, n);

      if (hasStory) {
        for (let j = maxJ; j > i; j--) {
          const slice = runes.slice(i, j).join("");
          if (storyOv[slice] !== undefined) {
            out += storyOv[slice] + " ";
            i = j;
            matched = true;
            break;
          }
        }
      }
      if (matched) continue;

      if (hasGlobal) {
        for (let j = maxJ; j > i; j--) {
          const slice = runes.slice(i, j).join("");
          if (globalOv[slice] !== undefined) {
            out += globalOv[slice] + " ";
            i = j;
            matched = true;
            break;
          }
        }
      }
      if (matched) continue;

      const minJ = isDigit(c) ? i + 1 : i;
      if (useFull) {
        for (let j = maxJ; j > minJ; j--) {
          const slice = runes.slice(i, j).join("");
          const v = lookupFlat(slice);
          if (v !== null) {
            if (v !== "") out += v + " ";
            i = j;
            matched = true;
            break;
          }
        }
      }
      if (matched) continue;

      const hv = hanVietMap.get(c);
      if (hv) {
        out += hv + " ";
        i++;
        continue;
      }
    }
    out += c;
    i++;
  }

  return cleanupVietnamese(out);
}

function capitalizeFirstLetter(s: string): string {
  for (let i = 0; i < s.length; i++) {
    const ch = s[i];
    if (/[\p{L}\p{N}]/u.test(ch)) {
      return s.slice(0, i) + ch.toUpperCase() + s.slice(i + 1);
    }
  }
  return s;
}

function translateParagraphTokens(
  text: string,
  storyOv: Record<string, string>,
  globalOv: Record<string, string>,
): [string, string][] {
  if (!text) return [];
  let clean = text;
  for (const b of blacklist) {
    if (b && clean.includes(b)) {
      clean = clean.split(b).join("");
    }
  }

  const runes = Array.from(clean);
  const n = runes.length;
  const hasStory = Object.keys(storyOv).length > 0;
  const hasGlobal = Object.keys(globalOv).length > 0;
  const useFull = entryCount > 0;
  const tokens: [string, string][] = [];
  let capNext = true;

  const pushTok = (rawVi: string, zh: string) => {
    let vi = rawVi
      .replace(/\{([^{}:]+):[^{}]*\}/g, "$1")
      .replace(/[ \t\r]+/g, " ")
      .trim();
    if (!vi) return;
    if (zh && capNext) {
      vi = capitalizeFirstLetter(vi);
      capNext = false;
    } else if (!zh) {
      if (/[.!?…“‘]$/.test(vi)) capNext = true;
      else if (/[\p{L}\p{N}]/u.test(vi)) capNext = false;
    } else {
      capNext = false;
    }
    tokens.push([vi, zh]);
  };

  for (let i = 0; i < n; ) {
    const c = runes[i];
    const punct = PUNCT[c];
    if (punct !== undefined) {
      const pTrim = punct.trim();
      if (pTrim) pushTok(pTrim, "");
      i++;
      continue;
    }
    if (isCJKOrDigit(c)) {
      let matched = false;
      const maxJ = Math.min(i + 16, n);

      if (hasStory) {
        for (let j = maxJ; j > i; j--) {
          const slice = runes.slice(i, j).join("");
          if (storyOv[slice] !== undefined) {
            pushTok(storyOv[slice], slice);
            i = j;
            matched = true;
            break;
          }
        }
      }
      if (matched) continue;

      if (hasGlobal) {
        for (let j = maxJ; j > i; j--) {
          const slice = runes.slice(i, j).join("");
          if (globalOv[slice] !== undefined) {
            pushTok(globalOv[slice], slice);
            i = j;
            matched = true;
            break;
          }
        }
      }
      if (matched) continue;

      const minJ = isDigit(c) ? i + 1 : i;
      if (useFull) {
        for (let j = maxJ; j > minJ; j--) {
          const slice = runes.slice(i, j).join("");
          const v = lookupFlat(slice);
          if (v !== null) {
            if (v !== "") pushTok(v, slice);
            i = j;
            matched = true;
            break;
          }
        }
      }
      if (matched) continue;

      const hv = hanVietMap.get(c);
      if (hv) {
        pushTok(hv, c);
        i++;
        continue;
      }
      pushTok(c, "");
      i++;
      continue;
    }
    if (/\s/.test(c)) {
      i++;
      continue;
    }
    let j = i + 1;
    while (j < n && !/\s/.test(runes[j]) && !isCJKOrDigit(runes[j]) && PUNCT[runes[j]] === undefined) {
      j++;
    }
    const word = runes.slice(i, j).join("");
    pushTok(word, "");
    i = j;
  }

  return tokens;
}

function translateBodyWithTokens(
  body: string,
  storyOv: Record<string, string>,
  globalOv: Record<string, string>,
): { body: string; tokens: [string, string][][] } {
  if (!body) return { body: "", tokens: [] };
  const rawParas = body.split(/\n+/).map((p) => p.trim()).filter(Boolean);
  const tokens: [string, string][][] = [];
  const viParas: string[] = [];
  for (const p of rawParas) {
    const pToks = translateParagraphTokens(p, storyOv, globalOv);
    if (pToks.length === 0) continue;
    tokens.push(pToks);
    viParas.push(cleanupVietnamese(pToks.map((t) => t[0]).join(" ")));
  }
  return { body: viParas.join("\n"), tokens };
}

self.onmessage = async (ev: MessageEvent) => {
  const msg = ev.data;
  if (!msg || typeof msg !== "object") return;

  if (msg.type === "warmup") {
    await ensureQuickDict(msg.apiBase || "");
    void ensureFullDict(msg.apiBase || "");
    return;
  }

  if (msg.type === "translate") {
    const { id, apiBase, title, body, storyOverrides, globalOverrides } = msg;
    await ensureQuickDict(apiBase || "");
    // Always load the full 1.38M VietPhrase bundle (cached in IndexedDB after first load)
    await ensureFullDict(apiBase || "");

    const sOv = storyOverrides || {};
    const gOv = globalOverrides || {};
    const viTitle = translateText(title || "", sOv, gOv);
    const { body: viBody, tokens } = translateBodyWithTokens(body || "", sOv, gOv);
    self.postMessage({
      type: "translated",
      id,
      title: viTitle,
      body: viBody,
      tokens,
      engine: entryCount > 0 ? "client-vietphrase" : "client-hanviet",
      stage: dictStage,
    });
  }
};
