const origin = "https://truyen-api.thanhtung.xyz";

// Strictly public, Zero-Storage catalog metadata endpoints safe for short edge caching.
// NEVER include /api/books/:id (ephemeral RAM synopsis), /api/books/:id/:seq (chapter RAM stream),
// /api/me/*, /api/shelf, /api/auth/*, /api/policy, or /api/takedown.
const PUBLIC_CACHEABLE_PATHS = new Set(["/api/home", "/api/books", "/api/stats", "/api/library"]);

function isPublicCacheableCatalogRequest(request, pathname) {
  return (
    request.method === "GET" &&
    PUBLIC_CACHEABLE_PATHS.has(pathname) &&
    !request.headers.get("Authorization")
  );
}

function unavailable() {
  return Response.json(
    { error: "Không kết nối được dịch vụ. Hãy thử lại." },
    { status: 502, headers: { "Cache-Control": "no-store", "CDN-Cache-Control": "no-store" } },
  );
}

export default {
  async fetch(request, env) {
    const { pathname, search } = new URL(request.url);
    if (!pathname.startsWith("/api/")) return env.ASSETS.fetch(request);

    // Match backend/server.go's proxy boundary. Never forward browser cookies or Host.
    const headers = new Headers();
    for (const name of ["Content-Type", "Range", "Authorization", "If-None-Match"]) {
      const value = request.headers.get(name);
      if (value) headers.set(name, value);
    }

    const cacheable = isPublicCacheableCatalogRequest(request, pathname);
    const fetchOpts = {
      method: request.method,
      headers,
      body: request.body,
      redirect: "manual",
    };

    if (cacheable) {
      fetchOpts.cf = {
        cacheEverything: true,
        cacheTtlByStatus: { "200-299": 60, "400-599": 0 },
      };
    } else {
      fetchOpts.cache = "no-store";
    }

    try {
      const upstream = await fetch(origin + pathname + search, fetchOpts);
      if (upstream.ok && upstream.headers.get("content-type")?.includes("text/html")) {
        return unavailable();
      }

      // Stream the original body and retain the Go API's status and cache policy.
      const response = new Response(upstream.body, upstream);
      response.headers.delete("Set-Cookie");
      return response;
    } catch {
      return unavailable();
    }
  },
};
