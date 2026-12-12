import type { ReactNode } from "react";
import { Search } from "lucide-react";
import { CharacterGrid, type CharacterGridProps } from "../../src/character-grid.js";
import { TabsView, type TabsProps } from "../../src/sections.js";
import { SearchField } from "../../src/search.js";

export type EmojiTab = "emoji" | "symbols" | "favorites";

export type { CharacterPreview } from "../../src/character-grid.js";

export function CharacterPanel({ children }: { children: ReactNode }) {
  return <div className="emoji-panel">{children}</div>;
}

export function CharacterSearch({ label, value, onChange, scoped = false }: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  scoped?: boolean;
}) {
  if (scoped) {
    return <SearchField className="emoji-search deziro-search-field" inputRole="searchbox"
      label={label} query={value} onQueryChange={onChange} />;
  }
  return <div className="emoji-search">
    <Search className="search-icon" size={14} aria-hidden="true" />
    <input className="search-input" type="text" role="searchbox" value={value}
      aria-label={label} placeholder={label} onChange={event => onChange(event.currentTarget.value)} />
  </div>;
}

export function EmojiTabs({ active, labels, onChange }: {
  active: EmojiTab;
  labels: Record<"emoji" | "favorites", string> & Partial<Record<"symbols", string>>;
  onChange: (tab: EmojiTab) => void;
}) {
  const tabs: EmojiTab[] = labels.symbols ? ["emoji", "symbols", "favorites"] : ["emoji", "favorites"];
  return <div className="emoji-tabs">
    {tabs.map(tab => <button key={tab} type="button" aria-pressed={active === tab}
      className={`btn-icon emoji-tab${active === tab ? " active" : ""}`} onClick={() => onChange(tab)}>
      {labels[tab]}
    </button>)}
  </div>;
}

export function CharacterTabs(props: Omit<TabsProps<EmojiTab>, "orientation" | "focusPanel">) {
  return <TabsView {...props} listClassName="emoji-tabs" panelClassName="emoji-tab-panel" focusPanel={false}
    renderTab={({ key, ...button }, selected) =>
      <button key={key} {...button} className={`btn-icon emoji-tab${selected ? " active" : ""}`} />}
  />;
}

export function EmojiGrid({ groups, ...props }: Omit<CharacterGridProps, "groups" | "appearance" | "empty"> & {
  groups: readonly { name: string; emojis: readonly (string | { value: string; name: string })[] }[];
  empty: string;
}) {
  return <CharacterGrid {...props} appearance="desktop"
    groups={groups.map(({ name, emojis }) => ({ name, characters: emojis }))} />;
}
