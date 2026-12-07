import { useEffect, useRef, type ComponentPropsWithRef, type ComponentPropsWithoutRef, type KeyboardEvent, type ReactNode } from "react";

export interface PickerItem {
  id: string | number;
  label: string;
  detail?: string;
}

type DataAttributes = { [name: `data-${string}`]: string | number | boolean | undefined };
type RowAttributes = ComponentPropsWithoutRef<"div"> & DataAttributes;
type PickerClasses = Partial<Record<"root" | "input" | "list" | "row" | "active" | "label" | "detail" | "empty", string>>;

export interface SearchablePickerProps<T extends PickerItem> {
  label: string;
  placeholder?: string;
  query: string;
  items: readonly T[];
  activeIndex: number;
  autoFocus?: boolean;
  beforeQuery?: ReactNode;
  empty?: ReactNode;
  onQueryChange: (query: string) => void;
  onHighlight: (item: T) => void;
  onMove: (delta: -1 | 1) => void;
  onActivate: (item: T) => void;
  classNames?: PickerClasses;
  inputAttributes?: ComponentPropsWithoutRef<"input"> & DataAttributes;
  listAttributes?: RowAttributes;
  rowAttributes?: RowAttributes;
  emptyAttributes?: RowAttributes;
}

function classes(base: string, alias?: string) {
  return alias ? base + " " + alias : base;
}

export function PickerQuery({ className, type = "text", ...props }: ComponentPropsWithRef<"input">) {
  return <input {...props} type={type} className={classes("deziro-picker-query", className)} />;
}

export function PickerRow({ label, detail, active = false, classNames = {}, className, ...props }:
  Omit<RowAttributes, "children"> & { label: string; detail?: string; active?: boolean; classNames?: PickerClasses }) {
  return <div {...props} data-active={active || undefined}
    className={[classes("deziro-picker-row", className ?? classNames.row), active && classNames.active].filter(Boolean).join(" ")}>
    <div className={classes("deziro-picker-label", classNames.label)}>{label}</div>
    {detail !== undefined && <div className={classes("deziro-picker-detail", classNames.detail)}>{detail}</div>}
  </div>;
}

export function SearchablePicker<T extends PickerItem>({
  label, placeholder = label, query, items, activeIndex, autoFocus, beforeQuery, empty,
  onQueryChange, onHighlight, onMove, onActivate, classNames = {},
  inputAttributes, listAttributes, rowAttributes, emptyAttributes,
}: SearchablePickerProps<T>) {
  const input = useRef<HTMLInputElement>(null);
  const viewport = useRef<HTMLDivElement>(null);
  const active = items[activeIndex];

  useEffect(() => { if (autoFocus) input.current?.focus(); }, [autoFocus]);
  useEffect(() => {
    viewport.current?.children.item(activeIndex)?.scrollIntoView?.({ block: "nearest" });
  }, [activeIndex, active?.id]);

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.nativeEvent.isComposing || event.defaultPrevented) return;
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      onMove(event.key === "ArrowDown" ? 1 : -1);
    } else if (event.key === "Enter" && !event.repeat && active) {
      event.preventDefault();
      onActivate(active);
    }
  };

  return <div className={classes("deziro-picker", classNames.root)}>
    {beforeQuery}
    <PickerQuery {...inputAttributes} ref={input} className={classNames.input}
      aria-label={label} placeholder={placeholder} value={query}
      onKeyDown={onKeyDown} onChange={event => onQueryChange(event.currentTarget.value)} />
    <div {...listAttributes} ref={viewport} className={classes("deziro-picker-list", classNames.list)} onKeyDown={onKeyDown}>
      {items.length ? items.map((item, index) => {
        const selected = index === activeIndex;
        return <PickerRow {...rowAttributes} key={item.id} role="button" tabIndex={0}
          aria-label={item.label} aria-description={item.detail} aria-current={selected}
          classNames={classNames} label={item.label} detail={item.detail} active={selected}
          onFocus={() => onHighlight(item)}
          onMouseEnter={() => onHighlight(item)}
          onClick={() => onActivate(item)}
          onKeyDown={event => {
            if (event.key !== " " || event.nativeEvent.isComposing || event.repeat) return;
            event.preventDefault();
            onActivate(item);
          }} />;
      }) : <div {...emptyAttributes} className={classes("deziro-picker-empty", classNames.empty)}>{empty}</div>}
    </div>
  </div>;
}
