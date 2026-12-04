import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import Select from "react-select";
import type { FilterOptionOption, SelectInstance, SingleValue } from "react-select";
import { FuzzyIndex } from "../fuzzy";
import { useOverlayHost } from "../theme.js";

export interface ThemedSelectOption {
  value: string;
  label: string;
  disabled?: boolean;
  fontFamily?: string;
}

export interface ThemedSelectProps {
  options: ThemedSelectOption[];
  value: string;
  onChange: (value: string) => void | Promise<void>;
  width?: string;
  placeholder?: string;
  searchable?: boolean;
  noOptionsMessage?: string;
  isDisabled?: boolean;
  inputId?: string;
  ariaLabel?: string;
  onActivate?: () => void;
}

const ThemedSelect = ({
  options,
  value,
  onChange,
  width = "160px",
  placeholder,
  searchable = false,
  noOptionsMessage,
  isDisabled = false,
  inputId,
  ariaLabel,
  onActivate,
}: ThemedSelectProps) => {
  const selected = options.find((option) => option.value === value) ?? null;
  const control = useRef<SelectInstance<ThemedSelectOption, false>>(null);
  const [menuOpen, setMenuOpen] = useState(false);
  const [anchor, setAnchor] = useState<HTMLDivElement | null>(null);
  const [portalLayer, setPortalLayer] = useState<HTMLDivElement | null>(null);
  const overlayHost = useOverlayHost();
  const dialog = anchor?.closest("dialog");
  const boundary = overlayHost && (!dialog || dialog.contains(overlayHost)) ? overlayHost : dialog;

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
      if (row.top < viewport.top) list.scrollTop += row.top - viewport.top;
      else if (row.bottom > viewport.bottom) list.scrollTop += row.bottom - viewport.bottom;
    });
    return () => cancelAnimationFrame(frame);
  }, [menuOpen]);

  const index = useMemo(
    () =>
      new FuzzyIndex(options, {
        keys: [
          { name: "label", weight: 2 },
          { name: "value", weight: 1 }
        ],
        threshold: 0.4,
        ignoreDiacritics: true,
        minMatchCharLength: 1
      }),
    [options]
  );

  const allowCacheRef = useRef<{ input: string; index: FuzzyIndex<ThemedSelectOption>; values: Set<string> } | null>(null);

  const filterOption = useMemo(
    () =>
      searchable
        ? (option: FilterOptionOption<ThemedSelectOption>, rawInput: string) => {
            const input = rawInput ?? "";
            if (!input) return true;
            const cached = allowCacheRef.current;
            if (cached?.index === index && cached.input === input) return cached.values.has(option.value);
            const values = new Set(index.search(input, options.length).map(match => match.item.value));
            allowCacheRef.current = { input, index, values };
            return values.has(option.value);
          }
        : undefined,
    [searchable, index, options]
  );

  return (
    <div
      ref={setAnchor}
      className="settings-themed-select"
      style={{ width }}
      onMouseDown={onActivate}
      onFocus={onActivate}
    >
      <Select
        ref={control}
        aria-label={ariaLabel}
        inputId={inputId}
        classNamePrefix="dezirclip-select"
        options={options}
        value={selected}
        placeholder={placeholder}
        isSearchable={searchable}
        isClearable={false}
        isDisabled={isDisabled}
        isOptionDisabled={(option) => !!option.disabled}
        noOptionsMessage={() => noOptionsMessage ?? "无匹配项"}
        menuPortalTarget={boundary ? portalLayer : anchor?.ownerDocument.body}
        menuPosition="fixed"
        filterOption={filterOption}
        onMenuOpen={() => setMenuOpen(true)}
        onMenuClose={() => setMenuOpen(false)}
        onKeyDown={(event) => {
          if (event.key === "Enter" && !event.nativeEvent.isComposing && !isDisabled && !menuOpen) {
            event.preventDefault();
            control.current?.openMenu("first");
          }
        }}
        onChange={(option: SingleValue<ThemedSelectOption>) => {
          if (!option) return;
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
};

export default ThemedSelect;
