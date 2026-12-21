import { useState } from "react";
import { useData } from "../../lib/api";
type Entry = { id: number; issues: [number, string][] };
export function TranslationAudit() {
  const [open, toggle] = useState(false);
  const [query, filter] = useState("");
  const { data, error } = useData<Entry[]>(
    open ? "/test/translation-audit.json" : "",
  );
  const matches = data?.flatMap(({ id, issues }) =>
    issues
      .filter(([, text]) => text.includes(query) || String(id) === query)
      .map(([paragraph, text]) => ({ id, paragraph, text })),
  );
  return (
    <details id="audit" onToggle={(e) => toggle(e.currentTarget.open)}>
      <summary>Rà soát bản dịch</summary>
      <label>
        Lọc theo chữ Hán hoặc số chương
        <input value={query} onChange={(e) => filter(e.target.value.trim())} />
      </label>
      <div id="results">
        {error ||
          (!matches
            ? "Đang tải…"
            : !matches.length
              ? "Không có kết quả"
              : matches.map(({ id, paragraph, text }, index) => (
                  <a
                    key={index}
                    href={"/truyen/2/chuong/" + id + "?p=" + paragraph}
                  >
                    Chương {id} · Đoạn {paragraph} · {text}
                  </a>
                )))}
      </div>
    </details>
  );
}
