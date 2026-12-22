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

export type ReaderTheme = "light" | "sepia" | "dark";
export type ReaderFont = "sans" | "serif";

export function useReader() {
  const [story, setStory] = useState(0),
    [seq, select] = useState(0),
    [sourceId, setSourceId] = useState(0),
    [vi, setVi] = useState(true),
    [inspect, setInspect] = useState(false),
    [rev, bumpRev] = useState(0);
  const [mode, setMode] = useState<ReaderTheme>("light"),
    [font, setFont] = useState<ReaderFont>("sans"),
    [size, resize] = useState(17),
    [progress, setProgress] = useState(0),
    [message, report] = useState("");
  const [url, link] = useState("");
  const audio = useRef<HTMLAudioElement>(null),
    body = useRef<HTMLDivElement>(null);
  const { items, set, ready, signed, error } = usePositions();
  const item = items.find((x) => x.story === story);
  const path = story ? base + "/api/books/" + story : "";
  const bookUrl = path ? path + (sourceId ? "?source=" + sourceId : "") : "";
  const { data: book } = useData<Book>(bookUrl);
  const chUrl = (() => {
    if (!path || !seq) return "";
    const qs = new URLSearchParams();
    if (sourceId) qs.set("source", String(sourceId));
    if (vi) {
      qs.set("lang", "vi");
      if (inspect) {
        qs.set("tokens", "1");
        qs.set("v", String(rev));
      }
    }
    const qStr = qs.toString();
    return path + "/" + seq + (qStr ? "?" + qStr : "");
  })();
  const { data: chapter, error: loadError } = useData<Chapter>(chUrl);
  const chapters = book?.chapters || [];
  const index = chapters.findIndex((c) => c.id === seq);
  const dialog = (name: string) =>
    document.querySelector<HTMLDialogElement>("#" + name + "Dialog");
  function go(next: number, lang = vi) {
    if (!next) return;
    dialog("toc")?.close();
    const qs = new URLSearchParams();
    if (sourceId) qs.set("source", String(sourceId));
    if (!lang) qs.set("lang", "zh");
    const qStr = qs.toString();
    const dest =
      "/truyen/" + story + "/chuong/" + next + (qStr ? "?" + qStr : "");
    history.replaceState(null, "", dest);
    link(location.href);
    select(next);
    setVi(lang);
    window.scrollTo(0, 0);
  }
  useEffect(() => {
    if (demo) {
      location.replace("/test/ben-ke/");
      return;
    }
    const paths = location.pathname.split("/");
    setStory(Number(paths[2]));
    select(Number(paths[4]));
    const sp = new URLSearchParams(location.search);
    const sid = Number(sp.get("source") || 0);
    if (sid > 0) setSourceId(sid);
    setVi(sp.get("lang") !== "zh");
    const savedTheme = localStorage.getItem("thongtha-reader-theme");
    if (savedTheme === "dark" || savedTheme === "sepia" || savedTheme === "light") {
      setMode(savedTheme);
    }
    const savedFont = localStorage.getItem("thongtha-reader-font");
    if (savedFont === "serif" || savedFont === "sans") setFont(savedFont);
    resize(
      Math.min(
        30,
        Math.max(
          14,
          Number(localStorage.getItem("thongtha-reader-size")) || 17,
        ),
      ),
    );
    link(location.href);
  }, []);
  useEffect(() => {
    if (!story) return;
    document.documentElement.dataset.theme = mode;
    document.documentElement.dataset.font = font;
    document.documentElement.style.setProperty("--reading-size", size + "px");
    localStorage.setItem("thongtha-reader-theme", mode);
    localStorage.setItem("thongtha-reader-font", font);
    localStorage.setItem("thongtha-reader-size", String(size));
  }, [mode, font, size, story]);
  useEffect(() => {
    const onScroll = () => {
      const h =
        document.documentElement.scrollHeight - window.innerHeight;
      setProgress(h > 0 ? Math.min(100, Math.max(0, (window.scrollY / h) * 100)) : 0);
    };
    const onKey = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (e.key === "ArrowLeft" && index > 0) {
        go(chapters[index - 1]?.id);
      } else if (e.key === "ArrowRight" && index >= 0 && index < chapters.length - 1) {
        go(chapters[index + 1]?.id);
      }
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("keydown", onKey);
    onScroll();
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("keydown", onKey);
    };
  }, [index, chapters, vi]);
  useEffect(() => {
    if (!message) return;
    const t = setTimeout(() => report(""), 2600);
    return () => clearTimeout(t);
  }, [message]);
  useEffect(() => {
    if (!chapter || !ready || !chapter.body || chapter.quality !== "ok") return;
    document.title = chapterLabel(chapter) + " · Thong Thả";
    const rows = body.current!.children,
      player = audio.current!;
    const pos =
      Number(new URLSearchParams(location.search).get("p")) ||
      (item?.seq === seq ? item.paragraph : 0) ||
      0;
    if (pos > 1) rows[pos - 1]?.scrollIntoView({ block: "center" });
    if (chapter.audio && item?.seconds && item.seq === seq)
      player.currentTime = item.seconds;
    let previous = "",
      timer: number;
    function save(leaving = false) {
      let lo = 0,
        hi = rows.length;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (rows[mid].getBoundingClientRect().bottom < 70) lo = mid + 1;
        else hi = mid;
      }
      const paragraph = Math.min(rows.length, lo + 1);
      const seconds = chapter?.audio ? Math.floor(player.currentTime) : 0;
      const key = paragraph + "-" + seconds;
      if (key === previous || !paragraph) return;
      previous = key;
      savePosition(
        { story, page: chapter!.page, seq, paragraph, seconds },
        leaving,
      ).catch(() => {
        previous = "";
        report("Chưa đồng bộ được vị trí đọc.");
      });
    }
    const schedule = () => {
      clearTimeout(timer);
      timer = window.setTimeout(() => save(), 500);
    };
    const leave = () => save(true);
    const tick = window.setInterval(() => {
      if (!player.paused) save();
    }, 10000);
    addEventListener("scroll", schedule);
    addEventListener("pagehide", leave);
    player.addEventListener("pause", schedule);
    save();
    return () => {
      clearTimeout(timer);
      clearInterval(tick);
      removeEventListener("scroll", schedule);
      removeEventListener("pagehide", leave);
      player.removeEventListener("pause", schedule);
    };
  }, [chapter, ready, story, seq]);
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
    inspect,
    setInspect,
    reloadChapter: () => bumpRev((n) => n + 1),
    mode,
    setMode,
    dark: mode === "dark",
    cycleTheme: () =>
      setMode((m) => (m === "light" ? "sepia" : m === "sepia" ? "dark" : "light")),
    font,
    setFont,
    progress,
    size,
    resize,
    message: message || error,
    url,
    audio,
    body,
    book,
    chapter,
    loadError,
    chapters,
    index,
    dialog,
    ready,
    signed,
    bookmark,
    saved: !!item?.saved,
    report,
  };
}
