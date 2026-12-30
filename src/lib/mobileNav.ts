type NavEntry = {
  group: string;
  url: string;
};

const STACK_KEY = "thongtha-mobile-nav-stack";
const MAX_STACK = 20;

const INFO_PATHS = new Set([
  "/ve-thong-tha",
  "/dich-cuc-bo",
  "/ban-quyen",
  "/lien-he",
  "/donate",
  "/gop-y",
  "/kiem-duyet",
]);

const AUTH_PATHS = new Set(["/dang-nhap", "/dang-ky", "/tai-khoan"]);

export function routeGroupFor(pathname: string): string {
  const clean = pathname.replace(/\/+$/, "") || "/";
  if (clean === "/") return "home";
  if (clean === "/thu-vien") return "library";
  if (clean === "/tim-kiem") return "search";
  if (clean === "/bang-xep-hang") return "rank";
  if (clean === "/tu-truyen") return "shelf";
  if (INFO_PATHS.has(clean)) return "info";
  if (AUTH_PATHS.has(clean)) return "auth";
  const readerMatch = clean.match(/^\/truyen\/([^/]+)\/chuong\/\d+/);
  if (readerMatch) return `reader:${readerMatch[1]}`;
  const bookMatch = clean.match(/^\/truyen\/([^/]+)/);
  if (bookMatch) return `book:${bookMatch[1]}`;
  return `page:${clean}`;
}

function readStack(): NavEntry[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = sessionStorage.getItem(STACK_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed.filter(
      (x): x is NavEntry =>
        Boolean(x && typeof x.group === "string" && typeof x.url === "string"),
    );
  } catch {
    return [];
  }
}

function writeStack(stack: NavEntry[]): void {
  if (typeof window === "undefined") return;
  try {
    sessionStorage.setItem(STACK_KEY, JSON.stringify(stack.slice(-MAX_STACK)));
  } catch {
    // ignore storage errors
  }
}

/**
 * Records the current page into the app-style mobile navigation stack.
 * - Home resets the stack to root.
 * - Revisiting an existing route group (e.g. switching info tabs, changing filters,
 *   or navigating back) truncates forward loops and updates that entry's URL.
 */
export function recordNavVisit(): void {
  if (typeof window === "undefined") return;
  const url = window.location.pathname + window.location.search;
  const group = routeGroupFor(window.location.pathname);

  if (group === "home") {
    writeStack([{ group: "home", url: "/" }]);
    return;
  }

  const stack = readStack();
  const existingIdx = stack.findIndex((e) => e.group === group);
  if (existingIdx >= 0) {
    const next = stack.slice(0, existingIdx + 1);
    next[existingIdx] = { group, url };
    writeStack(next);
    return;
  }

  stack.push({ group, url });
  writeStack(stack);
}

/**
 * Updates the current top stack entry's query string when filters/tabs change in-place.
 */
export function syncCurrentNavUrl(): void {
  if (typeof window === "undefined") return;
  const url = window.location.pathname + window.location.search;
  const group = routeGroupFor(window.location.pathname);
  const stack = readStack();
  if (stack.length > 0 && stack[stack.length - 1].group === group) {
    stack[stack.length - 1] = { group, url };
    writeStack(stack);
  }
}

/**
 * Pops the current screen from the app navigation stack and navigates to the
 * true previous screen (or fallbackHref if opened directly from outside).
 */
export function navigateBack(fallbackHref = "/"): void {
  if (typeof window === "undefined") return;
  const currentGroup = routeGroupFor(window.location.pathname);
  const stack = readStack();

  // Remove current screen (and anything after it) from the stack
  let curIdx = stack.length - 1;
  while (curIdx >= 0 && stack[curIdx].group !== currentGroup) {
    curIdx--;
  }
  const remaining = curIdx > 0 ? stack.slice(0, curIdx) : [];
  const prev = remaining.length > 0 ? remaining[remaining.length - 1] : null;

  if (prev && prev.url !== window.location.pathname + window.location.search) {
    writeStack(remaining);
    window.location.assign(prev.url);
    return;
  }

  writeStack(
    fallbackHref === "/"
      ? [{ group: "home", url: "/" }]
      : [{ group: routeGroupFor(fallbackHref.split("?")[0]), url: fallbackHref }],
  );
  window.location.assign(fallbackHref);
}
