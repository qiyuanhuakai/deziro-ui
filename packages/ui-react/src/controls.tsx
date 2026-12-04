import { useId, type ComponentPropsWithRef, type ReactNode } from "react";
import { useRecipeStyle } from "./recipe.js";
import { DisclosureView, TabsView, type DisclosureProps, type TabsProps } from "./sections.js";

export type ButtonProps = ComponentPropsWithRef<"button"> & {
  busy?: boolean;
  tone?: "default" | "primary";
};

export function Button({ busy = false, tone = "default", disabled, type = "button", className, style, ...props }: ButtonProps) {
  const paint = useRecipeStyle(tone === "primary" ? "primaryButton" : "button");
  return <button {...props} type={type} data-tone={tone} disabled={disabled || busy}
    aria-busy={busy || undefined} style={paint ? { ...paint, ...style } : style}
    className={["deziro-button", className].filter(Boolean).join(" ")} />;
}

export type FieldProps = ComponentPropsWithRef<"input"> & { label: ReactNode; description?: ReactNode };

export function Field({ label, description, id, className, style, "aria-describedby": describedBy, ...props }: FieldProps) {
  const paint = useRecipeStyle("field");
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const descriptionId = description != null ? `${generatedId}-description` : undefined;
  return (
    <div className="deziro-field">
      <label htmlFor={inputId}>{label}</label>
      <input {...props} id={inputId} style={paint ? { ...paint, ...style } : style}
        className={["deziro-field-input", className].filter(Boolean).join(" ")}
        aria-describedby={[describedBy, descriptionId].filter(Boolean).join(" ") || undefined} />
      {descriptionId && <div className="deziro-field-description" id={descriptionId}>{description}</div>}
    </div>
  );
}

export { Dialog } from "./dialog.js";
export type { DialogProps } from "./dialog.js";
export { ContextMenu, Menu, Select } from "./choices.js";
export type { Choice, ContextMenuProps, MenuOption, MenuProps, SelectProps } from "./choices.js";

export type { DisclosureProps, TabOption, TabsProps } from "./sections.js";

export function Tabs<ID extends string>(props: TabsProps<ID>) {
  return <TabsView {...props} listClassName="deziro-tabs" panelClassName="deziro-tab-panel"
    renderTab={({ key, ...button }, selected) => <Button key={key} {...button} tone={selected ? "primary" : "default"} />} />;
}

export function Disclosure(props: DisclosureProps) {
  return <DisclosureView {...props} className={["deziro-disclosure", props.className].filter(Boolean).join(" ")}
    renderTrigger={({ children, ...button }) => <Button {...button}>
      <span className="deziro-disclosure-indicator" aria-hidden="true">{props.open ? "−" : "+"}</span>{children}
    </Button>} />;
}
