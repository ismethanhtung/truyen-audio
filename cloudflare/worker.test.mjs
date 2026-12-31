import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import worker from "./worker.mjs";

const site = "https://example.workers.dev";
const assets = { ASSETS: { fetch: () => new Response("<!doctype html>") } };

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

test("public GET catalog endpoints opt into short edge cache while authenticated requests stay no-store", async (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => Response.json({ items: [] }, {
    status: 200, headers: { "Cache-Control": "public, max-age=30" },
  }));
  for (const path of ["/api/home", "/api/books", "/api/stats", "/api/library?page=2"]) {
    await worker.fetch(new Request(site + path), assets);
    const opts = fetch.mock.calls.at(-1).arguments[1];
    assert.equal(opts.cache, undefined, `expected edge-cacheable fetch for ${path}`);
    assert.deepEqual(opts.cf, {
      cacheEverything: true,
      cacheTtlByStatus: { "200-299": 60, "400-599": 0 },
    });
  }
  await worker.fetch(new Request(site + "/api/books", { headers: { Authorization: "Bearer tok" } }), assets);
  const authOpts = fetch.mock.calls.at(-1).arguments[1];
  assert.equal(authOpts.cache, "no-store");
  assert.equal(authOpts.cf, undefined);
});

test("HTML and connection failures return a JSON error instead of index.html", async (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => { throw Error("offline"); });
  fetch.mock.mockImplementationOnce(async () => new Response("<!doctype html>", {
    headers: { "Content-Type": "text/html; charset=utf-8" },
  }));
  for (let i = 0; i < 2; i++) {
    const response = await worker.fetch(new Request(site + "/api/stats"), assets);
    assert.equal(response.status, 502);
    assert.ok((await response.json()).error);
    assert.equal(response.headers.get("Cache-Control"), "no-store");
  }
});
