import { useId, type ComponentPropsWithRef, type ReactNode } from "react";
import { useRecipeStyle } from "./recipe.js";

export type FieldProps = ComponentPropsWithRef<"input"> & {
  label: ReactNode;
  description?: ReactNode;
  error?: ReactNode;
  monospace?: boolean;
};

type FieldClasses = {
  root: string;
  label?: string;
  input: string;
  description?: string;
  error: string;
  actionRow?: string;
};

export type FieldViewProps = FieldProps & {
  classes: FieldClasses;
  action?: ReactNode;
};

const coreClasses: FieldClasses = {
  root: "deziro-field",
  input: "deziro-field-input",
  description: "deziro-field-description",
  error: "deziro-field-error",
};

export function FieldView({
  classes, action, label, description, error, id, className, monospace,
  "aria-describedby": describedBy, "aria-errormessage": errorMessage, "aria-invalid": invalid, ...props
}: FieldViewProps) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const descriptionId = description != null ? `${generatedId}-description` : undefined;
  const errorId = error || error === 0 ? `${generatedId}-error` : undefined;
  const input = <input {...props} id={inputId}
    className={[classes.input, monospace && "deziro-monospace", className].filter(Boolean).join(" ")}
    aria-invalid={errorId ? true : invalid}
    aria-describedby={[describedBy, descriptionId, errorId].filter(Boolean).join(" ") || undefined}
    aria-errormessage={[errorMessage, errorId].filter(Boolean).join(" ") || undefined} />;
  return <div className={classes.root}>
    <label htmlFor={inputId} className={classes.label}>{label}</label>
    {action ? <div className={classes.actionRow}>{input}{action}</div> : input}
    {descriptionId && <div className={classes.description} id={descriptionId}>{description}</div>}
    {errorId && <div className={classes.error} id={errorId}>{error}</div>}
  </div>;
}

export function Field({ style, ...props }: FieldProps) {
  const paint = useRecipeStyle("field");
  return <FieldView {...props} classes={coreClasses} style={paint ? { ...paint, ...style } : style} />;
}
