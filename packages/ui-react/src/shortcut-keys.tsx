import type { ComponentPropsWithRef } from "react";
import { X } from "lucide-react";

export interface ShortcutKeysProps extends ComponentPropsWithRef<"div"> {
  keys: readonly string[];
  placeholder?: string;
  recording?: boolean;
  unset?: boolean;
  appearance?: "scoped" | "desktop";
}

export function ShortcutKeys({
  keys, placeholder, recording, unset, appearance = "scoped", className, ...props
}: ShortcutKeysProps) {
  const scoped = appearance === "scoped";
  const group = scoped ? "deziro-shortcut-keys" : "key-group";
  const cap = scoped ? "deziro-keycap" : "key-cap";
  return <div {...props} className={[group, !scoped && recording && "recording", className].filter(Boolean).join(" ")}
    data-recording={scoped && recording ? "" : undefined}>
    {keys.length > 0 && !recording
      ? keys.map((key, index) => <div key={`${key}-${index}`} className={cap}>{key}</div>)
      : <div className={[cap, `${cap}--placeholder`, !recording && unset && `${cap}--unset`].filter(Boolean).join(" ")}>
          {placeholder}
        </div>}
  </div>;
}

interface ShortcutRemoveProps extends ComponentPropsWithRef<"button"> {
  label: string;
}

export function ShortcutRemove({ label, title = label, className, ...props }: ShortcutRemoveProps) {
  return <button type="button" aria-label={label} title={title} {...props}
    className={["deziro-shortcut-remove", className].filter(Boolean).join(" ")}>
    <X size={12} strokeWidth={2.6} aria-hidden="true" />
  </button>;
}
