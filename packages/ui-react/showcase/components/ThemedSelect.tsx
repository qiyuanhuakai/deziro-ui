import { SelectInput, type ComboBoxOption, type ComboBoxProps } from "../../src/combo-box.js";

export type ThemedSelectOption = ComboBoxOption;

export interface ThemedSelectProps extends Omit<ComboBoxProps, "label" | "emptyMessage" | "disabled" | "id" | "appearance" | "options"> {
  options: ThemedSelectOption[];
  searchable?: boolean;
  noOptionsMessage?: string;
  isDisabled?: boolean;
  inputId?: string;
  ariaLabel?: string;
}

export default function ThemedSelect({
  ariaLabel, searchable = false, noOptionsMessage = "无匹配项", isDisabled, inputId, ...props
}: ThemedSelectProps) {
  return <SelectInput {...props} label={ariaLabel} emptyMessage={noOptionsMessage}
    disabled={isDisabled} id={inputId} searchable={searchable} appearance="desktop" documentPortal />;
}
