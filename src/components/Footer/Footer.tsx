import { useI18n } from "../../lib/i18n";
import { SiteIcon } from "../SiteIcon";
import "./footer.css";

export function Footer() {
  const { t } = useI18n();

  return (
    <footer className="qd-global-footer">
      <nav className="footer-directory" aria-label={t("footer.explore")}>
        <strong>{t("footer.explore")}</strong>
        <a href="/">{t("nav.home")}</a>
        <a href="/thu-vien">{t("footer.library")}</a>
        <a href="/bang-xep-hang">{t("nav.rank")}</a>
        <a href="/tu-truyen">{t("nav.shelf")}</a>
        <a href="/tim-kiem">{t("nav.search")}</a>
        <a href="/tai-khoan">{t("footer.account")}</a>
      </nav>
      <nav className="qd-global-footer-links" aria-label={t("info.about")}>
        <a href="/ve-thong-tha">{t("info.about")}</a>
        <a href="/dich-cuc-bo">{t("info.localGuide")}</a>
        <a href="/ban-quyen">{t("info.copyright")}</a>
        <a href="/lien-he">{t("info.contact")}</a>
        <a href="/donate">{t("nav.donate")}</a>
        <a href="/gop-y">{t("nav.feedback")}</a>
      </nav>
      <p>{t("footer.tagline")}</p>
      <p>{t("footer.sub")}</p>
      <p>{t("footer.notice1")}</p>
      <p>{t("footer.notice2")}</p>
      <div className="footer-actions">
        <a href="https://t.me/ismethanhtung">
          <SiteIcon name="telegram" className="footer-telegram" />
          Telegram
        </a>
        <a href="mailto:ismethanhtung1@gmail.com">
          <SiteIcon name="mail" />
          Email
        </a>
        <span>
          <SiteIcon name="facebook" className="footer-facebook" />
          Facebook
        </span>
        <a href="/lien-he#bao-cao">
          <SiteIcon name="check-circle" />
          {t("footer.takedown")}
        </a>
      </div>
    </footer>
  );
}
