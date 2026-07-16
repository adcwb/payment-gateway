import type { ReactNode } from "react";
import { IconX } from "../icons";
import { Button } from "./Button";
import { useDialogElement } from "./dialogAnimation";

export interface DrawerProps {
  open: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  children: ReactNode;
  footer?: ReactNode;
}

/** Right-side panel — all Create/Edit forms. Unlike Dialog, a backdrop
 *  click does NOT close it (design spec rule: too easy to lose a
 *  half-filled Channel credential form to a stray click) — only the close
 *  button and ESC do. */
export function Drawer({ open, onClose, title, subtitle, children, footer }: DrawerProps) {
  const ref = useDialogElement(open, onClose);

  return (
    <dialog ref={ref} className="drawer">
      <div className="drawer-header">
        <div>
          <div className="drawer-title">{title}</div>
          {subtitle && <div className="drawer-subtitle">{subtitle}</div>}
        </div>
        <Button variant="ghost" size="icon" onClick={onClose} aria-label="Close">
          <IconX />
        </Button>
      </div>
      <div className="drawer-body">{children}</div>
      {footer && <div className="drawer-footer">{footer}</div>}
    </dialog>
  );
}
