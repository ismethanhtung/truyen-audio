import { useEffect, useState, type FormEvent } from "react";
import { InfoNav } from "../InfoNav";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileInfoTabs } from "../MobileShell/MobileInfoTabs";
import { MobileFooter } from "../MobileShell/MobileFooter";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import { base } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import "../MobileShell/mobileInner.css";
import "../CopyrightView/copyright.css";
import "./feedback.css";

const TOPICS = [
  "Giao diện & trải nghiệm đọc",
  "Đề xuất tính năng mới",
  "Dịch cục bộ & từ điển",
  "Báo lỗi kỹ thuật",
  "Góp ý khác",
];

export function FeedbackView() {
  const isMobile = useIsMobileViewport(768);
  const { t } = useI18n();
  const [topic, setTopic] = useState(TOPICS[0]);
  const [name, setName] = useState("");
  const [contact, setContact] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<{ ok: boolean; text: string } | null>(
    null,
  );

  useEffect(() => {
    document.title = `${t("info.feedback")} · ${t("brand.name")}`;
  }, [t]);

  async function submit(e: FormEvent) {
    e.preventDefault();
    const content = message.trim();
    if (!content) {
      setStatus({ ok: false, text: t("feedback.emptyErr") });
      return;
    }
    setBusy(true);
    setStatus(null);
    try {
      const res = await fetch(`${base}/api/feedback`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          topic,
          name: name.trim() || "Độc giả Thong Thả",
          contact: contact.trim(),
          message: content,
        }),
      });
      if (!res.ok) throw new Error(String(res.status));
      setMessage("");
      setStatus({ ok: true, text: t("feedback.sentOk") });
    } catch {
      const subject = encodeURIComponent(`[Góp ý Thong Thả] ${topic}`);
      const body = encodeURIComponent(
        `Chủ đề: ${topic}\nNgười gửi: ${name.trim() || "Ẩn danh"}\nLiên hệ: ${contact.trim() || "Không có"}\n\nNội dung:\n${content}`,
      );
      window.location.href = `mailto:ismethanhtung1@gmail.com?subject=${subject}&body=${body}`;
      setStatus({
        ok: true,
        text: "Đã mở ứng dụng email với nội dung góp ý sẵn sàng gửi tới ismethanhtung1@gmail.com.",
      });
    } finally {
      setBusy(false);
    }
  }

  if (isMobile) {
    return (
      <div className="qmi-page">
        <MobileSubHeader title={t("info.feedback")} showSearch />
        <MobileInfoTabs currentPath="/gop-y" />
        <main id="main">
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <span className="qmi-cr-kicker">{t("feedback.kicker")}</span>
            <h2>{t("feedback.h1")}</h2>
            <p>{t("feedback.lead")}</p>
          </section>

          <section className="qmi-card qmi-card-pad">
            <div className="qmi-bd-sec-head">
              <h3>{t("feedback.cardTitle")}</h3>
            </div>
            <p className="qmi-cr-intro">
              {t("feedback.cardNote")}{" "}
              <a href="/lien-he" className="qmi-cr-link">
                {t("info.contact")}
              </a>{" "}
              {t("feedback.cardNoteTail")}
            </p>

            <form className="qmi-cr-form" onSubmit={submit}>
              <div className="qmi-fb-group">
                <span className="qmi-fb-label">{t("feedback.topicLabel")}</span>
                <div
                  className="qmi-pill-wrap"
                  role="radiogroup"
                  aria-label={t("feedback.topicLabel")}
                >
                  {TOPICS.map((item) => (
                    <button
                      key={item}
                      type="button"
                      role="radio"
                      aria-checked={topic === item}
                      className={
                        "qmi-pill" + (topic === item ? " is-active" : "")
                      }
                      onClick={() => setTopic(item)}
                    >
                      {item}
                    </button>
                  ))}
                </div>
              </div>

              <label>
                <span>{t("feedback.nameLabel")}</span>
                <input
                  type="text"
                  maxLength={120}
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder={t("feedback.namePlaceholder")}
                />
              </label>

              <label>
                <span>{t("feedback.contactLabel")}</span>
                <input
                  type="text"
                  maxLength={180}
                  value={contact}
                  onChange={(e) => setContact(e.target.value)}
                  placeholder={t("feedback.contactPlaceholder")}
                />
              </label>

              <label>
                <span>{t("feedback.msgLabel")}</span>
                <textarea
                  rows={5}
                  maxLength={3000}
                  required
                  value={message}
                  onChange={(e) => setMessage(e.target.value)}
                  placeholder={t("feedback.msgPlaceholder")}
                />
              </label>

              {status && (
                <div
                  className={
                    "qmi-cr-alert " + (status.ok ? "is-success" : "is-error")
                  }
                  role="status"
                >
                  {status.text}
                </div>
              )}

              <button
                type="submit"
                className="qmi-btn-primary"
                style={{ width: "100%" }}
                disabled={busy}
              >
                {busy ? t("feedback.submitting") : t("feedback.submit")}
              </button>
              <p className="qmi-cr-hint">
                {t("feedback.orDirect")}{" "}
                <a
                  href="https://t.me/ismethanhtung"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="qmi-cr-link"
                >
                  Telegram
                </a>{" "}
                ·{" "}
                <a
                  href="mailto:ismethanhtung1@gmail.com"
                  className="qmi-cr-link"
                >
                  Email
                </a>
              </p>
            </form>
          </section>
        </main>
        <MobileFooter />
      </div>
    );
  }

  return (
    <div className="cr-page">
      <Topbar page="feedback" active="feedback" />
      <div className="cr-layout">
        <InfoNav />
        <main className="cr-main" id="main">
          <header className="cr-hero">
            <span className="cr-kicker">{t("feedback.kicker")}</span>
            <h1>{t("feedback.h1")}</h1>
            <p className="cr-lead">{t("feedback.lead")}</p>
          </header>

          <section className="cr-card">
            <h2>{t("feedback.cardTitle")}</h2>
            <p>
              {t("feedback.cardNote")}{" "}
              <a href="/lien-he">{t("info.contact")}</a>{" "}
              {t("feedback.cardNoteTail")}
            </p>

            <form className="fb-form" onSubmit={submit}>
              <div className="fb-field">
                <label>{t("feedback.topicLabel")}</label>
                <div className="fb-topics" role="radiogroup" aria-label={t("feedback.topicLabel")}>
                  {TOPICS.map((item) => (
                    <button
                      key={item}
                      type="button"
                      role="radio"
                      aria-checked={topic === item}
                      className={"fb-topic" + (topic === item ? " is-active" : "")}
                      onClick={() => setTopic(item)}
                    >
                      {item}
                    </button>
                  ))}
                </div>
              </div>

              <div className="fb-row">
                <div className="fb-field">
                  <label htmlFor="fbName">{t("feedback.nameLabel")}</label>
                  <input
                    id="fbName"
                    type="text"
                    maxLength={120}
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder={t("feedback.namePlaceholder")}
                  />
                </div>
                <div className="fb-field">
                  <label htmlFor="fbContact">{t("feedback.contactLabel")}</label>
                  <input
                    id="fbContact"
                    type="text"
                    maxLength={180}
                    value={contact}
                    onChange={(e) => setContact(e.target.value)}
                    placeholder={t("feedback.contactPlaceholder")}
                  />
                </div>
              </div>

              <div className="fb-field">
                <label htmlFor="fbMsg">{t("feedback.msgLabel")}</label>
                <textarea
                  id="fbMsg"
                  rows={5}
                  maxLength={3000}
                  required
                  value={message}
                  onChange={(e) => setMessage(e.target.value)}
                  placeholder={t("feedback.msgPlaceholder")}
                />
              </div>

              {status && (
                <div
                  className={"fb-status" + (status.ok ? " is-ok" : " is-err")}
                  role="status"
                >
                  {status.text}
                </div>
              )}

              <div className="fb-actions">
                <button type="submit" className="fb-submit" disabled={busy}>
                  {busy ? t("feedback.submitting") : t("feedback.submit")}
                </button>
                <span className="fb-alt">
                  {t("feedback.orDirect")}{" "}
                  <a
                    href="https://t.me/ismethanhtung"
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    Telegram
                  </a>{" "}
                  ·{" "}
                  <a href="mailto:ismethanhtung1@gmail.com">Email</a>
                </span>
              </div>
            </form>
          </section>
        </main>
      </div>
      <Footer />
    </div>
  );
}
