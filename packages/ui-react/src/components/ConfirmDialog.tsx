import { useId, useRef } from "react";
import { ModalSurface } from "../modal-surface.js";

export interface ConfirmDialogProps {
  open: boolean;
  title: string;
  message: string;
  themeClass?: string;
  confirmLabel: string;
  cancelLabel: string;
  onConfirm: () => void;
  onClose: () => void;
}

function Confirmation({
  title,
  message,
  themeClass,
  confirmLabel,
  cancelLabel,
  onConfirm,
  onClose
}: Omit<ConfirmDialogProps, "open">) {
  const titleId = useId();
  const messageId = useId();
  const cancel = useRef<HTMLButtonElement>(null);

  return (
    <ModalSurface className="modal-overlay confirm-dialog-overlay" onDismiss={onClose} dismissOnBackdrop
      aria-labelledby={titleId} aria-describedby={messageId} initialFocus={cancel}>
      <div className={["confirm-dialog", themeClass].filter(Boolean).join(" ")}>
        <div className="confirm-dialog-title" id={titleId}>{title}</div>
        <div className="confirm-dialog-message" id={messageId}>{message}</div>
        <div className="confirm-dialog-buttons">
          <button type="button" ref={cancel} className="confirm-dialog-button" onClick={onClose}>
            {cancelLabel}
          </button>
          <button type="button" className="confirm-dialog-button primary" onClick={onConfirm}>
            {confirmLabel}
          </button>
        </div>
      </div>
    </ModalSurface>
  );
}

export default function ConfirmDialog({ open, ...props }: ConfirmDialogProps) {
  return open ? <Confirmation {...props} /> : null;
}
