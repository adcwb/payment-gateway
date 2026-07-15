import { useState } from "react";
import { Navigate, NavLink, Route, Routes, useNavigate } from "react-router-dom";
import { clearToken, getToken } from "./api/client";
import { getLang, setLang, t, type Lang } from "./i18n";
import Login from "./pages/Login";
import Dashboard from "./pages/Dashboard";
import Merchants from "./pages/Merchants";
import ApiKeys from "./pages/ApiKeys";
import Channels from "./pages/Channels";
import RoutingRules from "./pages/RoutingRules";
import Transactions from "./pages/Transactions";
import Users from "./pages/Users";

interface NavItem {
  to: string;
  key: string;
  end?: boolean;
}

const NAV: NavItem[] = [
  { to: "/", key: "dashboard", end: true },
  { to: "/merchants", key: "merchants" },
  { to: "/api-keys", key: "apiKeys" },
  { to: "/channels", key: "channels" },
  { to: "/routing-rules", key: "routingRules" },
  { to: "/transactions", key: "transactions" },
  { to: "/users", key: "users" },
];

export default function App() {
  const [lang, setLangState] = useState<Lang>(getLang());
  const [authed, setAuthed] = useState<boolean>(!!getToken());
  const navigate = useNavigate();

  const toggleLang = () => {
    const next: Lang = lang === "en" ? "zh" : "en";
    setLang(next);
    setLangState(next);
  };

  if (!authed) {
    return <Login lang={lang} onLogin={() => setAuthed(true)} onToggleLang={toggleLang} />;
  }

  const logout = () => {
    clearToken();
    setAuthed(false);
    navigate("/");
  };

  return (
    <div className="layout">
      <aside className="sidebar">
        <div>
          <div className="brand">payment-gateway</div>
          <div className="brand-sub">console</div>
        </div>
        <nav className="nav-group">
          {NAV.map((item) => (
            <NavLink key={item.to} to={item.to} end={item.end} className={({ isActive }) => `nav-link${isActive ? " active" : ""}`}>
              {t(item.key, lang)}
            </NavLink>
          ))}
        </nav>
        <div className="sidebar-foot">
          <button className="nav-link" onClick={toggleLang} style={{ border: "none", cursor: "pointer", width: "100%", textAlign: "left" }}>
            {lang === "en" ? "中文" : "English"}
          </button>
          <button className="nav-link" onClick={logout} style={{ border: "none", cursor: "pointer", width: "100%", textAlign: "left" }}>
            {t("logout", lang)}
          </button>
        </div>
      </aside>
      <main className="main">
        <Routes>
          <Route path="/" element={<Dashboard lang={lang} />} />
          <Route path="/merchants" element={<Merchants lang={lang} />} />
          <Route path="/api-keys" element={<ApiKeys lang={lang} />} />
          <Route path="/channels" element={<Channels lang={lang} />} />
          <Route path="/routing-rules" element={<RoutingRules lang={lang} />} />
          <Route path="/transactions" element={<Transactions lang={lang} />} />
          <Route path="/users" element={<Users lang={lang} />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>
    </div>
  );
}
