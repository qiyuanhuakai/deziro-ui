import { useId, useRef } from "react";
import { DialogActions, DialogView } from "../../src/dialog.js";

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
  const messageId = useId();
  const cancel = useRef<HTMLButtonElement>(null);

  return (
    <DialogView className="modal-overlay confirm-dialog-overlay" onDismiss={onClose} dismissOnBackdrop
      aria-describedby={messageId} initialFocus={cancel}>
      {titleId => <div className={["confirm-dialog", themeClass].filter(Boolean).join(" ")}>
        <div className="confirm-dialog-title" id={titleId}>{title}</div>
        <div className="confirm-dialog-message" id={messageId}>{message}</div>
        <DialogActions cancelLabel={cancelLabel} confirmLabel={confirmLabel} onCancel={onClose} onConfirm={onConfirm}
          cancelRef={cancel} classes={{ root: "confirm-dialog-buttons", cancel: "confirm-dialog-button", confirm: "confirm-dialog-button primary" }} />
      </div>}
    </DialogView>
  );
}

export default function ConfirmDialog({ open, ...props }: ConfirmDialogProps) {
  return open ? <Confirmation {...props} /> : null;
}
