import type { ReactNode } from "react";
import { IconX } from "../icons";
import { Button } from "./Button";
import { useDialogElement } from "./dialogAnimation";

export interface DialogProps {
  open: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  children: ReactNode;
  footer?: ReactNode;
}

/** Centered modal — confirmations, destructive actions, one-time secret
 *  reveal. Backdrop click closes (unlike Drawer, which suppresses it for
 *  in-progress forms). Stay mounted across `open` toggles so the close
 *  animation can play — see dialogAnimation.ts. */
export function Dialog({ open, onClose, title, subtitle, children, footer }: DialogProps) {
  const ref = useDialogElement(open, onClose);

  return (
    <dialog
      ref={ref}
      className="dialog"
      onClick={(e) => {
        if (e.target === ref.current) onClose();
      }}
    >
      <div className="dialog-header">
        <div>
          <div className="dialog-title">{title}</div>
          {subtitle && <div className="dialog-subtitle">{subtitle}</div>}
        </div>
        <Button variant="ghost" size="icon" onClick={onClose} aria-label="Close">
          <IconX />
        </Button>
      </div>
      <div className="dialog-body">{children}</div>
      {footer && <div className="dialog-footer">{footer}</div>}
    </dialog>
  );
}
