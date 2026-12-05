import {
  useCallback, useId, useLayoutEffect, useRef, useState,
  type KeyboardEvent, type ReactNode,
} from "react";
import { OverlayPortal } from "./theme.js";
import { useRecipeStyle } from "./recipe.js";

export interface Choice {
  id: string;
  label: string;
  disabled?: boolean;
}

export interface MenuOption extends Choice {
  icon?: ReactNode;
  separatorBefore?: boolean;
  /** A branch opens another menu. An empty branch is disabled. */
  children?: readonly MenuOption[];
  /** Keep the menu visible after invoking this leaf action. */
  keepOpen?: boolean;
}

export interface MenuProps {
  label: string;
  options: readonly MenuOption[];
  disabled?: boolean;
  onPick: (id: string) => void;
}

type Placement = "last" | "selected" | "pointer";
type Point = Readonly<{ x: number; y: number }>;
type Appearance = "default" | "desktop";

function unavailable(option: MenuOption, role: "menu" | "listbox") {
  return option.disabled || role === "menu" && option.children?.length === 0;
}

function enabledChoices(panel: HTMLElement) {
  return Array.from(panel.querySelectorAll<HTMLButtonElement>(":scope > button:not(:disabled)"));
}

function popupZoom(panel: HTMLElement, view: Window) {
  if (panel.currentCSSZoom) return panel.currentCSSZoom;
  // Older WebViews expose the computed CSS property without the DOM attribute.
  let zoom = 1;
  for (let element: Element | null = panel; element; element = element.parentElement) {
    const css = view.getComputedStyle(element).getPropertyValue("zoom");
    const value = parseFloat(css);
    if (value > 0) zoom *= css.endsWith("%") ? value / 100 : value;
  }
  return zoom;
}

function positionPopup(panel: HTMLElement, anchor: HTMLElement, submenu: boolean, branches: boolean, point?: Point, legacy = false, align: "start" | "end" = "start") {
  const view = panel.ownerDocument.defaultView;
  if (!view) return;
  const edge = 8;
  const gap = 4;
  // Browser rectangles and pointer coordinates include CSS zoom. The popup's
  // style offsets and layout dimensions use its unscaled CSS pixels.
  const zoom = popupZoom(panel, view);
  const rect = anchor.getBoundingClientRect();
  const bounds = { left: rect.left / zoom, right: rect.right / zoom, top: rect.top / zoom,
    bottom: rect.bottom / zoom, width: rect.width / zoom };
  const viewportWidth = view.innerWidth / zoom;
  const viewportHeight = view.innerHeight / zoom;
  const width = Math.max(0, viewportWidth - 2 * edge);
  const height = Math.max(0, Math.min(viewportHeight - 2 * edge, legacy ? (submenu ? 320 : 480) : Infinity));
  const rtl = view.getComputedStyle(anchor).direction === "rtl";
  const limit = branches || submenu ? Math.max(0, (width - gap) / 2) : width;
  panel.style.minInlineSize = legacy || point ? "0" : `${Math.min(bounds.width, limit)}px`;
  panel.style.maxInlineSize = `${limit}px`;
  const placeRootInline = (desired: number) => {
    const last = viewportWidth - edge - panel.offsetWidth;
    const left = Math.max(edge, Math.min(desired, last));
    if (!branches) return left;
    const reserve = panel.offsetWidth + gap;
    const lastWithRoomAfter = last - reserve;
    const firstWithRoomBefore = edge + reserve;
    if (left <= lastWithRoomAfter || left >= firstWithRoomBefore) return left;
    return left - lastWithRoomAfter <= firstWithRoomBefore - left ? lastWithRoomAfter : firstWithRoomBefore;
  };

  if (submenu) {
    panel.style.maxBlockSize = `${height}px`;
    const parent = anchor.parentElement?.getBoundingClientRect() ?? rect;
    const parentLeft = parent.left / zoom;
    const parentRight = parent.right / zoom;
    const before = parentLeft - edge - gap;
    const after = viewportWidth - edge - parentRight - gap;
    const preferred = rtl ? before : after;
    const opposite = rtl ? after : before;
    const flips = panel.offsetWidth > preferred && opposite > preferred;
    const opensLeft = rtl !== flips;
    panel.style.maxInlineSize = `${Math.max(0, Math.min(limit, opensLeft ? before : after))}px`;
    panel.style.minInlineSize = legacy ? "0" : `${Math.max(0, Math.min(bounds.width, limit, opensLeft ? before : after))}px`;
    panel.style.left = `${Math.max(edge, opensLeft ? parentLeft - gap - panel.offsetWidth : parentRight + gap)}px`;
    panel.style.top = `${Math.max(edge, Math.min(bounds.top, viewportHeight - edge - panel.offsetHeight))}px`;
    return;
  }

  if (point) {
    panel.style.maxBlockSize = `${height}px`;
    panel.style.left = `${placeRootInline(point.x / zoom)}px`;
    panel.style.top = `${Math.max(edge, Math.min(point.y / zoom, viewportHeight - edge - panel.offsetHeight))}px`;
    return;
  }

  const below = viewportHeight - edge - bounds.bottom - gap;
  const above = bounds.top - edge - gap;
  const opensUp = panel.scrollHeight > below && above > below;
  panel.style.maxBlockSize = `${Math.max(0, Math.min(height, opensUp ? above : below))}px`;

  const rightAligned = align === "end" ? !rtl : rtl;
  const inlineStart = rightAligned ? bounds.right - panel.offsetWidth : bounds.left;
  panel.style.left = `${placeRootInline(inlineStart)}px`;
  const top = opensUp ? bounds.top - gap - panel.offsetHeight : bounds.bottom + gap;
  panel.style.top = `${Math.max(edge, Math.min(top, viewportHeight - edge - panel.offsetHeight))}px`;
}

