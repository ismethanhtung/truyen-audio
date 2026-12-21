import { useEffect, useState } from "react";
import { AccountCard } from "./AccountCard";
import { initMotion } from "./motion";
import { Topbar } from "../Topbar/Topbar";
import { api, getSession, sessionToken, type Session } from "../../lib/api";
import type { PageProps } from "../../App";
import "./account.css";

function safeNext() {
  if (typeof window === "undefined") return null;
  const raw = new URLSearchParams(window.location.search).get("next");
  return raw && raw.startsWith("/") && !raw.startsWith("//") ? raw : null;
}

export function Auth({ active }: PageProps) {
  const [session, setSession] = useState<Session>();
  const [error, setError] = useState("");
  const token = sessionToken();
  const next = safeNext();
  const registration = active === "register";

  useEffect(() => {
    document.title =
      (registration ? "Đăng ký" : active === "account" ? "Tài khoản" : "Đăng nhập") +
      " · Thong Thả";
    initMotion();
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
  }, [active, registration, token]);

  return (
    <>
      <div className="backdrop" aria-hidden="true">
        <video
          id="ambient"
          muted
          loop
          playsInline
          preload="none"
          tabIndex={-1}
        />
      </div>
      <Topbar page="auth" active={active} />
      <main className="account-layout">
        <section
          className="statement"
          aria-label="Chuyện hay chạm đến nhiều người hơn."
        >
          <p className="handwriting" aria-hidden="true">
            <span>Chuyện hay</span>
            <span>chạm đến</span>
            <span>nhiều người hơn.</span>
          </p>
          <svg className="ink-line" viewBox="0 0 300 36" aria-hidden="true">
            <path
              d="M3 28C73 12 181 8 292 8c-25 2-51 6-71 15 18-3 44-4 68-2"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.1"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
          <p className="statement-note">Đọc một chút. Nghe một chút.</p>
        </section>
        <section className="account-card" aria-labelledby="page-title">
          <AccountCard
            registration={registration}
            next={next}
            session={session}
            token={token}
            error={error}
            api={api}
          />
          <noscript>Hãy bật JavaScript để đăng nhập.</noscript>
        </section>
      </main>
      <footer>
        <p>© Thong Thả · Đọc và nghe truyện</p>
        <button type="button" id="motionBtn" hidden>
          Tạm dừng nền
        </button>
      </footer>
    </>
  );
}
