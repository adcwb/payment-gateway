import type { ReactNode } from "react";
import { IconInbox } from "../icons";

export function EmptyState({
  title,
  description,
  icon,
  primaryAction,
  secondaryAction,
}: {
  title: string;
  description?: string;
  icon?: ReactNode;
  primaryAction?: ReactNode;
  secondaryAction?: ReactNode;
}) {
  return (
    <div className="empty-state">
      <div className="empty-state-icon">{icon ?? <IconInbox width={22} height={22} />}</div>
      <div className="empty-state-title">{title}</div>
      {description && <div className="empty-state-desc">{description}</div>}
      {(primaryAction || secondaryAction) && (
        <div className="empty-state-actions">
          {primaryAction}
          {secondaryAction}
        </div>
      )}
    </div>
  );
}