interface PopupProps {
  id: string;
  labelledBy?: string;
  label?: string;
  anchor: HTMLElement;
  point?: Point;
  role: "menu" | "listbox";
  options: readonly MenuOption[];
  selected?: string;
  initial: Placement;
  closeAll: (restoreFocus: boolean) => void;
  closeLevel?: () => void;
  onPick: (id: string) => void;
  legacy?: boolean;
  desktopSelect?: boolean;
  align?: "start" | "end";
  keepAnchor?: boolean;
}

function ChoicePopup({
  id, labelledBy, label, anchor, point, role, options, selected, initial, closeAll, closeLevel, onPick,
  legacy = false, desktopSelect = false, align, keepAnchor = Boolean(labelledBy),
}: PopupProps) {
  const panelPaint = useRecipeStyle("menu");
  const itemPaint = useRecipeStyle("menuItem");
  const ref = useRef<HTMLDivElement>(null);
  const initialSelected = useRef(selected);
  const dismiss = useRef(closeAll);
  const [focused, setFocused] = useState<string | null>(null);
  const [branch, setBranch] = useState<{ id: string; anchor: HTMLButtonElement; initial: Placement } | null>(null);
  const submenu = closeLevel !== undefined;
  const hasBranches = role === "menu" && options.some(option => option.children?.length);
  const children = options.find(option => option.id === branch?.id && !unavailable(option, role))?.children;
  const legacyPanel = submenu ? "item-context-menu__submenu item-context-menu__submenu--open" : "item-context-menu";
  const legacyItem = submenu ? "item-context-menu__submenu-item" : "item-context-menu__item";
  const recipePaint = !legacy && !desktopSelect;

  useLayoutEffect(() => { dismiss.current = closeAll; }, [closeAll]);

  useLayoutEffect(() => {
    const panel = ref.current;
    if (!panel) return;
    const doc = panel.ownerDocument;
    panel.showPopover?.();
    const outside = (event: PointerEvent) => {
      const path = event.composedPath();
      if (!path.includes(panel) && (!keepAnchor || !path.includes(anchor))) dismiss.current(false);
    };
    if (!submenu) doc.addEventListener("pointerdown", outside, true);
    return () => {
      if (!submenu) doc.removeEventListener("pointerdown", outside, true);
      panel.hidePopover?.();
    };
  }, [anchor, keepAnchor, submenu]);

  useLayoutEffect(() => {
    const panel = ref.current;
    const view = panel?.ownerDocument.defaultView;
    if (!panel || !view) return;
    const place = () => positionPopup(panel, anchor, submenu, hasBranches, point, legacy, align);
    place();
    const observer = typeof ResizeObserver === "function" ? new ResizeObserver(place) : null;
    observer?.observe(panel);
    observer?.observe(anchor);
    view.addEventListener("resize", place);
    view.addEventListener("scroll", place, { capture: true, passive: true });
    return () => {
      observer?.disconnect();
      view.removeEventListener("resize", place);
      view.removeEventListener("scroll", place, true);
    };
  }, [anchor, submenu, hasBranches, point, legacy, align]);

  useLayoutEffect(() => {
    const panel = ref.current;
    if (!panel || initial === "pointer") return;
    const choices = enabledChoices(panel);
    const current = initial === "last" ? choices.at(-1)
      : choices.find(control => control.dataset.choice === initialSelected.current);
    (current ?? choices[0] ?? panel).focus();
  }, [initial]);

  useLayoutEffect(() => {
    if (!branch || children?.length) return;
    const panel = ref.current;
    if (panel && !panel.contains(panel.ownerDocument.activeElement)) {
      (enabledChoices(panel)[0] ?? panel).focus();
    }
    setBranch(null);
  }, [branch, children]);

  const expand = (control: HTMLButtonElement, initial: Placement) => {
    const id = control.dataset.choice;
    const option = options.find(option => option.id === id);
    if (role !== "menu" || !option?.children?.length || unavailable(option, role)) {
      setBranch(null);
      return false;
    }
    setBranch(current => {
      if (current?.anchor !== control) return { id: option.id, anchor: control, initial };
      if (initial !== "pointer" && current.initial === "pointer") return { ...current, initial };
      return current;
    });
    return true;
  };

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.nativeEvent.isComposing || event.defaultPrevented) return;
    const panel = event.currentTarget;
    const target = event.target as HTMLButtonElement;
    if (event.key === "Escape") {
      event.preventDefault();
      event.stopPropagation();
      if (closeLevel) closeLevel();
      else closeAll(true);
      return;
    }
    if (event.key === "Tab") {
      event.stopPropagation();
      closeAll(true);
      return;
    }
    if (role === "menu" && (event.key === "ArrowLeft" || event.key === "ArrowRight")) {
      const rtl = panel.ownerDocument.defaultView?.getComputedStyle(panel).direction === "rtl";
      const forward = rtl ? "ArrowLeft" : "ArrowRight";
      event.preventDefault();
      event.stopPropagation();
      if (event.key === forward) expand(target, "selected");
      else closeLevel?.();
      return;
    }
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    event.stopPropagation();
    const choices = enabledChoices(panel);
    if (!choices.length) return;
    const index = choices.indexOf(target);
    const next = event.key === "Home" ? 0 : event.key === "End" ? choices.length - 1
      : event.key === "ArrowDown" ? (index + 1) % choices.length
      : index <= 0 ? choices.length - 1 : index - 1;
    setBranch(null);
    choices[next]?.focus();
  };

  return (
    <div id={id} ref={ref} popover="manual" role={role} tabIndex={-1} aria-labelledby={labelledBy} aria-label={label}
      className={legacy ? `${legacyPanel} deziro-legacy-menu` : desktopSelect ? "deziro-desktop-select-popup" : "deziro-choice-popup"}
      style={recipePaint ? panelPaint : undefined} onKeyDown={onKeyDown}
      onContextMenu={legacy ? event => { event.preventDefault(); event.stopPropagation(); } : undefined}
      onClick={legacy ? event => event.stopPropagation() : undefined}
      onWheel={legacy ? event => event.stopPropagation() : undefined}>
      {options.map((option, index) => {
        const { id: value, label } = option;
        const hasMenu = role === "menu" && !!option.children;
        const expanded = hasMenu && branch?.id === value && !!children?.length;
        const itemClass = legacy ? [
          legacyItem, "deziro-legacy-menu-item",
          (focused === value || expanded) && `${legacyItem}--active`,
          hasMenu && "item-context-menu__item--has-submenu",
        ].filter(Boolean).join(" ") : desktopSelect ? "deziro-desktop-select-option" : "deziro-choice-item";
        return (
          <button key={value} id={id + "-item-" + index} data-choice={value} type="button"
            role={role === "menu" ? "menuitem" : "option"} disabled={unavailable(option, role)}
            aria-selected={role === "listbox" ? selected === value : undefined}
            aria-haspopup={hasMenu ? "menu" : undefined} aria-expanded={hasMenu ? expanded : undefined}
            aria-controls={expanded ? id + "-submenu" : undefined}
            tabIndex={-1} data-separator-before={option.separatorBefore || undefined} className={itemClass}
            style={recipePaint ? itemPaint : undefined}
            onFocus={legacy ? () => setFocused(value) : undefined}
            onBlur={legacy ? () => setFocused(null) : undefined}
            onPointerMove={role === "menu" ? event => {
              if (event.pointerType === "touch") return;
              event.currentTarget.focus({ preventScroll: true });
              expand(event.currentTarget, "pointer");
            } : undefined}
            onClick={event => {
              if (!expand(event.currentTarget, "selected")) {
                if (role !== "menu" || !option.keepOpen) closeAll(true);
                onPick(value);
              }
            }}>
            {legacy || option.icon ? <span className={legacy ? "item-context-menu__item-label" : "deziro-choice-label"}>
              {option.icon && <span className="deziro-choice-icon" aria-hidden="true">{option.icon}</span>}{label}
            </span> : label}
            {hasMenu && <span className={legacy ? "item-context-menu__item-arrow" : "deziro-submenu-arrow"}
              aria-hidden="true">{legacy ? "▶" : "›"}</span>}
          </button>
        );
      })}
      {branch && children?.length ? (
        <ChoicePopup key={branch.id} id={id + "-submenu"} labelledBy={branch.anchor.id} anchor={branch.anchor}
          role="menu" options={children} initial={branch.initial} closeAll={closeAll} onPick={onPick} legacy={legacy}
          closeLevel={() => { branch.anchor.focus({ preventScroll: true }); setBranch(null); }} />
      ) : null}
    </div>
  );
}

