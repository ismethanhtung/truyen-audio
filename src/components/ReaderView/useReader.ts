import { useEffect, useRef, useState } from "react";
import {
  base,
  chapterLabel,
  demo,
  savePosition,
  useData,
  usePositions,
  type Book,
  type Chapter,
} from "../../lib/api";
import {
  clearOverrideCache,
  readTranslateOptIn,
  subscribeDictStage,
  translateChapterLocally,
  warmupClientDict,
  writeTranslateOptIn,
  type DictStage,
  type DictStatus,
} from "../../lib/clientTranslator";
import {
  readLocalTextFile,
  splitLocalChapters,
  type LocalChapter,
} from "../../lib/localFileParser";

export type ReaderTheme = "light" | "sepia" | "dark";
export type ReaderFont = "sans" | "serif";
export type ReaderAlign = "left" | "center" | "justify" | "right";

export type ReaderPrefs = {
  bgColor: string;
  textColor: string;
  textShadow: boolean;
  lineHeight: number;
  fontFamily: string;
  textAlign: ReaderAlign;
  textIndent: boolean;
};

const DEFAULT_PREFS: ReaderPrefs = {
  bgColor: "",
  textColor: "",
  textShadow: false,
  lineHeight: 1.8,
  fontFamily: "Be Vietnam Pro",
  textAlign: "left",
  textIndent: false,
};

const FONT_STACKS: Record<string, string> = {
  "Be Vietnam Pro": '"Be Vietnam Pro","PingFang SC",-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif',
  Helvetica: 'Helvetica,Arial,sans-serif',
  Arial: 'Arial,Helvetica,sans-serif',
  Georgia: 'Georgia,"Times New Roman",serif',
  "Times New Roman": '"Times New Roman",Times,serif',
  "System UI": 'system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif',
};

