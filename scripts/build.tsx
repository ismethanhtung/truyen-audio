import { buildSync } from "esbuild";
import {
  cpSync,
  rmSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  writeFileSync,
} from "node:fs";
import { dirname, join } from "node:path";
import { renderToString } from "react-dom/server";
import { views } from "../src/App";
import { Studio } from "../src/components/AdminPanel/Studio";
import { Login } from "../src/components/AdminPanel/Login";

const pages = {
  LandingPage: ["/", "index.html"],
  BookView: ["/truyen/:id", "novel/index.html"],
  ReaderView: ["/truyen/:id/chuong/:seq", "novel/reader.html"],
  Auth: ["/dang-nhap", "account/index.html"],
  ShelfView: ["/tu-truyen", "shelf/index.html"],
  LibraryView: ["/thu-vien", "thu-vien/index.html"],
  LeaderboardView: ["/bang-xep-hang", "bang-xep-hang/index.html"],
  SearchView: ["/tim-kiem", "tim-kiem/index.html"],
  Demo: ["/test/ben-ke/", "test/ben-ke/index.html"],
  BrandGuide: ["/css", "css/index.html"],
} satisfies Record<keyof typeof views, [string, string]>;
const styles: Record<string, string> = {
  LandingPage: "fanqie/styles.css",
  Topbar: "shared/topbar.css",
  BookView: "novel/book.css",
  ReaderView: "novel/reader.css",
  Auth: "account/account.css",
  ShelfView: "shelf/shelf.css",
  LibraryView: "fanqie/library.css",
  LeaderboardView: "fanqie/rank.css",
  SearchView: "fanqie/search.css",
  Demo: "test/ben-ke/style.css",
  BrandGuide: "css/guide.css",
};
const write = (file: string, contents: string | Uint8Array) => {
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, contents);
};
function bundle(entry: string) {
  return buildSync({
    entryPoints: [entry],
    bundle: true,
    platform: "browser",
    format: "esm",
    target: "es2022",
    jsx: "automatic",
    minify: true,
    write: false,
    define: { "process.env.NODE_ENV": '"production"' },
  }).outputFiles[0].text;
}
const site = bundle("src/site.tsx"),
  account = bundle("src/components/Auth/account.client.tsx");
function assets(dir: string) {
  cpSync("public", dir, {
    recursive: true,
    filter: (path) => !path.endsWith(".DS_Store"),
  });
  for (const [name, path] of Object.entries(styles)) {
    const file = path.split("/").pop();
    write(join(dir, path), readFileSync("src/components/" + name + "/" + file));
  }
  write(join(dir, "assets/site.js"), site);
  write(join(dir, "account/account.js"), account);
}
function page(name: keyof typeof pages, api = "", active?: string) {
  const Page = views[name];
  const attributes: Record<string, string> = {
    "data-view": name,
    "data-api": api,
    "data-public": String(!!api),
    "data-catalog-live": String(api !== "demo"),
  };
  if (api)
    attributes["data-accounts"] = String(
      api !== "demo" && process.env.VERCEL_ENV !== "preview",
    );
  if (active) attributes["data-active"] = active;
  return (
    "<!doctype html>" +
    renderToString(<Page attributes={attributes} active={active} />)
  );
}
function server() {
  const dir = ".generated/web";
  rmSync(dir, { recursive: true, force: true });
  assets(dir);
  const routes: Record<string, string> = {};
  for (const file of readdirSync(dir, {
    recursive: true,
    withFileTypes: true,
  })) {
    if (file.isFile()) {
      const path = join(file.parentPath, file.name);
      routes[path.slice(dir.length)] = path;
    }
  }
  for (const name of Object.keys(pages) as (keyof typeof pages)[]) {
    const [url] = pages[name];
    if (url.includes(":")) continue;
    const path = ".generated/" + name + ".html";
    write(path, page(name, "", name === "Auth" ? "login" : undefined));
    routes[url] = path;
  }
  for (const [url, active] of [
    ["/tai-khoan", "account"],
    ["/dang-ky", "register"],
  ]) {
    const file = ".generated/user-" + active + ".html";
    write(file, page("Auth", "", active));
    routes[url] = file;
  }
  write(".generated/book.html", page("BookView"));
  write(".generated/reader.html", page("ReaderView"));
  write(".generated/routes.json", JSON.stringify(routes));
  for (const [name, Component] of Object.entries({ Studio, Login })) {
    const css = readFileSync(
      "src/components/AdminPanel/" + name.toLowerCase() + ".css",
      "utf8",
    );
    const script = bundle("src/components/AdminPanel/" + name + ".client.tsx");
    write(
      ".generated/" + name.toLowerCase() + ".html",
      "<!doctype html>" +
        renderToString(<Component css={css} script={script} />),
    );
  }
}
function publish() {
  const api = (
    process.env.API_ORIGIN || "https://truyen-api.thanhtung.xyz"
  ).replace(/\/$/, "");
  if (
    api !== "demo" &&
    (!api.startsWith("https://") || new URL(api).origin !== api)
  )
    throw Error("Cần URL HTTPS");
  rmSync("dist", { recursive: true, force: true });
  assets("dist");
  for (const name of Object.keys(pages) as (keyof typeof pages)[])
    write("dist/" + pages[name][1], page(name, api));
  if (api === "demo") cpSync("public-demo", "dist", { recursive: true });
}
if (process.argv.includes("--server")) server();
else publish();
