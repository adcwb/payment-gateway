// Dropdown menu built on the native Popover API (`popover="auto"`) rather
// than a Radix dependency: light-dismiss, ESC, and top-layer stacking (which
// also solves the table wrapper's `overflow: auto` clipping row menus) all
// come from the browser. Positioning is a small manual calc on open, since
// CSS anchor positioning isn't universally supported yet.
//
// The `popover`/`popoverTargetElement` DOM APIs exist in TS's lib.dom.d.ts,
// but React 18's JSX attribute types don't cover them — so this component
// drives everything imperatively (refs + setAttribute + showPopover/
// hidePopover) instead of the declarative `popovertarget` HTML attribute.
import { useEffect, useRef } from "react";
import type { ReactNode } from "react";
import { IconCheck } from "../icons";

export function Menu({
  trigger,
  children,
  align = "end",
}: {
  trigger: (props: { onClick: () => void }) => ReactNode;
  children: ReactNode;
  align?: "start" | "end";
}) {
  const triggerRef = useRef<HTMLSpanElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    menuRef.current?.setAttribute("popover", "auto");
  }, []);

  useEffect(() => {
    const menu = menuRef.current;
    const trigger = triggerRef.current;
    if (!menu || !trigger) return;
    const onToggle = (e: Event) => {
      if ((e as ToggleEvent).newState !== "open") return;
      const r = trigger.getBoundingClientRect();
      const mw = menu.offsetWidth || 190;
      const left = Math.max(8, Math.min(align === "end" ? r.right - mw : r.left, window.innerWidth - mw - 8));
      const top = Math.min(r.bottom + 6, window.innerHeight - (menu.offsetHeight || 0) - 8);
      menu.style.left = `${left}px`;
      menu.style.top = `${top}px`;
    };
    menu.addEventListener("toggle", onToggle);
    return () => menu.removeEventListener("toggle", onToggle);
  }, [align]);

  return (
    <>
      <span ref={triggerRef} style={{ display: "inline-flex" }}>
        {trigger({ onClick: () => menuRef.current?.togglePopover() })}
      </span>
      <div ref={menuRef} className="menu" style={{ position: "fixed" }} role="menu">
        {children}
      </div>
    </>
  );
}

export function MenuItem({
  icon,
  destructive,
  checked,
  disabled,
  title,
  onClick,
  children,
}: {
  icon?: ReactNode;
  destructive?: boolean;
  checked?: boolean;
  disabled?: boolean;
  title?: string;
  onClick?: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      role="menuitem"
      title={title}
      className={["menu-item", destructive && "destructive", checked && "checked"].filter(Boolean).join(" ")}
      disabled={disabled}
      onClick={(e) => {
        onClick?.();
        (e.currentTarget.closest("[popover]") as HTMLElement | null)?.hidePopover();
      }}
    >
      {icon}
      {children}
      {checked && <IconCheck width={14} height={14} style={{ marginLeft: "auto" }} />}
    </button>
  );
}

export function MenuSeparator() {
  return <div className="menu-sep" role="separator" />;
}

export function MenuLabel({ children }: { children: ReactNode }) {
  return <div className="menu-label">{children}</div>;
}
