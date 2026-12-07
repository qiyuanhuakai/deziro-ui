import type { ComponentPropsWithoutRef, ReactNode } from "react";

export interface RowSelection {
  label: string;
  checked: boolean;
  disabled?: boolean;
  onToggle: () => void;
}

type DataAttributes = { [name: `data-${string}`]: string | number | boolean | undefined };

export type SelectableRowProps = Omit<ComponentPropsWithoutRef<"div">, "tabIndex"> & DataAttributes & {
  selection?: RowSelection;
  classNames?: { selecting?: string; checkbox?: string; content?: string };
};

export function SelectableRow({ children, selection, classNames, className, onKeyDown, ...row }: SelectableRowProps) {
  const toggle = () => { if (selection && !selection.disabled) selection.onToggle(); };
  return <div {...row} data-selecting={selection ? "" : undefined} data-disabled={selection?.disabled ? "" : undefined}
    className={["deziro-selectable-row", className, selection && classNames?.selecting].filter(Boolean).join(" ")}
    tabIndex={selection?.disabled ? -1 : 0}
    onClick={selection ? toggle : row.onClick}
    onContextMenu={selection ? event => { event.preventDefault(); event.stopPropagation(); } : row.onContextMenu}
    onKeyDown={event => {
      if (!selection) { onKeyDown?.(event); return; }
      if (event.nativeEvent.isComposing || event.target !== event.currentTarget || !["Enter", " "].includes(event.key)) return;
      event.preventDefault();
      if (!event.repeat) toggle();
    }}>
    {selection && <input type="checkbox" className={classNames?.checkbox} aria-label={selection.label}
      checked={selection.checked} disabled={selection.disabled} onClick={event => event.stopPropagation()}
      onChange={toggle} onKeyDown={event => {
        if (event.key !== "Enter" || event.nativeEvent.isComposing) return;
        event.preventDefault();
        event.stopPropagation();
        if (!event.repeat) toggle();
      }} />}
    <div className={["deziro-selectable-content", classNames?.content].filter(Boolean).join(" ")}
      inert={Boolean(selection)}>{children}</div>
  </div>;
}

export interface BatchToolbarProps {
  count: string;
  leading: ReactNode;
  children?: ReactNode;
  className?: string;
}

export function BatchToolbar({ count, leading, children, className }: BatchToolbarProps) {
  return <div className={["deziro-batch-toolbar", className].filter(Boolean).join(" ")}>
    {leading}
    <span role="status" aria-live="polite">{count}</span>
    {children}
  </div>;
}
