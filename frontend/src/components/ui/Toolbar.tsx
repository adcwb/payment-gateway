import type { ReactNode } from "react";
import { IconSearch } from "../icons";

export function Toolbar({ children }: { children: ReactNode }) {
  return <div className="toolbar">{children}</div>;
}

export function ToolbarSearch({ value, onChange, placeholder }: { value: string; onChange: (v: string) => void; placeholder: string }) {
  return (
    <label className="toolbar-search">
      <IconSearch width={14} height={14} />
      <input value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} aria-label={placeholder} />
    </label>
  );
}

export function ToolbarSpacer() {
  return <div className="toolbar-spacer" />;
}
