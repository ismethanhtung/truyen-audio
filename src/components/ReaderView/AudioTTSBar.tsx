import { useEffect, useRef, useState } from "react";

export function AudioTTSBar({
  paragraphs,
  hasNext,
  onNextChapter,
  onActiveParagraph,
}: {
  paragraphs: string[];
  hasNext: boolean;
  onNextChapter: () => void;
  onActiveParagraph?: (idx: number) => void;
}) {
  const supported =
    typeof window !== "undefined" && "speechSynthesis" in window;
  const [playing, setPlaying] = useState(false);
  const [paused, setPaused] = useState(false);
  const [rate, setRate] = useState(() => {
    const saved = Number(localStorage.getItem("thongtha-tts-rate"));
    return saved >= 0.7 && saved <= 2 ? saved : 1.0;
  });
  const [autoNext, setAutoNext] = useState(
    () => localStorage.getItem("thongtha-tts-autonext") !== "0",
  );
  const [currentIdx, setCurrentIdx] = useState(0);
  const idxRef = useRef(0);
  const playingRef = useRef(false);
  const rateRef = useRef(rate);
  const autoNextRef = useRef(autoNext);
  const parasRef = useRef(paragraphs);

  rateRef.current = rate;
  autoNextRef.current = autoNext;
  parasRef.current = paragraphs;

  function pickViVoice(): SpeechSynthesisVoice | null {
    const voices = window.speechSynthesis.getVoices();
    return (
      voices.find((v) => v.lang.toLowerCase().startsWith("vi")) ||
      voices.find((v) => /vietnam|tiếng việt/i.test(v.name)) ||
      null
    );
  }

  function stop() {
    playingRef.current = false;
    setPlaying(false);
    setPaused(false);
    onActiveParagraph?.(-1);
    if (supported) window.speechSynthesis.cancel();
  }

  function speakAt(idx: number) {
    if (!supported) return;
    const list = parasRef.current;
    if (idx >= list.length) {
      stop();
      if (autoNextRef.current && hasNext) {
        onNextChapter();
      }
      return;
    }
    idxRef.current = idx;
    setCurrentIdx(idx);
    onActiveParagraph?.(idx);
    window.speechSynthesis.cancel();
    const utter = new SpeechSynthesisUtterance(list[idx]);
    utter.lang = "vi-VN";
    utter.rate = rateRef.current;
    const voice = pickViVoice();
    if (voice) utter.voice = voice;
    utter.onend = () => {
      if (playingRef.current) {
        speakAt(idx + 1);
      }
    };
    utter.onerror = () => {
      if (playingRef.current) {
        stop();
      }
    };
    window.speechSynthesis.speak(utter);
  }

  function togglePlay() {
    if (!supported || paragraphs.length === 0) return;
    if (playing && !paused) {
      window.speechSynthesis.pause();
      setPaused(true);
      return;
    }
    if (playing && paused) {
      window.speechSynthesis.resume();
      setPaused(false);
      return;
    }
    playingRef.current = true;
    setPlaying(true);
    setPaused(false);
    speakAt(currentIdx < paragraphs.length ? currentIdx : 0);
  }

  function changeRate(next: number) {
    setRate(next);
    rateRef.current = next;
    localStorage.setItem("thongtha-tts-rate", String(next));
    if (playingRef.current && !paused) {
      speakAt(idxRef.current);
    }
  }

  useEffect(() => {
    stop();
    setCurrentIdx(0);
    idxRef.current = 0;
    return () => {
      if (supported) window.speechSynthesis.cancel();
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [paragraphs.length, paragraphs[0]]);

  if (!supported || paragraphs.length === 0) return null;

  return (
    <div className="tts-bar" role="region" aria-label="Nghe đọc truyện tự động">
      <button
        type="button"
        className={"tts-play" + (playing && !paused ? " is-playing" : "")}
        onClick={togglePlay}
      >
        {playing && !paused
          ? "⏸ Tạm dừng"
          : paused
            ? "▶ Tiếp tục nghe"
            : "🔊 Nghe đọc chương"}
      </button>

      {playing && (
        <button type="button" className="tts-btn" onClick={stop}>
          ⏹ Dừng
        </button>
      )}

      <div className="tts-rates" aria-label="Tốc độ đọc">
        {[0.9, 1.0, 1.2, 1.5, 1.8].map((r) => (
          <button
            key={r}
            type="button"
            className={"tts-rate" + (rate === r ? " is-active" : "")}
            onClick={() => changeRate(r)}
          >
            {r}x
          </button>
        ))}
      </div>

      <label className="tts-auto">
        <input
          type="checkbox"
          checked={autoNext}
          onChange={(e) => {
            setAutoNext(e.target.checked);
            localStorage.setItem(
              "thongtha-tts-autonext",
              e.target.checked ? "1" : "0",
            );
          }}
        />
        <span>Tự qua chương</span>
      </label>

      {playing && (
        <span className="tts-status">
          Đoạn {currentIdx + 1} / {paragraphs.length}
        </span>
      )}
    </div>
  );
}
