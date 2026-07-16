import { IconBell, IconMenu, IconMoon, IconSearch, IconSun } from "../components/icons";
import { useTheme } from "../theme";
import { t, type Lang } from "../i18n";
import { AccountMenu } from "./AccountMenu";
import type { Principal } from "../api/client";

export function Header({
  pageName,
  lang,
  onToggleLang,
  onLogout,
  principal,
  onOpenSidebar,
}: {
  pageName: string;
  lang: Lang;
  onToggleLang: () => void;
  onLogout: () => void;
  principal: Principal | null;
  onOpenSidebar: () => void;
}) {
  const { dark, toggle } = useTheme();
  return (
    <header className="header">
      <button type="button" className="icon-btn header-menu-btn" onClick={onOpenSidebar} aria-label="Open navigation">
        <IconMenu width={18} height={18} />
      </button>
      <span className="header-page-name">{pageName}</span>
      <div className="header-spacer" />
      {/* Reserved: no search backend exists yet — this is a real, focusable
          input (not a fake result list) so the visual states are honest
          about being inert. See design spec §"Reserved features". */}
      <label className="header-search">
        <IconSearch width={14} height={14} />
        <input value="" onChange={() => {}} placeholder={t("searchPlaceholder", lang)} aria-label={t("searchPlaceholder", lang)} />
        <kbd>⌘K</kbd>
      </label>
      <div className="header-actions">
        <button type="button" className="icon-btn" aria-label={t("notifications", lang)}>
          <IconBell width={17} height={17} />
        </button>
        <button type="button" className="icon-btn" onClick={toggle} aria-label={t("theme", lang)}>
          {dark ? <IconSun width={17} height={17} /> : <IconMoon width={17} height={17} />}
        </button>
        <AccountMenu principal={principal} lang={lang} onToggleLang={onToggleLang} onLogout={onLogout} variant="icon" />
      </div>
    </header>
  );
}
