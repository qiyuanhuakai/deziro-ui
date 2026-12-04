import { useId, useLayoutEffect, useRef, type ReactNode, type RefObject } from "react";
import { OverlayHost, OverlayPortal } from "./theme.js";
import { useRecipeStyle } from "./recipe.js";

export interface DialogProps {
  open: boolean;
  title: ReactNode;
  children: ReactNode;
  onDismiss: () => void;
  initialFocus?: RefObject<HTMLElement | null>;
}

function Modal({ title, children, onDismiss, initialFocus }: Omit<DialogProps, "open">) {
  const titleId = useId();
  const ref = useRef<HTMLDialogElement>(null);
  const requestedFocus = useRef(initialFocus);
  const paint = useRecipeStyle("dialog");
  useLayoutEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    const opener = dialog.ownerDocument.activeElement;
    dialog.showModal();
    requestedFocus.current?.current?.focus();
    return () => {
      dialog.close();
      if (opener instanceof HTMLElement && opener.isConnected) opener.focus();
    };
  }, []);

  return (
    <dialog ref={ref} className="deziro-dialog" style={paint} aria-labelledby={titleId}
      onCancel={event => { event.preventDefault(); onDismiss(); }}>
      <div className="deziro-dialog-content">
        <h2 id={titleId}>{title}</h2>
        <OverlayHost>{children}</OverlayHost>
      </div>
    </dialog>
  );
}

export function Dialog({ open, ...props }: DialogProps) {
  return open ? <OverlayPortal><Modal {...props} /></OverlayPortal> : null;
}
