import { useEffect, useRef, useState } from "react";
import { format } from "../../lib/api";

export const CHAPTER_STOPS = [
  0, 10, 20, 30, 50, 80, 100, 150, 200, 300, 400, 500, 700, 1000, 1500, 2000,
  3000, 5000,
] as const;
export const MAX_STOP_IDX = CHAPTER_STOPS.length - 1;

const CHAPTER_TICKS: { idx: number; label: string }[] = [
  { idx: 0, label: "0" },
  { idx: 6, label: "100" },
  { idx: 11, label: "500" },
  { idx: 13, label: "1k" },
  { idx: MAX_STOP_IDX, label: "5k+" },
];

function closestStopIndex(val: number): number {
  let best = 0;
  let bestDiff = Infinity;
  for (let i = 0; i < CHAPTER_STOPS.length; i++) {
    const diff = Math.abs(CHAPTER_STOPS[i] - val);
    if (diff < bestDiff) {
      bestDiff = diff;
      best = i;
    }
  }
  return best;
}

export function parseChapterBounds(params: URLSearchParams): [number, number] {
  const minRaw = Number(params.get("minChapters") || 0);
  const maxRaw = Number(params.get("maxChapters") || 0);
  if (minRaw > 0 || maxRaw > 0) {
    const lo = minRaw > 0 ? closestStopIndex(minRaw) : 0;
    const hi = maxRaw > 0 ? closestStopIndex(maxRaw) : MAX_STOP_IDX;
    if (lo < hi) return [lo, hi];
    return [Math.max(0, hi - 1), Math.min(MAX_STOP_IDX, Math.max(1, hi))];
  }
  switch (params.get("size")) {
    case "short":
      return [0, 1];
    case "mid":
      return [1, 6];
    case "long":
      return [6, MAX_STOP_IDX];
    case "500":
      return [11, MAX_STOP_IDX];
    case "1000":
      return [13, MAX_STOP_IDX];
    default:
      return [0, MAX_STOP_IDX];
  }
}

export function formatChapterRange(minIdx: number, maxIdx: number): string {
  if (minIdx <= 0 && maxIdx >= MAX_STOP_IDX) return "Tất cả";
  if (minIdx <= 0) return `≤ ${format(CHAPTER_STOPS[maxIdx])} ch.`;
  if (maxIdx >= MAX_STOP_IDX) return `Từ ${format(CHAPTER_STOPS[minIdx])} ch.`;
  return `${format(CHAPTER_STOPS[minIdx])} – ${format(CHAPTER_STOPS[maxIdx])} ch.`;
}

export function MobileChapterSlider({
  params,
  onCommit,
}: {
  params: URLSearchParams;
  onCommit: (minCh: number, maxCh: number) => void;
}) {
  const [urlMin, urlMax] = parseChapterBounds(params);
  const [draft, setDraft] = useState<[number, number]>([urlMin, urlMax]);
  const draftRef = useRef<[number, number]>([urlMin, urlMax]);

  useEffect(() => {
    draftRef.current = [urlMin, urlMax];
    setDraft([urlMin, urlMax]);
  }, [urlMin, urlMax]);

  const [minIdx, maxIdx] = draft;
  const isCustom = minIdx > 0 || maxIdx < MAX_STOP_IDX;
  const leftPct = (minIdx / MAX_STOP_IDX) * 100;
  const rightPct = (maxIdx / MAX_STOP_IDX) * 100;

  const commitLatest = () => {
    const [lo, hi] = draftRef.current;
    if (lo === urlMin && hi === urlMax) return;
    onCommit(
      lo > 0 ? CHAPTER_STOPS[lo] : 0,
      hi < MAX_STOP_IDX ? CHAPTER_STOPS[hi] : 0,
    );
  };

  const reset = () => {
    draftRef.current = [0, MAX_STOP_IDX];
    setDraft([0, MAX_STOP_IDX]);
    onCommit(0, 0);
  };

  return (
    <div className="tt-ch-slider">
      <div className="tt-ch-slider-head">
        <span className={"tt-ch-range-val" + (isCustom ? " is-active" : "")}>
          {formatChapterRange(minIdx, maxIdx)}
        </span>
        {isCustom && (
          <button type="button" className="tt-ch-reset" onClick={reset}>
            Đặt lại
          </button>
        )}
      </div>
      <div className="tt-ch-track-wrap">
        <div className="tt-ch-track" aria-hidden="true">
          <div
            className="tt-ch-fill"
            style={{
              left: `${leftPct}%`,
              width: `${Math.max(0, rightPct - leftPct)}%`,
            }}
          />
        </div>
        <input
          type="range"
          min={0}
          max={MAX_STOP_IDX}
          step={1}
          value={minIdx}
          aria-label="Số chương tối thiểu"
          className="tt-ch-input is-min"
          style={{ zIndex: minIdx >= MAX_STOP_IDX - 1 ? 4 : 3 }}
          onChange={(e) => {
            const nextMin = Math.min(
              Number(e.target.value),
              draftRef.current[1] - 1,
            );
            const next: [number, number] = [nextMin, draftRef.current[1]];
            draftRef.current = next;
            setDraft(next);
          }}
          onPointerUp={commitLatest}
          onMouseUp={commitLatest}
          onTouchEnd={commitLatest}
          onKeyUp={commitLatest}
        />
        <input
          type="range"
          min={0}
          max={MAX_STOP_IDX}
          step={1}
          value={maxIdx}
          aria-label="Số chương tối đa"
          className="tt-ch-input is-max"
          style={{ zIndex: 3 }}
          onChange={(e) => {
            const nextMax = Math.max(
              Number(e.target.value),
              draftRef.current[0] + 1,
            );
            const next: [number, number] = [draftRef.current[0], nextMax];
            draftRef.current = next;
            setDraft(next);
          }}
          onPointerUp={commitLatest}
          onMouseUp={commitLatest}
          onTouchEnd={commitLatest}
          onKeyUp={commitLatest}
        />
      </div>
      <div className="tt-ch-ticks" aria-hidden="true">
        {CHAPTER_TICKS.map((tk) => (
          <span
            key={tk.idx}
            style={{ left: `${(tk.idx / MAX_STOP_IDX) * 100}%` }}
          >
            {tk.label}
          </span>
        ))}
      </div>
    </div>
  );
}
