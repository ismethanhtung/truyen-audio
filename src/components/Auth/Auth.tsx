import { useEffect, useState } from "react";
import { AccountCard } from "./AccountCard";
import { Topbar } from "../Topbar/Topbar";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import { api, getSession, sessionToken, type Session } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import type { PageProps } from "../../App";
import "../MobileShell/mobileInner.css";
import "./account.css";

function safeNext() {
  if (typeof window === "undefined") return null;
  const raw = new URLSearchParams(window.location.search).get("next");
  return raw && raw.startsWith("/") && !raw.startsWith("//") ? raw : null;
}

export function Auth({ active }: PageProps) {
  const { t } = useI18n();
  const isMobile = useIsMobileViewport(768);
  const [session, setSession] = useState<Session>();
  const [error, setError] = useState("");
  const [registration, setRegistration] = useState(active === "register");
  const token = sessionToken();
  const next = safeNext();

  useEffect(() => {
    setRegistration(active === "register");
  }, [active]);

  useEffect(() => {
    document.title =
      (registration
        ? "Đăng ký"
        : active === "account"
          ? "Tài khoản"
          : "Đăng nhập") + " · Thong Thả";
  }, [registration, active]);

  useEffect(() => {
    let live = true;
    getSession({ refresh: true })
      .then((data) => {
        if (!live) return;
        if (data.disabled) {
          setError("Tính năng tài khoản đang tạm khóa.");
          return;
        }
        setSession(data);
      })
      .catch(() => {
        if (!live) return;
        setSession({ items: [] });
        setError("Không kết nối được máy chủ tài khoản.");
      });
    return () => {
      live = false;
    };
  }, [token]);

  function switchMode(isReg: boolean) {
    setRegistration(isReg);
    const suffix = next ? "?next=" + encodeURIComponent(next) : "";
    const dest = (isReg ? "/dang-ky" : "/dang-nhap") + suffix;
    if (window.location.pathname + window.location.search !== dest) {
      history.replaceState(null, "", dest);
    }
  }

  const mobileTitle = registration
    ? t("nav.register")
    : active === "account"
      ? t("nav.myAccount")
      : t("nav.login");

  if (isMobile) {
    return (
      <div className="qmi-page qmi-auth-page">
        <MobileSubHeader title={mobileTitle} showSearch={false} />
        <main className="account-layout is-mobile">
          <section className="account-card is-mobile" aria-labelledby="page-title">
            <div className="account-brand">
              <img src="/icons/thong-tha-flag.svg" alt="" />
              <div>
                <strong>
                  {registration ? t("auth.registerTitle") : t("auth.loginTitle")}
                </strong>
                <span>{t("auth.subtitle")}</span>
              </div>
            </div>
            <AccountCard
              registration={registration}
              onSwitchMode={switchMode}
              next={next}
              session={session}
              token={token}
              error={error}
              api={api}
            />
            <noscript>Hãy bật JavaScript để đăng nhập.</noscript>
          </section>
        </main>
      </div>
    );
  }

  return (
    <>
      <Topbar page="auth" active={registration ? "register" : "login"} />
      <main className="account-layout">
        <section className="account-card" aria-labelledby="page-title">
          <div className="account-brand">
            <img src="/icons/thong-tha-flag.svg" alt="" />
            <div>
              <strong>
                {registration ? t("auth.registerTitle") : t("auth.loginTitle")}
              </strong>
              <span>{t("auth.subtitle")}</span>
            </div>
          </div>
          <AccountCard
            registration={registration}
            onSwitchMode={switchMode}
            next={next}
            session={session}
            token={token}
            error={error}
            api={api}
          />
          <noscript>Hãy bật JavaScript để đăng nhập.</noscript>
        </section>
      </main>
    </>
  );
}