function ChoiceControl({
  label, options, disabled, role, selected, onPick, id: triggerId, appearance,
}: MenuProps & { role: "menu" | "listbox"; selected?: string; id?: string; appearance?: Appearance }) {
  const generatedId = useId();
  const id = triggerId ?? generatedId;
  const desktopSelect = role === "listbox" && appearance === "desktop";
  const [popup, setPopup] = useState<{ anchor: HTMLButtonElement; initial: Placement } | null>(null);
  const paint = useRecipeStyle("button");
  const disabledTrigger = disabled || !options.some(option => !unavailable(option, role));
  const open = popup !== null && !disabledTrigger;
  if (disabledTrigger && popup !== null) setPopup(null);
  const close = useCallback((restoreFocus: boolean) => {
    if (restoreFocus) popup?.anchor.focus();
    setPopup(null);
  }, [popup]);
  const labelShown = role === "listbox" ? options.find(option => option.id === selected)?.label ?? label : label;
  return (
    <>
      <button type="button" id={id} className={desktopSelect ? "deziro-desktop-select" : "deziro-button"}
        style={desktopSelect ? undefined : paint} disabled={disabledTrigger}
        aria-label={label} aria-haspopup={role} aria-expanded={open}
        aria-controls={open ? id + "-popup" : undefined}
        onClick={event => open ? close(true) : setPopup({ anchor: event.currentTarget, initial: "selected" })}
        onKeyDown={event => {
          if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
          event.preventDefault();
          if (!open) setPopup({ anchor: event.currentTarget, initial: event.key === "ArrowUp" ? "last" : "selected" });
        }}
      >
        {desktopSelect ? <><span>{labelShown}</span><span className="deziro-desktop-select-indicator" aria-hidden="true" /></> : labelShown}
      </button>
      {open && (
        <OverlayPortal>
          <ChoicePopup id={id + "-popup"} labelledBy={id} role={role} anchor={popup.anchor} options={options}
            selected={selected} initial={popup.initial} closeAll={close} onPick={onPick} desktopSelect={desktopSelect} />
        </OverlayPortal>
      )}
    </>
  );
}

