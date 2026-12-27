import { useEffect, useRef, useState } from "react";
import {
  api,
  deleteMyAccount,
  getSession,
  sessionToken,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import "./userMenu.css";

export function UserMenu({ label }: { label?: string }) {
  const { t } = useI18n();
  const triggerLabel = label || t("nav.myAccount");
  const [open, setOpen] = useState(false);
  const [email, setEmail] = useState<string>("");
  const [signed, setSigned] = useState<boolean>(() => Boolean(sessionToken()));
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const wrapRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const token = sessionToken();
    if (!token) {
      setSigned(false);
      setEmail("");
      return;
    }
    getSession({ refresh: true })
      .then((me) => {
        if (me.email) {
          setSigned(true);
          setEmail(me.email);
        } else {
          setSigned(false);
          setEmail("");
        }
      })
      .catch(() => {
        setSigned(false);
      });
  }, []);

  useEffect(() => {
    if (!open) return;
    function onDocClick(e: MouseEvent) {
      if (wrapRef.current && !wrapRef.current.contains(e.target as Node)) {
        setOpen(false);
        setConfirmDelete(false);
        setErr("");
      }
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") {
        setOpen(false);
        setConfirmDelete(false);
        setErr("");
      }
    }
    document.addEventListener("mousedown", onDocClick);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDocClick);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const handle = email ? "@" + email.split("@")[0] : "";
  const initial = email ? email[0].toUpperCase() : "";

  async function handleLogout() {
    setBusy(true);
    setErr("");
    try {
      const token = sessionToken();
      if (token) {
        await api("logout", {}, token).catch(() => {});
      }
      sessionStorage.removeItem("session");
    } finally {
      setBusy(false);
      location.href = "/";
    }
  }

  async function handleDeleteAccount() {
    setBusy(true);
    setErr("");
    try {
      await deleteMyAccount();
      sessionStorage.removeItem("session");
      localStorage.removeItem("guestShelf");
      location.href = "/";
    } catch (e) {
      setErr(
        e instanceof Error
          ? e.message
          : "Không thể xóa tài khoản lúc này. Vui lòng thử lại.",
      );
      setBusy(false);
    }
  }

  return (
    <div className="tt-um" ref={wrapRef}>
      <button
        type="button"
        className={`tt-um-trigger${open ? " is-open" : ""}`}
        aria-label={signed ? `${triggerLabel} ${handle}` : triggerLabel}
        aria-expanded={open}
        aria-haspopup="menu"
        onClick={() => {
          setOpen((v) => !v);
          setConfirmDelete(false);
          setErr("");
        }}
      >
        <span>{triggerLabel}</span>
        <svg
          viewBox="0 0 16 16"
          width="12"
          height="12"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.8"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden="true"
        >
          <path d="M4 6l4 4 4-4" />
        </svg>
      </button>

      {open && (
        <div className="tt-um-menu" role="menu">
          <div className="tt-um-head">
            {signed ? (
              <>
                <strong className="tt-um-handle">{handle}</strong>
                <span className="tt-um-email">{email}</span>
              </>
            ) : (
              <div className="tt-um-guest">
                <span>{t("nav.login")}</span>
                <div className="tt-um-guest-links">
                  <a href="/dang-nhap" className="tt-um-primary">
                    {t("nav.login")}
                  </a>
                  <a href="/dang-ky" className="tt-um-secondary">
                    {t("nav.register")}
                  </a>
                </div>
              </div>
            )}
          </div>

          <div className="tt-um-list">
            <a href="/tai-khoan" role="menuitem">
              {t("menu.profile")}
            </a>
            <a href="/tai-khoan#cai-dat" role="menuitem">
              {t("menu.settings")}
            </a>
            <a href="/tu-truyen" role="menuitem">
              {t("menu.bookmarks")}
            </a>
            <a href="/tu-truyen#da-doc" role="menuitem">
              {t("menu.history")}
            </a>
            <a href="/dich-cuc-bo" role="menuitem">
              {t("menu.localTxt")}
            </a>
            <a href="/ban-quyen" role="menuitem">
              {t("menu.rights")}
            </a>
          </div>

          {signed && (
            <div className="tt-um-foot">
              <button
                type="button"
                className="tt-um-item"
                role="menuitem"
                disabled={busy}
                onClick={handleLogout}
              >
                {t("menu.logout")}
              </button>

              {!confirmDelete ? (
                <button
                  type="button"
                  className="tt-um-item is-danger"
                  role="menuitem"
                  disabled={busy}
                  onClick={() => setConfirmDelete(true)}
                >
                  {t("menu.deleteAccount")}
                </button>
              ) : (
                <div className="tt-um-confirm">
                  <p>{t("menu.deleteConfirm")}</p>
                  {err && <div className="tt-um-err">{err}</div>}
                  <div className="tt-um-confirm-actions">
                    <button
                      type="button"
                      className="tt-um-cancel"
                      disabled={busy}
                      onClick={() => {
                        setConfirmDelete(false);
                        setErr("");
                      }}
                    >
                      {t("menu.cancel")}
                    </button>
                    <button
                      type="button"
                      className="tt-um-del-go"
                      disabled={busy}
                      onClick={handleDeleteAccount}
                    >
                      {busy ? t("auth.busy") : t("menu.confirmDelete")}
                    </button>
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
