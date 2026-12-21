import { chromium } from "playwright";
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";

async function main() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
  });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(4000);
    const errors: string[] = [];
    page.on("pageerror", (e) => errors.push(e.message));
    const books = Array.from({ length: 31 }, (_, id) => ({
      id,
      title: "Đêm " + id,
      author: "An",
      chapters: 5,
    }));
    const responses: Record<string, unknown> = {
      books,
      "import/status": { state: "idle", items: [], free: 0 },
      "import/catalog": {
        items: [],
        page: 1,
        pages: 1,
        total: 0,
        sections: [],
      },
      preview: { issues: [], count: 1, first: ["Chương 1"], last: [] },
    };
    const requests: string[] = [];
    await page.route("**/*", (route) => {
      const url = new URL(route.request().url());
      const action = url.pathname.slice("/thanhtung/".length);
      if (url.pathname === "/thanhtung")
        return route.fulfill({
          contentType: "text/html; charset=utf-8",
          body: readFileSync(".generated/studio.html"),
        });
      requests.push(action);
      return route.fulfill({ json: responses[action] || {} });
    });
    await page.goto("http://localhost/thanhtung");
    await page.click('[data-view="library"]');
    await page.waitForSelector("#rows .row");
    assert.equal(await page.locator("#rows .row").count(), 30);
    await page.click("#next");
    assert.equal(await page.locator("#rows .row").count(), 1);
    await page.fill("#query", "dem 12");
    await page.waitForSelector('#rows .row b:text("Đêm 12")');
    await page.click("#rows button");
    await page.waitForSelector("dialog[open]");
    await page.click("#cancel");
    await page.click("#add");
    await page.fill("#draft", "Chương 1\nNội dung");
    await page.fill("#title", "Sách thử");
    await page.fill("#author", "An");
    await page.click("#preview");
    await page.waitForSelector('#status:text("1 chương")');
    assert.ok(requests.includes("preview"));
    assert.ok(!requests.includes("save"));
    assert.deepEqual(errors, []);
    console.log("Studio OK");
  } finally {
    await browser.close();
  }
}
main();
