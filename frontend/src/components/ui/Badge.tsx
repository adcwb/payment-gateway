import type { ReactNode } from "react";

export type Tone = "ok" | "warn" | "err" | "muted";

export function Badge({ tone, children }: { tone: Tone; children: ReactNode }) {
  return <span className={`badge badge-${tone}`}>{children}</span>;
}

export function statusTone(status: string): Tone {
  if (["PAYMENT_STATUS_CAPTURED", "PAYMENT_STATUS_SETTLED", "PAYMENT_STATUS_AUTHORIZED", "REFUND_STATUS_SUCCEEDED"].includes(status)) return "ok";
  if (["PAYMENT_STATUS_PENDING", "PAYMENT_STATUS_CREATED", "PAYMENT_STATUS_REFUND_PENDING", "REFUND_STATUS_PENDING"].includes(status)) return "warn";
  if (["PAYMENT_STATUS_FAILED", "PAYMENT_STATUS_CANCELED", "PAYMENT_STATUS_EXPIRED", "REFUND_STATUS_FAILED"].includes(status)) return "err";
  return "muted";
}
