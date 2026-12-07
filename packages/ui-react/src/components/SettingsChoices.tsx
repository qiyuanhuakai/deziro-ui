import { ChoiceButtons, type ButtonChoice, type ChoiceButtonsProps } from "../choice-buttons.js";

export type SettingsChoice<Value extends string> = ButtonChoice<Value>;

export function SettingsChoices<Value extends string>(
  props: Omit<ChoiceButtonsProps<Value>, "appearance" | "value"> & { value: Value },
) {
  return <ChoiceButtons {...props} appearance="desktop" />;
}
