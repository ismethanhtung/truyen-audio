import { useEffect, useState, type ReactElement } from "react";
import { InfoNav } from "../InfoNav";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileInfoTabs } from "../MobileShell/MobileInfoTabs";
import { MobileFooter } from "../MobileShell/MobileFooter";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import { useI18n } from "../../lib/i18n";
import "../MobileShell/mobileInner.css";
import "../CopyrightView/copyright.css";
import "./donate.css";

const BANK_INFO = [
  { label: "Ngân hàng", value: "Vietcombank (Mẫu — sẽ cập nhật)" },
  { label: "Chủ tài khoản", value: "THONG THA" },
  { label: "Số tài khoản", value: "0123 4567 8910" },
  { label: "Lời nhắn", value: "Gui chut am ap den Thong Tha" },
];

/* Crisp geometric sample QR matrix (21x21) so it looks authentic without external requests */
const QR_BITS = [
  "111111101011001111111",
  "100000100100101000001",
  "101110101110001011101",
  "101110100011101011101",
  "101110101001001011101",
  "100000101100101000001",
  "111111101010101111111",
  "000000000110000000000",
  "101101110010110101101",
  "010010001101001010010",
  "110110100000001101101",
  "001001010000000010011",
  "101110100000001011100",
  "000000001011010100010",
  "111111100100101011011",
  "100000101011000100101",
  "101110101100111011010",
  "101110100010100100111",
  "101110101101011010001",
  "100000100110001001100",
  "111111101001110110101",
];

function SampleQR() {
  const cells: ReactElement[] = [];
  for (let r = 0; r < QR_BITS.length; r++) {
    const row = QR_BITS[r];
    for (let c = 0; c < row.length; c++) {
      if (row[c] === "1") {
        // Leave clean center window for vermilion seal
        if (r >= 8 && r <= 12 && c >= 8 && c <= 12) continue;
        cells.push(
          <rect
            key={`${r}-${c}`}
            x={c * 8 + 12}
            y={r * 8 + 12}
            width="8"
            height="8"
            fill="#24211d"
          />,
        );
      }
    }
  }
  return (
    <svg
      viewBox="0 0 192 192"
      className="dn-qr-svg"
      role="img"
      aria-label="Mã QR ủng hộ mẫu"
    >
      <rect width="192" height="192" fill="#fffdf9" />
      {cells}
      {/* Vermilion traditional seal in center */}
      <rect x="78" y="78" width="36" height="36" fill="#b63227" />
      <rect
        x="81"
        y="81"
        width="30"
        height="30"
        fill="none"
        stroke="#fffdf9"
        strokeWidth="1.2"
      />
      <text
        x="96"
        y="102"
        textAnchor="middle"
        fill="#fffdf9"
        fontSize="14"
        fontFamily="Georgia, serif"
        fontWeight="700"
      >
        TT
      </text>
    </svg>
  );
}

