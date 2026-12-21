import { createRoot } from "react-dom/client";
import { AccountCard } from "./AccountCard";
import {
  accountsAvailable,
  api,
  getSession,
  sessionToken,
} from "../../lib/api";
import { initMotion } from "./motion";

function allowedNext(value: string | null) {
  if (!value?.startsWith("/") || value.startsWith("//") || value.includes("\\"))
    return null;
  const url = new URL(value, location.origin);
  if (url.origin !== location.origin) return null;
  if (
    ![
      "/",
      "/tu-truyen",
      "/thu-vien",
      "/bang-xep-hang",
      "/tim-kiem",
      "/test/ben-ke/",
    ].includes(url.pathname) &&
    !/^\/truyen\/[1-9]\d*(?:\/chuong\/[1-9]\d*)?$/.test(url.pathname) &&
    !/^\/fanqie\/(library|rank|search)\.html$/.test(url.pathname)
  )
    return null;
  return url.pathname + url.search + url.hash;
}
const next = allowedNext(new URLSearchParams(location.search).get("next"));
const registration = location.pathname === "/dang-ky";
const account = location.pathname === "/tai-khoan";
const root = createRoot(document.querySelector(".account-card")!);
async function init() {
  const props = { registration, next, api };
  if (!accountsAvailable) {
    root.render(
      <AccountCard
        {...props}
        error="Bản xem công khai chưa mở đăng nhập. Bạn vẫn có thể đọc truyện mà không cần tài khoản."
      />,
    );
    return;
  }
  try {
    const token = sessionToken();
    const me = await getSession();
    if (me.disabled) {
      root.render(
        <AccountCard
          {...props}
          error="Máy chủ này chưa bật tài khoản. Bạn vẫn có thể đọc truyện."
        />,
      );
      return;
    }
    if (me.email && !account) {
      location.replace(next || "/");
      return;
    }
    if (!me.email) {
      if (token) sessionStorage.removeItem("session");
      if (account) {
        location.replace(
          "/dang-nhap" + (next ? "?next=" + encodeURIComponent(next) : ""),
        );
        return;
      }
    }
    document.title =
      (account ? "Tài khoản" : registration ? "Đăng ký" : "Đăng nhập") +
      " · Thong Thả";
    root.render(<AccountCard {...props} session={me} token={token} />);
  } catch {
    root.render(
      <AccountCard
        {...props}
        error="Chưa kết nối được máy chủ tài khoản. Hãy tải lại trang."
      />,
    );
  }
}
initMotion();
void init();
