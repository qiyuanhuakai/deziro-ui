import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import Select, { components } from "react-select";
import type { ControlProps, FilterOptionOption, MenuProps, OptionProps, SelectInstance, SingleValue, StylesConfig } from "react-select";
import { FuzzyIndex } from "./fuzzy.js";
import { useRecipeStyle } from "./recipe.js";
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
  invalid?: boolean;
  "aria-errormessage"?: string;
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
  invalid,
  "aria-errormessage": errorMessage,
  keepFocusOnSelect = false,
  id,
  onActivate,
  appearance,
  documentPortal,
}: SelectInputProps) {
  const desktop = appearance === "desktop";
  const selected = options.find((option) => option.value === value) ?? null;
  const control = useRef<SelectInstance<ComboBoxOption, false>>(null);
  const [open, setOpen] = useState(false);
  const menuOpen = open && !busy && !disabled;
  const [anchor, setAnchor] = useState<HTMLDivElement | null>(null);
  const [portalLayer, setPortalLayer] = useState<HTMLDivElement | null>(null);
  const overlayHost = useOverlayHost();
  const dialog = anchor?.closest("dialog");
  const boundary = overlayHost && (!dialog || dialog.contains(overlayHost)) ? overlayHost : dialog;

  useLayoutEffect(() => {
    if (busy || disabled) setOpen(false);
  }, [busy, disabled]);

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
      className={desktop ? "settings-themed-select" : "deziro-combo-box"}
      aria-busy={busy || undefined}
      style={{ width, maxWidth: "100%", flex: "none" }}
      onMouseDown={onActivate}
      onFocus={onActivate}
    >
      <Select
        ref={control}
        aria-label={label}
        aria-invalid={invalid}
        aria-errormessage={errorMessage}
        inputId={id}
        classNamePrefix={desktop ? "dezirclip-select" : "deziro-combo-box"}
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
        onMenuOpen={() => { if (!busy && !disabled) setOpen(true); }}
        onMenuClose={() => setOpen(false)}
        onKeyDown={(event) => {
          if (event.key === "Enter" && !event.nativeEvent.isComposing && !disabled && !busy && !menuOpen) {
            event.preventDefault();
            control.current?.openMenu("first");
          }
        }}
        onChange={(option: SingleValue<ComboBoxOption>) => {
          if (!option || busy || disabled || option.disabled) return;
          void onChange(option.value);
        }}
        unstyled={!desktop}
        components={desktop ? undefined : scopedComponents}
        classNames={desktop ? undefined : scopedClasses}
        styles={desktop ? desktopStyles : scopedStyles}
      />
      {boundary && createPortal(<div ref={setPortalLayer} popover="manual"
        style={{ position: "fixed", inset: 0, width: "100%", height: "100%", maxWidth: "none", maxHeight: "none",
          font: "inherit", letterSpacing: "inherit", color: "inherit",
          margin: 0, padding: 0, border: 0, background: "transparent", overflow: "visible", pointerEvents: "none" }} />,
      boundary)}
    </div>
  );
}

// Stable component identities preserve react-select's input, focus and IME
// session when a ThemeRoot changes while the list is open.
function ScopedControl(props: ControlProps<ComboBoxOption, false>) {
  const paint = useRecipeStyle("field");
  return <components.Control {...props} innerProps={{
    ...props.innerProps,
    "aria-invalid": props.selectProps["aria-invalid"],
    "aria-busy": props.selectProps.isLoading || undefined,
    style: { ...props.innerProps.style, ...paint },
  }} />;
}

function ScopedMenu(props: MenuProps<ComboBoxOption, false>) {
  const paint = useRecipeStyle("menu");
  return <components.Menu {...props} innerProps={{
    ...props.innerProps, style: { ...props.innerProps.style, ...paint },
  }} />;
}

function ScopedOption(props: OptionProps<ComboBoxOption, false>) {
  const paint = useRecipeStyle("menuItem");
  return <components.Option {...props} innerProps={{
    ...props.innerProps, style: { ...props.innerProps.style, ...paint, fontFamily: props.data.fontFamily },
  }} />;
}

const scopedComponents = { Control: ScopedControl, Menu: ScopedMenu, Option: ScopedOption, IndicatorSeparator: null };
const scopedClasses = {
  control: () => "deziro-field-input",
  option: () => "deziro-choice-item",
};

// The library's field and menu classes own paint and metrics. Retain only
// react-select's positioning, measurement and input layout.
const scopedStyles: StylesConfig<ComboBoxOption, false> = {
  control: () => ({
    display: "flex", alignItems: "center", position: "relative",
    gap: "var(--deziro-field-gap, 0.35rem)", cursor: "pointer",
  }),
  singleValue: (base, { data }) => ({ ...base, fontFamily: data.fontFamily }),
  placeholder: base => ({ ...base, color: "var(--deziro-muted, #555862)" }),
  // Keep a disabled input in the accessibility tree. The native disabled
  // attribute handles keyboard and pointer interaction.
  input: base => ({ ...base, visibility: "visible", color: "inherit", "& input": { letterSpacing: "inherit" }, caretColor: "var(--deziro-accent, #1757c2)" }),
  dropdownIndicator: base => ({ ...base, color: "currentColor", svg: { width: "1em", height: "1em" } }),
  menuPortal: base => ({ ...base, zIndex: 1, pointerEvents: "auto" }),
  menu: base => ({ ...base, marginBlock: "0.25rem", overflow: "hidden" }),
  option: () => ({ display: "flex", alignItems: "center", userSelect: "none" }),
  noOptionsMessage: base => ({ ...base, padding: "var(--deziro-control-padding, 0.75rem)" }),
};

const desktopStyles: StylesConfig<ComboBoxOption, false> = {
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
};
