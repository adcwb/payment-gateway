// Field/FormGrid/ChipToggle/Switch. Input, Select, Textarea, and checkbox
// inputs are plain native elements — components.css styles the tag
// selectors directly, so a wrapper component here would add a file without
// adding behavior.
import type { ReactNode } from "react";

export function Field({ label, help, error, children }: { label: ReactNode; help?: string; error?: string; children: ReactNode }) {
  return (
    <div className="field">
      <span className="field-label">{label}</span>
      {children}
      {help && !error && <span className="field-help">{help}</span>}
      {error && <span className="field-error">{error}</span>}
    </div>
  );
}

export function FormGrid({ children }: { children: ReactNode }) {
  return <div className="form-grid">{children}</div>;
}

export function ChipToggle({ options, value, onChange, labelFor }: { options: string[]; value: string[]; onChange: (v: string[]) => void; labelFor?: (o: string) => string }) {
  const toggle = (o: string) => onChange(value.includes(o) ? value.filter((x) => x !== o) : [...value, o]);
  return (
    <div className="chip-toggle">
      {options.map((o) => (
        <button type="button" key={o} className="chip" data-checked={value.includes(o)} onClick={() => toggle(o)}>
          {labelFor ? labelFor(o) : o}
        </button>
      ))}
    </div>
  );
}

export function Switch({ checked, onChange, disabled, "aria-label": ariaLabel }: { checked: boolean; onChange: (v: boolean) => void; disabled?: boolean; "aria-label"?: string }) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={ariaLabel}
      className="switch"
      data-checked={checked}
      disabled={disabled}
      onClick={() => onChange(!checked)}
    >
      <span className="switch-thumb" />
    </button>
  );
}