export function Menu(props: MenuProps) {
  return <ChoiceControl {...props} role="menu" />;
}

export interface AnchoredMenuProps extends Omit<MenuProps, "disabled"> {
  id?: string;
  anchor: HTMLButtonElement;
  align?: "start" | "end";
  appearance?: Appearance;
  onDismiss: () => void;
}

/** A menu opened by a caller-rendered button. Place its popup in the trigger's theme scope. */
export function AnchoredMenu({ id, label, anchor, options, align, onDismiss, onPick, appearance }: AnchoredMenuProps) {
  const fallback = useId();
  return <OverlayPortal>
    <ChoicePopup id={id ?? fallback} label={label} labelledBy={anchor.id || undefined} anchor={anchor} role="menu"
      options={options} initial="selected" align={align} keepAnchor legacy={appearance === "desktop"}
      closeAll={restoreFocus => {
        if (restoreFocus) anchor.focus({ preventScroll: true });
        onDismiss();
      }} onPick={onPick} />
  </OverlayPortal>;
}

export interface ContextMenuProps extends Omit<MenuProps, "disabled"> {
  anchor: HTMLElement;
  /** Coordinates in the viewport. Omit for an invocation from the keyboard. */
  point?: Point;
  /** Use the desktop menu styles when migrating a window with global theme CSS. */
  appearance?: Appearance;
  onDismiss: () => void;
}

/** Mount within the invoking theme when the host opens its context menu. */
export function ContextMenu(props: ContextMenuProps) {
  return (
    <OverlayPortal>
      <ContextMenuLayer {...props} />
    </OverlayPortal>
  );
}

export function ContextMenuLayer({ label, options, anchor, point, appearance, onDismiss, onPick }: ContextMenuProps) {
  const id = useId();
  return <ChoicePopup id={id} label={label} role="menu" anchor={anchor} point={point} options={options}
    initial="selected" onPick={onPick} legacy={appearance === "desktop"} closeAll={restoreFocus => {
      if (restoreFocus) anchor.focus({ preventScroll: true });
      onDismiss();
    }} />;
}

export interface SelectProps extends Omit<MenuProps, "onPick" | "options"> {
  id?: string;
  appearance?: Appearance;
  options: readonly Choice[];
  value: string;
  onChange: (value: string) => void;
}

export function Select({ value, onChange, ...props }: SelectProps) {
  return <ChoiceControl {...props} selected={value} onPick={onChange} role="listbox" />;
}
