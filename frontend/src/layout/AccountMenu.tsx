import { Avatar } from "../components/ui/Avatar";
import { Menu, MenuItem, MenuLabel, MenuSeparator } from "../components/ui/Menu";
import { IconChevronDown, IconGlobe, IconLogOut, IconMonitor, IconMoon, IconSettings, IconSun } from "../components/icons";
import { useTheme } from "../theme";
import { t, type Lang } from "../i18n";
import type { Principal } from "../api/client";

// Shared by the Sidebar footer (full row: avatar + name + org) and the
// Header (avatar only) — one implementation, so Theme/Language/Sign-out
// can never drift between the two entry points.
export function AccountMenu({
  principal,
  lang,
  onToggleLang,
  onLogout,
  variant,
}: {
  principal: Principal | null;
  lang: Lang;
  onToggleLang: () => void;
  onLogout: () => void;
  variant: "row" | "icon";
}) {
  const { pref, setPref } = useTheme();
  const displayName = principal?.displayName || t("administrator", lang);

  return (
    <Menu
      align="end"
      trigger={({ onClick }) =>
        variant === "row" ? (
          <button type="button" className="account-row" onClick={onClick}>
            <Avatar name={displayName} />
            <span className="account-row-text">
              <span className="account-row-name">{displayName}</span>
              <span className="account-row-org">{t("organizationName", lang)}</span>
            </span>
            <IconChevronDown width={14} height={14} className="faint" />
          </button>
        ) : (
          <button type="button" className="icon-btn" onClick={onClick} aria-label={displayName}>
            <Avatar name={displayName} size="sm" />
          </button>
        )
      }
    >
      <MenuLabel>{t("theme", lang)}</MenuLabel>
      <MenuItem icon={<IconSun width={15} height={15} />} checked={pref === "light"} onClick={() => setPref("light")}>
        {t("themeLight", lang)}
      </MenuItem>
      <MenuItem icon={<IconMoon width={15} height={15} />} checked={pref === "dark"} onClick={() => setPref("dark")}>
        {t("themeDark", lang)}
      </MenuItem>
      <MenuItem icon={<IconMonitor width={15} height={15} />} checked={pref === "system"} onClick={() => setPref("system")}>
        {t("themeSystem", lang)}
      </MenuItem>
      <MenuSeparator />
      <MenuItem icon={<IconGlobe width={15} height={15} />} onClick={onToggleLang}>
        {lang === "en" ? "中文" : "English"}
      </MenuItem>
      <MenuItem icon={<IconSettings width={15} height={15} />} disabled>
        {t("settings", lang)}
      </MenuItem>
      <MenuSeparator />
      <MenuItem icon={<IconLogOut width={15} height={15} />} destructive onClick={onLogout}>
        {t("logout", lang)}
      </MenuItem>
    </Menu>
  );
}
