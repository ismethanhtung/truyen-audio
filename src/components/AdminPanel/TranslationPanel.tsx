import { useCallback, useEffect, useState } from "react";
import { errorMessage, request } from "./client";

const format = (n: number) => n.toLocaleString("vi-VN");

type AuditData = {
  total_catalog: number;
  cjk_catalog: number;
  brace_catalog: number;
  spacing_catalog: number;
  total_stories: number;
  cjk_stories: number;
  brace_stories: number;
  overrides_global: number;
  overrides_story: number;
  dict_stats: {
    phien_am: number;
    vietphrase: number;
    names: number;
    luat_nhan: number;
  };
  top_missing: {
    token: string;
    count: number;
    sample: string;
    suggested: string;
  }[];
  samples: {
    source_id: string;
    story_id?: number;
    title: string;
    original_title: string;
    preview_fixed: string;
    issues: string[];
  }[];
};

type StoryAuditData = {
  story_id: number;
  story_title: string;
  total_chapters: number;
  cjk_chapters: number;
  brace_chapters: number;
  spacing_chapters: number;
  top_missing: { token: string; count: number; suggested: string }[];
  samples: {
    sequence: number;
    title: string;
    issues: string[];
    snippet: string;
  }[];
};

type DictItem = {
  id: number;
  story_id: number;
  source_text: string;
  target_text: string;
  kind: string;
  enabled: number;
  updated_at: number;
};

type RuleFlags = {
  luat_nhan: boolean;
  smart_le: boolean;
  smart_de: boolean;
  fix_spacing: boolean;
};

type StoryOpt = {
  id: number;
  title: string;
  original_title: string;
};

type TestRes = {
  converted: string;
  issues: string[];
  matched: { source: string; target: string; scope: string }[];
};

type HistoryBatch = {
  batch_id: number;
  scope?: string;
  total: number;
  active: number;
  created_at: number;
};

type HistoryItem = {
  id: number;
  batch_id: number;
  scope?: string;
  item_key: string;
  story_id: number;
  old_title: string;
  new_title: string;
  reverted: number;
  created_at: number;
};

type RecentCatalogItem = {
  source_id: string;
  story_id?: number;
  title: string;
  original_title: string;
  updated_at: number;
};

const SAMPLES = [
  "斗罗，吾为魂兽共主",
  "我在斗罗召唤宝可梦",
  "火影：从头开始当预言家",
  "邪神Online发648",
  "在叶修的面前，千机伞展开了！我靠，这也太强了吧！",
];

const tabBtnStyle = (active: boolean): React.CSSProperties => ({
  padding: "8px 14px",
  borderRadius: 10,
  fontSize: 13,
  fontWeight: 600,
  cursor: "pointer",
  border: active ? "1px solid #2f6f5e" : "1px solid #e2ddd3",
  background: active ? "#2f6f5e" : "#ffffff",
  color: active ? "#ffffff" : "#374151",
  transition: "all .15s ease",
});

const primaryBtnStyle: React.CSSProperties = {
  padding: "8px 14px",
  borderRadius: 10,
  fontSize: 13,
  fontWeight: 600,
  cursor: "pointer",
  border: "1px solid #2f6f5e",
  background: "#2f6f5e",
  color: "#ffffff",
};

const ghostBtnStyle: React.CSSProperties = {
  padding: "8px 14px",
  borderRadius: 10,
  fontSize: 13,
  fontWeight: 500,
  cursor: "pointer",
  border: "1px solid #ded8cc",
  background: "#ffffff",
  color: "#2c3531",
};

