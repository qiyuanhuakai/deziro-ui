import {
  useEffect, useId, useLayoutEffect, useRef, useState,
  type ComponentPropsWithRef, type ReactNode, type RefObject,
} from "react";
import { Virtuoso, type VirtuosoHandle } from "react-virtuoso";

export interface VirtualPickerItem {
  id: string;
  label: string;
}

interface PickerClasses {
  panel?: string;
  tools?: string;
  list?: string;
  cell?: string;
  option?: string;
  highlighted?: string;
  empty?: string;
}

export interface VirtualPickerProps<T extends VirtualPickerItem> {
  id?: string;
  label: string;
  listLabel: string;
  trigger: RefObject<HTMLElement | null>;
  query: string;
  items: readonly T[];
  selected?: string | null;
  busy?: boolean;
  rowHeight: number;
  visibleRows: number;
  classNames?: PickerClasses;
  empty?: ReactNode;
  action?: ReactNode;
  renderInput?: (props: ComponentPropsWithRef<"input">) => ReactNode;
  renderOption?: (item: T) => ReactNode;
  onQueryChange: (query: string) => void;
  onCompositionChange?: (composing: boolean) => void;
  onChoose: (item: T) => void;
  onDismiss: () => void;
}

/** Mount while the picker is open. Focus stays on the combobox while results scroll. */
export function VirtualPicker<T extends VirtualPickerItem>({
  id, label, listLabel, trigger, query, items, selected, busy, rowHeight, visibleRows,
  classNames = {}, empty, action, renderInput, renderOption, onQueryChange, onCompositionChange, onChoose, onDismiss,
}: VirtualPickerProps<T>) {
  const generatedId = useId();
  const listId = (id ?? generatedId) + "-list";
  const panel = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const list = useRef<VirtuosoHandle>(null);
  const composing = useRef(false);
  const dismiss = useRef(onDismiss);
  const [highlightedId, setHighlight] = useState<string | null>(null);
  const [requested, setRequested] = useState<string | null>(null);
  const [range, setRange] = useState({ startIndex: 0, endIndex: -1 });
  const highlight = highlightedId === null ? -1 : items.findIndex(item => item.id === highlightedId);
  const optionId = (index: number) => listId + "-" + index;

  const requestedIndex = requested === null ? -1 : items.findIndex(item => item.id === requested);
  const viewportReady = range.endIndex >= 0;
  useEffect(() => {
    if (!viewportReady || requestedIndex < 0) return;
    list.current?.scrollToIndex({ index: requestedIndex, align: "center" });
    setRequested(null);
  }, [requestedIndex, viewportReady]);

  useLayoutEffect(() => { dismiss.current = onDismiss; }, [onDismiss]);
  useLayoutEffect(() => {
    const element = panel.current;
    if (!element) return;
    const doc = element.ownerDocument;
    input.current?.focus();
    const outside = (event: PointerEvent) => {
      const path = event.composedPath();
      const anchor = trigger.current;
      if (!path.includes(element) && (!anchor || !path.includes(anchor))) dismiss.current();
    };
    doc.addEventListener("pointerdown", outside, true);
    return () => doc.removeEventListener("pointerdown", outside, true);
  }, [trigger]);

  const close = () => {
    trigger.current?.focus({ preventScroll: true });
    onDismiss();
  };
  const choose = (item: T) => {
    if (busy) return;
    close();
    onChoose(item);
  };
  const setQuery = (value: string) => {
    if (value !== query) {
      setHighlight(null);
      setRequested(null);
    }
    onQueryChange(value);
  };
  const field: ComponentPropsWithRef<"input"> = {
    ref: input, type: "text", role: "combobox", value: query, placeholder: label, "aria-label": label,
    "aria-autocomplete": "list", "aria-expanded": true, "aria-controls": listId,
    "aria-activedescendant": highlight >= range.startIndex && highlight <= range.endIndex
      ? optionId(highlight) : undefined,
    onChange: event => setQuery(event.currentTarget.value),
    onCompositionStart: () => {
      composing.current = true;
      onCompositionChange?.(true);
    },
    onCompositionEnd: event => {
      composing.current = false;
      setQuery(event.currentTarget.value);
      onCompositionChange?.(false);
    },
    onBlur: () => {
      if (!composing.current) return;
      composing.current = false;
      onCompositionChange?.(false);
    },
    onKeyDown: event => {
      if (event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229 || composing.current) return;
      if (busy && ["ArrowDown", "ArrowUp", "Enter"].includes(event.key)) {
        event.preventDefault();
        event.stopPropagation();
        return;
      }
      if ((event.key === "ArrowDown" || event.key === "ArrowUp") && items.length) {
        event.preventDefault();
        event.stopPropagation();
        const index = event.key === "ArrowDown" ? Math.min(highlight + 1, items.length - 1)
          : highlight < 0 ? items.length - 1 : Math.max(0, highlight - 1);
        setHighlight(items[index].id);
        setRequested(items[index].id);
      } else if (event.key === "Enter" && highlight >= 0) {
        event.preventDefault();
        event.stopPropagation();
        if (!event.repeat) choose(items[highlight]);
      }
    },
  };
  return <div ref={panel} id={id ?? generatedId} role="dialog" aria-label={label} className={classNames.panel ?? "deziro-virtual-picker"}
    onBlur={event => {
      const next = event.relatedTarget;
      if (next instanceof Node && next !== trigger.current && !event.currentTarget.contains(next)) onDismiss();
    }}
    onKeyDown={event => {
      if (event.key !== "Escape" || event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229 || composing.current) return;
      event.preventDefault();
      event.stopPropagation();
      close();
    }}>
    <div className={classNames.tools ?? "deziro-virtual-picker-tools"}>{renderInput ? renderInput(field) : <input {...field} className="deziro-field-input" />}{action}</div>
    <div id={listId} role="listbox" aria-label={listLabel} aria-busy={busy} className={items.length ? classNames.list : classNames.empty ?? "deziro-virtual-picker-empty"}>
      {items.length ? <Virtuoso ref={list} data={items} fixedItemHeight={rowHeight}
        style={{ height: Math.min(items.length, visibleRows) * rowHeight, maxHeight: "inherit" }}
        computeItemKey={(_, item) => item.id} rangeChanged={setRange}
        itemContent={(index, item) => <div className={classNames.cell}>
          <button id={optionId(index)} type="button" role="option" tabIndex={-1} disabled={busy} aria-label={item.label}
            aria-selected={item.id === selected} title={item.label}
            className={[classNames.option ?? "deziro-virtual-picker-option",
              (highlight === index || highlight < 0 && item.id === selected) && (classNames.highlighted ?? "deziro-virtual-picker-highlighted")]
              .filter(Boolean).join(" ")}
            onPointerMove={event => { if (event.pointerType !== "touch") setHighlight(item.id); }}
            onMouseDown={event => event.preventDefault()} onClick={() => choose(item)}>
            {renderOption ? renderOption(item) : item.label}
          </button>
        </div>} /> : empty}
    </div>
  </div>;
}
