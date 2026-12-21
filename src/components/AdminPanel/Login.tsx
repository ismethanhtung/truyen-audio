import { useState } from "react";
import { post, errorMessage } from "./client";
import "./login.css";

export function Login({ onSuccess }: { onSuccess?: () => void }) {
  const [busy, lock] = useState(false);
  const [error, report] = useState("");

  return (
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
          if (onSuccess) onSuccess();
          else location.reload();
        } catch (err) {
          report(errorMessage(err));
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
  );
}
