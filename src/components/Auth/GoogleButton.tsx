import { useEffect, useRef, useState } from "react";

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
export function GoogleButton({
  id,
  registration,
  signIn,
}: {
  id?: string;
  registration: boolean;
  signIn: (credential: string) => void;
}) {
  const target = useRef<HTMLDivElement>(null);
  const [failed, setFailed] = useState(false);
  const callback = useRef(signIn);
  useEffect(() => {
    callback.current = signIn;
  }, [signIn]);
  useEffect(() => {
    if (!id) return;
    const script = document.createElement("script");
    script.src = "https://accounts.google.com/gsi/client";
    script.async = true;
    script.onload = () => {
      const google = window.google?.accounts?.id;
      const root = target.current;
      if (!google || !root) {
        setFailed(true);
        return;
      }
      google.initialize({
        client_id: id,
        use_fedcm_for_button: true,
        button_auto_select: false,
        callback: (result) => {
          if (result.credential) callback.current(result.credential);
        },
      });
      google.renderButton(root, {
        type: "standard",
        theme: "outline",
        size: "large",
        text: registration ? "signup_with" : "signin_with",
        locale: "vi",
        width: Math.min(364, root.clientWidth),
      });
    };
    script.onerror = () => setFailed(true);
    document.head.append(script);
    return () => {
      script.onload = script.onerror = null;
      script.remove();
    };
  }, [id, registration]);
  return (
    <div className="google-block" id="googleBlock" hidden={!id || failed}>
      <p className="separator">
        <span>hoặc</span>
      </p>
      <div id="googleButton" ref={target} />
    </div>
  );
}
