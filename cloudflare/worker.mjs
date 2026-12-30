const origin = "https://truyen-api.thanhtung.xyz";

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

    try {
      const upstream = await fetch(origin + pathname + search, {
        method: request.method,
        headers,
        body: request.body,
        redirect: "manual",
        cache: "no-store",
      });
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
