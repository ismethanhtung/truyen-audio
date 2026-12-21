import { spawn } from "node:child_process";
import { once } from "node:events";
import assert from "node:assert/strict";
import { createInterface } from "node:readline";
const server = spawn(".generated/api", ["--dev"], {
  env: { ...process.env, PORT: "0" },
  stdio: ["ignore", "inherit", "pipe"],
});
const timer = setTimeout(() => server.kill("SIGKILL"), 20000);
try {
  const logs = createInterface({ input: server.stderr });
  const [line] = await once(logs, "line");
  const address = line.match(/127\.0\.0\.1:\d+/)?.[0];
  assert.ok(address, line);
  const get = (url: string, options?: RequestInit) =>
    fetch("http://" + address + url, { redirect: "manual", ...options });
  for (const url of [
    "/",
    "/thu-vien",
    "/dang-nhap",
    "/truyen/2",
    "/truyen/2/chuong/1",
    "/thanhtung",
    "/assets/site.js",
  ]) {
    const res = await get(url);
    assert.equal(res.status, 200, url);
    const body = await res.text();
    if (url === "/thanhtung") assert.match(body, /Mật khẩu quản trị/);
    if (url === "/thu-vien") assert.match(body, /data-catalog-live="true"/);
    assert.doesNotMatch(body, /id="catalog2"/);
  }
  for (const path of [
    "/.generated/studio.html",
    "/src/App.tsx",
    "/.env",
    "/seed/1.wav",
    "/app.js",
  ])
    assert.equal((await get(path)).status, 404);
  assert.equal(
    (await get("/thanhtung", { headers: { origin: "https://example.org" } }))
      .status,
    403,
  );
  assert.equal(
    (await get("/account/ambient.mp4", { headers: { range: "bytes=0-11" } }))
      .status,
    206,
  );
  assert.equal(
    (await get("/fanqie/search.html?q=x")).headers.get("location"),
    "/tim-kiem?q=x",
  );
  console.log("Go HTTP OK");
} finally {
  clearTimeout(timer);
  if (server.exitCode === null && server.signalCode === null) {
    server.kill();
    await once(server, "exit");
  }
}
