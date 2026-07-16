import { NavLink } from "react-router-dom";
import { t, type Lang } from "../i18n";
import { AccountMenu } from "./AccountMenu";
import { NAV_SECTIONS } from "./nav";
import type { Principal } from "../api/client";

export function Sidebar({
  lang,
  open,
  onNavigate,
  principal,
  onToggleLang,
  onLogout,
}: {
  lang: Lang;
  open: boolean;
  onNavigate: () => void;
  principal: Principal | null;
  onToggleLang: () => void;
  onLogout: () => void;
}) {
  return (
    <>
      {open && <div className="sidebar-scrim" onClick={onNavigate} />}
      <aside className={`sidebar${open ? " open" : ""}`}>
        <div className="sidebar-logo">
          <span className="sidebar-logo-mark">P</span>
          <span className="sidebar-logo-word">{t("organizationName", lang)}</span>
        </div>
        <nav className="sidebar-nav">
          {NAV_SECTIONS.map((section) => (
            <div className="sidebar-section" key={section.labelKey}>
              <div className="sidebar-section-label">{t(section.labelKey, lang)}</div>
              {section.items.map((item) => {
                const Icon = item.icon;
                return (
                  <NavLink
                    key={item.to}
                    to={item.to}
                    end={item.end}
                    className={({ isActive }) => `nav-link${isActive ? " active" : ""}`}
                    onClick={onNavigate}
                  >
                    <Icon width={16} height={16} />
                    {t(item.key, lang)}
                  </NavLink>
                );
              })}
            </div>
          ))}
        </nav>
        <div className="sidebar-footer">
          <AccountMenu principal={principal} lang={lang} onToggleLang={onToggleLang} onLogout={onLogout} variant="row" />
        </div>
      </aside>
    </>
  );
}
