import { chromium } from "playwright";
import assert from "node:assert/strict";

// Only use the isolated MySQL fixture on loopback.
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH,
});
try {
  const page = await browser.newPage({ baseURL: "http://127.0.0.1:31989" });
  page.setDefaultTimeout(8000);
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.route("**/thanhtung/import/catalog", (route) =>
    route.fulfill({ json: { items: [], page: 1, pages: 1, total: 0 } }),
  );
  await page.goto("/thanhtung");
  await page.fill("input[type=password]", "fixture-only");
  await page.click("button");
  await page.click('[data-view="library"]');
  await page.waitForSelector("#rows .row");
  await page.click("#add");
  await page.fill("#draft", "Chương 1\nNội dung");
  await page.fill("#title", "Sách thử");
  await page.fill("#author", "An");
  await page.click("#preview");
  await page.waitForSelector('#status:text("1 chương")');
  assert.deepEqual(errors, []);
  console.log("Go Studio OK");
} finally {
  await browser.close();
}
