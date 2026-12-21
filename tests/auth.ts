import { chromium } from "playwright";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
async function main() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
  });
  try {
    const page = await browser.newPage();
    page.setDefaultTimeout(4000);
    let registered = false;
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.route("**/*", (route) => {
      const url = new URL(route.request().url());
      switch (url.pathname) {
        case "/dang-ky":
        case "/dang-nhap":
        case "/tai-khoan":
          return route.fulfill({
            contentType: "text/html; charset=utf-8",
            body: readFileSync(
              ".generated/" +
                (url.pathname === "/dang-ky"
                  ? "user-register"
                  : url.pathname === "/tai-khoan"
                    ? "user-account"
                    : "Auth") +
                ".html",
            ),
          });
        case "/account/account.js":
          return route.fulfill({
            contentType: "text/javascript",
            body: readFileSync(".generated/web/account/account.js"),
          });
        case "/api/me":
          return route.fulfill({
            json: registered ? { email: "user@example.test" } : {},
          });
        case "/api/register":
          registered = true;
          return route.fulfill({
            json: { email: "user@example.test", token: "fake" },
          });
        case "/api/logout":
          registered = false;
          return route.fulfill({ json: {} });
        case "/tu-truyen":
          return route.fulfill({ body: "OK" });
        default:
          return route.abort();
      }
    });
    await page.goto("http://localhost/dang-ky?next=/tu-truyen");
    await page.fill("#email", "user@example.test");
    await page.fill("#password", "example-12345");
    await page.click("#togglePassword");
    assert.equal(await page.getAttribute("#password", "type"), "text");
    await page.fill("#confirm", "wrong");
    await page.click("#submitBtn");
    await page.waitForSelector('#status:text("chưa khớp")');
    assert.equal(registered, false);
    await page.fill("#confirm", "example-12345");
    await page.click("#submitBtn");
    await page.waitForURL("http://localhost/tu-truyen");
    await page.goto("http://localhost/tai-khoan");
    await page.waitForSelector('#activeEmail:text("user@example.test")');
    await page.click("#logoutBtn");
    await page.waitForURL("http://localhost/dang-nhap");
    await page.waitForSelector("#accountForm");
    assert.equal(registered, false);
    assert.deepEqual(errors, []);
    console.log("Auth OK");
  } finally {
    await browser.close();
  }
}
main();