export function useReader() {
  const [story, setStory] = useState(0),
    [seq, select] = useState(0),
    [sourceId, setSourceId] = useState(0),
    [autoTranslate, setAutoTranslate] = useState(() => readTranslateOptIn()),
    [translating, setTranslating] = useState(false),
    [translated, setTranslated] = useState<{
      key: string;
      title: string;
      body: string;
      tokens: [string, string][][];
      engine: "raw" | "client-hanviet" | "client-vietphrase";
    }>({
      key: "",
      title: "",
      body: "",
      tokens: [],
      engine: "raw",
    }),
    [dictStatus, setDictStatus] = useState<DictStatus>({
      stage: "idle",
      progress: 0,
    });
  const dictStage: DictStage = dictStatus.stage;
  const dictProgress = dictStatus.progress;

  // Local TXT / Pasted-text mode (100% browser RAM, zero server fetch)
  const [localMode, setLocalMode] = useState(false),
    [localChapters, setLocalChapters] = useState<LocalChapter[]>([]),
    [localIdx, setLocalIdx] = useState(0);

  const [mode, setMode] = useState<ReaderTheme>("light"),
    [font, setFont] = useState<ReaderFont>("sans"),
    [size, resize] = useState(17),
    [prefs, setPrefs] = useState<ReaderPrefs>(DEFAULT_PREFS),
    [progress, setProgress] = useState(0),
    [message, report] = useState("");
  const [url, link] = useState("");
  const body = useRef<HTMLDivElement>(null);
  const { items, set, ready, signed, error } = usePositions();
  const item = items.find((x) => Number(x.story) === story);

  const path = story ? base + "/api/books/" + story : "";
  const bookUrl = path ? path + (sourceId ? "?source=" + sourceId : "") : "";
  const { data: book } = useData<Book>(bookUrl);

  const chapters = localMode
    ? localChapters.map((c) => ({
        id: c.id,
        page: `local-${c.id}`,
        title: c.title,
        body: "",
      }))
    : book?.chapters || [];

  // Layer 6: Server NEVER translates; always request raw Chinese text only.
  const chUrl = (() => {
    if (localMode || !path || seq < 0 || (seq === 0 && !chapters.some((c) => Number(c.id) === 0))) return "";
    const qs = new URLSearchParams();
    if (sourceId) qs.set("source", String(sourceId));
    const qStr = qs.toString();
    return path + "/" + seq + (qStr ? "?" + qStr : "");
  })();
  const { data: serverChapter, error: loadError } = useData<Chapter>(chUrl);

  const activeLocal = localMode ? localChapters[localIdx] : undefined;
  const rawTitle = localMode
    ? activeLocal?.title || ""
    : serverChapter?.title || "";
  const rawBody = localMode
    ? activeLocal?.body || ""
    : serverChapter?.body || "";
  const chapterKey = rawBody
    ? `${localMode ? "local" : story}:${localMode ? localIdx : seq}:${sourceId}:${rawTitle.length}:${rawBody.length}`
    : "";
  const hasTranslation = Boolean(
    chapterKey && translated.key === chapterKey && translated.body,
  );
  const vi = autoTranslate && hasTranslation;
  const tokens = vi ? translated.tokens : [];
  const clientEngine = vi ? translated.engine : "raw";

  const chapter: Chapter | undefined = localMode
    ? activeLocal
      ? {
          id: activeLocal.id,
          page: `local-${activeLocal.id}`,
          title: vi && translated.title ? translated.title : activeLocal.title,
          body: vi && translated.body ? translated.body : activeLocal.body,
          quality: "ok",
          engine: vi ? translated.engine : "raw",
        }
      : undefined
    : serverChapter
      ? {
          ...serverChapter,
          title: vi && translated.title ? translated.title : serverChapter.title,
          body: vi && translated.body ? translated.body : serverChapter.body,
          engine: vi ? translated.engine : "raw",
        }
      : undefined;
  const index = localMode
    ? localIdx
    : chapters.findIndex((c) => Number(c.id) === seq);
  const prevChapterId = localMode
    ? index > 0
      ? Number(chapters[index - 1]?.id) || 0
      : 0
    : index > 0
      ? Number(chapters[index - 1]?.id)
      : index < 0 && seq > 1
        ? seq - 1
        : 0;
  const nextChapterId = localMode
    ? index >= 0 && index < chapters.length - 1
      ? Number(chapters[index + 1]?.id) || 0
      : 0
    : index >= 0 && index < chapters.length - 1
      ? Number(chapters[index + 1]?.id)
      : index < 0 && seq >= 1
        ? seq + 1
        : 0;

  const dialog = (name: string) =>
    document.querySelector<HTMLDialogElement>("#" + name + "Dialog");

  function resetClientTranslation() {
    setTranslated({
      key: "",
      title: "",
      body: "",
      tokens: [],
      engine: "raw",
    });
  }

  async function retranslateAfterDictSave() {
    if (!rawBody || !autoTranslate || !chapterKey) return;
    clearOverrideCache(story);
    clearOverrideCache(0);
    try {
      const res = await translateChapterLocally({
        title: rawTitle,
        body: rawBody,
        storyId: story,
        waitFull: true,
      });
      setTranslated({
        key: chapterKey,
        title: res.title,
        body: res.body,
        tokens: res.tokens || [],
        engine: res.engine,
      });
    } catch {
      // keep existing translation on transient error
    }
  }

  function toggleClientTranslate() {
    if (!rawBody) return;
    setAutoTranslate((prev) => {
      const next = !prev;
      writeTranslateOptIn(next);
      return next;
    });
  }

  // Automatically translate the active chapter locally on device when autoTranslate is enabled
  useEffect(() => {
    if (!autoTranslate || !rawBody || !chapterKey) {
      setTranslating(false);
      return;
    }
    if (translated.key === chapterKey && translated.body) {
      setTranslating(false);
      return;
    }
    let cancelled = false;
    setTranslating(true);
    void translateChapterLocally({
      title: rawTitle,
      body: rawBody,
      storyId: story,
      waitFull: true,
    })
      .then((res) => {
        if (cancelled) return;
        setTranslated({
          key: chapterKey,
          title: res.title,
          body: res.body,
          tokens: res.tokens || [],
          engine: res.engine,
        });
        if (res.engine !== "client-vietphrase") {
          report("Đang tải ngầm bộ dịch đầy đủ vào máy bạn…");
        }
      })
      .catch(() => {
        if (!cancelled) {
          report("Không thể khởi chạy bộ dịch cục bộ trên trình duyệt này.");
        }
      })
      .finally(() => {
        if (!cancelled) setTranslating(false);
      });
    return () => {
      cancelled = true;
    };
  }, [autoTranslate, chapterKey, rawTitle, rawBody, story, translated.key, translated.body]);

  // Upgrade from quick HanViet to full VietPhrase automatically once background bundle finishes loading
  useEffect(() => {
    if (
      vi &&
      clientEngine === "client-hanviet" &&
      dictStage === "ready-full" &&
      rawBody &&
      chapterKey
    ) {
      let cancelled = false;
      void translateChapterLocally({
        title: rawTitle,
        body: rawBody,
        storyId: story,
      }).then((res) => {
        if (cancelled) return;
        setTranslated({
          key: chapterKey,
          title: res.title,
          body: res.body,
          tokens: res.tokens || [],
          engine: res.engine,
        });
      });
      return () => {
        cancelled = true;
      };
    }
  }, [dictStage, vi, clientEngine, rawBody, rawTitle, story, chapterKey]);

  async function openLocalFile(file: File) {
    try {
      const parsed = await readLocalTextFile(file);
      if (parsed.length === 0) {
        report("Tệp trống hoặc không đọc được nội dung.");
        return;
      }
      resetClientTranslation();
      setLocalChapters(parsed);
      setLocalIdx(0);
      setLocalMode(true);
      report(
        `Đã mở cục bộ ${parsed.length} chương từ tệp "${file.name}" (không tải lên máy chủ).`,
      );
    } catch {
      report("Không thể đọc tệp này trên trình duyệt.");
    }
  }

  function openLocalPaste(text: string) {
    const parsed = splitLocalChapters(text, "Văn bản dán cục bộ");
    if (parsed.length === 0) {
      report("Vui lòng dán nội dung văn bản hợp lệ.");
      return;
    }
    resetClientTranslation();
    setLocalChapters(parsed);
    setLocalIdx(0);
    setLocalMode(true);
    report(`Đã nạp cục bộ ${parsed.length} phần vào bộ nhớ trình duyệt.`);
  }

  function go(next: number) {
    if (next == null || Number.isNaN(next) || next < 0) return;
    if (next === 0 && !chapters.some((c) => Number(c.id) === 0)) return;
    dialog("toc")?.close();
    resetClientTranslation();
    if (localMode) {
      const idx = localChapters.findIndex((c) => c.id === next);
      if (idx >= 0) setLocalIdx(idx);
      window.scrollTo(0, 0);
      return;
    }
    const qs = new URLSearchParams();
    if (sourceId) qs.set("source", String(sourceId));
    const qStr = qs.toString();
    const dest =
      "/truyen/" + story + "/chuong/" + next + (qStr ? "?" + qStr : "");
    history.replaceState(null, "", dest);
    link(location.href);
    select(next);
    window.scrollTo(0, 0);
  }

  useEffect(() => {
    if (demo) {
      location.replace("/test/ben-ke/");
      return;
    }
    const paths = location.pathname.split("/");
    setStory(Number(paths[2]) || 0);
    select(Number(paths[4]) || 1);
    const sp = new URLSearchParams(location.search);
    const sid = Number(sp.get("source") || 0);
    if (sid > 0) setSourceId(sid);
    if (sp.get("local") === "1") setLocalMode(true);

    const savedTheme = localStorage.getItem("thongtha-reader-theme");
    if (
      savedTheme === "dark" ||
      savedTheme === "sepia" ||
      savedTheme === "light"
    ) {
      setMode(savedTheme);
    }
    const savedFont = localStorage.getItem("thongtha-reader-font");
    if (savedFont === "serif" || savedFont === "sans") setFont(savedFont);
    resize(
      Math.min(
        36,
        Math.max(
          14,
          Number(localStorage.getItem("thongtha-reader-size")) || 17,
        ),
      ),
    );
    try {
      const rawPrefs = localStorage.getItem("thongtha-reader-prefs-v1");
      if (rawPrefs) {
        const parsed = JSON.parse(rawPrefs) as Partial<ReaderPrefs>;
        setPrefs({
          ...DEFAULT_PREFS,
          ...parsed,
          lineHeight: Math.min(2.6, Math.max(1.1, Number(parsed.lineHeight) || 1.8)),
        });
      }
    } catch {
      // ignore corrupted prefs
    }
    link(location.href);

    const unsub = subscribeDictStage(setDictStatus);
    warmupClientDict();
    return unsub;
  }, []);

  useEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = mode;
    root.dataset.font = font;
    root.style.setProperty("--reading-size", size + "px");
    root.style.setProperty("--reading-line-height", String(prefs.lineHeight));
    root.style.setProperty(
      "--reading-font-family",
      FONT_STACKS[prefs.fontFamily] || FONT_STACKS["Be Vietnam Pro"],
    );
    root.style.setProperty("--reading-align", prefs.textAlign);
    root.style.setProperty("--reading-indent", prefs.textIndent ? "2em" : "0");
    root.style.setProperty(
      "--reading-shadow",
      prefs.textShadow ? "0 1px 1px rgba(0,0,0,.22)" : "none",
    );
    if (prefs.bgColor) root.style.setProperty("--reader-custom-bg", prefs.bgColor);
    else root.style.removeProperty("--reader-custom-bg");
    if (prefs.textColor) root.style.setProperty("--reader-custom-ink", prefs.textColor);
    else root.style.removeProperty("--reader-custom-ink");

    localStorage.setItem("thongtha-reader-theme", mode);
    localStorage.setItem("thongtha-reader-font", font);
    localStorage.setItem("thongtha-reader-size", String(size));
    try {
      localStorage.setItem("thongtha-reader-prefs-v1", JSON.stringify(prefs));
    } catch {
      // ignore storage quota errors
    }
  }, [mode, font, size, prefs]);

  function updatePrefs(patch: Partial<ReaderPrefs>) {
    setPrefs((prev) => ({ ...prev, ...patch }));
  }

  function resetReaderPrefs() {
    setPrefs(DEFAULT_PREFS);
    resize(18);
    setMode("light");
  }

  useEffect(() => {
    const onScroll = () => {
      const h = document.documentElement.scrollHeight - window.innerHeight;
      setProgress(
        h > 0 ? Math.min(100, Math.max(0, (window.scrollY / h) * 100)) : 0,
      );
    };
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (e.key === "ArrowLeft" && prevChapterId > 0) {
        go(prevChapterId);
      } else if (e.key === "ArrowRight" && nextChapterId > 0) {
        go(nextChapterId);
      }
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("keydown", onKey);
    onScroll();
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("keydown", onKey);
    };
  }, [prevChapterId, nextChapterId, localMode]);

  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => report(""), 3200);
    return () => clearTimeout(t);
  }, [message]);

  useEffect(() => {
    if (
      localMode ||
      !chapter ||
      !ready ||
      !chapter.body ||
      chapter.quality !== "ok"
    )
      return;
    document.title = chapterLabel(chapter) + " · Thong Thả";
    const rows = body.current?.children;
    if (!rows) return;
    const pos =
      Number(new URLSearchParams(location.search).get("p")) ||
      (item?.seq === seq ? item.paragraph : 0) ||
      0;
    if (pos > 1) rows[pos - 1]?.scrollIntoView({ block: "center" });
    let previous = "",
      timer: number;
    function save(leaving = false) {
      if (!rows) return;
      let lo = 0,
        hi = rows.length;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (rows[mid].getBoundingClientRect().bottom < 70) lo = mid + 1;
        else hi = mid;
      }
      const paragraph = Math.min(rows.length, lo + 1);
      const key = String(paragraph);
      if (key === previous || !paragraph) return;
      previous = key;
      savePosition(
        { story, page: chapter!.page, seq, paragraph, seconds: 0 },
        leaving,
      ).catch(() => {
        previous = "";
      });
    }
    const schedule = () => {
      clearTimeout(timer);
      timer = window.setTimeout(() => save(), 500);
    };
    const leave = () => save(true);
    addEventListener("scroll", schedule);
    addEventListener("pagehide", leave);
    save();
    return () => {
      clearTimeout(timer);
      removeEventListener("scroll", schedule);
      removeEventListener("pagehide", leave);
    };
  }, [chapter?.page, ready, story, seq, localMode]);

  async function bookmark() {
    try {
      const saved = !item?.saved;
      set(await savePosition({ story, saved }));
      report(saved ? "Đã lưu truyện." : "Đã bỏ lưu.");
    } catch {
      report("Không thể cập nhật tủ truyện.");
    }
  }

  return {
    story,
    seq,
    sourceId,
    go,
    vi,
    translating,
    tokens,
    retranslateAfterDictSave,
    clientEngine,
    dictStage,
    dictProgress,
    toggleClientTranslate,
    localMode,
    setLocalMode,
    localChapters,
    openLocalFile,
    openLocalPaste,
    mode,
    setMode,
    dark: mode === "dark",
    cycleTheme: () =>
      setMode((m) =>
        m === "light" ? "sepia" : m === "sepia" ? "dark" : "light",
      ),
    font,
    setFont,
    progress,
    size,
    resize,
    prefs,
    updatePrefs,
    resetReaderPrefs,
    message: message || error,
    url,
    body,
    book,
    chapter,
    loadError,
    chapters,
    index,
    prevChapterId,
    nextChapterId,
    dialog,
    ready,
    signed,
    bookmark,
    saved: !!item?.saved,
    report,
  };
}
