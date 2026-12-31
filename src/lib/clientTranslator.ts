import { base, json } from "./api";
import { trackClientTranslation } from "./telemetry";

export type DictStage =
  | "idle"
  | "loading-hanviet"
  | "ready-hanviet"
  | "loading-full"
  | "ready-full"
  | "failed-full";

export type DictStatus = {
  stage: DictStage;
  progress: number;
};

export type LocalTranslationResult = {
  title: string;
  body: string;
  tokens?: [string, string][][];
  engine: "client-vietphrase" | "client-hanviet";
  stage: DictStage;
};

type OverrideResponse = {
  storyId: number;
  global: Record<string, string>;
  story: Record<string, string>;
};

let worker: Worker | null = null;
let currentStatus: DictStatus = { stage: "idle", progress: 0 };
let reqSeq = 1;
const pending = new Map<number, (res: LocalTranslationResult) => void>();
const listeners = new Set<(status: DictStatus) => void>();
const overrideCache = new Map<number, OverrideResponse>();

function getWorker(): Worker {
  if (!worker) {
    worker = new Worker(new URL("./vietphrase.worker.ts", import.meta.url), {
      type: "module",
    });
    worker.onmessage = (ev: MessageEvent) => {
      const msg = ev.data;
      if (!msg) return;
      if (msg.type === "stage") {
        currentStatus = {
          stage: msg.stage,
          progress: typeof msg.progress === "number" ? msg.progress : currentStatus.progress,
        };
        listeners.forEach((fn) => fn(currentStatus));
      } else if (msg.type === "translated") {
        const cb = pending.get(msg.id);
        if (cb) {
          pending.delete(msg.id);
          cb({
            title: msg.title,
            body: msg.body,
            tokens: msg.tokens,
            engine: msg.engine,
            stage: msg.stage,
          });
        }
      }
    };
  }
  return worker;
}

const AUTO_TRANSLATE_KEY = "thongtha-client-translate-optin";

export function readTranslateOptIn(): boolean {
  if (typeof window === "undefined") return false;
  try {
    return localStorage.getItem(AUTO_TRANSLATE_KEY) === "1";
  } catch {
    return false;
  }
}

export function writeTranslateOptIn(enabled: boolean): void {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(AUTO_TRANSLATE_KEY, enabled ? "1" : "0");
  } catch {
    // ignore storage errors
  }
}

export function getDictStage(): DictStage {
  return currentStatus.stage;
}

export function subscribeDictStage(fn: (status: DictStatus) => void): () => void {
  listeners.add(fn);
  fn(currentStatus);
  return () => listeners.delete(fn);
}

export function warmupClientDict() {
  if (typeof window === "undefined") return;
  getWorker().postMessage({ type: "warmup", apiBase: base });
}

export function clearOverrideCache(storyId?: number) {
  if (typeof storyId === "number") overrideCache.delete(storyId);
  else overrideCache.clear();
}

async function fetchOverrides(storyId: number): Promise<OverrideResponse> {
  if (overrideCache.has(storyId)) return overrideCache.get(storyId)!;
  try {
    const res = await json<OverrideResponse>(
      base + "/api/dict/overrides?story=" + encodeURIComponent(String(storyId || 0)),
    );
    overrideCache.set(storyId, res);
    return res;
  } catch {
    return { storyId, global: {}, story: {} };
  }
}

export async function translateChapterLocally(params: {
  title: string;
  body: string;
  storyId?: number;
  waitFull?: boolean;
}): Promise<LocalTranslationResult> {
  trackClientTranslation();
  const ov = await fetchOverrides(params.storyId || 0);
  const w = getWorker();
  const id = reqSeq++;
  return new Promise((resolve) => {
    pending.set(id, resolve);
    w.postMessage({
      type: "translate",
      id,
      apiBase: base,
      title: params.title,
      body: params.body,
      storyOverrides: ov.story,
      globalOverrides: ov.global,
      waitFull: !!params.waitFull,
    });
  });
}
