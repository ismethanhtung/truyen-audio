import { LOCALES, useI18n } from "../../lib/i18n";
import { useSiteTheme } from "../../lib/theme";
import "./mobileFooter.css";

type MobileFooterProps = {
  signed?: boolean;
};

export function MobileFooter({ signed }: MobileFooterProps) {
  const { locale, setLocale } = useI18n();
  const { isDark, toggleTheme } = useSiteTheme();

  return (
    <footer className="qmf-footer" aria-label="Chân trang Thong Thả">
      {/* 1. Warm Centered Brand Signature */}
      <div className="qmf-sign">
        <a href="/" className="qmf-brand">
          Thong Thả
        </a>
        <p className="qmf-poetic">Chậm rãi đọc một chương truyện hay.</p>
      </div>

      {/* 2. Info & Support Links */}
      <nav className="qmf-nav" aria-label="Thông tin & Hỗ trợ">
        <a href="/truyen/1/chuong/1?local=1">Đọc .TXT</a>
        <a href="/ve-thong-tha">Về Thong Thả</a>
        <a href="/dich-cuc-bo">Hướng dẫn dịch</a>
        <a href="/ban-quyen">Bản quyền</a>
        <a href="/donate">Donate</a>
        <a href="/gop-y">Góp ý</a>
      </nav>

      {/* 3. Contact Channels (Telegram · Email · Facebook) */}
      <div className="qmf-quick">
        <a
          href="https://t.me/ismethanhtung"
          target="_blank"
          rel="noopener noreferrer"
          className="qmf-quick-item"
        >
          <svg
            viewBox="0 0 24 24"
            width="15"
            height="15"
            fill="none"
            stroke="#229ED9"
            strokeWidth="1.9"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M21 5 2 12.5l7 2.2M21 5l-2.5 14-6.5-4.3M21 5 9 14.7m0 0V19l3-2.5" />
          </svg>
          <span>Telegram</span>
        </a>

        <a href="mailto:ismethanhtung1@gmail.com" className="qmf-quick-item">
          <svg
            viewBox="0 0 24 24"
            width="15"
            height="15"
            fill="none"
            stroke="var(--qmf-red)"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <rect x="3" y="5" width="18" height="14" rx="2.5" />
            <path d="m4 7 8 6 8-6" />
          </svg>
          <span>Email</span>
        </a>

        <span className="qmf-quick-item is-placeholder" aria-disabled="true">
          <svg
            viewBox="0 0 24 24"
            width="15"
            height="15"
            fill="none"
            stroke="#1877F2"
            strokeWidth="1.9"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M18 2h-3a5 5 0 0 0-5 5v3H7v4h3v8h4v-8h3l1-4h-4V7a1 1 0 0 1 1-1h3z" />
          </svg>
          <span>Facebook</span>
        </span>
      </div>

      {/* 4. Light Centered Utility Row */}
      <div className="qmf-utils">
        <div className="qmf-langs" role="group" aria-label="Ngôn ngữ">
          {LOCALES.map((item, idx) => (
            <span key={item.code} className="qmf-lang-item">
              {idx > 0 && (
                <span className="qmf-dot" aria-hidden="true">
                  ·
                </span>
              )}
              <button
                type="button"
                className={locale === item.code ? "is-active" : undefined}
                onClick={() => setLocale(item.code)}
              >
                {item.short}
              </button>
            </span>
          ))}
        </div>

        <span className="qmf-pipe" aria-hidden="true" />

        <button type="button" className="qmf-util-btn" onClick={toggleTheme}>
          {isDark ? "☀ Sáng" : "☾ Tối"}
        </button>

        <span className="qmf-pipe" aria-hidden="true" />

        <a
          href={signed === false ? "/dang-nhap" : "/tai-khoan"}
          className={`qmf-util-btn${signed === false ? " is-accent" : ""}`}
        >
          {signed === false ? "Đăng nhập" : "Tài khoản"}
        </a>
      </div>

      {/* 5. Soft Single-Breath Closing */}
      <p className="qmf-copy">
        © 2026 Thong Thả · Dịch cục bộ trên thiết bị · Xử lý gỡ bỏ &lt; 24h
      </p>
    </footer>
  );
}
