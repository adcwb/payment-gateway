import React from "react";

export function Button({
  children,
  variant = "default",
  size = "md",
  ...rest
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "default" | "primary" | "danger"; size?: "md" | "sm" }) {
  const cls = ["btn", variant === "primary" ? "btn-primary" : variant === "danger" ? "btn-danger" : "", size === "sm" ? "btn-sm" : ""]
    .filter(Boolean)
    .join(" ");
  return (
    <button className={cls} {...rest}>
      {children}
    </button>
  );
}

export function Card({ children, style }: { children: React.ReactNode; style?: React.CSSProperties }) {
  return (
    <div className="card" style={style}>
      {children}
    </div>
  );
}

export function StatCard({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <Card>
      <div className="stat-label">{label}</div>
      <div className="stat-value">{value}</div>
    </Card>
  );
}

export function Topbar({
  eyebrow,
  title,
  actions,
}: {
  eyebrow?: string;
  title: string;
  actions?: React.ReactNode;
}) {
  return (
    <div className="topbar">
      <div>
        {eyebrow && <div className="topbar-eyebrow">{eyebrow}</div>}
        <div className="topbar-title">{title}</div>
      </div>
      {actions && <div className="topbar-actions">{actions}</div>}
    </div>
  );
}

export function TableWrap({ children }: { children: React.ReactNode }) {
  return <div className="table-wrap">{children}</div>;
}

export function TableSkeleton({ cols, rows = 4 }: { cols: number; rows?: number }) {
  return (
    <table>
      <tbody>
        {Array.from({ length: rows }).map((_, r) => (
          <tr key={r}>
            {Array.from({ length: cols }).map((__, c) => (
              <td key={c}>
                <div className="skeleton" style={{ width: c === 0 ? "60%" : "80%" }} />
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

export function EmptyState({ label }: { label: string }) {
  return <div className="empty">{label}</div>;
}

export function ErrorBanner({ message }: { message: string }) {
  if (!message) return null;
  return <div className="error-banner">{message}</div>;
}

export function Pill({ tone, children }: { tone: "ok" | "warn" | "err" | "muted"; children: React.ReactNode }) {
  return <span className={`pill pill-${tone}`}>{children}</span>;
}

export function statusTone(status: string): "ok" | "warn" | "err" | "muted" {
  if (["PAYMENT_STATUS_CAPTURED", "PAYMENT_STATUS_SETTLED", "PAYMENT_STATUS_AUTHORIZED", "REFUND_STATUS_SUCCEEDED"].includes(status)) return "ok";
  if (["PAYMENT_STATUS_PENDING", "PAYMENT_STATUS_CREATED", "PAYMENT_STATUS_REFUND_PENDING", "REFUND_STATUS_PENDING"].includes(status)) return "warn";
  if (["PAYMENT_STATUS_FAILED", "PAYMENT_STATUS_CANCELED", "PAYMENT_STATUS_EXPIRED", "REFUND_STATUS_FAILED"].includes(status)) return "err";
  return "muted";
}

export function Field({ label, children }: { label: React.ReactNode; children: React.ReactNode }) {
  return (
    <div className="field">
      <span className="field-label">{label}</span>
      {children}
    </div>
  );
}

export function FormGrid({ children }: { children: React.ReactNode }) {
  return <div className="form-grid">{children}</div>;
}

export function Modal({ title, onClose, children }: { title: string; onClose: () => void; children: React.ReactNode }) {
  return (
    <div className="modal-overlay" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <strong>{title}</strong>
          <Button size="sm" onClick={onClose}>
            ✕
          </Button>
        </div>
        <div className="modal-body">{children}</div>
      </div>
    </div>
  );
}
