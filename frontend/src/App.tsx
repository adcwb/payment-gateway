import { useEffect, useState } from "react";
import { Navigate, Route, Routes, useLocation, useNavigate } from "react-router-dom";
import { api, clearToken, getToken, type Principal } from "./api/client";
import { getLang, setLang, t, type Lang } from "./i18n";
import { Header } from "./layout/Header";
import { Sidebar } from "./layout/Sidebar";
import { NAV_ITEMS } from "./layout/nav";
import Login from "./pages/Login";
import Dashboard from "./pages/Dashboard";
import Merchants from "./pages/Merchants";
import ApiKeys from "./pages/ApiKeys";
import Channels from "./pages/Channels";
import RoutingRules from "./pages/RoutingRules";
import Transactions from "./pages/Transactions";
import AdminUsers from "./pages/AdminUsers";
import AdminApiKeys from "./pages/AdminApiKeys";

function pageNameFor(pathname: string, lang: Lang): string {
  const item = NAV_ITEMS.find((i) => (i.end ? pathname === i.to : pathname === i.to || pathname.startsWith(`${i.to}/`)));
  return item ? t(item.key, lang) : "";
}

function Shell({
  lang,
  principal,
  onToggleLang,
  onLogout,
}: {
  lang: Lang;
  principal: Principal | null;
  onToggleLang: () => void;
  onLogout: () => void;
}) {
  const location = useLocation();
  const [sidebarOpen, setSidebarOpen] = useState(false);

  // Route changes (including in-app nav clicks) always close the mobile
  // sidebar overlay — it's a one-shot navigation drawer, not a pinned panel.
  useEffect(() => setSidebarOpen(false), [location.pathname]);

  return (
    <div className="shell">
      <Sidebar
        lang={lang}
        open={sidebarOpen}
        onNavigate={() => setSidebarOpen(false)}
        principal={principal}
        onToggleLang={onToggleLang}
        onLogout={onLogout}
      />
      <div className="content">
        <Header
          pageName={pageNameFor(location.pathname, lang)}
          lang={lang}
          onToggleLang={onToggleLang}
          onLogout={onLogout}
          principal={principal}
          onOpenSidebar={() => setSidebarOpen(true)}
        />
        <main className="page">
          <Routes>
            <Route path="/" element={<Dashboard lang={lang} />} />
            <Route path="/merchants" element={<Merchants lang={lang} />} />
            <Route path="/api-keys" element={<ApiKeys lang={lang} />} />
            <Route path="/channels" element={<Channels lang={lang} />} />
            <Route path="/routing-rules" element={<RoutingRules lang={lang} />} />
            <Route path="/transactions" element={<Transactions lang={lang} />} />
            <Route path="/users" element={<AdminUsers lang={lang} />} />
            <Route path="/admin-keys" element={<AdminApiKeys lang={lang} />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </main>
      </div>
    </div>
  );
}

export default function App() {
  const [lang, setLangState] = useState<Lang>(getLang());
  const [authed, setAuthed] = useState<boolean>(!!getToken());
  const [principal, setPrincipal] = useState<Principal | null>(null);
  const navigate = useNavigate();

  const toggleLang = () => {
    const next: Lang = lang === "en" ? "zh" : "en";
    setLang(next);
    setLangState(next);
  };

  useEffect(() => {
    if (!authed) {
      setPrincipal(null);
      return;
    }
    let cancelled = false;
    api
      .get<Principal>("/v1/auth/me")
      .then((p) => {
        if (!cancelled) setPrincipal(p);
      })
      .catch(() => {
        // Sidebar/Header fall back to a generic "Administrator" label —
        // this endpoint failing isn't fatal to using the console.
      });
    return () => {
      cancelled = true;
    };
  }, [authed]);

  if (!authed) {
    return <Login lang={lang} onLogin={() => setAuthed(true)} onToggleLang={toggleLang} />;
  }

  const logout = () => {
    clearToken();
    setAuthed(false);
    navigate("/");
  };

  return <Shell lang={lang} principal={principal} onToggleLang={toggleLang} onLogout={logout} />;
}
