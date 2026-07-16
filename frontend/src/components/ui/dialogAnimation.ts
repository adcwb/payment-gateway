// Shared open/close plumbing for the native-<dialog>-based Dialog and
// Drawer components. Opening is handled by CSS (@starting-style); closing
// needs JS because the browser removes a <dialog> from the render tree the
// instant .close() runs, which would otherwise skip the exit transition —
// so we flag `data-closing`, let the CSS transition play, then close().
import { useEffect, useRef, useState } from "react";

export function closeAnimated(dialog: HTMLDialogElement) {
  if (!dialog.open || dialog.dataset.closing) return;
  dialog.dataset.closing = "true";
  let done = false;
  const finish = () => {
    if (done) return;
    done = true;
    dialog.removeEventListener("transitionend", onEnd);
    delete dialog.dataset.closing;
    dialog.close();
  };
  const onEnd = (e: TransitionEvent) => {
    if (e.target === dialog && e.propertyName === "opacity") finish();
  };
  dialog.addEventListener("transitionend", onEnd);
  // Reduced-motion / no-transition fallback so the dialog never gets stuck.
  window.setTimeout(finish, 250);
}

/** Keeps the dialog element's open/closed state in sync with an `open`
 *  boolean prop, animating the close, and calls `onClose` on ESC (the
 *  browser's native `cancel` event) so parent state stays authoritative. */
export function useDialogElement(open: boolean, onClose: () => void) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) dialog.showModal();
    else if (!open && dialog.open) closeAnimated(dialog);
  }, [open]);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const onCancel = (e: Event) => {
      e.preventDefault(); // we drive closing via the `open` prop, not the UA default
      onClose();
    };
    dialog.addEventListener("cancel", onCancel);
    return () => dialog.removeEventListener("cancel", onCancel);
  }, [onClose]);

  return ref;
}

/** Holds on to the last non-null value while a Dialog/Drawer is animating
 *  closed, so content doesn't blank out mid-transition (the dialog element
 *  itself must stay mounted for the exit animation to play). */
export function useLatched<T>(value: T | null): T | null {
  const [latched, setLatched] = useState(value);
  useEffect(() => {
    if (value !== null) setLatched(value);
  }, [value]);
  return value !== null ? value : latched;
}
