// Run with Playwright available and the local dev server running.
import assert from "node:assert/strict";
import { chromium } from "playwright";

async function check() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
  });
  try {
    const page = await browser.newPage();
    await page.route("**/api/me", (route) =>
      route.fulfill({ json: { email: "reader@example.test" } }),
    );
    for (const path of ["/", "/thu-vien", "/bang-xep-hang", "/tim-kiem"]) {
      const positions = new Map();
      for (const signedIn of [false, true]) {
        if (page.url() !== "about:blank")
          await page.evaluate((value) => {
            if (value) sessionStorage.setItem("session", "layout-test");
            else sessionStorage.removeItem("session");
          }, signedIn);
        await page.goto(
          (process.env.TEST_ORIGIN || "http://localhost:3090") + path,
          { waitUntil: "domcontentloaded" },
        );
        await page
          .locator(signedIn ? ".tt-avatar" : ".tt-guest-links")
          .waitFor({ timeout: 4000 });
        await page.evaluate(() => document.fonts.ready);
        for (const width of [
          1440, 1240, 1239, 1131, 1101, 1100, 941, 911, 910, 741, 461, 420, 375,
          320,
        ]) {
          await page.setViewportSize({ width, height: 800 });
          const label = JSON.stringify({ path, signedIn, width });
          const { links, brand, account, search, inner } = await page.evaluate(
            () => {
              function rect(node: Element) {
                return node.getBoundingClientRect().toJSON();
              }
              function box(selector: string) {
                return rect(document.querySelector(selector)!);
              }
              const links = [...document.querySelectorAll(".tt-nav a")]
                .map(rect)
                .filter((b) => b.width);
              return {
                links,
                brand: box(".tt-brand"),
                account: box(".tt-account"),
                search: box(".tt-search"),
                inner: box(".tt-topbar-inner"),
              };
            },
          );
          assert.ok(
            account.right <= inner.right + 1 && inner.right <= width,
            label,
          );
          assert.ok(
            links.length >= 4 && links.at(-1).right <= inner.right + 1,
            label,
          );
          for (let i = 1; i < links.length; i++)
            assert.ok(links[i].left >= links[i - 1].right, label);
          if (width > 910) {
            assert.ok(
              links[0].left - brand.right >= 12 &&
                links[0].left - brand.right <= 24,
              label,
            );
            assert.ok(
              links.at(-1).right <= (search.width ? search.left : account.left),
              label,
            );
          } else assert.ok(links[0].top >= brand.bottom, label);
          if (signedIn) {
            assert.equal(links[0].left, positions.get(width), label);
            assert.ok(account.width <= 50, label);
          } else positions.set(width, links[0].left);
        }
      }
    }
  } finally {
    await browser.close();
  }
}
check();
