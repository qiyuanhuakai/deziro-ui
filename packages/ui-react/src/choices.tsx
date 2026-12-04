import {
  useCallback, useId, useLayoutEffect, useRef, useState,
  type KeyboardEvent, type RefObject,
} from "react";
import { OverlayPortal } from "./theme.js";
import { useRecipeStyle } from "./recipe.js";

export interface Choice {
  id: string;
  label: string;
  disabled?: boolean;
}

export interface MenuProps {
  label: string;
  options: readonly Choice[];
  disabled?: boolean;
  onPick: (id: string) => void;
}

type Placement = "last" | "selected";

function enabledChoices(panel: HTMLElement) {
  return Array.from(panel.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"));
}

function positionPopup(panel: HTMLElement, anchor: HTMLElement) {
  const view = panel.ownerDocument.defaultView;
  if (!view) return;
  const edge = 8;
  const gap = 4;
  const bounds = anchor.getBoundingClientRect();
  const width = Math.max(0, view.innerWidth - 2 * edge);
  panel.style.minInlineSize = `${Math.min(bounds.width, width)}px`;
  panel.style.maxInlineSize = `${width}px`;

  const below = view.innerHeight - edge - bounds.bottom - gap;
  const above = bounds.top - edge - gap;
  const opensUp = panel.scrollHeight > below && above > below;
  panel.style.maxBlockSize = `${Math.max(0, Math.min(view.innerHeight - 2 * edge, opensUp ? above : below))}px`;

  const inlineStart = view.getComputedStyle(anchor).direction === "rtl"
    ? bounds.right - panel.offsetWidth : bounds.left;
  panel.style.left = `${Math.max(edge, Math.min(inlineStart, view.innerWidth - edge - panel.offsetWidth))}px`;
  const top = opensUp ? bounds.top - gap - panel.offsetHeight : bounds.bottom + gap;
  panel.style.top = `${Math.max(edge, Math.min(top, view.innerHeight - edge - panel.offsetHeight))}px`;
}

interface PopupProps {
  id: string;
  labelledBy: string;
  anchor: RefObject<HTMLButtonElement | null>;
  role: "menu" | "listbox";
  options: readonly Choice[];
  selected?: string;
  initial: Placement;
  close: (restoreFocus: boolean) => void;
  onPick: (id: string) => void;
}

function ChoicePopup({ id, labelledBy, anchor, role, options, selected, initial, close, onPick }: PopupProps) {
  const panelPaint = useRecipeStyle("menu");
  const itemPaint = useRecipeStyle("menuItem");
  const ref = useRef<HTMLDivElement>(null);
  const initialFocus = useRef({ initial, selected });
  useLayoutEffect(() => {
    const panel = ref.current;
    const trigger = anchor.current;
    if (!panel || !trigger) return;
    const doc = panel.ownerDocument;
    const view = doc.defaultView;
    if (!view) return;
    panel.showPopover();
    const place = () => positionPopup(panel, trigger);
    place();
    const controls = enabledChoices(panel);
    const first = initialFocus.current;
    const current = first.initial === "last" ? controls.at(-1)
      : first.initial === "selected" ? controls.find(control => control.dataset.choice === first.selected) : null;
    (current ?? controls[0] ?? panel).focus();

    const outside = (event: PointerEvent) => {
      if (!event.composedPath().includes(panel) && !event.composedPath().includes(trigger)) close(false);
    };
    const observer = new ResizeObserver(place);
    observer.observe(panel);
    observer.observe(trigger);
    doc.addEventListener("pointerdown", outside, true);
    view.addEventListener("resize", place);
    view.addEventListener("scroll", place, { capture: true, passive: true });
    return () => {
      observer.disconnect();
      doc.removeEventListener("pointerdown", outside, true);
      view.removeEventListener("resize", place);
      view.removeEventListener("scroll", place, true);
      panel.hidePopover();
    };
  }, [anchor, close]);

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      close(true);
      return;
    }
    if (event.key === "Tab") {
      close(true);
      return;
    }
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    const choices = enabledChoices(event.currentTarget);
    if (!choices.length) return;
    const index = choices.indexOf(event.target as HTMLButtonElement);
    const next = event.key === "Home" ? 0 : event.key === "End" ? choices.length - 1
      : event.key === "ArrowDown" ? (index + 1) % choices.length
      : index <= 0 ? choices.length - 1 : index - 1;
    choices[next]?.focus();
  };

  return (
    <div id={id} ref={ref} popover="manual" role={role} tabIndex={-1} aria-labelledby={labelledBy}
      className="deziro-choice-popup" style={panelPaint} onKeyDown={onKeyDown}>
      {options.map(({ id: value, label, disabled }) => (
        <button key={value} data-choice={value} type="button" role={role === "menu" ? "menuitem" : "option"}
          disabled={disabled} aria-selected={role === "listbox" ? selected === value : undefined}
          tabIndex={-1} className="deziro-choice-item" style={itemPaint}
          onClick={() => { close(true); onPick(value); }}>{label}</button>
      ))}
    </div>
  );
}

function ChoiceControl({
  label, options, disabled, role, selected, onPick,
}: MenuProps & { role: "menu" | "listbox"; selected?: string }) {
  const id = useId();
  const [placement, setPlacement] = useState<Placement | null>(null);
  const anchor = useRef<HTMLButtonElement>(null);
  const paint = useRecipeStyle("button");
  const unavailable = disabled || !options.some(option => !option.disabled);
  const open = placement !== null && !unavailable;
  if (unavailable && placement !== null) setPlacement(null);
  const close = useCallback((restoreFocus: boolean) => {
    if (restoreFocus) anchor.current?.focus();
    setPlacement(null);
  }, []);
  const labelShown = role === "listbox" ? options.find(option => option.id === selected)?.label ?? label : label;
  return (
    <>
      <button type="button" ref={anchor} id={id} className="deziro-button" style={paint} disabled={unavailable}
        aria-label={label} aria-haspopup={role} aria-expanded={open}
        aria-controls={open ? id + "-popup" : undefined}
        onClick={() => open ? close(true) : setPlacement("selected")}
        onKeyDown={event => {
          if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
          event.preventDefault();
          if (!open) setPlacement(event.key === "ArrowUp" ? "last" : "selected");
        }}
      >{labelShown}</button>
      {open && (
        <OverlayPortal>
          <ChoicePopup id={id + "-popup"} labelledBy={id} role={role} anchor={anchor} options={options}
            selected={selected} initial={placement} close={close} onPick={onPick} />
        </OverlayPortal>
      )}
    </>
  );
}

export function Menu(props: MenuProps) {
  return <ChoiceControl {...props} role="menu" />;
}

export interface SelectProps extends Omit<MenuProps, "onPick"> {
  value: string;
  onChange: (value: string) => void;
}

export function Select({ value, onChange, ...props }: SelectProps) {
  return <ChoiceControl {...props} selected={value} onPick={onChange} role="listbox" />;
}
