import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import worker, { clearWorkerMemoryCache } from "./worker.mjs";

const site = "https://example.workers.dev";
const assets = { ASSETS: { fetch: () => new Response("<!doctype html>") } };

test.beforeEach(() => {
  clearWorkerMemoryCache();
});

test("Cloudflare routes the catalog to the same API as Vercel before SPA fallback", async (t) => {
  const config = JSON.parse(readFileSync(new URL("../wrangler.jsonc", import.meta.url)));
  assert.ok(config.assets.run_worker_first.includes("/api/*"));
  const vercel = JSON.parse(readFileSync(new URL("../vercel.json", import.meta.url)));
  const rewrite = vercel.rewrites.find(({ source }) => source === "/api/:path*");
  const fetch = t.mock.method(globalThis, "fetch", async () => Response.json([{ id: 42 }]));
  const result = await worker.fetch(new Request(site + "/api/books?lang=vi&limit=1"), assets);
  assert.deepEqual(await result.json(), [{ id: 42 }]);
  assert.equal(fetch.mock.calls[0].arguments[0], rewrite.destination.replace(":path*", "books?lang=vi&limit=1"));
});

test("client routes and similar prefixes never reach the API", async (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => Response.error());
  for (const path of ["/thu-vien", "/api-other", "/assets/index.js"]) {
    const response = await worker.fetch(new Request(site + path), assets);
    assert.equal(await response.text(), "<!doctype html>");
  }
  assert.equal(fetch.mock.callCount(), 0);
});

test("POST preserves session authorization and body but never forwards cookies", async (t) => {
  const request = new Request(site + "/api/shelf", {
    method: "POST",
    body: "{}",
    headers: { Authorization: "Bearer test", Cookie: "local=test", "Content-Type": "application/json" },
  });
  const fetch = t.mock.method(globalThis, "fetch", async () => Response.json({}, {
    status: 401, headers: { "Set-Cookie": "unexpected=test", "Cache-Control": "private, no-store" },
  }));
  const response = await worker.fetch(request, assets);
  const options = fetch.mock.calls[0].arguments[1];
  assert.equal(options.method, "POST");
  assert.equal(await new Response(options.body).text(), "{}");
  assert.equal(options.headers.get("Authorization"), "Bearer test");
  assert.equal(options.headers.get("Content-Type"), "application/json");
  assert.equal(options.headers.has("Cookie"), false);
  assert.equal(options.redirect, "manual");
  assert.equal(response.status, 401);
  assert.equal(response.headers.has("Set-Cookie"), false);
  assert.equal(response.headers.get("Cache-Control"), "private, no-store");
});

test("upstream restrictions and no-store headers are retained for chapters, book details, and policy", async (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => Response.json({ blocked: true }, {
    status: 451, headers: { "CDN-Cache-Control": "no-store", "Cache-Control": "private, no-store" },
  }));
  for (const path of ["/api/books/42/1", "/api/books/42", "/api/policy"]) {
    const response = await worker.fetch(new Request(site + path), assets);
    const opts = fetch.mock.calls.at(-1).arguments[1];
    assert.equal(opts.cache, "no-store", `expected no-store for ${path}`);
    assert.equal(opts.cf, undefined, `expected no cf edge cache for ${path}`);
    assert.equal(response.status, 451);
    assert.equal(response.headers.get("CDN-Cache-Control"), "no-store");
    assert.equal(response.headers.get("Cache-Control"), "private, no-store");
  }
});

test("public GET catalog endpoints serve L1 edge cache HITs while authenticated & ?ids= stay no-store", async (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => Response.json({ items: [{ id: 1 }] }, {
    status: 200, headers: { "Cache-Control": "public, max-age=30" },
  }));
  for (const path of ["/api/home", "/api/books", "/api/stats", "/api/library?page=2&limit=18"]) {
    const miss = await worker.fetch(new Request(site + path), assets);
    assert.equal(miss.headers.get("X-Worker-Cache"), "MISS");
    const opts = fetch.mock.calls.at(-1).arguments[1];
    assert.equal(opts.cache, undefined, `expected edge-cacheable fetch for ${path}`);
    assert.deepEqual(opts.cf, {
      cacheEverything: true,
      cacheTtlByStatus: { "200-299": 60, "400-599": 0 },
    });
  }
  const callsAfterWarm = fetch.mock.callCount();
  // Repeat query (even with reordered query params!) hits in-isolate L1 cache with 0 origin calls
  const hit = await worker.fetch(new Request(site + "/api/library?limit=18&page=2"), assets);
  assert.equal(hit.headers.get("X-Worker-Cache"), "HIT");
  assert.deepEqual(await hit.json(), { items: [{ id: 1 }] });
  assert.equal(fetch.mock.callCount(), callsAfterWarm);

  // Authenticated GET and personal shelf batch (?ids=) MUST bypass edge cache
  await worker.fetch(new Request(site + "/api/books", { headers: { Authorization: "Bearer tok" } }), assets);
  assert.equal(fetch.mock.calls.at(-1).arguments[1].cache, "no-store");

  await worker.fetch(new Request(site + "/api/books?ids=1,2,3"), assets);
  assert.equal(fetch.mock.calls.at(-1).arguments[1].cache, "no-store");
});

test("HTML and connection failures return a JSON error instead of index.html", async (t) => {
  let call = 0;
  t.mock.method(globalThis, "fetch", async () => {
    call++;
    if (call === 1) {
      return new Response("<!doctype html>", {
        headers: { "Content-Type": "text/html; charset=utf-8" },
      });
    }
    throw Error("offline");
  });
  for (let i = 0; i < 2; i++) {
    clearWorkerMemoryCache();
    const response = await worker.fetch(new Request(site + "/api/stats"), assets);
    assert.equal(response.status, 502);
    assert.ok((await response.json()).error);
    assert.equal(response.headers.get("Cache-Control"), "no-store");
  }
});
