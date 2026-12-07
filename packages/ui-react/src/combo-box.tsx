import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import Select from "react-select";
import type { FilterOptionOption, SelectInstance, SingleValue } from "react-select";
import { FuzzyIndex } from "./fuzzy.js";
import { useOverlayHost } from "./theme.js";

export interface ComboBoxOption {
  value: string;
  label: string;
  disabled?: boolean;
  fontFamily?: string;
}

export interface ComboBoxProps {
  options: readonly ComboBoxOption[];
  value: string;
  label: string;
  onChange: (value: string) => void | Promise<void>;
  emptyMessage: string;
  width?: string;
  placeholder?: string;
  disabled?: boolean;
  busy?: boolean;
  keepFocusOnSelect?: boolean;
  id?: string;
  onActivate?: () => void;
  appearance?: "default" | "desktop";
}

export interface SelectInputProps extends Omit<ComboBoxProps, "label"> {
  label?: string;
  searchable: boolean;
  documentPortal?: boolean;
}

export function ComboBox(props: ComboBoxProps) {
  return <SelectInput {...props} searchable />;
}

export function SelectInput({
  options,
  value,
  label,
  onChange,
  width = "160px",
  placeholder,
  searchable,
  emptyMessage,
  disabled = false,
  busy = false,
  keepFocusOnSelect = false,
  id,
  onActivate,
  appearance,
  documentPortal,
}: SelectInputProps) {
  const selected = options.find((option) => option.value === value) ?? null;
  const control = useRef<SelectInstance<ComboBoxOption, false>>(null);
  const [open, setOpen] = useState(false);
  const menuOpen = open && !busy;
  const [anchor, setAnchor] = useState<HTMLDivElement | null>(null);
  const [portalLayer, setPortalLayer] = useState<HTMLDivElement | null>(null);
  const overlayHost = useOverlayHost();
  const dialog = anchor?.closest("dialog");
  const boundary = overlayHost && (!dialog || dialog.contains(overlayHost)) ? overlayHost : dialog;

  useLayoutEffect(() => {
    if (busy) setOpen(false);
  }, [busy]);

  useLayoutEffect(() => {
    if (!portalLayer || !menuOpen) return;
    portalLayer.showPopover?.();
    return () => portalLayer.hidePopover?.();
  }, [menuOpen, portalLayer]);

  useLayoutEffect(() => {
    if (!menuOpen) return;
    const frame = requestAnimationFrame(() => {
      if (control.current?.inputRef?.value) return;
      const list = control.current?.menuListRef;
      const choice = list?.querySelector('[role="option"][aria-selected="true"]');
      if (!list || !choice) return;
      const row = choice.getBoundingClientRect(), viewport = list.getBoundingClientRect();
      const zoom = list.offsetHeight > 0 ? viewport.height / list.offsetHeight : 1;
      if (!zoom) return;
      if (row.top < viewport.top) list.scrollTop += (row.top - viewport.top) / zoom;
      else if (row.bottom > viewport.bottom) list.scrollTop += (row.bottom - viewport.bottom) / zoom;
    });
    return () => cancelAnimationFrame(frame);
  }, [menuOpen]);

  const filterOption = useMemo(() => {
    if (!searchable) return undefined;
    let index: FuzzyIndex<ComboBoxOption> | undefined;
    let lastQuery = "";
    let matches = new Set<string>();
    return (option: FilterOptionOption<ComboBoxOption>, rawInput: string) => {
      const query = rawInput.trim();
      if (!query) return true;
      if (query !== lastQuery) {
        index ??= new FuzzyIndex([...options], {
          keys: [{ name: "label", weight: 2 }, { name: "value", weight: 1 }],
          threshold: 0.4,
          ignoreDiacritics: true,
          minMatchCharLength: 1,
        });
        matches = new Set(index.search(query, options.length).map(match => match.item.value));
        lastQuery = query;
      }
      return matches.has(option.value);
    };
  }, [searchable, options]);

  return (
    <div
      ref={setAnchor}
      className={appearance === "desktop" ? "settings-themed-select" : "deziro-combo-box"}
      aria-busy={busy || undefined}
      style={{ width, maxWidth: "100%", flex: "none" }}
      onMouseDown={onActivate}
      onFocus={onActivate}
    >
      <Select
        ref={control}
        aria-label={label}
        inputId={id}
        classNamePrefix={appearance === "desktop" ? "dezirclip-select" : "deziro-combo-box"}
        options={options}
        value={selected}
        placeholder={placeholder}
        isSearchable={searchable}
        isClearable={false}
        isDisabled={disabled}
        isLoading={busy}
        blurInputOnSelect={keepFocusOnSelect ? false : undefined}
        isOptionDisabled={(option) => !!option.disabled}
        noOptionsMessage={() => emptyMessage}
        menuPortalTarget={boundary ? portalLayer : documentPortal ? anchor?.ownerDocument.body : undefined}
        menuPosition="fixed"
        filterOption={filterOption}
        menuIsOpen={menuOpen}
        onMenuOpen={() => { if (!busy) setOpen(true); }}
        onMenuClose={() => setOpen(false)}
        onKeyDown={(event) => {
          if (event.key === "Enter" && !event.nativeEvent.isComposing && !disabled && !busy && !menuOpen) {
            event.preventDefault();
            control.current?.openMenu("first");
          }
        }}
        onChange={(option: SingleValue<ComboBoxOption>) => {
          if (!option || busy) return;
          void onChange(option.value);
        }}
        styles={{
          control: (base, state) => ({
            ...base,
            minHeight: "34px",
            width: "100%",
            borderRadius: "var(--select-control-radius, var(--deziro-radius, 0.5rem))",
            border: state.isFocused
              ? "var(--select-control-focus-border, 1px solid var(--deziro-focus, #1757c2))"
              : "var(--select-control-border, 1px solid var(--deziro-border, #85868a))",
            background: "var(--select-control-bg, var(--deziro-surface, #fff))",
            boxShadow: state.isFocused ? "var(--select-control-focus-shadow, none)" : "var(--select-control-shadow, none)",
            cursor: "pointer",
            fontSize: "12px"
          }),
          input: (base) => ({
            ...base,
            color: "var(--select-single-value-color, var(--deziro-text, #191b20))",
            caretColor: "var(--accent-color, var(--deziro-accent, #1757c2))"
          }),
          singleValue: (base, { data }) => ({
            ...base,
            ...(data.fontFamily ? { fontFamily: data.fontFamily } : {}),
            color: "var(--select-single-value-color, var(--deziro-text, #191b20))",
            fontWeight: 600
          }),
          placeholder: (base) => ({
            ...base,
            color: "var(--select-placeholder-color, var(--deziro-muted, #555862))",
            fontWeight: 500
          }),
          dropdownIndicator: (base) => ({
            ...base,
            color: "var(--select-indicator-color, var(--deziro-muted, #555862))",
            padding: "0 8px"
          }),
          indicatorSeparator: () => ({
            display: "none"
          }),
          menuPortal: (base) => ({
            ...base,
            zIndex: 99999,
            pointerEvents: "auto"
          }),
          menu: (base) => ({
            ...base,
            marginTop: "4px",
            borderRadius: "var(--deziro-radius, 10px)",
            overflow: "hidden",
            border: "var(--select-menu-border, 1px solid var(--deziro-border, #85868a))",
            background: "var(--select-menu-bg, var(--deziro-material-fallback, var(--deziro-popup, #fff)))",
            backdropFilter: "var(--deziro-backdrop-filter, none)",
            boxShadow: "var(--select-menu-shadow, none)"
          }),
          option: (base, state) => ({
            ...base,
            ...(state.data.fontFamily ? { fontFamily: state.data.fontFamily } : {}),
            fontSize: "12px",
            overflowWrap: "anywhere",
            cursor: "pointer",
            background: state.isSelected
              ? "var(--select-option-selected-bg, var(--deziro-selected, #dce8fb))"
              : state.isFocused
                ? "var(--select-option-focus-bg, var(--deziro-selected, #dce8fb))"
                : "transparent",
            color: state.isSelected
              ? "var(--select-option-selected-color, var(--deziro-text, #191b20))"
              : state.isFocused
                ? "var(--select-option-focus-color, var(--deziro-text, #191b20))"
                : "var(--select-option-color, var(--deziro-text, #191b20))"
          })
        }}
      />
      {boundary && createPortal(<div ref={setPortalLayer} popover="manual"
        style={{ position: "fixed", inset: 0, width: "100%", height: "100%", maxWidth: "none", maxHeight: "none",
          margin: 0, padding: 0, border: 0, background: "transparent", overflow: "visible", pointerEvents: "none" }} />,
      boundary)}
    </div>
  );
}
