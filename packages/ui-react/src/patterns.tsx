import type { ComponentPropsWithRef, ReactNode } from "react";

export type FieldGroupProps = ComponentPropsWithRef<"fieldset"> & { label: ReactNode };

export function FieldGroup({ label, children, className, ...props }: FieldGroupProps) {
  return <fieldset {...props} className={["deziro-field-group", className].filter(Boolean).join(" ")}>
    <legend>{label}</legend>
    {children}
  </fieldset>;
}
