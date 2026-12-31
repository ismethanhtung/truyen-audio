const origin = "https://truyen-api.thanhtung.xyz";

// Strictly public, Zero-Storage catalog metadata endpoints safe for short edge caching.
// NEVER include /api/books/:id (ephemeral RAM synopsis), /api/books/:id/:seq (chapter RAM stream),
// /api/me/*, /api/shelf, /api/auth/*, /api/policy, or /api/takedown.
const PUBLIC_CACHEABLE_PATHS = new Set(["/api/home", "/api/books", "/api/stats", "/api/library"]);
const PUBLIC_DICT_PATHS = new Set(["/api/dict/bundle", "/api/dict/hanviet", "/api/dict/blacklist"]);

const L1_FRESH_MS = 60_000; // 60s fresh in-isolate HIT (<0.2ms compute, works even on *.workers.dev!)
const L1_STALE_MS = 300_000; // 5m stale-while-revalidate window + origin outage fallback
const L1_MAX_ENTRIES = 72;
const L1_MAX_BYTES = 524_288; // 512 KB cap per entry to keep Worker isolate memory tiny
const UPSTREAM_TIMEOUT_MS = 9_000;

const l1Cache = new Map();
const l1Refreshing = new Set();

export function clearWorkerMemoryCache() {
  l1Cache.clear();
  l1Refreshing.clear();
}

function isPublicCacheableCatalogRequest(request, urlObj) {
  if (request.method !== "GET") return false;
  if (request.headers.get("Authorization")) return false;
  if (!PUBLIC_CACHEABLE_PATHS.has(urlObj.pathname)) return false;
  // Personal bookshelf batch lookup (?ids=1,2,3) stays private/uncached at edge
  if (urlObj.pathname === "/api/books" && urlObj.searchParams.has("ids")) return false;
  return true;
}

function canonicalCacheKey(urlObj) {
  const entries = [...urlObj.searchParams.entries()].sort((a, b) =>
    a[0] === b[0] ? a[1].localeCompare(b[1]) : a[0].localeCompare(b[0]),
  );
  const qs = new URLSearchParams(entries).toString();
  return "https://edge-cache.thongtha.internal" + urlObj.pathname + (qs ? "?" + qs : "");
}

function l1Get(key) {
  const entry = l1Cache.get(key);
  if (!entry) return undefined;
  // Refresh LRU order
  l1Cache.delete(key);
  l1Cache.set(key, entry);
  return entry;
}

function l1Set(key, entry) {
  if (l1Cache.has(key)) l1Cache.delete(key);
  while (l1Cache.size >= L1_MAX_ENTRIES) {
    const oldest = l1Cache.keys().next().value;
    if (oldest === undefined) break;
    l1Cache.delete(oldest);
  }
  l1Cache.set(key, entry);
}

function buildCachedResponse(entry, cacheLabel) {
  const headers = new Headers(entry.headers);
  headers.set("X-Worker-Cache", cacheLabel);
  return new Response(entry.body, { status: entry.status, headers });
}

function sanitizeCachedHeaders(srcHeaders) {
  const out = [];
  for (const [k, v] of srcHeaders.entries()) {
    const low = k.toLowerCase();
    // arrayBuffer() is already decoded by Workers runtime; Cloudflare re-compresses automatically (br/gzip).
    if (low === "set-cookie" || low === "content-encoding" || low === "content-length" || low === "transfer-encoding") {
      continue;
    }
    out.push([k, v]);
  }
  return out;
}

function unavailable() {
  return Response.json(
    { error: "Không kết nối được dịch vụ. Hãy thử lại." },
    { status: 502, headers: { "Cache-Control": "no-store", "CDN-Cache-Control": "no-store" } },
  );
}

async function fetchOriginCatalog(targetUrl, forwardHeaders) {
  let lastErr;
  for (let attempt = 0; attempt < 2; attempt++) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), UPSTREAM_TIMEOUT_MS);
    try {
      const upstream = await fetch(targetUrl, {
        method: "GET",
        headers: forwardHeaders,
        redirect: "manual",
        signal: controller.signal,
        cf: {
          cacheEverything: true,
          cacheTtlByStatus: { "200-299": 60, "400-599": 0 },
        },
      });
      clearTimeout(timer);
      return upstream;
    } catch (err) {
      clearTimeout(timer);
      lastErr = err;
    }
  }
  throw lastErr || new Error("upstream_unreachable");
}

function getColoCache() {
  try {
    return typeof caches !== "undefined" && caches.default ? caches.default : null;
  } catch {
    return null;
  }
}