export function DonateView() {
  const isMobile = useIsMobileViewport(768);
  const { t } = useI18n();
  const [copied, setCopied] = useState("");
  const [hasRealQr, setHasRealQr] = useState(true);

  useEffect(() => {
    document.title = `${t("info.donate")} · ${t("brand.name")}`;
  }, [t]);

  function copyText(label: string, val: string) {
    navigator.clipboard
      ?.writeText(val)
      .then(() => {
        setCopied(label);
        window.setTimeout(() => setCopied(""), 2000);
      })
      .catch(() => {});
  }

  if (isMobile) {
    return (
      <div className="qmi-page">
        <MobileSubHeader title={t("info.donate")} showSearch />
        <MobileInfoTabs currentPath="/donate" />
        <main id="main">
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <span className="qmi-cr-kicker">{t("donate.kicker")}</span>
            <h2>{t("donate.h1")}</h2>
            <p>{t("donate.lead")}</p>
            <blockquote className="qmi-dn-quote">
              <p>{t("donate.quote")}</p>
              <footer>{t("donate.quoteBy")}</footer>
            </blockquote>
          </section>

          <section className="qmi-card qmi-card-pad">
            <div className="qmi-bd-sec-head">
              <h3>{t("donate.teaTitle")}</h3>
            </div>
            <p className="qmi-cr-intro">{t("donate.teaBody")}</p>

            <div className="qmi-dn-qr">
              <div className="qmi-dn-qr-frame">
                {hasRealQr ? (
                  <img
                    src="/donate-qr.png"
                    alt={t("info.donate")}
                    onError={() => setHasRealQr(false)}
                  />
                ) : (
                  <SampleQR />
                )}
              </div>
              <span className="qmi-dn-caption">{t("donate.qrCaption")}</span>
            </div>

            <div className="qmi-dn-bank">
              <div className="qmi-dn-bank-head">
                <strong>{t("donate.bankTitle")}</strong>
                <span>{t("donate.bankSub")}</span>
              </div>
              {BANK_INFO.map((row) => (
                <div key={row.label} className="qmi-dn-row">
                  <div className="qmi-dn-val">
                    <span>{row.label}</span>
                    <strong>{row.value}</strong>
                  </div>
                  <button
                    type="button"
                    className="qmi-bd-mini-btn"
                    onClick={() => copyText(row.label, row.value)}
                  >
                    {copied === row.label ? t("donate.copied") : t("donate.copy")}
                  </button>
                </div>
              ))}
            </div>
          </section>

          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>{t("donate.useTitle")}</h3>
            </div>
            <ol className="qmi-cr-steps">
              <li>{t("donate.use1")}</li>
              <li>{t("donate.use2")}</li>
              <li>{t("donate.use3")}</li>
            </ol>
          </section>

          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <div className="qmi-bd-sec-head">
              <h3>{t("donate.closingTitle")}</h3>
            </div>
            <p>{t("donate.closingBody")}</p>
            <a href="/thu-vien" className="qmi-btn-primary qmi-cr-cta">
              {t("donate.backLibrary")}
            </a>
          </section>
        </main>
        <MobileFooter />
      </div>
    );
  }

  return (
    <div className="cr-page">
      <Topbar page="donate" active="donate" />
      <div className="cr-layout">
        <InfoNav />
        <main className="cr-main" id="main">
          <header className="cr-hero">
            <span className="cr-kicker">{t("donate.kicker")}</span>
            <h1>{t("donate.h1")}</h1>
            <p className="cr-lead">{t("donate.lead")}</p>
          </header>

          <blockquote className="dn-quote">
            <p>{t("donate.quote")}</p>
            <footer>{t("donate.quoteBy")}</footer>
          </blockquote>

          <section className="cr-card">
            <h2>{t("donate.teaTitle")}</h2>
            <p>{t("donate.teaBody")}</p>

            <div className="dn-qr-panel">
              <div className="dn-qr-box">
                <div className="dn-qr-frame">
                  {hasRealQr ? (
                    <img
                      src="/donate-qr.png"
                      alt={t("info.donate")}
                      onError={() => setHasRealQr(false)}
                    />
                  ) : (
                    <SampleQR />
                  )}
                </div>
                <span className="dn-qr-caption">{t("donate.qrCaption")}</span>
              </div>

              <div className="dn-bank-col">
                <div className="dn-bank-head">
                  <strong>{t("donate.bankTitle")}</strong>
                  <span>{t("donate.bankSub")}</span>
                </div>

                <div className="dn-bank-list">
                  {BANK_INFO.map((row) => (
                    <div key={row.label} className="dn-bank-row">
                      <div className="dn-bank-val">
                        <span>{row.label}</span>
                        <strong>{row.value}</strong>
                      </div>
                      <button
                        type="button"
                        onClick={() => copyText(row.label, row.value)}
                      >
                        {copied === row.label ? t("donate.copied") : t("donate.copy")}
                      </button>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </section>

          <section className="cr-card">
            <h2>{t("donate.useTitle")}</h2>
            <ol>
              <li>{t("donate.use1")}</li>
              <li>{t("donate.use2")}</li>
              <li>{t("donate.use3")}</li>
            </ol>
          </section>

          <section className="cr-card dn-closing">
            <h2>{t("donate.closingTitle")}</h2>
            <p>{t("donate.closingBody")}</p>
            <a href="/thu-vien">{t("donate.backLibrary")}</a>
          </section>
        </main>
      </div>
      <Footer />
    </div>
  );
}
