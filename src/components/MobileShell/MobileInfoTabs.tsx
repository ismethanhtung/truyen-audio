import { useEffect, useRef } from "react";
import { useI18n, type TranslationKey } from "../../lib/i18n";

const INFO_PAGES: [string, TranslationKey][] = [
  ["/ve-thong-tha", "info.about"],
  ["/dich-cuc-bo", "info.localGuide"],
  ["/ban-quyen", "info.copyright"],
  ["/lien-he", "info.contact"],
  ["/donate", "info.donate"],
  ["/gop-y", "info.feedback"],
  ["/kiem-duyet", "info.moderation"],
];

export function MobileInfoTabs({ currentPath }: { currentPath?: string }) {
  const { t } = useI18n();
  const activeRef = useRef<HTMLAnchorElement>(null);
  const path =
    currentPath ??
    (typeof window !== "undefined" ? window.location.pathname : "");

  useEffect(() => {
    activeRef.current?.scrollIntoView({
      inline: "center",
      block: "nearest",
      behavior: "instant" as ScrollBehavior,
    });
  }, [path]);

  return (
    <nav className="qmi-sticky-tabs" aria-label={t("info.about")}>
      {INFO_PAGES.map(([url, key]) => {
        const isActive = path === url;
        return (
          <a
            key={url}
            ref={isActive ? activeRef : undefined}
            href={url}
            className={"qmi-tab-pill" + (isActive ? " is-active" : "")}
            aria-current={isActive ? "page" : undefined}
          >
            {t(key)}
          </a>
        );
      })}
    </nav>
  );
}
