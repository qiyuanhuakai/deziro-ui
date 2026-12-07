import { useId, type ReactNode, type RefObject } from "react";
import { OverlayHost, OverlayPortal } from "./theme.js";
import { useRecipeStyle } from "./recipe.js";
import { ModalSurface, type ModalSurfaceProps } from "./modal-surface.js";

export interface DialogViewProps extends Omit<ModalSurfaceProps, "children" | "aria-labelledby"> {
  children: (titleId: string) => ReactNode;
  scoped?: boolean;
}

/** A modal with caller-rendered content and a caller-chosen location and style. */
export function DialogView({ children, scoped = false, className, style, ...surface }: DialogViewProps) {
  const titleId = useId();
  const paint = useRecipeStyle("dialog");
  return <ModalSurface {...surface} aria-labelledby={titleId}
    data-deziro-title-typography={scoped && paint && "--deziro-dialog-title-weight" in paint ? "" : undefined}
    className={scoped ? ["deziro-dialog", className].filter(Boolean).join(" ") : className}
    style={scoped && paint ? { ...paint, ...style } : style}>{children(titleId)}</ModalSurface>;
}

export interface DialogActionsProps {
  cancelLabel: ReactNode;
  confirmLabel: ReactNode;
  onCancel: () => void;
  onConfirm?: () => void;
  /** Submit the enclosing form instead of invoking onConfirm on click. */
  submit?: boolean;
  busy?: boolean;
  confirmDisabled?: boolean;
  cancelRef?: RefObject<HTMLButtonElement | null>;
  classes?: { root?: string; cancel?: string; confirm?: string };
}

/** The cancel and confirm controls share the dialog's busy state. */
export function DialogActions({ cancelLabel, confirmLabel, onCancel, onConfirm, submit = false, busy,
  confirmDisabled, cancelRef, classes }: DialogActionsProps) {
  return <div className={classes?.root}>
    <button type="button" ref={cancelRef} className={classes?.cancel} disabled={busy} onClick={onCancel}>{cancelLabel}</button>
    <button type={submit ? "submit" : "button"} className={classes?.confirm} disabled={busy || confirmDisabled}
      onClick={submit ? undefined : onConfirm}>{confirmLabel}</button>
  </div>;
}

export interface DialogProps {
  open: boolean;
  title: ReactNode;
  children: ReactNode;
  onDismiss: () => void;
  busy?: boolean;
  initialFocus?: RefObject<HTMLElement | null>;
}

function Modal({ title, children, ...modal }: Omit<DialogProps, "open">) {
  return (
    <DialogView {...modal} scoped>
      {titleId => <div className="deziro-dialog-content">
        <h2 id={titleId}>{title}</h2>
        <OverlayHost>{children}</OverlayHost>
      </div>}
    </DialogView>
  );
}

export function Dialog({ open, ...props }: DialogProps) {
  return open ? <OverlayPortal><Modal {...props} /></OverlayPortal> : null;
}
