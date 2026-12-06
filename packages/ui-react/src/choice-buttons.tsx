import { Button } from "./controls.js";
import "./styles/components/choice-buttons.css";

export interface ButtonChoice<Value extends string> {
  value: Value;
  label: string;
  disabled?: boolean;
}

export interface ChoiceButtonsProps<Value extends string> {
  label: string;
  value: Value | null;
  options: readonly ButtonChoice<Value>[];
  segmented?: boolean;
  className?: string;
  disabled?: boolean;
  appearance?: "scoped" | "desktop";
  onChange: (value: Value) => void;
}

export function ChoiceButtons<Value extends string>({
  label, value, options, segmented, className, disabled, appearance = "scoped", onChange,
}: ChoiceButtonsProps<Value>) {
  const desktop = appearance === "desktop";
  const groupClass = desktop ? (segmented ? "segmented-control" : "settings-choice-cards") : "deziro-choice-buttons";
  return <div className={[groupClass, className].filter(Boolean).join(" ")} role="group" aria-label={label}
    data-segmented={!desktop && segmented || undefined}>
    {options.map(option => {
      const selected = option.value === value;
      const buttonProps = {
        disabled: disabled || option.disabled,
        "aria-pressed": selected,
        onClick: () => { if (!selected) onChange(option.value); },
      };
      if (desktop) {
        const buttonClass = segmented ? "segment-btn" : "btn-icon settings-choice-card";
        return <button type="button" key={option.value} {...buttonProps}
          className={selected ? buttonClass + " active" : buttonClass}>{option.label}</button>;
      }
      return <Button key={option.value} {...buttonProps} tone={selected ? "primary" : "default"}>
        {option.label}
      </Button>;
    })}
  </div>;
}
