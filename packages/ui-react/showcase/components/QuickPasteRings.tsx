import { RadialMenu, type RadialDock, type RadialItem } from "../../src/radial-menu.js";
import "../styles/components/quick-paste-rings.css";

export type QuickPasteDock = RadialDock;

interface RingItem extends Omit<RadialItem, "onPointerEnter" | "onPointerMove"> {
    onHighlight?: () => void;
}

interface QuickPasteRingsProps {
    dock: QuickPasteDock;
    categories: RingItem[];
    entries: RingItem[];
    categoryLabel: string;
    entryLabel: string;
    entrySlots: number;
}

export function QuickPasteRings({ dock, categories, entries, categoryLabel, entryLabel, entrySlots }: QuickPasteRingsProps) {
    const adapt = (items: RingItem[]) => items.map(({ onHighlight, ...item }) => ({ ...item, onPointerEnter: onHighlight }));
    return <RadialMenu dock={dock}
        inner={{ label: categoryLabel, items: adapt(categories) }}
        outer={{ label: entryLabel, items: adapt(entries), slots: entrySlots }}
        classNames={{
            root: "quick-paste-ring" + (dock ? " quick-paste-ring--" + dock : ""),
            inner: "quick-paste-ring__category",
            outer: "quick-paste-ring__entry",
            label: "quick-paste-ring__label",
            empty: "quick-paste-ring__empty-sector",
        }} />;
}
