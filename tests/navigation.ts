import { chromium } from "playwright";
import assert from "node:assert/strict";
const origin = process.env.TEST_ORIGIN || "http://127.0.0.1:3090";
async function check() {
  const { id, title } = (
    await (await fetch(origin + "/api/books")).json()
  ).find((book: { total: number }) => book.total > 0);

  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
  });
  try {
    const page = await browser.newPage({ baseURL: origin });
    page.setDefaultTimeout(6500);
    const errors: string[] = [];
    page.on("pageerror", (err) => errors.push(err.message));
    page.on("response", (r) => {
      if (r.url().startsWith(origin) && r.status() >= 400)
        errors.push(r.status() + " " + r.url());
    });
    await page.route("**/*", (r) =>
      r.request().url().startsWith(origin) ? r.continue() : r.abort(),
    );
    for (const [path, selector] of [
      ["/", ".tt-brand"],
      ["/dang-nhap", "#accountForm"],
      ["/dang-ky", "#accountForm"],
      ["/thu-vien", ".lib-card"],
      ["/bang-xep-hang", ".rank-row"],
      [
        "/tim-kiem?q=" + encodeURIComponent(process.env.TEST_QUERY || title),
        ".search-row",
      ],
      [`/truyen/${id}`, "#book-count"],
      [`/truyen/${id}/chuong/1`, "#content p"],
      ["/tu-truyen", "#recentTab"],
    ]) {
      await page.goto(path, { waitUntil: "domcontentloaded" });
      await page.locator(selector).first().waitFor();
      if (path === `/truyen/${id}`)
        assert.match(await page.locator(selector).innerText(), /\d/);
      if (path === "/tu-truyen") {
        await page.locator("#recentTab").click();
        await page
          .locator(`.shelf-row a[href^="/truyen/${id}/chuong/1"]`)
          .first()
          .waitFor();
      }
      console.log("OK", path);
    }
    assert.deepEqual(errors, []);
  } finally {
    await browser.close();
  }
}
check();