export default {
  async fetch(request, env, ctx) {
    const urlObj = new URL(request.url);
    const { pathname, search } = urlObj;
    if (!pathname.startsWith("/api/")) return env.ASSETS.fetch(request);

    // Match backend/server.go's proxy boundary. Never forward browser cookies or Host.
    // Forward CF-Connecting-IP so Go's per-IP rate limiter identifies real users behind Cloudflare.
    const headers = new Headers();
    for (const name of ["Content-Type", "Range", "Authorization", "If-None-Match", "CF-Connecting-IP"]) {
      const value = request.headers.get(name);
      if (value) headers.set(name, value);
    }

    const cacheable = isPublicCacheableCatalogRequest(request, urlObj);
    const targetUrl = origin + pathname + search;

    // Fast path for public Zero-Storage catalog GETs: L1 in-isolate SWR + L2 datacenter Cache API
    if (cacheable) {
      const key = canonicalCacheKey(urlObj);
      const now = Date.now();
      const mem = l1Get(key);

      const refreshInBackground = () => {
        if (l1Refreshing.has(key)) return;
        l1Refreshing.add(key);
        const task = (async () => {
          try {
            const upstream = await fetchOriginCatalog(targetUrl, headers);
            if (!upstream.ok || upstream.headers.get("content-type")?.includes("text/html")) return;
            const buf = await upstream.arrayBuffer();
            if (buf.byteLength > 0 && buf.byteLength <= L1_MAX_BYTES) {
              const entry = {
                body: buf,
                status: upstream.status,
                headers: sanitizeCachedHeaders(upstream.headers),
                at: Date.now(),
              };
              l1Set(key, entry);
              const colo = getColoCache();
              if (colo) {
                await colo.put(key, buildCachedResponse(entry, "COLO-HIT")).catch(() => {});
              }
            }
          } catch {
            // Keep serving stale entry until next refresh
          } finally {
            l1Refreshing.delete(key);
          }
        })();
        if (ctx && typeof ctx.waitUntil === "function") ctx.waitUntil(task);
      };

      if (mem) {
        const age = now - mem.at;
        if (age < L1_FRESH_MS) {
          return buildCachedResponse(mem, "HIT");
        }
        if (age < L1_FRESH_MS + L1_STALE_MS) {
          refreshInBackground();
          return buildCachedResponse(mem, "STALE");
        }
      }

      // Check L2 datacenter Cache API (shared across isolates in the same Cloudflare POP)
      const colo = getColoCache();
      if (colo) {
        try {
          const hit = await colo.match(key);
          if (hit && hit.ok) {
            const buf = await hit.arrayBuffer();
            if (buf.byteLength > 0 && buf.byteLength <= L1_MAX_BYTES) {
              const entry = {
                body: buf,
                status: hit.status,
                headers: sanitizeCachedHeaders(hit.headers),
                at: now,
              };
              l1Set(key, entry);
              return buildCachedResponse(entry, "COLO-HIT");
            }
          }
        } catch {
          // Proceed to origin fetch
        }
      }

      try {
        const upstream = await fetchOriginCatalog(targetUrl, headers);
        if (upstream.ok && upstream.headers.get("content-type")?.includes("text/html")) {
          return mem ? buildCachedResponse(mem, "STALE-FALLBACK") : unavailable();
        }
        if (upstream.ok) {
          const buf = await upstream.arrayBuffer();
          const cleanHeaders = sanitizeCachedHeaders(upstream.headers);
          const entry = { body: buf, status: upstream.status, headers: cleanHeaders, at: Date.now() };
          if (buf.byteLength > 0 && buf.byteLength <= L1_MAX_BYTES) {
            l1Set(key, entry);
            if (colo) {
              const putTask = colo.put(key, buildCachedResponse(entry, "COLO-HIT")).catch(() => {});
              if (ctx && typeof ctx.waitUntil === "function") ctx.waitUntil(putTask);
            }
          }
          return buildCachedResponse(entry, "MISS");
        }
        const response = new Response(upstream.body, upstream);
        response.headers.delete("Set-Cookie");
        return response;
      } catch {
        return mem ? buildCachedResponse(mem, "STALE-FALLBACK") : unavailable();
      }
    }

    // Non-catalog API requests: strict pass-through (dictionary binaries opt into 24h CDN cache; everything else no-store)
    const isPublicDict = request.method === "GET" && PUBLIC_DICT_PATHS.has(pathname);
    const fetchOpts = {
      method: request.method,
      headers,
      body: request.method === "GET" || request.method === "HEAD" ? undefined : request.body,
      redirect: "manual",
    };
    if (isPublicDict) {
      fetchOpts.cf = {
        cacheEverything: true,
        cacheTtlByStatus: { "200-299": 86400, "400-599": 0 },
      };
    } else {
      fetchOpts.cache = "no-store";
    }

    try {
      const upstream = await fetch(targetUrl, fetchOpts);
      if (upstream.ok && upstream.headers.get("content-type")?.includes("text/html")) {
        return unavailable();
      }
      const response = new Response(upstream.body, upstream);
      response.headers.delete("Set-Cookie");
      return response;
    } catch {
      return unavailable();
    }
  },
};
