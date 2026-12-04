import { useId, useRef, type ComponentProps, type ReactNode } from "react";
import { Check } from "lucide-react";
import { FieldView } from "../field.js";
import { ModalSurface } from "../modal-surface.js";

export function BackupDialog({ title, busy = false, onClose, children, footer }: {
  title: string; busy?: boolean; onClose: () => void; children: ReactNode; footer: ReactNode;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  const titleId = useId();
  return <ModalSurface className="data-modal-overlay" aria-labelledby={titleId}
    initialFocus={heading} busy={busy} dismissOnBackdrop onDismiss={onClose}>
    <div className="data-modal-content">
      <h2 ref={heading} className="data-modal-title" id={titleId} tabIndex={-1}>{title}</h2>
      <div className="data-modal-body">{children}</div>
      {footer}
    </div>
  </ModalSurface>;
}

export function BackupChoices<T extends string>({ label, value, options, disabled, onChange }: {
  label: string; value: T; options: readonly { value: T; label: string }[];
  disabled?: boolean; onChange: (value: T) => void;
}) {
  const group = useId();
  return <fieldset className="data-form-group data-choice-group" disabled={disabled}>
    <legend className="data-label">{label}</legend>
    <div className="data-radio-group">
      {options.map(option => <label className="data-radio-item" key={option.value}>
        <input type="radio" name={group} checked={value === option.value} onChange={() => onChange(option.value)} />
        <span>{option.label}</span>
      </label>)}
    </div>
  </fieldset>;
}

export function BackupField({ browse, onBrowse, disabled, ...props }: ComponentProps<"input"> & {
  label: string; browse?: string; onBrowse?: () => void; error?: string;
}) {
  return <FieldView {...props} disabled={disabled} classes={{
    root: "data-form-group", label: "data-label", input: browse ? "data-input data-input-path" : "data-input",
    error: "data-error", actionRow: "data-path-row",
  }} action={browse &&
    <button type="button" className="btn-icon btn-icon-export-browse" disabled={disabled} onClick={onBrowse}>{browse}</button>} />;
}

export function BackupPreview({ label, entries }: { label: string; entries: readonly string[] }) {
  const title = useId();
  return <div className="data-form-group">
    <div className="data-label" id={title}>{label}</div>
    <ul className="data-preview-list" aria-labelledby={title}>
      {entries.map((entry, index) => <li className="data-preview-item" key={index} title={entry}>{entry}</li>)}
    </ul>
  </div>;
}

export function BackupReplaceConfirmation({ label, checked, disabled, onChange }: {
  label: string; checked: boolean; disabled?: boolean; onChange: (checked: boolean) => void;
}) {
  return <label className="data-replace-confirm">
    <input type="checkbox" checked={checked} disabled={disabled} onChange={event => onChange(event.target.checked)} />
    <span className="data-replace-mark" aria-hidden="true">{checked && <Check size={12} />}</span>
    <span>{label}</span>
  </label>;
}

export function BackupActions({ cancel, submit, busy, disabled, onCancel, onSubmit }: {
  cancel: string; submit: string; busy?: boolean; disabled?: boolean;
  onCancel: () => void; onSubmit: () => void;
}) {
  return <div className="data-modal-actions">
    <button type="button" className="data-btn data-btn-cancel" onClick={onCancel} disabled={busy}>{cancel}</button>
    <button type="button" className="data-btn data-btn-primary" onClick={onSubmit} disabled={busy || disabled}>{submit}</button>
  </div>;
}
