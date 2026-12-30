import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../lib/i18n";

type GoogleIdentity = {
  initialize(options: {
    client_id: string;
    use_fedcm_for_button: boolean;
    button_auto_select: boolean;
    callback: (result: { credential?: string }) => void;
  }): void;
  renderButton(
    root: HTMLElement,
    options: Record<string, string | number>,
  ): void;
};

declare global {
  interface Window {
    google?: { accounts?: { id?: GoogleIdentity } };
  }
}

let gsiPromise: Promise<GoogleIdentity> | null = null;
let initializedClientId = "";
let activeCredentialCallback: ((credential: string) => void) | null = null;

function loadGsiScript(): Promise<GoogleIdentity> {
  if (typeof window === "undefined") {
    return Promise.reject(new Error("SSR"));
  }
  if (window.google?.accounts?.id) {
    return Promise.resolve(window.google.accounts.id);
  }
  if (gsiPromise) return gsiPromise;
  gsiPromise = new Promise<GoogleIdentity>((resolve, reject) => {
    const existing = document.querySelector<HTMLScriptElement>(
      'script[src="https://accounts.google.com/gsi/client"]',
    );
    const onReady = () => {
      if (window.google?.accounts?.id) {
        resolve(window.google.accounts.id);
      } else {
        gsiPromise = null;
        reject(new Error("GSI unavailable"));
      }
    };
    const onFail = () => {
      gsiPromise = null;
      reject(new Error("GSI script failed"));
    };
    if (existing) {
      existing.addEventListener("load", onReady, { once: true });
      existing.addEventListener("error", onFail, { once: true });
      return;
    }
    const script = document.createElement("script");
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.onload = onReady;
    script.onerror = onFail;
    document.head.append(script);
  });
  return gsiPromise;
}

const CACHED_CLIENT_ID_KEY = "thongtha-gsi-client-id";

function readCachedClientId(): string {
  try {
    return sessionStorage.getItem(CACHED_CLIENT_ID_KEY) || "";
  } catch {
    return "";
  }
}

export function GoogleButton({
  id,
  sessionLoaded,
  registration,
  signIn,
}: {
  id?: string;
  sessionLoaded: boolean;
  registration: boolean;
  signIn: (credential: string) => void;
}) {
  const { t } = useI18n();
  const target = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);
  const [cachedId] = useState(readCachedClientId);

  const effectiveId = id || (!sessionLoaded ? cachedId : "");

  useEffect(() => {
    if (!id) return;
    try {
      sessionStorage.setItem(CACHED_CLIENT_ID_KEY, id);
    } catch {
      // ignore storage errors
    }
  }, [id]);

  useEffect(() => {
    activeCredentialCallback = signIn;
  }, [signIn]);

  useEffect(() => {
    if (!effectiveId) return;
    let cancelled = false;

    loadGsiScript()
      .then((google) => {
        if (cancelled) return;
        const root = target.current;
        if (!root) return;

        if (initializedClientId !== effectiveId) {
          google.initialize({
            client_id: effectiveId,
            use_fedcm_for_button: true,
            button_auto_select: false,
            callback: (result) => {
              if (result.credential && activeCredentialCallback) {
                activeCredentialCallback(result.credential);
              }
            },
          });
          initializedClientId = effectiveId;
        }

        if (root.childElementCount === 0) {
          const width = Math.max(240, Math.min(344, root.clientWidth || 344));
          google.renderButton(root, {
            type: "standard",
            theme: "outline",
            size: "large",
            text: "continue_with",
            locale: "vi",
            width,
          });
        }
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      });

    return () => {
      cancelled = true;
    };
  }, [effectiveId]);

  if (failed || (sessionLoaded && !effectiveId)) {
    return null;
  }

  return (
    <div className="google-block" id="googleBlock">
      <p className="separator">
        <span>{t("auth.or")}</span>
      </p>
      <div id="googleButton" ref={target} />
    </div>
  );
}
