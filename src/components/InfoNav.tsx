import { useI18n, type TranslationKey } from "../lib/i18n";

const pages: [string, TranslationKey][] = [
  ["/ve-thong-tha", "info.about"],
  ["/dich-cuc-bo", "info.localGuide"],
  ["/ban-quyen", "info.copyright"],
  ["/lien-he", "info.contact"],
  ["/donate", "info.donate"],
  ["/gop-y", "info.feedback"],
  ["/kiem-duyet", "info.moderation"],
];

export function InfoNav() {
  const { t } = useI18n();
  return (
    <nav className="cr-index" aria-label={t("info.about")}>
      {pages.map(([url, key], index) => (
        <a
          key={url}
          href={url}
          aria-current={location.pathname === url ? "page" : undefined}
        >
          <span aria-hidden="true">0{index + 1}</span>
          {t(key)}
        </a>
      ))}
    </nav>
  );
}
