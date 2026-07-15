import { useState } from "react";
import { api, setToken } from "../api/client";
import { t, type Lang } from "../i18n";

export default function Login({ lang, onLogin, onToggleLang }: { lang: Lang; onLogin: () => void; onToggleLang: () => void }) {
  const [token, setTokenInput] = useState("");
  const [error, setError] = useState("");
  const [checking, setChecking] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setChecking(true);
    setError("");
    setToken(token);
    try {
      await api.get("/v1/auth/me");
      onLogin();
    } catch (e) {
      setToken("");
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setChecking(false);
    }
  };

  return (
    <div className="login-wrap">
      <div className="login-pane">
        <div>
          <h1 style={{ color: "#fff", fontSize: 28 }}>{t("appName", lang)}</h1>
          <p className="login-tagline">{t("loginTagline", lang)}</p>
        </div>
      </div>
      <div className="login-form-pane">
        <form className="login-card" onSubmit={submit}>
          <h2>{t("login", lang)}</h2>
          <p className="muted" style={{ fontSize: 12.5 }}>
            {t("loginHint", lang)}
          </p>
          <input
            type="password"
            placeholder={t("adminToken", lang)}
            value={token}
            onChange={(e) => setTokenInput(e.target.value)}
            autoFocus
          />
          {error && <div className="error-banner">{error}</div>}
          <button className="btn btn-primary" type="submit" disabled={checking || !token}>
            {checking ? t("loading", lang) : t("login", lang)}
          </button>
          <button type="button" className="btn" onClick={onToggleLang}>
            {lang === "en" ? "中文" : "English"}
          </button>
          <div className="login-trust">{t("loginTrust", lang)}</div>
        </form>
      </div>
    </div>
  );
}
