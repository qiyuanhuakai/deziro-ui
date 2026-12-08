import type { ComponentPropsWithRef } from "react";
import { useRecipeStyle } from "./recipe.js";
import { DisclosureView, TabsView, type DisclosureProps, type TabsProps } from "./sections.js";

export type ButtonProps = ComponentPropsWithRef<"button"> & {
  busy?: boolean;
  tone?: "default" | "primary";
};

function ButtonSurface({ recipe, busy = false, tone = "default", disabled, type = "button", className, style, ...props }: ButtonProps & {
  recipe?: "tab";
}) {
  const buttonRecipe = tone === "primary" ? "primaryButton" : "button";
  const paint = useRecipeStyle(recipe ?? buttonRecipe, recipe ? buttonRecipe : undefined);
  return <button {...props} type={type} data-tone={tone} disabled={disabled || busy}
    aria-busy={busy || undefined} style={paint ? { ...paint, ...style } : style}
    className={["deziro-button", className].filter(Boolean).join(" ")} />;
}

export function Button(props: ButtonProps) {
  return <ButtonSurface {...props} />;
}

export { Field, FieldView } from "./field.js";
export type { FieldProps, FieldViewProps } from "./field.js";
export { SearchInput, type SearchInputProps } from "./search-input.js";
export { Slider } from "./slider.js";
export type { SliderProps } from "./slider.js";

export { Dialog, DialogActions, DialogView } from "./dialog.js";
export type { DialogActionsProps, DialogProps, DialogViewProps } from "./dialog.js";
export { AnchoredMenu, ContextMenu, Menu, Select } from "./choices.js";
export type { AnchoredMenuProps, Choice, ContextMenuProps, MenuOption, MenuProps, SelectProps } from "./choices.js";
export { ComboBox } from "./combo-box.js";
export type { ComboBoxOption, ComboBoxProps } from "./combo-box.js";

export { DisclosureView, TabsView } from "./sections.js";
export type { DisclosureProps, DisclosureViewProps, TabOption, TabsProps, TabsViewProps } from "./sections.js";

export function Tabs<ID extends string>(props: TabsProps<ID>) {
  return <TabsView {...props} listClassName="deziro-tabs" panelClassName="deziro-tab-panel"
    renderTab={({ key, ...button }, selected) =>
      <ButtonSurface key={key} {...button} recipe="tab" tone={selected ? "primary" : "default"} />} />;
}

export function Disclosure(props: DisclosureProps) {
  return <DisclosureView {...props} className={["deziro-disclosure", props.className].filter(Boolean).join(" ")}
    renderTrigger={({ children, ...button }) => <Button {...button}>
      <span className="deziro-disclosure-indicator" aria-hidden="true">{props.open ? "−" : "+"}</span>{children}
    </Button>} />;
}
