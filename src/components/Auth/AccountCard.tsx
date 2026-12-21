import { useState, useRef, type FormEvent } from "react";
import type { Session, api as request } from "../../lib/api";
import { GoogleButton } from "./GoogleButton";

type Props = {
  registration?: boolean;
  next?: string | null;
  session?: Session;
  token?: string | null;
  error?: string;
  api?: typeof request;
};
export function AccountCard({
  registration = false,
  next,
  session,
  token,
  error = "",
  api,
}: Props) {
  const [visible, setVisible] = useState(false);
  const [message, setMessage] = useState(error);
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  const confirm = useRef<HTMLInputElement>(null);
  const profile = Boolean(session?.email);
  const showForm = Boolean(session && !profile);
  const suffix = next ? "?next=" + encodeURIComponent(next) : "";
  const label = registration ? "Đăng ký" : "Đăng nhập";
  async function signIn(path: string, values: Record<string, string>) {
    if (pending.current || !api) return;
    pending.current = true;
    setBusy(true);
    setMessage("");
    try {
      const result = await api(path, values);
      if (!result.token || !result.email)
        throw Error("Máy chủ chưa tạo phiên đăng nhập.");
      sessionStorage.setItem("session", result.token);
      location.replace(next || "/");
    } catch (e) {
      setMessage(
        e instanceof TypeError
          ? "Không kết nối được máy chủ. Thử lại nhé."
          : e instanceof Error
            ? e.message
            : "Đăng nhập thất bại.",
      );
      pending.current = false;
      setBusy(false);
    }
  }
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const password = String(data.get("password"));
    if (registration && password !== confirm.current?.value) {
      setMessage("Hai mật khẩu chưa khớp.");
      confirm.current?.focus();
      return;
    }
    void signIn(registration ? "register" : "login", {
      email: String(data.get("email")).trim(),
      password,
    });
  }
  async function logout() {
    if (!api || busy) return;
    setBusy(true);
    try {
      await api("logout", {}, token);
      sessionStorage.removeItem("session");
      location.replace("/dang-nhap");
    } catch {
      setMessage("Chưa đăng xuất được. Hãy thử lại.");
      setBusy(false);
    }
  }
  return (
    <>
      <h1 id="page-title" className={profile ? "" : "sr"}>
        {profile ? "Tài khoản" : label} · Thong Thả
      </h1>
      <nav
        className="account-tabs"
        id="tabs"
        hidden={!showForm}
        aria-label="Chọn trang tài khoản"
      >
        <a
          id="loginTab"
          href={"/dang-nhap" + suffix}
          aria-current={!registration ? "page" : undefined}
        >
          Đăng nhập
        </a>
        <a
          id="registerTab"
          href={"/dang-ky" + suffix}
          aria-current={registration ? "page" : undefined}
        >
          Đăng ký
        </a>
      </nav>
      <form
        id="accountForm"
        method="post"
        hidden={!showForm}
        onSubmit={submit}
        onInput={() => setMessage("")}
      >
        <div className="field">
          <label className="sr" htmlFor="email">
            Email
          </label>
          <input
            id="email"
            name="email"
            type="email"
            autoComplete="username"
            maxLength={254}
            placeholder="Địa chỉ email"
            required
          />
        </div>
        <div className="field password-field">
          <label className="sr" htmlFor="password">
            Mật khẩu
          </label>
          <input
            id="password"
            name="password"
            type={visible ? "text" : "password"}
            maxLength={128}
            minLength={10}
            autoComplete={registration ? "new-password" : "current-password"}
            placeholder="Mật khẩu"
            required
          />
          <button
            type="button"
            id="togglePassword"
            aria-label={visible ? "Ẩn mật khẩu" : "Hiện mật khẩu"}
            onClick={() => setVisible(!visible)}
            aria-pressed={visible}
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.6"
              aria-hidden="true"
            >
              <path d="M2.3 12s3.4-5.6 9.7-5.6 9.7 5.6 9.7 5.6-3.4 5.6-9.7 5.6S2.3 12 2.3 12Z" />
              <circle cx="12" cy="12" r="2.5" />
              <path className="eye-slash" d="m4 4 16 16" />
            </svg>
          </button>
        </div>
        <div className="field" id="confirmField" hidden={!registration}>
          <label className="sr" htmlFor="confirm">
            Nhập lại mật khẩu
          </label>
          <input
            id="confirm"
            ref={confirm}
            required={registration}
            type="password"
            maxLength={128}
            autoComplete="new-password"
            placeholder="Nhập lại mật khẩu"
          />
        </div>
        <p className="helper" id="formHint">
          {registration
            ? "Tạo mật khẩu từ 10 đến 128 ký tự."
            : "Đọc tiếp từ chương đang dở và lưu truyện yêu thích."}
        </p>
        <button
          type="submit"
          className="primary"
          id="submitBtn"
          disabled={!showForm || busy}
        >
          {busy ? "Đang xử lý…" : label}
        </button>
      </form>
      <GoogleButton
        id={showForm ? session?.clientId : undefined}
        registration={registration}
        signIn={(credential) => void signIn("google", { credential })}
      />
      <p
        id="status"
        className="account-status"
        role="status"
        aria-live="polite"
        hidden={!message}
      >
        {message}
      </p>
      <div id="profile" className="profile" hidden={!profile}>
        <p className="profile-label">Bạn đang đăng nhập bằng</p>
        <p id="activeEmail">{session?.email}</p>
        <a className="primary" href="/tu-truyen">
          Mở tủ truyện
        </a>
        <button
          type="button"
          id="logoutBtn"
          disabled={busy}
          onClick={logout}
          className="text-btn"
        >
          Đăng xuất
        </button>
      </div>
      <p className="guest" hidden={profile}>
        <a href={next || "/"} id="guestLink">
          Tiếp tục đọc không cần tài khoản
        </a>
      </p>
    </>
  );
}
