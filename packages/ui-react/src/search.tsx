import { Suspense, useEffect, useId, useRef, type KeyboardEvent, type ReactNode, type RefObject } from "react";
import { Search } from "lucide-react";
import { Button } from "./controls.js";
import { useRecipeStyle } from "./recipe.js";

export interface SearchSuggestionHandle {
  handleInputKeyDown: (event: KeyboardEvent<HTMLInputElement>) => void;
}

export interface SearchSuggestionSlot {
  id: string;
  ref: RefObject<SearchSuggestionHandle | null>;
  inputRef: RefObject<HTMLInputElement | null>;
  close: () => void;
}

export interface SearchFieldProps {
  label: string;
  placeholder?: string;
  query: string;
  onQueryChange: (query: string) => void;
  inputRef?: RefObject<HTMLInputElement | null>;
  onActivate?: () => void;
  onInteract?: () => void;
  onCompositionChange?: (composing: boolean) => void;
  suggestions?: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    onFocusChange?: (focused: boolean) => void;
    pending?: (id: string) => ReactNode;
    render?: (slot: SearchSuggestionSlot) => ReactNode;
  };
  className?: string;
  inputClassName?: string;
  iconClassName?: string;
  inputRole?: "searchbox" | "textbox";
}

export function SearchField({ label, placeholder = label, query, onQueryChange, inputRef, onActivate,
  onInteract, onCompositionChange, suggestions, className = "deziro-search-field",
  inputClassName = "deziro-field-input deziro-search-input", iconClassName = "deziro-search-icon", inputRole,
}: SearchFieldProps) {
  const paint = useRecipeStyle("field");
  const localInput = useRef<HTMLInputElement>(null);
  const field = useRef<HTMLDivElement>(null);
  const input = inputRef ?? localInput;
  const popup = useRef<SearchSuggestionHandle>(null);
  const composing = useRef(false);
  const id = useId();
  const blur = useRef<ReturnType<typeof setTimeout> | null>(null);
  const hasPopup = Boolean(suggestions?.render);
  const open = hasPopup && suggestions?.open === true;
  useEffect(() => () => { if (blur.current !== null) clearTimeout(blur.current); }, []);

  const close = () => {
    suggestions?.onOpenChange(false);
    if (input.current?.ownerDocument.activeElement !== input.current) suggestions?.onFocusChange?.(false);
  };
  return <div className={className} ref={field}>
    <Search size={14} className={iconClassName} aria-hidden="true" />
    <input ref={input} type="text" className={`${inputClassName}${open ? " dropdown-open" : ""}`} style={paint}
      placeholder={placeholder} aria-label={label} value={query}
      role={hasPopup ? "combobox" : inputRole} aria-autocomplete={hasPopup ? "list" : undefined}
      aria-expanded={hasPopup ? open : undefined} aria-controls={open ? id : undefined}
      onKeyDown={event => {
        if (composing.current || event.nativeEvent.isComposing || event.nativeEvent.keyCode === 229) return;
        if (popup.current) popup.current.handleInputKeyDown(event);
        else if (open && ["ArrowDown", "ArrowUp", "Enter", "Escape"].includes(event.key)) {
          event.preventDefault();
          event.stopPropagation();
          if (event.key === "Escape") suggestions?.onOpenChange(false);
        }
      }}
      onCompositionStart={() => {
        composing.current = true;
        onCompositionChange?.(true);
      }}
      onCompositionEnd={event => {
        composing.current = false;
        onCompositionChange?.(false);
        onQueryChange(event.currentTarget.value);
      }}
      onChange={event => onQueryChange(event.currentTarget.value)}
      onMouseDown={onActivate}
      onClick={() => { suggestions?.onOpenChange(true); onInteract?.(); }}
      onFocus={() => {
        if (blur.current !== null) { clearTimeout(blur.current); blur.current = null; }
        onActivate?.();
        suggestions?.onOpenChange(true);
        suggestions?.onFocusChange?.(true);
        onInteract?.();
      }}
      onBlur={() => {
        composing.current = false;
        onCompositionChange?.(false);
        if (!suggestions) return;
        blur.current = setTimeout(() => {
          blur.current = null;
          const root = field.current;
          if (root?.contains(root.ownerDocument.activeElement)) return;
          suggestions.onOpenChange(false);
          suggestions.onFocusChange?.(false);
        }, 200);
      }} />
    {open && suggestions && <Suspense fallback={suggestions.pending?.(id)}>
      {suggestions.render?.({ id, ref: popup, inputRef: input, close })}
    </Suspense>}
  </div>;
}

export interface FilterGroupProps {
  label?: string;
  options: readonly { id: string; label: string }[];
  selected: string | null;
  onSelectionChange: (selected: string | null) => void;
  className?: string;
  buttonClassName?: string;
}

export function FilterGroup({ label, options, selected, onSelectionChange,
  className = "deziro-filter-group", buttonClassName }: FilterGroupProps) {
  return <div className={className} role={label ? "group" : undefined} aria-label={label}
    onWheel={event => { if (event.deltaY !== 0) event.currentTarget.scrollLeft += event.deltaY; }}>
    {options.map(option => {
      const pressed = option.id === selected;
      const props = { "aria-pressed": pressed, title: option.label, onClick: () => onSelectionChange(pressed ? null : option.id) };
      return buttonClassName
        ? <button key={option.id} type="button" className={`${buttonClassName}${pressed ? " active" : ""}`} {...props}>{option.label}</button>
        : <Button key={option.id} tone={pressed ? "primary" : "default"} {...props}>{option.label}</Button>;
    })}
  </div>;
}
