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

export function useReader() {
  const [story, setStory] = useState(0),
    [seq, select] = useState(0),
    [vi, setVi] = useState(true),
    [inspect, setInspect] = useState(false),
    [rev, bumpRev] = useState(0);
  const [dark, theme] = useState(false),
    [size, resize] = useState(16),
    [message, report] = useState("");
  const [url, link] = useState("");
  const audio = useRef<HTMLAudioElement>(null),
    body = useRef<HTMLDivElement>(null);
  const { items, set, ready, signed, error } = usePositions();
  const item = items.find((x) => x.story === story);
  const path = story ? base + "/api/books/" + story : "";
  const { data: book } = useData<Book>(path);
  const { data: chapter, error: loadError } = useData<Chapter>(
    path && seq
      ? path +
          "/" +
          seq +
          (vi
            ? "?lang=vi" + (inspect ? "&tokens=1&v=" + rev : "")
            : "")
      : "",
  );
  const chapters = book?.chapters || [];
  const index = chapters.findIndex((c) => c.id === seq);
  const dialog = (name: string) =>
    document.querySelector<HTMLDialogElement>("#" + name + "Dialog");
  function go(next: number, lang = vi) {
    if (!next) return;
    dialog("toc")?.close();
    const dest =
      "/truyen/" + story + "/chuong/" + next + (lang ? "" : "?lang=zh");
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
    setVi(new URLSearchParams(location.search).get("lang") !== "zh");
    theme(localStorage.getItem("thongtha-reader-theme") === "dark");
    resize(
      Math.min(
        30,
        Math.max(
          14,
          Number(localStorage.getItem("thongtha-reader-size")) || 16,
        ),
      ),
    );
    link(location.href);
  }, []);
  useEffect(() => {
    if (!story) return;
    document.documentElement.dataset.theme = dark ? "dark" : "light";
    document.documentElement.style.setProperty("--reading-size", size + "px");
    localStorage.setItem("thongtha-reader-theme", dark ? "dark" : "light");
    localStorage.setItem("thongtha-reader-size", String(size));
  }, [dark, size, story]);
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
    go,
    vi,
    inspect,
    setInspect,
    reloadChapter: () => bumpRev((n) => n + 1),
    dark,
    theme,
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
