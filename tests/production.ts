import assert from "node:assert/strict";
import { chromium } from "playwright";

const origin = "https://truyen-api.thanhtung.xyz";
const health = await fetch(origin + "/api/health");
assert.equal(health.headers.get("x-thongtha-backend"), "go");
assert.equal(await health.text(), "ok");
const response = await fetch(origin + "/api/books");
assert.equal(response.status, 200);
const books = await response.json();
assert.ok(books.length);
const id = books.find((b: { total: number }) => b.total > 0)?.id;
assert.ok(id);
console.log("Go HTTP OK", books.length, "books");
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH,
});
try {
  const page = await browser.newPage({ baseURL: origin });
  const errors: string[] = [];
  page.setDefaultTimeout(25000);
  page.on("pageerror", (e) => errors.push(e.message));
  await page.route("**/*", (r) =>
    r.request().url().startsWith(origin) ? r.continue() : r.abort(),
  );
  for (const [path, selector] of [
    ["/", ".tt-brand"],
    ["/thu-vien", ".lib-card"],
    ["/bang-xep-hang", ".rank-row"],
    ["/dang-nhap", "#accountForm"],
    ["/thanhtung", "input[type=password]"],
    ["/truyen/" + id, "#book-count"],
    ["/truyen/" + id + "/chuong/1?lang=zh", "#content p"],
    ["/tu-truyen", "#recentTab"],
  ]) {
    const result = await page.goto(path, { waitUntil: "domcontentloaded" });
    assert.equal(result?.status(), 200);
    await page.locator(selector).first().waitFor();
    if (path === "/tu-truyen") {
      await page.click("#recentTab");
      await page
        .locator('.shelf-row a[href^="/truyen/' + id + '/chuong/1"]')
        .first()
        .waitFor();
    }
    console.log("OK", selector);
  }
  assert.deepEqual(errors, []);
} finally {
  await browser.close();
}
