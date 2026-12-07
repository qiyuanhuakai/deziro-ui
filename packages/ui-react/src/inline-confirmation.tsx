import { useId, useLayoutEffect, useRef, type ComponentPropsWithRef, type ReactNode } from "react";

type ActionButtonProps = Pick<ComponentPropsWithRef<"button">, "type" | "disabled" | "onClick">;

export interface InlineConfirmationProps {
  open: boolean;
  disabled?: boolean;
  label: string;
  prompt: ReactNode;
  triggerLabel: ReactNode;
  cancelLabel: ReactNode;
  confirmLabel: string;
  onRequest: () => void;
  onCancel: () => void;
  onConfirm: () => void;
  classes?: { trigger?: string; group?: string; actions?: string; cancel?: string };
  renderConfirm?: (button: ActionButtonProps, label: string) => ReactNode;
}

/** Confirms a caller-owned action within its row without blocking the page. */
export function InlineConfirmation({ open, disabled, label, prompt, triggerLabel, cancelLabel, confirmLabel,
  onRequest, onCancel, onConfirm, classes, renderConfirm }: InlineConfirmationProps) {
  const id = useId();
  const trigger = useRef<HTMLButtonElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  const focusWithin = useRef(false);

  useLayoutEffect(() => {
    if (open) {
      cancel.current?.focus({ preventScroll: true });
    } else if (focusWithin.current) {
      const button = trigger.current;
      if (button && button.ownerDocument.activeElement === button.ownerDocument.body) {
        button.focus({ preventScroll: true });
      }
      focusWithin.current = false;
    }
  }, [open]);

  if (!open) {
    return <button type="button" ref={trigger} className={classes?.trigger} disabled={disabled}
      onClick={onRequest}>{triggerLabel}</button>;
  }
  const confirm: ActionButtonProps = {
    type: "button", disabled, onClick: () => { if (!disabled) onConfirm(); },
  };
  return <div className={classes?.group} role="group" aria-label={label} aria-describedby={id}
    onFocus={() => { focusWithin.current = true; }}
    onBlur={event => {
      if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) focusWithin.current = false;
    }}
    onKeyDown={event => {
      if (event.defaultPrevented || event.nativeEvent.isComposing || event.key !== "Escape") return;
      event.preventDefault();
      event.stopPropagation();
      if (!disabled) onCancel();
    }}>
    <p id={id}>{prompt}</p>
    <div className={classes?.actions}>
      <button type="button" ref={cancel} className={classes?.cancel} disabled={disabled}
        onClick={onCancel}>{cancelLabel}</button>
      {renderConfirm ? renderConfirm(confirm, confirmLabel) : <button {...confirm}>{confirmLabel}</button>}
    </div>
  </div>;
}
