import { useId, type ReactNode, type RefObject } from "react";
import { OverlayHost, OverlayPortal } from "./theme.js";
import { useRecipeStyle } from "./recipe.js";
import { ModalSurface } from "./modal-surface.js";

export interface DialogProps {
  open: boolean;
  title: ReactNode;
  children: ReactNode;
  onDismiss: () => void;
  busy?: boolean;
  initialFocus?: RefObject<HTMLElement | null>;
}

function Modal({ title, children, ...modal }: Omit<DialogProps, "open">) {
  const titleId = useId();
  const paint = useRecipeStyle("dialog");

  return (
    <ModalSurface {...modal} className="deziro-dialog" style={paint} aria-labelledby={titleId}>
      <div className="deziro-dialog-content">
        <h2 id={titleId}>{title}</h2>
        <OverlayHost>{children}</OverlayHost>
      </div>
    </ModalSurface>
  );
}

export function Dialog({ open, ...props }: DialogProps) {
  return open ? <OverlayPortal><Modal {...props} /></OverlayPortal> : null;
}
