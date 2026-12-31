import { useState } from "react";
import { format } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  MobileChapterSlider,
  formatChapterRange,
  parseChapterBounds,
} from "./MobileChapterSlider";

function normalizeStatusParam(raw: string | null): string {
  const s = (raw || "").trim().toLowerCase();
  if (s === "completed" || s === "hoàn thành" || s === "full" || s === "done") {
    return "completed";
  }
  if (s === "ongoing" || s === "đang ra") return "ongoing";
  return "all";
}

type MobileFilterPanelProps = {
  params: URLSearchParams;
  genres: string[];
  total: number;
  queryPrefix?: string;
  defaultOpen?: boolean;
  onChange: (key: string, value: string) => void;
  onChangeChapters: (minCh: number, maxCh: number) => void;
  onReset: () => void;
};

export function MobileFilterPanel({
  params,
  genres,
  total,
  queryPrefix,
  defaultOpen = false,
  onChange,
  onChangeChapters,
  onReset,
}: MobileFilterPanelProps) {
  const { tGenre } = useI18n();
  const [open, setOpen] = useState(defaultOpen);

  const cleanGenres = genres.filter(
    (g) => !/quân sự|đam mỹ|quan trường/i.test(g),
  );
  const activeGenre = params.get("genre") || "all";
  const activeStatus = normalizeStatusParam(params.get("status"));
  const activeSort = params.get("sort") || "pick";
  const [minIdx, maxIdx] = parseChapterBounds(params);
  const chLabel = formatChapterRange(minIdx, maxIdx);

  const activeFilterCount =
    (activeGenre !== "all" ? 1 : 0) +
    (activeStatus !== "all" ? 1 : 0) +
    (chLabel !== "Tất cả" ? 1 : 0) +
    (activeSort !== "pick" ? 1 : 0);
  const hasFilters = activeFilterCount > 0;

  return (
    <>
      <div className="qmi-meta-bar">
        <span>
          {queryPrefix || ""}
          <strong style={{ color: "var(--qmi-text)" }}>{format(total)}</strong>{" "}
          truyện
          {activeGenre !== "all" ? ` · ${tGenre(activeGenre)}` : ""}
        </span>
        <button
          type="button"
          className={"qmi-filter-toggle" + (hasFilters ? " has-active" : "")}
          aria-expanded={open}
          onClick={() => setOpen((v) => !v)}
        >
          <svg
            viewBox="0 0 24 24"
            width="13"
            height="13"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.1"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M4 6h16M7 12h10M10 18h4" />
          </svg>
          <span>
            {open
              ? "Ẩn bộ lọc"
              : hasFilters
                ? `Bộ lọc (${activeFilterCount})`
                : "Bộ lọc"}
          </span>
        </button>
      </div>

      {open && (
        <section className="qmi-card qmi-card-pad" aria-label="Bộ lọc truyện">
          <div className="qmi-filter-group">
            <div className="qmi-filter-title">
              <span>Thể loại</span>
              {hasFilters && (
                <button
                  type="button"
                  className="qmi-filter-reset"
                  onClick={onReset}
                >
                  Đặt lại
                </button>
              )}
            </div>
            <div className="qmi-pill-wrap">
              <button
                type="button"
                className={
                  "qmi-pill" + (activeGenre === "all" ? " is-active" : "")
                }
                onClick={() => onChange("genre", "all")}
              >
                Tất cả
              </button>
              {cleanGenres.map((g) => (
                <button
                  key={g}
                  type="button"
                  className={
                    "qmi-pill" + (activeGenre === g ? " is-active" : "")
                  }
                  onClick={() => onChange("genre", g)}
                >
                  {tGenre(g)}
                </button>
              ))}
            </div>
          </div>

          <div className="qmi-filter-group">
            <div className="qmi-filter-title">
              <span>Trạng thái</span>
            </div>
            <div className="qmi-pill-wrap">
              {[
                ["all", "Tất cả"],
                ["completed", "Hoàn thành"],
                ["ongoing", "Đang ra"],
              ].map(([v, label]) => (
                <button
                  key={v}
                  type="button"
                  className={
                    "qmi-pill" + (activeStatus === v ? " is-active" : "")
                  }
                  onClick={() => onChange("status", v)}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>

          <div className="qmi-filter-group">
            <div className="qmi-filter-title">
              <span>Số chương</span>
            </div>
            <MobileChapterSlider params={params} onCommit={onChangeChapters} />
          </div>

          <div className="qmi-filter-group">
            <div className="qmi-filter-title">
              <span>Sắp xếp</span>
            </div>
            <div className="qmi-pill-wrap">
              {[
                ["pick", "Đề cử"],
                ["trending", "Thịnh hành"],
                ["new", "Tân thư"],
                ["classic", "Kinh điển Full"],
                ["chapters", "Nhiều chương"],
                ["az", "Tên A–Z"],
              ].map(([v, label]) => (
                <button
                  key={v}
                  type="button"
                  className={
                    "qmi-pill" + (activeSort === v ? " is-active" : "")
                  }
                  onClick={() => onChange("sort", v)}
                >
                  {label}
                </button>
              ))}
            </div>
          </div>
        </section>
      )}
    </>
  );
}
