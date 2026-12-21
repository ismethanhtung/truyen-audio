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
  const [customVal, setCustomVal] = useState("");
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
        setCustomVal(data.override || data.meanings?.[0] || data.HV || "");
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
    const popW = 320;
    const left = Math.max(
      12,
      Math.min(window.innerWidth - popW - 12, rect.left),
    );
    const spaceBelow = window.innerHeight - rect.bottom;
    const top =
      spaceBelow > 260
        ? rect.bottom + window.scrollY + 8
        : Math.max(12, rect.top + window.scrollY - 260);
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

  async function saveName(scopeStoryId: number) {
    const src = selectedZh.trim();
    const dst = customVal.trim();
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
      report(`Đã lưu: ${src} → ${dst}`);
      setSel(null);
      onSaved();
    } catch {
      report("Không lưu được từ điển.");
    } finally {
      setSaving(false);
    }
  }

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
            <div className="wi-expand">
              <button
                type="button"
                onClick={() => expand(-1)}
                title="Mở rộng sang trái"
              >
                ◀ Mở rộng
              </button>
              <button
                type="button"
                onClick={() => expand(1)}
                title="Mở rộng sang phải"
              >
                Mở rộng ▶
              </button>
            </div>
            <button
              type="button"
              className="wi-close"
              onClick={() => setSel(null)}
              aria-label="Đóng"
            >
              ✕
            </button>
          </div>

          <div className="wi-body">
            <div className="wi-row">
              <span className="wi-lbl">Hán</span>
              <strong className="wi-zh">{selectedZh}</strong>
              <button
                type="button"
                className="wi-mini"
                onClick={() => {
                  navigator.clipboard?.writeText(selectedZh);
                  report("Đã chép chữ Hán: " + selectedZh);
                }}
              >
                Chép
              </button>
            </div>

            {loading ? (
              <div className="wi-muted">Đang tra từ…</div>
            ) : (
              lookup && (
                <>
                  {(lookup.hv || lookup.HV) && (
                    <div className="wi-row">
                      <span className="wi-lbl">H-V</span>
                      <div className="wi-chips">
                        {lookup.hv && (
                          <button
                            type="button"
                            className="wi-chip"
                            onClick={() => setCustomVal(lookup.hv)}
                          >
                            {lookup.hv}
                          </button>
                        )}
                        {lookup.HV && lookup.HV !== lookup.hv && (
                          <button
                            type="button"
                            className="wi-chip"
                            onClick={() => setCustomVal(lookup.HV)}
                          >
                            {lookup.HV}
                          </button>
                        )}
                      </div>
                    </div>
                  )}

                  {lookup.meanings.length > 0 && (
                    <div className="wi-row">
                      <span className="wi-lbl">Nghĩa</span>
                      <div className="wi-chips">
                        {lookup.meanings.map((m) => (
                          <button
                            key={m}
                            type="button"
                            className="wi-chip is-vp"
                            onClick={() => setCustomVal(m)}
                          >
                            {m}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}

                  <div className="wi-edit">
                    <input
                      type="text"
                      value={customVal}
                      onChange={(e) => setCustomVal(e.target.value)}
                      placeholder="Nhập nghĩa / Name tùy chỉnh…"
                    />
                    <div className="wi-actions">
                      <button
                        type="button"
                        className="wi-save"
                        disabled={saving || !customVal.trim()}
                        onClick={() => void saveName(storyId)}
                      >
                        {saving ? "Đang lưu…" : "+ Lưu truyện này"}
                      </button>
                      <button
                        type="button"
                        className="wi-save is-global"
                        disabled={saving || !customVal.trim()}
                        onClick={() => void saveName(0)}
                      >
                        + Lưu chung
                      </button>
                    </div>
                  </div>
                </>
              )
            )}
          </div>
        </div>
      )}
    </div>
  );
}