export function TranslationPanel() {
  const [sub, setSub] = useState<"audit" | "chapters" | "dict" | "history" | "sandbox" | "ai">("audit");
  const [audit, setAudit] = useState<AuditData | null>(null);
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState("");
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  // Selective approval & History/Undo state
  const [selectedKeys, setSelectedKeys] = useState<Record<string, boolean>>({});
  const [histBatches, setHistBatches] = useState<HistoryBatch[]>([]);
  const [histItems, setHistItems] = useState<HistoryItem[]>([]);
  const [recentCatalog, setRecentCatalog] = useState<RecentCatalogItem[]>([]);
  const [activeBatch, setActiveBatch] = useState<string>("");

  // Chapter content audit state (R2)
  const [selectedStoryId, setSelectedStoryId] = useState(0);
  const [storyAudit, setStoryAudit] = useState<StoryAuditData | null>(null);
  const [findStr, setFindStr] = useState("");
  const [replaceStr, setReplaceStr] = useState("");

  // Dict state
  const [scopeStory, setScopeStory] = useState(0);
  const [dictQuery, setDictQuery] = useState("");
  const [dictItems, setDictItems] = useState<DictItem[]>([]);
  const [rules, setRules] = useState<RuleFlags>({
    luat_nhan: true,
    smart_le: true,
    smart_de: true,
    fix_spacing: true,
  });
  const [stories, setStories] = useState<StoryOpt[]>([]);
  const [srcInput, setSrcInput] = useState("");
  const [dstInput, setDstInput] = useState("");
  const [kindInput, setKindInput] = useState<"name" | "phrase">("name");

  // Sandbox state
  const [testText, setTestText] = useState(SAMPLES[0]);
  const [testStory, setTestStory] = useState(0);
  const [testRes, setTestRes] = useState<TestRes | null>(null);

  const loadAudit = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const data = await request<AuditData>("translation/audit", {});
      setAudit(data);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  }, []);

  const loadDict = useCallback(async (sid: number, q: string) => {
    try {
      const res = await request<{ items: DictItem[]; stories: StoryOpt[]; rules?: RuleFlags }>(
        "translation/dict/list",
        { id: sid, query: q },
      );
      setDictItems(res.items || []);
      if (res.rules) setRules(res.rules);
      const list = res.stories || [];
      setStories(list);
      setSelectedStoryId((prev) => (prev === 0 && list.length > 0 ? list[0].id : prev));
    } catch (e) {
      setError(errorMessage(e));
    }
  }, []);

  const loadHistory = useCallback(async (batchFilter = "") => {
    try {
      const res = await request<{
        batches: HistoryBatch[];
        items: HistoryItem[];
        recent_catalog?: RecentCatalogItem[];
      }>("translation/history", { filter: batchFilter });
      setHistBatches(res.batches || []);
      setHistItems(res.items || []);
      setRecentCatalog(res.recent_catalog || []);
    } catch (e) {
      setError(errorMessage(e));
    }
  }, []);

  useEffect(() => {
    void loadAudit();
    void loadDict(0, "");
  }, [loadAudit, loadDict]);

  useEffect(() => {
    if (sub === "dict") {
      const t = window.setTimeout(() => void loadDict(scopeStory, dictQuery), 180);
      return () => clearTimeout(t);
    }
  }, [sub, scopeStory, dictQuery, loadDict]);

  async function handleAuditStory(sid = selectedStoryId) {
    if (!sid) return;
    setBusy("audit-story");
    setError("");
    setNotice("");
    try {
      const data = await request<StoryAuditData>("translation/audit-story", { id: sid });
      setStoryAudit(data);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy("");
    }
  }

  async function handleFixStoryChapters(withReplace: boolean) {
    if (!selectedStoryId) return;
    if (withReplace && !findStr.trim()) {
      setError("Nhập cụm từ cần tìm trước khi thay thế.");
      return;
    }
    setBusy(withReplace ? "replace-story" : "fix-story");
    setError("");
    setNotice("");
    try {
      const res = await request<{ fixed: number; bundles: number; message: string }>(
        "translation/fix-story-chapters",
        {
          id: selectedStoryId,
          originalTitle: withReplace ? findStr : "",
          title: withReplace ? replaceStr : "",
        },
      );
      setNotice(res.message);
      if (withReplace) {
        setFindStr("");
        setReplaceStr("");
      }
      await handleAuditStory(selectedStoryId);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy("");
    }
  }

  async function handleSaveDict(e?: React.FormEvent) {
    e?.preventDefault();
    if (!srcInput.trim() || !dstInput.trim()) return;
    setBusy("save-dict");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>("translation/dict/save", {
        id: scopeStory,
        originalTitle: srcInput.trim(),
        title: dstInput.trim(),
        status: kindInput,
      });
      setNotice(res.message);
      setSrcInput("");
      setDstInput("");
      await loadDict(scopeStory, dictQuery);
      void loadAudit();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleDeleteDict(id: number) {
    setBusy(`del-${id}`);
    setError("");
    try {
      await request("translation/dict/delete", { id });
      await loadDict(scopeStory, dictQuery);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleToggleRule(ruleKey: keyof RuleFlags, nextVal: boolean) {
    setBusy(`rule-${ruleKey}`);
    setError("");
    setNotice("");
    try {
      const res = await request<{ message?: string }>("translation/dict/toggle", {
        filter: ruleKey,
        rights: nextVal,
      });
      setRules((prev) => ({ ...prev, [ruleKey]: nextVal }));
      if (res.message) setNotice(res.message);
      void loadAudit();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleToggleDictItem(item: DictItem) {
    setBusy(`tog-${item.id}`);
    setError("");
    try {
      await request("translation/dict/toggle", {
        id: item.id,
        rights: item.enabled === 0,
      });
      await loadDict(scopeStory, dictQuery);
      void loadAudit();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleRetranslateCatalog(mode: "issues" | "all") {
    const msg =
      mode === "all"
        ? "Dịch lại tiêu đề & mô tả cho TOÀN BỘ kho nguồn theo từ điển mới? Hệ thống sẽ lưu lịch sử để anh có thể hoàn tác."
        : `Áp dụng dịch lại cho ${format(totalIssues)} mục đang phát hiện lỗi? Hệ thống sẽ lưu lịch sử để anh xem lại và hoàn tác bất cứ lúc nào.`;
    if (!confirm(msg)) {
      return;
    }
    setBusy(`retranslate-${mode}`);
    setError("");
    setNotice("");
    try {
      const res = await request<{ updated: number; message: string }>(
        "translation/retranslate-catalog",
        { filter: mode },
      );
      setNotice(res.message);
      setSelectedKeys({});
      await loadAudit();
      void loadHistory(activeBatch);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleRetranslateSelected() {
    const keys = Object.keys(selectedKeys).filter((k) => selectedKeys[k]);
    if (keys.length === 0) return;
    setBusy("retranslate-selected");
    setError("");
    setNotice("");
    try {
      const res = await request<{ updated: number; message: string }>(
        "translation/retranslate-selected",
        { links: keys.join(",") },
      );
      setNotice(res.message);
      setSelectedKeys({});
      await loadAudit();
      void loadHistory(activeBatch);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function handleUndo(rowId: number, batchId = "") {
    if (
      batchId &&
      !confirm("Hoàn tác toàn bộ các mục trong đợt dịch này về bản trước đó?")
    ) {
      return;
    }
    setBusy(rowId ? `undo-${rowId}` : `undo-batch-${batchId}`);
    setError("");
    setNotice("");
    try {
      const res = await request<{ reverted: number; message: string }>(
        "translation/undo",
        { id: rowIDOrZero(rowId), filter: batchId },
      );
      setNotice(res.message);
      await loadHistory(activeBatch);
      void loadAudit();
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  function rowIDOrZero(n: number) {
    return n > 0 ? n : 0;
  }

  async function handleRetranslateStory(sid: number) {
    if (!sid) return;
    setBusy("retranslate-story");
    setError("");
    setNotice("");
    try {
      const res = await request<{ message: string }>(
        "translation/retranslate-story",
        { id: sid },
      );
      setNotice(res.message);
      await loadDict(scopeStory, dictQuery);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  async function runSandbox(text = testText, sid = testStory) {
    setBusy("test");
    setError("");
    try {
      const res = await request<TestRes>("translation/test", {
        text,
        id: sid,
      });
      setTestRes(res);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy("");
    }
  }

  function quickAddToken(token: string, suggested: string, sid = 0) {
    setScopeStory(sid);
    setSrcInput(token);
    setDstInput(suggested);
    setSub("dict");
  }

  const totalIssues =
    (audit?.cjk_catalog ?? 0) +
    (audit?.brace_catalog ?? 0) +
    (audit?.spacing_catalog ?? 0);

  return (
    <div id="translation" className="ht-page">
      <div className="ht-page-head">
        <div>
          <span className="ht-kicker">CHẤT LƯỢNG DỊCH THUẬT · VIETPHRASE + LUẬT NHÂN</span>
          <h1>Trung tâm Dịch thuật</h1>
          <p>
            Quét &amp; sửa lỗi sót chữ Hán, cú pháp {"{a:b}"} cho cả tiêu đề kho nguồn lẫn nội dung chương trên R2, quản lý từ điển hot-reload.
          </p>
        </div>
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
          <button
            type="button"
            style={primaryBtnStyle}
            disabled={!!busy}
            onClick={() => void handleRetranslateCatalog("issues")}
          >
            {busy === "retranslate-issues"
              ? "Đang dịch lại…"
              : "✨ Dịch lại toàn bộ mục lỗi"}
          </button>
          <button
            type="button"
            style={ghostBtnStyle}
            disabled={loading}
            onClick={() => void loadAudit()}
          >
            {loading ? "Đang quét…" : "↻ Quét lại"}
          </button>
        </div>
      </div>

      {/* Sub-navigation tabs */}
      <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginBottom: 16 }}>
        {(
          [
            ["audit", `Tiêu đề & Mô tả (${format(totalIssues)})`],
            ["chapters", "Nội dung chương (R2)"],
            ["dict", `Từ điển & Tên riêng (${format((audit?.overrides_global ?? 0) + (audit?.overrides_story ?? 0))})`],
            ["history", "Lịch sử & Hoàn tác"],
            ["sandbox", "Thử nghiệm dịch"],
            ["ai", "Biên tập AI · Sắp ra mắt"],
          ] as const
        ).map(([id, label]) => (
          <button
            key={id}
            type="button"
            style={tabBtnStyle(sub === id)}
            onClick={() => {
              setSub(id);
              if (id === "sandbox" && !testRes) void runSandbox();
              if (id === "history") void loadHistory(activeBatch);
              if (id === "chapters" && !storyAudit && selectedStoryId > 0) {
                void handleAuditStory(selectedStoryId);
              }
            }}
          >
            {label}
          </button>
        ))}
      </div>

      {error && (
        <div className="ht-alert is-error" style={{ marginBottom: 14 }}>
          {error}
        </div>
      )}
      {notice && (
        <div className="ht-alert is-success" style={{ marginBottom: 14 }}>
          {notice}
        </div>
      )}

      {/* TAB 1: CATALOG & TITLE AUDIT */}
      {sub === "audit" && (
        <>
          <div className="ht-kpi-grid" style={{ marginBottom: 16 }}>
            <div className="ht-kpi">
              <span>Sót chữ Hán (kho nguồn)</span>
              <strong style={{ color: (audit?.cjk_catalog ?? 0) > 0 ? "#b45309" : "#15803d" }}>
                {format(audit?.cjk_catalog ?? 0)}
              </strong>
              <small>
                Thư viện: {format(audit?.cjk_stories ?? 0)} / {format(audit?.total_stories ?? 0)} truyện
              </small>
            </div>
            <div className="ht-kpi">
              <span>Lỗi cú pháp {"{a:b}"}</span>
              <strong style={{ color: (audit?.brace_catalog ?? 0) > 0 ? "#b91c1c" : "#15803d" }}>
                {format(audit?.brace_catalog ?? 0)}
              </strong>
              <small>Thư viện: {format(audit?.brace_stories ?? 0)} truyện</small>
            </div>
            <div className="ht-kpi">
              <span>Dính số với chữ</span>
              <strong>{format(audit?.spacing_catalog ?? 0)}</strong>
              <small>Vd: 100Phân, 3long, 648phát</small>
            </div>
            <div className="ht-kpi">
              <span>Bộ từ điển lõi đang nạp</span>
              <strong>{format(audit?.dict_stats?.phien_am ?? 0)}</strong>
              <small>
                Hán–Việt · {format(audit?.dict_stats?.luat_nhan ?? 0)} Luật Nhân ·{" "}
                {format(audit?.dict_stats?.names ?? 0)} Names
              </small>
            </div>
          </div>

          <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
            <div className="ht-sys-head" style={{ marginBottom: 12 }}>
              <div>
                <h2>Mẫu tiêu đề phát hiện lỗi (So sánh Trước → Sau khi vá)</h2>
                <p>
                  Bấm <b>✨ Dịch lại toàn bộ mục lỗi</b> ở góc trên để sửa toàn bộ {format(totalIssues)} mục trong kho nguồn &amp; đồng bộ thư viện.
                </p>
              </div>
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                {Object.values(selectedKeys).filter(Boolean).length > 0 && (
                  <button
                    type="button"
                    style={primaryBtnStyle}
                    disabled={!!busy}
                    onClick={() => void handleRetranslateSelected()}
                  >
                    {busy === "retranslate-selected"
                      ? "Đang áp dụng…"
                      : `✓ Áp dụng ${Object.values(selectedKeys).filter(Boolean).length} dòng đã chọn`}
                  </button>
                )}
                <button
                  type="button"
                  style={ghostBtnStyle}
                  disabled={!!busy}
                  onClick={() => void handleRetranslateCatalog("all")}
                >
                  {busy === "retranslate-all"
                    ? "Đang dịch lại toàn kho…"
                    : "↻ Dịch lại toàn bộ kho"}
                </button>
              </div>
            </div>

            {!audit || audit.samples.length === 0 ? (
              <p style={{ color: "#15803d", fontWeight: 600, margin: "8px 0" }}>
                ✓ Tuyệt vời! Không phát hiện tiêu đề nào còn sót chữ Hán, lỗi {"{a:b}"} hay dính chữ.
              </p>
            ) : (
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th style={{ width: 32 }}>
                        <input
                          type="checkbox"
                          checked={
                            audit.samples.length > 0 &&
                            audit.samples.every((s) => selectedKeys[s.source_id])
                          }
                          onChange={(e) => {
                            const next: Record<string, boolean> = {};
                            if (e.target.checked) {
                              for (const s of audit.samples) next[s.source_id] = true;
                            }
                            setSelectedKeys(next);
                          }}
                        />
                      </th>
                      <th>Mã</th>
                      <th>Tiêu đề hiện tại (đang lỗi)</th>
                      <th>Xem trước sau khi dịch lại</th>
                      <th>Lỗi phát hiện</th>
                    </tr>
                  </thead>
                  <tbody>
                    {audit.samples.map((s) => (
                      <tr key={s.source_id}>
                        <td>
                          <input
                            type="checkbox"
                            checked={!!selectedKeys[s.source_id]}
                            onChange={(e) =>
                              setSelectedKeys((prev) => ({
                                ...prev,
                                [s.source_id]: e.target.checked,
                              }))
                            }
                          />
                        </td>
                        <td style={{ whiteSpace: "nowrap", fontSize: 12 }}>
                          <code>{s.source_id}</code>
                        </td>
                        <td>
                          <div style={{ fontWeight: 500 }}>{s.title}</div>
                          <div style={{ fontSize: 12, color: "#6b7280" }}>
                            {s.original_title}
                          </div>
                        </td>
                        <td style={{ color: "#15803d", fontWeight: 500 }}>
                          {s.preview_fixed}
                        </td>
                        <td style={{ whiteSpace: "nowrap" }}>
                          {s.issues.map((iss) => (
                            <span
                              key={iss}
                              className="ht-badge"
                              style={{
                                marginRight: 4,
                                background: "#fef2f2",
                                color: "#b91c1c",
                              }}
                            >
                              {iss}
                            </span>
                          ))}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>

          {audit && audit.top_missing.length > 0 && (
            <section className="ht-card ht-sys-card">
              <div className="ht-sys-head" style={{ marginBottom: 12 }}>
                <div>
                  <h2>Top cụm chữ Hán bị sót nhiều nhất</h2>
                  <p>
                    Thêm 1 lần vào từ điển tùy biến rồi bấm <b>Dịch lại toàn bộ mục lỗi</b> là sạch hàng loạt truyện.
                  </p>
                </div>
              </div>
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th>Chữ Hán</th>
                      <th>Số truyện</th>
                      <th>Gợi ý theo bộ mới</th>
                      <th>Ví dụ tiêu đề</th>
                      <th>Thao tác</th>
                    </tr>
                  </thead>
                  <tbody>
                    {audit.top_missing.map((m) => (
                      <tr key={m.token}>
                        <td style={{ fontSize: 15, fontWeight: 600 }}>{m.token}</td>
                        <td>{format(m.count)}</td>
                        <td style={{ color: "#15803d", fontWeight: 500 }}>{m.suggested}</td>
                        <td style={{ fontSize: 13, color: "#4b5563" }}>{m.sample}</td>
                        <td>
                          <button
                            type="button"
                            style={ghostBtnStyle}
                            onClick={() => quickAddToken(m.token, m.suggested)}
                          >
                            + Thêm nghĩa
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}
        </>
      )}

      {/* TAB 2: CHAPTER CONTENT AUDIT & R2 FIXER */}
      {sub === "chapters" && (
        <>
          <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
            <div className="ht-sys-head" style={{ marginBottom: 14 }}>
              <div>
                <h2>Quét &amp; Sửa lỗi nội dung chương trực tiếp trên R2</h2>
                <p>
                  Đọc thẳng các gói 100 chương từ Cloudflare R2 để phát hiện chữ Hán sót, lỗi {"{a:b}"}, dính chữ và sửa sạch chỉ trong 1–2 giây.
                </p>
              </div>
            </div>

            <div style={{ display: "flex", gap: 10, flexWrap: "wrap", alignItems: "center", marginBottom: 16 }}>
              <select
                className="ht-select"
                style={{ minWidth: 320, padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
                value={selectedStoryId}
                onChange={(e) => {
                  const sid = Number(e.target.value);
                  setSelectedStoryId(sid);
                  if (sid > 0) void handleAuditStory(sid);
                }}
              >
                {stories.length === 0 && <option value={0}>Chưa có truyện nào trong thư viện</option>}
                {stories.map((s) => (
                  <option key={s.id} value={s.id}>
                    #{s.id} · {s.title}
                  </option>
                ))}
              </select>

              <button
                type="button"
                style={ghostBtnStyle}
                disabled={busy === "audit-story" || !selectedStoryId}
                onClick={() => void handleAuditStory(selectedStoryId)}
              >
                {busy === "audit-story" ? "Đang quét R2…" : "🔍 Quét lỗi nội dung"}
              </button>

              <button
                type="button"
                style={primaryBtnStyle}
                disabled={!!busy || !selectedStoryId}
                onClick={() => void handleFixStoryChapters(false)}
              >
                {busy === "fix-story"
                  ? "Đang sửa & ghi R2…"
                  : "✨ Tự động sửa sạch lỗi trên R2"}
              </button>
            </div>

            {/* Bulk Find & Replace on story chapters */}
            <div
              style={{
                padding: 14,
                borderRadius: 12,
                background: "#f7f5f0",
                border: "1px solid #e6e0d4",
                display: "grid",
                gridTemplateColumns: "1fr 1fr auto",
                gap: 10,
                alignItems: "center",
              }}
            >
              <input
                className="ht-input"
                style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc", background: "#fff" }}
                placeholder="Tìm cụm tiếng Việt dịch chưa hay (vd: Thiên cơ cái dù, Lá sửa)"
                value={findStr}
                onChange={(e) => setFindStr(e.target.value)}
              />
              <input
                className="ht-input"
                style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc", background: "#fff" }}
                placeholder="Thay bằng cụm chuẩn (vd: Thiên Cơ Tán, Diệp Tu)"
                value={replaceStr}
                onChange={(e) => setReplaceStr(e.target.value)}
              />
              <button
                type="button"
                style={primaryBtnStyle}
                disabled={!!busy || !selectedStoryId || !findStr.trim()}
                onClick={() => void handleFixStoryChapters(true)}
              >
                {busy === "replace-story" ? "Đang thay thế…" : "↻ Thay thế toàn truyện (R2)"}
              </button>
            </div>
          </section>

          {storyAudit && (
            <>
              <div className="ht-kpi-grid" style={{ marginBottom: 16 }}>
                <div className="ht-kpi">
                  <span>Tổng số chương</span>
                  <strong>{format(storyAudit.total_chapters)}</strong>
                  <small>{storyAudit.story_title}</small>
                </div>
                <div className="ht-kpi">
                  <span>Chương sót chữ Hán</span>
                  <strong style={{ color: storyAudit.cjk_chapters > 0 ? "#b45309" : "#15803d" }}>
                    {format(storyAudit.cjk_chapters)}
                  </strong>
                  <small>Có thể dịch nốt bằng 1 click</small>
                </div>
                <div className="ht-kpi">
                  <span>Chương lỗi {"{a:b}"}</span>
                  <strong style={{ color: storyAudit.brace_chapters > 0 ? "#b91c1c" : "#15803d" }}>
                    {format(storyAudit.brace_chapters)}
                  </strong>
                  <small>Vd: {"{vì:là}"}, {"{làm:lúc}"}</small>
                </div>
                <div className="ht-kpi">
                  <span>Chương dính số–chữ</span>
                  <strong>{format(storyAudit.spacing_chapters)}</strong>
                  <small>Tự động tách khoảng trắng chuẩn</small>
                </div>
              </div>

              {storyAudit.top_missing.length > 0 && (
                <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
                  <div className="ht-sys-head" style={{ marginBottom: 10 }}>
                    <div>
                      <h2>Chữ Hán sót nhiều nhất trong nội dung truyện</h2>
                      <p>Thêm vào Glossary riêng của truyện này rồi bấm <b>Tự động sửa sạch lỗi trên R2</b>.</p>
                    </div>
                  </div>
                  <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
                    {storyAudit.top_missing.map((m) => (
                      <button
                        key={m.token}
                        type="button"
                        style={ghostBtnStyle}
                        onClick={() => quickAddToken(m.token, m.suggested, storyAudit.story_id)}
                      >
                        <b>{m.token}</b> ({format(m.count)}) → {m.suggested}
                      </button>
                    ))}
                  </div>
                </section>
              )}

              <section className="ht-card ht-sys-card">
                <div className="ht-sys-head" style={{ marginBottom: 12 }}>
                  <div>
                    <h2>Danh sách chương phát hiện lỗi (tối đa 30 mẫu)</h2>
                    <p>Bấm vào số chương để mở trực tiếp trang đọc kiểm tra.</p>
                  </div>
                </div>
                {storyAudit.samples.length === 0 ? (
                  <p style={{ color: "#15803d", fontWeight: 600 }}>
                    ✓ Toàn bộ {format(storyAudit.total_chapters)} chương của truyện này đều sạch lỗi!
                  </p>
                ) : (
                  <div className="ht-table-wrap">
                    <table className="ht-table">
                      <thead>
                        <tr>
                          <th>Chương</th>
                          <th>Tên chương &amp; Trích đoạn lỗi</th>
                          <th>Loại lỗi</th>
                        </tr>
                      </thead>
                      <tbody>
                        {storyAudit.samples.map((ch) => (
                          <tr key={ch.sequence}>
                            <td style={{ whiteSpace: "nowrap" }}>
                              <a
                                href={`/truyen/${storyAudit.story_id}/chuong/${ch.sequence}`}
                                target="_blank"
                                rel="noreferrer"
                                style={{ fontWeight: 600, color: "#2f6f5e" }}
                              >
                                Ch. {ch.sequence} ↗
                              </a>
                            </td>
                            <td>
                              <div style={{ fontWeight: 500 }}>{ch.title}</div>
                              <div style={{ fontSize: 12.5, color: "#6b7280", marginTop: 2 }}>
                                {ch.snippet}
                              </div>
                            </td>
                            <td style={{ whiteSpace: "nowrap" }}>
                              {ch.issues.map((iss) => (
                                <span
                                  key={iss}
                                  className="ht-badge"
                                  style={{ marginRight: 4, background: "#fef2f2", color: "#b91c1c" }}
                                >
                                  {iss}
                                </span>
                              ))}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>
            </>
          )}
        </>
      )}

      {/* TAB 3: DICTIONARY OVERRIDES & RULES */}
      {sub === "dict" && (
        <>
          <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
            <div className="ht-sys-head" style={{ marginBottom: 12 }}>
              <div>
                <h2>Quy tắc dịch nâng cao (Bật / Tắt từng quy tắc)</h2>
                <p>
                  Toàn bộ quy tắc xử lý ngữ cảnh đều hiển thị công khai ở đây — anh không ưng quy tắc nào có thể tắt ngay lập tức.
                </p>
              </div>
            </div>
            <div style={{ display: "grid", gridTemplateColumns: "repeat(auto-fit, minmax(260px, 1fr))", gap: 10 }}>
              {(
                [
                  ["luat_nhan", "Luật Nhân đảo ngữ (222 mẫu)", "Đảo trật tự câu kiểu SangTacViet (vd: 在{0}面前 → trước mặt {0})"],
                  ["smart_le", "Ngữ cảnh chữ 了", "Cuối câu → “rồi”, giữa câu sau động từ → lược bỏ tự nhiên"],
                  ["smart_de", "Ngữ cảnh chữ 的", "Giữa câu → “của”, cuối câu → lược bỏ (không thừa chữ “Đích”)"],
                  ["fix_spacing", "Tách khoảng trắng số–chữ", "Tự tách 100Phân → 100 Phân, 3long → 3 long"],
                ] as const
              ).map(([key, label, desc]) => {
                const on = rules[key];
                return (
                  <label
                    key={key}
                    style={{
                      display: "flex",
                      gap: 10,
                      alignItems: "flex-start",
                      padding: 12,
                      borderRadius: 10,
                      border: on ? "1px solid #2f6f5e" : "1px solid #e2ddd3",
                      background: on ? "#f2f8f5" : "#faf9f6",
                      cursor: "pointer",
                    }}
                  >
                    <input
                      type="checkbox"
                      checked={on}
                      disabled={busy === `rule-${key}`}
                      onChange={(e) => void handleToggleRule(key, e.target.checked)}
                      style={{ marginTop: 3 }}
                    />
                    <div>
                      <div style={{ fontWeight: 600, fontSize: 13.5 }}>{label}</div>
                      <div style={{ fontSize: 12, color: "#6b7280", marginTop: 2 }}>{desc}</div>
                    </div>
                  </label>
                );
              })}
            </div>
          </section>

          <section className="ht-card ht-sys-card">
          <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center", marginBottom: 16 }}>
            <label style={{ fontSize: 13, fontWeight: 600 }}>Phạm vi:</label>
            <select
              className="ht-select"
              style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
              value={scopeStory}
              onChange={(e) => setScopeStory(Number(e.target.value))}
            >
              <option value={0}>🌐 Từ điển chung (Áp dụng toàn hệ thống)</option>
              {stories.map((s) => (
                <option key={s.id} value={s.id}>
                  📖 #{s.id} · {s.title}
                </option>
              ))}
            </select>
            {scopeStory > 0 && (
              <button
                type="button"
                style={ghostBtnStyle}
                disabled={busy === "retranslate-story"}
                onClick={() => void handleRetranslateStory(scopeStory)}
              >
                {busy === "retranslate-story"
                  ? "Đang dịch lại…"
                  : "↻ Dịch lại tiêu đề & mô tả truyện này"}
              </button>
            )}
          </div>

          <form
            onSubmit={handleSaveDict}
            style={{
              display: "grid",
              gridTemplateColumns: "1fr 1fr 150px auto",
              gap: 10,
              marginBottom: 16,
              alignItems: "center",
            }}
          >
            <input
              style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
              placeholder="Tiếng Trung (vd: 宝可梦, 千机伞, 我靠)"
              value={srcInput}
              onChange={(e) => setSrcInput(e.target.value)}
            />
            <input
              style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
              placeholder="Nghĩa tiếng Việt (vd: Pokémon, Thiên Cơ Tán, Ta dựa vào)"
              value={dstInput}
              onChange={(e) => setDstInput(e.target.value)}
            />
            <select
              style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
              value={kindInput}
              onChange={(e) => setKindInput(e.target.value === "phrase" ? "phrase" : "name")}
            >
              <option value="name">Tên riêng (Names)</option>
              <option value="phrase">Cụm từ (Phrase)</option>
            </select>
            <button
              type="submit"
              style={primaryBtnStyle}
              disabled={busy === "save-dict" || !srcInput.trim() || !dstInput.trim()}
            >
              {busy === "save-dict" ? "Đang lưu…" : "+ Lưu & Áp dụng ngay"}
            </button>
          </form>

          <div style={{ marginBottom: 12 }}>
            <input
              style={{ maxWidth: 340, width: "100%", padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
              placeholder="Lọc trong từ điển tùy biến…"
              value={dictQuery}
              onChange={(e) => setDictQuery(e.target.value)}
            />
          </div>

          {dictItems.length === 0 ? (
            <p className="ht-muted">
              Chưa có mục từ điển tùy biến nào trong phạm vi này. Thêm ở ô bên trên — có hiệu lực tức thì không cần khởi động lại máy chủ.
            </p>
          ) : (
            <div className="ht-table-wrap">
              <table className="ht-table">
                <thead>
                  <tr>
                    <th>Tiếng Trung</th>
                    <th>Nghĩa tiếng Việt</th>
                    <th>Loại</th>
                    <th>Thao tác</th>
                  </tr>
                </thead>
                <tbody>
                  {dictItems.map((it) => (
                    <tr key={it.id} style={{ opacity: it.enabled ? 1 : 0.45 }}>
                      <td style={{ fontWeight: 600 }}>{it.source_text}</td>
                      <td style={{ color: it.enabled ? "#15803d" : "#6b7280", fontWeight: 500 }}>
                        {it.target_text}
                      </td>
                      <td>
                        <span className="ht-badge">
                          {it.kind === "phrase" ? "Cụm từ" : "Tên riêng"}
                        </span>
                      </td>
                      <td style={{ whiteSpace: "nowrap" }}>
                        <button
                          type="button"
                          style={{ ...ghostBtnStyle, marginRight: 6 }}
                          disabled={busy === `tog-${it.id}`}
                          onClick={() => void handleToggleDictItem(it)}
                        >
                          {it.enabled ? "Đang bật" : "Đang tắt"}
                        </button>
                        <button
                          type="button"
                          style={{ ...ghostBtnStyle, marginRight: 6 }}
                          onClick={() => {
                            setSrcInput(it.source_text);
                            setDstInput(it.target_text);
                            setKindInput(it.kind === "phrase" ? "phrase" : "name");
                          }}
                        >
                          Sửa
                        </button>
                        <button
                          type="button"
                          style={ghostBtnStyle}
                          disabled={busy === `del-${it.id}`}
                          onClick={() => void handleDeleteDict(it.id)}
                        >
                          Xóa
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
        </>
      )}

      {/* TAB 4: HISTORY & UNDO */}
      {sub === "history" && (
        <>
          <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
            <div className="ht-sys-head" style={{ marginBottom: 12 }}>
              <div>
                <h2>Các đợt dịch lại gần đây (có thể hoàn tác)</h2>
                <p>
                  Mỗi lần áp dụng sửa dịch đều tự động lưu bản cũ trước khi ghi đè. Bấm chọn một đợt để xem chi tiết hoặc hoàn tác cả đợt.
                </p>
              </div>
              <button
                type="button"
                style={ghostBtnStyle}
                onClick={() => void loadHistory(activeBatch)}
              >
                ↻ Tải lại lịch sử
              </button>
            </div>

            {histBatches.length === 0 ? (
              <p className="ht-muted">
                Chưa có đợt dịch lại nào được ghi nhận kể từ khi bật lịch sử. Các lần dịch lại từ bây giờ trở đi sẽ tự động xuất hiện tại đây để anh xem và hoàn tác.
              </p>
            ) : (
              <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginBottom: 12 }}>
                <button
                  type="button"
                  style={tabBtnStyle(activeBatch === "")}
                  onClick={() => {
                    setActiveBatch("");
                    void loadHistory("");
                  }}
                >
                  Tất cả các đợt
                </button>
                {histBatches.map((b) => {
                  const idStr = String(b.batch_id);
                  return (
                    <div key={b.batch_id} style={{ display: "inline-flex", gap: 4, alignItems: "center" }}>
                      <button
                        type="button"
                        style={tabBtnStyle(activeBatch === idStr)}
                        onClick={() => {
                          setActiveBatch(idStr);
                          void loadHistory(idStr);
                        }}
                      >
                        {new Date(b.created_at).toLocaleString("vi-VN")} ({format(b.active)}/{format(b.total)})
                      </button>
                      {b.active > 0 && (
                        <button
                          type="button"
                          style={{ ...ghostBtnStyle, padding: "6px 10px", fontSize: 12 }}
                          disabled={busy === `undo-batch-${idStr}`}
                          onClick={() => void handleUndo(0, idStr)}
                        >
                          ↩ Hoàn tác đợt
                        </button>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </section>

          {histItems.length > 0 && (
            <section className="ht-card ht-sys-card" style={{ marginBottom: 16 }}>
              <div className="ht-sys-head" style={{ marginBottom: 12 }}>
                <div>
                  <h2>Nhật ký sửa dịch &amp; từ điển (100 thay đổi gần nhất)</h2>
                  <p>Gồm cả thay đổi từ điển (vd: 了 → rồi), sửa chương R2 và dịch lại tiêu đề. Bấm <b>↩ Hoàn tác</b> để quay lại ngay.</p>
                </div>
              </div>
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th>Loại</th>
                      <th>Mã / Từ gốc</th>
                      <th>Bản cũ</th>
                      <th>Bản mới (đã áp dụng)</th>
                      <th>Hoàn tác</th>
                    </tr>
                  </thead>
                  <tbody>
                    {histItems.map((it) => (
                      <tr key={it.id} style={{ opacity: it.reverted ? 0.55 : 1 }}>
                        <td style={{ whiteSpace: "nowrap" }}>
                          <span className="ht-badge">
                            {it.scope === "dict"
                              ? "Từ điển"
                              : it.scope === "chapters"
                                ? "Chương R2"
                                : "Tiêu đề"}
                          </span>
                        </td>
                        <td style={{ whiteSpace: "nowrap", fontSize: 13, fontWeight: 600 }}>
                          <code>{it.item_key}</code>
                        </td>
                        <td style={{ color: "#6b7280" }}>{it.old_title}</td>
                        <td style={{ fontWeight: 500, color: "#15803d" }}>{it.new_title}</td>
                        <td style={{ whiteSpace: "nowrap" }}>
                          {it.reverted ? (
                            <span className="ht-badge">Đã hoàn tác</span>
                          ) : it.scope === "chapters" ? (
                            <span className="ht-badge">Đã ghi R2</span>
                          ) : (
                            <button
                              type="button"
                              style={{ ...ghostBtnStyle, padding: "5px 10px", fontSize: 12 }}
                              disabled={busy === `undo-${it.id}`}
                              onClick={() => void handleUndo(it.id)}
                            >
                              ↩ Hoàn tác
                            </button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}

          {recentCatalog.length > 0 && (
            <section className="ht-card ht-sys-card">
              <div className="ht-sys-head" style={{ marginBottom: 12 }}>
                <div>
                  <h2>60 tiêu đề vừa được cập nhật gần nhất trong kho nguồn</h2>
                  <p>
                    Đối chiếu bản gốc tiếng Trung và bản tiếng Việt hiện tại (bao gồm cả đợt dịch lại vừa chạy). Nếu thấy từ nào chưa hay, anh thêm vào <b>Từ điển &amp; Tên riêng</b> rồi dịch lại.
                  </p>
                </div>
              </div>
              <div className="ht-table-wrap">
                <table className="ht-table">
                  <thead>
                    <tr>
                      <th>Mã</th>
                      <th>Gốc tiếng Trung</th>
                      <th>Tiêu đề tiếng Việt hiện tại</th>
                      <th>Cập nhật lúc</th>
                    </tr>
                  </thead>
                  <tbody>
                    {recentCatalog.map((r) => (
                      <tr key={r.source_id}>
                        <td style={{ whiteSpace: "nowrap", fontSize: 12 }}>
                          <code>{r.source_id}</code>
                        </td>
                        <td style={{ fontSize: 13, color: "#6b7280" }}>{r.original_title}</td>
                        <td style={{ fontWeight: 500 }}>{r.title}</td>
                        <td style={{ whiteSpace: "nowrap", fontSize: 12, color: "#6b7280" }}>
                          {new Date(r.updated_at).toLocaleString("vi-VN")}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </section>
          )}
        </>
      )}

      {/* TAB 5: SANDBOX */}
      {sub === "sandbox" && (
        <section className="ht-card ht-sys-card">
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap", marginBottom: 12 }}>
            {SAMPLES.map((s) => (
              <button
                key={s}
                type="button"
                style={{ ...ghostBtnStyle, fontSize: 12, padding: "6px 10px" }}
                onClick={() => {
                  setTestText(s);
                  void runSandbox(s, testStory);
                }}
              >
                {s.length > 26 ? s.slice(0, 26) + "…" : s}
              </button>
            ))}
          </div>

          <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 16 }}>
            <div>
              <label style={{ display: "block", fontSize: 13, fontWeight: 600, marginBottom: 6 }}>
                Văn bản gốc tiếng Trung
              </label>
              <textarea
                rows={7}
                style={{
                  width: "100%",
                  padding: 12,
                  borderRadius: 10,
                  border: "1px solid #ded8cc",
                  fontFamily: "inherit",
                  fontSize: 14,
                }}
                value={testText}
                onChange={(e) => setTestText(e.target.value)}
                placeholder="Dán tiêu đề hoặc đoạn văn tiếng Trung để kiểm tra bản dịch…"
              />
              <div style={{ display: "flex", gap: 10, marginTop: 10, alignItems: "center" }}>
                <select
                  style={{ padding: "8px 12px", borderRadius: 10, border: "1px solid #ded8cc" }}
                  value={testStory}
                  onChange={(e) => setTestStory(Number(e.target.value))}
                >
                  <option value={0}>Dùng từ điển chung</option>
                  {stories.map((s) => (
                    <option key={s.id} value={s.id}>
                      Kèm Glossary #{s.id} · {s.title}
                    </option>
                  ))}
                </select>
                <button
                  type="button"
                  style={primaryBtnStyle}
                  disabled={busy === "test"}
                  onClick={() => void runSandbox()}
                >
                  {busy === "test" ? "Đang dịch…" : "▶ Dịch thử ngay"}
                </button>
              </div>
            </div>

            <div>
              <label style={{ display: "block", fontSize: 13, fontWeight: 600, marginBottom: 6 }}>
                Kết quả dịch (VietPhrase + Luật Nhân + Từ điển tùy biến)
              </label>
              <div
                style={{
                  minHeight: 164,
                  padding: 14,
                  borderRadius: 10,
                  background: "#f7f5f0",
                  border: "1px solid #e6e0d4",
                  whiteSpace: "pre-wrap",
                  lineHeight: 1.65,
                }}
              >
                {testRes ? testRes.converted : "Bấm “Dịch thử ngay” để xem kết quả."}
              </div>
              {testRes && (
                <div style={{ marginTop: 10, display: "flex", gap: 8, flexWrap: "wrap" }}>
                  {testRes.issues.length === 0 ? (
                    <span className="ht-badge" style={{ background: "#dcfce7", color: "#15803d" }}>
                      ✓ Sạch lỗi (không sót chữ Hán, không rác cú pháp)
                    </span>
                  ) : (
                    testRes.issues.map((iss) => (
                      <span
                        key={iss}
                        className="ht-badge"
                        style={{ background: "#fef2f2", color: "#b91c1c" }}
                      >
                        ⚠ {iss}
                      </span>
                    ))
                  )}
                  {testRes.matched.map((m) => (
                    <span key={m.source} className="ht-badge">
                      {m.scope === "story" ? "📖" : "🌐"} {m.source} → {m.target}
                    </span>
                  ))}
                </div>
              )}
            </div>
          </div>
        </section>
      )}

      {/* TAB 5: AI POLISH ROADMAP (PLACEHOLDER) */}
      {sub === "ai" && (
        <section className="ht-card ht-sys-card">
          <div className="ht-sys-head" style={{ marginBottom: 14 }}>
            <div>
              <h2>Tầng 2 · Biên tập mượt bằng AI (LLM Polish)</h2>
              <p>
                Kết hợp văn bản gốc + bản VietPhrase + Glossary tên riêng của truyện để biên tập văn phong tiểu thuyết Việt mượt mà (tối ưu cho Truyện Audio).
              </p>
            </div>
            <span
              className="ht-badge"
              style={{
                background: "#fef3c7",
                color: "#92400e",
                fontWeight: 600,
                padding: "6px 12px",
              }}
            >
              ⏳ Tương lai sẽ phát triển
            </span>
          </div>

          <div className="ht-kpi-grid" style={{ opacity: 0.65, pointerEvents: "none" }}>
            <div className="ht-kpi">
              <span>Nhà cung cấp AI</span>
              <strong>Gemini / DeepSeek</strong>
              <small>Chưa kích hoạt · hỗ trợ API key tùy chọn</small>
            </div>
            <div className="ht-kpi">
              <span>Phạm vi áp dụng</span>
              <strong>Theo yêu cầu</strong>
              <small>Ưu tiên tiêu đề, mô tả &amp; truyện Audio nổi bật</small>
            </div>
            <div className="ht-kpi">
              <span>Nhất quán tên riêng</span>
              <strong>Tự động nạp Glossary</strong>
              <small>Đọc từ điển riêng của truyện để không lệch tên</small>
            </div>
          </div>

          <div
            style={{
              marginTop: 16,
              padding: 14,
              borderRadius: 10,
              background: "#f7f5f0",
              border: "1px dashed #cbd5e1",
              fontSize: 13,
              color: "#475569",
            }}
          >
            <strong>Lộ trình Tầng 2 (tạm hoãn để tối ưu thời gian &amp; chi phí):</strong>{" "}
            Khi sẵn sàng, chỉ cần nhập API Key tại đây để bật nút <em>“Biên tập mượt bằng AI”</em> cho từng bộ truyện hoặc chương audio.
          </div>
        </section>
      )}
    </div>
  );
}
