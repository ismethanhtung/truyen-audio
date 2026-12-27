---
trigger: always_on
description: Mandatory architecture, zero-storage, fetch-on-click, and Vietnam legal compliance rules for Thong Tha.
---

# Mandatory Project Rules — Thong Thả (Always On)

Before designing, modifying, or adding any feature touching crawlers, database schema, chapter fetching, translation, APIs, Admin Studio, or UI pages, you **MUST** read and follow `docs/RULES-VA-KIEN-TRUC-HE-THONG.md` as the single source of truth.

## Non-Negotiable Hard Constraints

1. **Zero-Storage of Story Content:** NEVER store chapter bodies (`chapters.body`), chapter translations (`translations`), binary book cover images (`cover LONGBLOB`), copied synopses (`description`), or audio files (`chapter_audio`, `assets`, Cloudflare R2) on the server, database, Redis, CDN, or logs. *(External `cover_url` string metadata may be retained in `novels.cover_url` / `novel_sources.cover_url` for future use, but binary images must NEVER be downloaded/hosted and public UI must remain text-only with `/api/books/*/cover` returning `410 Gone`.)*
2. **Strict Fetch-on-Click:** NEVER prefetch or batch-download chapter content. The server may ONLY fetch a single chapter into RAM at the exact moment a user clicks that specific chapter (`/api/books/{id}/{seq}`), must emit `Cache-Control: private, no-store, no-cache, must-revalidate` and `CDN-Cache-Control: no-store`, and must release RAM immediately after responding.
3. **Client-Side Opt-In Translation Only:** NEVER translate chapter bodies on the Go backend. Chapter endpoints must always return raw original text (`engine: "raw"`). Translation runs 100% client-side in `src/lib/vietphrase.worker.ts` ONLY when the user explicitly clicks the Translate button.
4. **Mandatory 3-Tier Safety Gate (Crawl + RAM):**
   - At metadata indexing (`upsertCatalogEntries` / `fastBatchUpsertEntries`): strip `description` (retain external `cover_url` string only, never served in public UI); hard-block `danmei` and `guanchang` (never store); archive `junshi` in DB **and immediately add to `rights_blacklist` (`status='blocked'`)** so it stays hidden from public catalog & blocked (`HTTP 451`); keep normal `tongren` (Đồng nhân); run `checkContentSafety()` (sovereignty / đường lưỡi bò / anti-Vietnam history & 18+ explicit content) and `isRightsBlocked()` (`rights_blacklist`); record blocked counts in `compliance_metrics`.
   - At chapter RAM stream (`pullChapterFromSource`): check `ALLOW_SERVER_STREAM`, `isRightsBlocked()` (HTTP `451`), refuse `vip_only`/`blocked` sources (never bypass VIP/DRM), and run `checkContentSafety()` in RAM (HTTP `451`).
5. **No Audio, No Cover Images, No Stored Synopsis, No Social UGC:**
   - `/api/audio/*` and `/api/books/*/cover` must return `410 Gone`.
   - Never persist `description` in DB; ephemeral raw synopsis may only be fetched into RAM on `/truyen/{id}` with `checkContentSafety()` + `Cache-Control: private, no-store` for client-side opt-in translation.
   - `POST /api/embed` (public UGC embed) must remain disabled (`403 Forbidden`); do NOT add public comments, user reviews, or forums (Nghị định `147/2024/NĐ-CP`).
   - Keep `xbanxia`, `txt80`, `txt520`, `zxcs` disabled.
6. **Emergency Kill-Switch & Local Reader:** Always preserve `ALLOW_SERVER_STREAM=false` fallback and the 100% browser-local `.TXT` / paste reader (`src/lib/localFileParser.ts`).
7. **100% Honesty on `/ban-quyen`:** Every statement on `src/components/CopyrightView/CopyrightView.tsx` and `/api/policy` MUST accurately match actual running code. Whenever architecture changes, update `CopyrightView.tsx`, `docs/RULES-VA-KIEN-TRUC-HE-THONG.md`, and `docs/kien-truc-phap-ly-va-ban-quyen.md` together.
