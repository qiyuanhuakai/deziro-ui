import type { ReactNode, RefObject } from "react";
import { FilterGroup, SearchField, type SearchSuggestionHandle } from "../../src/search.js";

export type TagFilterHandle = SearchSuggestionHandle;


export interface HeaderTagFilter {
  ref: RefObject<TagFilterHandle | null>;
  id: string;
  query: string;
  isComposing: boolean;
  inputRef: RefObject<HTMLInputElement | null>;
  onClose: () => void;
  onSelect: (tag: string) => void;
}

export interface ClipboardSearchProps {
  t: (key: string) => string;
  onActivate?: () => void;
  renderTagFilter?: (props: HeaderTagFilter) => ReactNode;
  contentTypes: readonly { id: string; label: string }[];
  search: string;
  setSearch: (val: string) => void;
  isComposing: boolean;
  setIsComposing: (val: boolean) => void;
  searchInputRef: RefObject<HTMLInputElement | null>;
  showTagFilter: boolean;
  setShowTagFilter: (val: boolean) => void;
  searchIsFocused: boolean;
  setSearchIsFocused: (val: boolean) => void;
  setEditingTagsId: (val: number | null) => void;
  typeFilter: string | null;
  setTypeFilter: (val: string | null) => void;
}

/** @deprecated Compose SearchField and FilterGroup from the patterns entry point. */
export function ClipboardSearch({
  t, onActivate, renderTagFilter, contentTypes, search, setSearch, isComposing, setIsComposing,
  searchInputRef, showTagFilter, setShowTagFilter, searchIsFocused, setSearchIsFocused,
  setEditingTagsId, typeFilter, setTypeFilter,
}: ClipboardSearchProps) {
  return <div className="search-container" data-clipboard-search>
    <SearchField label={t("search_placeholder")} query={search} onQueryChange={setSearch}
      inputRef={searchInputRef} onActivate={onActivate} onInteract={() => setEditingTagsId(null)}
      onCompositionChange={setIsComposing} className="clipboard-search-field"
      inputClassName="search-input" iconClassName="search-icon"
      suggestions={{
        open: showTagFilter && searchIsFocused,
        onOpenChange: setShowTagFilter,
        onFocusChange: setSearchIsFocused,
        pending: id => <div className="dc-tag-filter-picker" id={id} role="listbox" aria-label={t("tags")}>
          <div className="dc-tag-filter-empty">{t("common_loading")}</div>
        </div>,
        render: renderTagFilter && (({ id, ref, inputRef, close }) => renderTagFilter({
          ref, id, query: search, isComposing, inputRef, onClose: close,
          onSelect: tag => { setSearch("tag:" + tag); setShowTagFilter(false); },
        })),
      }} />
    <FilterGroup options={contentTypes} selected={typeFilter} onSelectionChange={setTypeFilter}
      className="hide-scrollbar clipboard-search-types" buttonClassName="btn-icon" />
  </div>;
}
