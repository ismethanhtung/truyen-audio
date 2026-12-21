import { useState } from "react";
import { post, errorMessage } from "./client";
export function Login({ css, script }: { css: string; script: string }) {
  const [busy, lock] = useState(false),
    [error, report] = useState("");
  return (
    <html lang="vi">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width,initial-scale=1" />
        <title>Đăng nhập quản trị</title>
        <style>{css}</style>
      </head>
      <body>
        <form
          method="post"
          onSubmit={async (e) => {
            e.preventDefault();
            if (busy) return;
            lock(true);
            try {
              await post("login", {
                password: new FormData(e.currentTarget).get("password"),
              });
              location.reload();
            } catch (e) {
              report(errorMessage(e));
              lock(false);
            }
          }}
        >
          <small>THONG THẢ STUDIO</small>
          <h1>Đăng nhập</h1>
          <label>
            Mật khẩu quản trị
            <input
              type="password"
              name="password"
              required
              autoComplete="current-password"
              autoFocus
            />
          </label>
          <button disabled={busy}>Đăng nhập</button>
          <output role="status">{error}</output>
        </form>
        <script type="module">{script}</script>
      </body>
    </html>
  );
}
