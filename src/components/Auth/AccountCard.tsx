import { useState, useRef, type FormEvent } from "react";
import type { Session, api as request } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { GoogleButton } from "./GoogleButton";

type Props = {
  registration?: boolean;
  onSwitchMode?: (isReg: boolean) => void;
  next?: string | null;
  session?: Session;
  token?: string | null;
  error?: string;
  api?: typeof request;
};
export function AccountCard({
  registration = false,
  onSwitchMode,
  next,
  session,
  token,
  error = "",
  api,
}: Props) {
  const { t } = useI18n();
  const [visible, setVisible] = useState(false);
  const [message, setMessage] = useState(error);
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  const confirm = useRef<HTMLInputElement>(null);
  const profile = Boolean(session?.email);
  const showForm = !profile;
  const suffix = next ? "?next=" + encodeURIComponent(next) : "";
  const label = registration ? t("nav.register") : t("nav.login");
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
      setMessage(t("auth.mismatch"));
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
        className={"account-tabs" + (registration ? " is-register" : "")}
        id="tabs"
        hidden={!showForm}
        aria-label="Chọn trang tài khoản"
      >
        <a
          id="loginTab"
          href={"/dang-nhap" + suffix}
          aria-current={!registration ? "page" : undefined}
          onClick={(e) => {
            if (!onSwitchMode) return;
            e.preventDefault();
            setMessage("");
            onSwitchMode(false);
          }}
        >
          {t("nav.login")}
        </a>
        <a
          id="registerTab"
          href={"/dang-ky" + suffix}
          aria-current={registration ? "page" : undefined}
          onClick={(e) => {
            if (!onSwitchMode) return;
            e.preventDefault();
            setMessage("");
            onSwitchMode(true);
          }}
        >
          {t("nav.register")}
        </a>
        <span className="account-tab-bar" aria-hidden="true" />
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
            placeholder={t("auth.emailPlaceholder")}
            required
          />
        </div>
        <div className="field password-field">
          <label className="sr" htmlFor="password">
            {t("auth.passwordPlaceholder")}
          </label>
          <input
            id="password"
            name="password"
            type={visible ? "text" : "password"}
            maxLength={128}
            minLength={10}
            autoComplete={registration ? "new-password" : "current-password"}
            placeholder={t("auth.passwordPlaceholder")}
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
        <div
          className={"field-collapse" + (registration ? " is-open" : "")}
          id="confirmField"
          aria-hidden={!registration}
        >
          <div className="field-collapse-inner">
            <div className="field">
              <label className="sr" htmlFor="confirm">
                Nhập lại mật khẩu
              </label>
              <input
                id="confirm"
                ref={confirm}
                required={registration}
                tabIndex={registration ? 0 : -1}
                type="password"
                maxLength={128}
                autoComplete="new-password"
                placeholder={t("auth.confirmPlaceholder")}
              />
            </div>
            <p className="helper" id="formHint">
              {t("auth.passwordHint")}
            </p>
          </div>
        </div>
        <button
          type="submit"
          className="primary"
          id="submitBtn"
          disabled={!showForm || busy}
        >
          {busy ? t("auth.busy") : label}
        </button>
      </form>
      {showForm && (
        <GoogleButton
          id={session?.clientId}
          sessionLoaded={session !== undefined}
          registration={registration}
          signIn={(credential) => void signIn("google", { credential })}
        />
      )}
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
        <p className="profile-label">{t("auth.signedInAs")}</p>
        <p id="activeEmail">{session?.email}</p>
        <a className="primary" href="/tu-truyen">
          {t("auth.openShelf")}
        </a>
        <button
          type="button"
          id="logoutBtn"
          disabled={busy}
          onClick={logout}
          className="text-btn"
        >
          {t("menu.logout")}
        </button>
      </div>
      <p className="guest" hidden={profile}>
        <a href={next || "/"} id="guestLink">
          {t("auth.guest")}
        </a>
      </p>
    </>
  );
}
