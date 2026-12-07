import { useLayoutEffect, useRef, type ComponentPropsWithoutRef, type RefObject } from "react";

export type ModalSurfaceProps = Omit<ComponentPropsWithoutRef<"dialog">, "open" | "onCancel"> & {
  onDismiss: () => void;
  busy?: boolean;
  dismissOnBackdrop?: boolean;
  initialFocus?: RefObject<HTMLElement | null>;
};

// Callers mount a surface for each open session and supply its own layout.
export function ModalSurface({
  onDismiss, busy = false, dismissOnBackdrop = false, initialFocus, onClick, ...props
}: ModalSurfaceProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const openingFocus = useRef(initialFocus);
  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const document = dialog.ownerDocument;
    const opener = document.activeElement;
    if (dialog.showModal) dialog.showModal();
    else dialog.open = true;
    const focus = openingFocus.current?.current;
    if (focus && dialog.contains(focus)) focus.focus({ preventScroll: true });

    return () => {
      if (dialog.close) dialog.close();
      else dialog.open = false;
      // Preserve focus placed by the browser or another still-open surface.
      const active = document.activeElement;
      const HTMLElement = document.defaultView?.HTMLElement;
      if (HTMLElement && opener instanceof HTMLElement && opener.isConnected &&
          (active === document.body || dialog.contains(active))) {
        opener.focus({ preventScroll: true });
      }
    };
  }, []);

  return <dialog {...props} ref={ref} aria-busy={busy}
    onCancel={event => {
      if (event.target !== event.currentTarget) return;
      event.preventDefault();
      if (!busy) onDismiss();
    }}
    onClick={event => {
      onClick?.(event);
      if (!event.defaultPrevented && dismissOnBackdrop && !busy && event.target === event.currentTarget) onDismiss();
    }} />;
}
