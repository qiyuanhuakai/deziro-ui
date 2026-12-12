import type { ComponentPropsWithoutRef, ComponentPropsWithRef } from "react";
import { PickerQuery, PickerRow } from "../../src/searchable-picker.js";
import "../styles/components/QuickPasteWindow.css";

export function QuickPastePanel({ className, ...props }: ComponentPropsWithoutRef<"div">) {
  return <div {...props} className={className ? `quick-paste-window ${className}` : "quick-paste-window"} />;
}

export function QuickPasteSearch(props: ComponentPropsWithRef<"input">) {
  return <PickerQuery {...props} className="quick-paste-window__search-input" />;
}

type QuickPasteRowProps = Omit<ComponentPropsWithoutRef<"div">, "children"> & {
  preview: string;
  source: string;
  active?: boolean;
};

export function QuickPasteRow({ preview, source, active, ...props }: QuickPasteRowProps) {
  return <PickerRow {...props} label={preview} detail={source} active={active} className="quick-paste-window__item"
    classNames={{ active: "quick-paste-window__item--active", label: "quick-paste-window__item-preview",
      detail: "quick-paste-window__item-meta" }} />;
}
