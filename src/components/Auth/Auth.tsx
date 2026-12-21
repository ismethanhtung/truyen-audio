import { AccountCard } from "./AccountCard";
import { Topbar } from "../Topbar/Topbar";
import type { PageProps } from "../../App";
import "./account.css";
export function Auth({ active }: PageProps) {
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
            <AccountCard />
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
