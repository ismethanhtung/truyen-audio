import { useEffect, useState } from "react";
import { base } from "../../lib/api";

type LookupData = {
  zh: string;
  hv: string;
  HV: string;
  meanings: string[];
  override: string;
  override_scope?: string;
};

type Selection = {
  pIdx: number;
  start: number;
  end: number;
  top: number;
  left: number;
};

const NO_SPACE_BEFORE = /^[,.\!?;:\)\]\”\’\》\…]/;
const NO_SPACE_AFTER = /[(\[\“\‘\《]$/;

export function WordInspector({
  storyId,
  tokens,
  onSaved,
  report,
}: {
  storyId: number;
  tokens: [string, string][][];
  onSaved: () => void;
  report: (msg: string) => void;
}) {
  const [sel, setSel] = useState<Selection | null>(null);
  const [lookup, setLookup] = useState<LookupData | null>(null);
  const [loading, setLoading] = useState(false);
  const [hvVal, setHvVal] = useState("");
  const [HVVal, setHVVal] = useState("");
  const [trVal, setTrVal] = useState("");
  const [saving, setSaving] = useState(false);

  const selectedZh = sel
    ? tokens[sel.pIdx]
        ?.slice(sel.start, sel.end + 1)
        .map((t) => t[1])
        .join("") || ""
    : "";

  useEffect(() => {
    if (!selectedZh) {
      setLookup(null);
      return;
    }
    let live = true;
    setLoading(true);
    fetch(
      `${base}/api/dict/lookup?q=${encodeURIComponent(selectedZh)}&story=${storyId}`,
    )
      .then((r) => r.json())
      .then((data: LookupData) => {
        if (!live) return;
        setLookup(data);
        setHvVal(data.hv || "");
        setHVVal(data.HV || "");
        setTrVal((data.meanings || []).join("/"));
      })
      .catch(() => {})
      .finally(() => {
        if (live) setLoading(false);
      });
    return () => {
      live = false;
    };
  }, [selectedZh, storyId]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setSel(null);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  function selectToken(
    e: React.MouseEvent<HTMLSpanElement>,
    pIdx: number,
    tIdx: number,
  ) {
    e.stopPropagation();
    const rect = e.currentTarget.getBoundingClientRect();
    const popW = 290;
    const popH = 190;
    const left = Math.max(
      12,
      Math.min(window.innerWidth - popW - 12, rect.left),
    );
    const spaceBelow = window.innerHeight - rect.bottom;
    const top =
      spaceBelow > popH + 16
        ? rect.bottom + window.scrollY + 8
        : Math.max(12, rect.top + window.scrollY - popH - 8);
    setSel({ pIdx, start: tIdx, end: tIdx, top, left });
  }

  function expand(dir: -1 | 1) {
    if (!sel) return;
    const para = tokens[sel.pIdx];
    if (!para) return;
    if (dir === -1) {
      let next = sel.start - 1;
      while (next >= 0 && !para[next][1]) next--;
      if (next >= 0) setSel({ ...sel, start: next });
    } else {
      let next = sel.end + 1;
      while (next < para.length && !para[next][1]) next++;
      if (next < para.length) setSel({ ...sel, end: next });
    }
  }

  async function saveEntry(rawDst: string, scopeStoryId: number) {
    const src = selectedZh.trim();
    const dst = rawDst.trim();
    if (!src || !dst) return;
    setSaving(true);
    try {
      const res = await fetch(`${base}/thanhtung/translation/dict/save`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          id: scopeStoryId,
          originalTitle: src,
          title: dst,
          status: "name",
        }),
      });
      if (!res.ok) throw new Error(await res.text());
      report(
        `Đã lưu (${scopeStoryId > 0 ? "truyện này" : "chung"}): ${src} → ${dst}`,
      );
      setSel(null);
      onSaved();
    } catch {
      report("Không lưu được từ điển.");
    } finally {
      setSaving(false);
    }
  }

  function copyZh() {
    if (!selectedZh) return;
    navigator.clipboard?.writeText(selectedZh);
    report("Đã chép chữ Hán: " + selectedZh);
  }

  const gTranslateUrl = `https://translate.google.com/?sl=zh-CN&tl=vi&text=${encodeURIComponent(selectedZh)}&op=translate`;
  const searchUrl = `/tim-kiem?q=${encodeURIComponent(selectedZh)}`;

  return (
    <div className="wi-wrap" onClick={() => setSel(null)}>
      {tokens.map((para, pIdx) => (
        <p key={pIdx}>
          {para.map(([vi, zh], tIdx) => {
            const prev = tIdx > 0 ? para[tIdx - 1][0] : "";
            const needSpace =
              tIdx > 0 &&
              !NO_SPACE_BEFORE.test(vi) &&
              !NO_SPACE_AFTER.test(prev);
            const active =
              sel?.pIdx === pIdx && tIdx >= sel.start && tIdx <= sel.end;
            return (
              <span key={tIdx}>
                {needSpace ? " " : ""}
                {zh ? (
                  <span
                    className={"wi-tok" + (active ? " is-active" : "")}
                    onClick={(e) => selectToken(e, pIdx, tIdx)}
                  >
                    {vi}
                  </span>
                ) : (
                  vi
                )}
              </span>
            );
          })}
        </p>
      ))}

      {sel && (
        <div
          className="wi-popover"
          style={{ top: sel.top, left: sel.left }}
          onClick={(e) => e.stopPropagation()}
        >
          <div className="wi-head">
            <button
              type="button"
              className="wi-close"
              onClick={() => setSel(null)}
              aria-label="Đóng"
              title="Đóng"
            >
              ×
            </button>
            <div className="wi-expand">
              <button
                type="button"
                onClick={() => expand(-1)}
                title="Mở rộng sang trái"
              >
                ‹ Mở rộng
              </button>
              <button
                type="button"
                onClick={() => expand(1)}
                title="Mở rộng sang phải"
              >
                Mở rộng ›
              </button>
            </div>
            <button
              type="button"
              className="wi-close"
              onClick={() => setSel(null)}
              aria-label="Đóng"
              title="Đóng"
            >
              ×
            </button>
          </div>

          <div className="wi-grid">
            {/* hv */}
            <div className="wi-lbl">hv</div>
            <input
              type="text"
              className="wi-inp"
              value={loading ? "…" : hvVal}
              onChange={(e) => setHvVal(e.target.value)}
              aria-label="Hán Việt thường"
            />
            <div className="wi-row-acts">
              <button
                type="button"
                className="wi-icon-btn"
                disabled={saving || !hvVal.trim()}
                onClick={() => void saveEntry(hvVal, storyId)}
                title="Áp dụng & lưu cho truyện này"
              >
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2.2">
                  <circle cx="12" cy="12" r="9" />
                  <path d="m8.5 12 2.5 2.5 4.5-5" />
                </svg>
              </button>
              <button
                type="button"
                className="wi-icon-btn"
                disabled={saving || !hvVal.trim()}
                onClick={() => void saveEntry(hvVal, 0)}
                title="Lưu dùng chung toàn bộ truyện"
              >
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2">
                  <path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z" />
                  <path d="M17 21v-8H7v8M7 3v5h8" />
                </svg>
              </button>
            </div>

            {/* HV */}
            <div className="wi-lbl">HV</div>
            <input
              type="text"
              className="wi-inp"
              value={loading ? "…" : HVVal}
              onChange={(e) => setHVVal(e.target.value)}
              aria-label="Hán Việt viết hoa"
            />
            <div className="wi-row-acts">
              <button
                type="button"
                className="wi-icon-btn"
                disabled={saving || !HVVal.trim()}
                onClick={() => void saveEntry(HVVal, storyId)}
                title="Áp dụng & lưu cho truyện này"
              >
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2.2">
                  <circle cx="12" cy="12" r="9" />
                  <path d="m8.5 12 2.5 2.5 4.5-5" />
                </svg>
              </button>
              <button
                type="button"
                className="wi-icon-btn"
                disabled={saving || !HVVal.trim()}
                onClick={() => void saveEntry(HVVal, 0)}
                title="Lưu dùng chung toàn bộ truyện"
              >
                <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2">
                  <path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z" />
                  <path d="M17 21v-8H7v8M7 3v5h8" />
                </svg>
              </button>
            </div>

            {/* zw */}
            <div className="wi-lbl">zw</div>
            <input
              type="text"
              className="wi-inp is-zh"
              value={selectedZh}
              readOnly
              aria-label="Chữ Hán gốc"
            />
            <div className="wi-row-acts is-three">
              <a
                href={gTranslateUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="wi-icon-btn"
                title="Mở Google Dịch"
              >
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" strokeWidth="2">
                  <path d="m5 8 6 6M4 14l6-6 2-3M2 5h12M7 2h1M22 22l-5-10-5 10M14 18h6" />
                </svg>
              </a>
              <button
                type="button"
                className="wi-icon-btn"
                onClick={copyZh}
                title="Chép chữ Hán"
              >
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" strokeWidth="2">
                  <rect x="9" y="9" width="12" height="12" rx="1" />
                  <path d="M5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1" />
                </svg>
              </button>
              <a
                href={searchUrl}
                className="wi-icon-btn"
                title="Tìm từ này"
              >
                <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" strokeWidth="2">
                  <circle cx="11" cy="11" r="7" />
                  <path d="m20 20-3.5-3.5" />
                </svg>
              </a>
            </div>

            {/* Tr */}
            <div className="wi-lbl">Tr</div>
            <input
              type="text"
              className="wi-inp"
              value={loading ? "…" : trVal}
              onChange={(e) => setTrVal(e.target.value)}
              placeholder="chưa có nghĩa trong từ điển"
              aria-label="Nghĩa từ điển"
            />
            <div className="wi-row-acts">
              <button
                type="button"
                className="wi-edit-btn"
                disabled={saving || !trVal.trim()}
                onClick={() => {
                  const first = (trVal.split("/")[0] || "").trim();
                  if (first) void saveEntry(first, storyId);
                }}
                title="Lưu nghĩa đầu tiên cho truyện này"
              >
                <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" strokeWidth="2">
                  <path d="M12 20h9" />
                  <path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z" />
                </svg>
                <span>Sửa</span>
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
