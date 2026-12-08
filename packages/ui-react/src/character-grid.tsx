import { useEffect, useRef, useState, type ReactNode } from "react";
import { Button } from "./controls.js";

export type CharacterPreview =
  | { type: "sprite"; src: string; index: number; columns: number; rows: number }
  | { type: "font"; family: string }
  | { type: "code"; code: string };

export interface CharacterGroup {
  name: string;
  characters: readonly (string | { value: string; name: string })[];
}

export interface CharacterGridProps {
  groups: readonly CharacterGroup[];
  empty: ReactNode;
  onSelect: (value: string) => void;
  footer?: ReactNode;
  onLoadMore?: () => void;
  getPreview?: (value: string) => CharacterPreview | undefined;
  appearance?: "scoped" | "desktop";
}

export function CharacterGrid({ groups, empty, onSelect, footer, onLoadMore, getPreview,
  appearance = "scoped" }: CharacterGridProps) {
  const viewport = useRef<HTMLDivElement>(null);
  const [lastTile, setLastTile] = useState<HTMLButtonElement | null>(null);
  const lastGroup = groups.reduce((last, group, index) => group.characters.length ? index : last, -1);
  useEffect(() => {
    if (!onLoadMore || !lastTile || !viewport.current) return;
    let active = true;
    const observer = new IntersectionObserver(entries => {
      if (!active || !entries.some(entry => entry.isIntersecting)) return;
      active = false;
      observer.disconnect();
      onLoadMore();
    }, { root: viewport.current, rootMargin: "0px 0px 120px 0px" });
    observer.observe(lastTile);
    return () => {
      active = false;
      observer.disconnect();
    };
  }, [lastTile, onLoadMore]);

  const scoped = appearance === "scoped";
  const prefix = scoped ? "deziro-character" : "emoji";
  const Tile = scoped ? Button : "button";
  return <div className={`${prefix}-content`} ref={viewport}>
    {groups.map((group, groupIndex) => {
      const entries = group.characters.map(entry => {
        const value = typeof entry === "string" ? entry : entry.value;
        return { value, name: typeof entry === "string" ? undefined : entry.name, preview: getPreview?.(value) };
      });
      const gridClass = `${prefix}-grid`;
      const className = entries.some(entry => entry.preview?.type === "code")
        ? `${gridClass} ${gridClass}--descriptions`
        : gridClass;
      return <div key={group.name} className={`${prefix}-group`} role={scoped ? "group" : undefined}
        aria-label={scoped ? group.name : undefined}>
        <div className={`${prefix}-group-title`}>{group.name}</div>
        <div className={className}>
          {entries.map(({ value, name, preview }, index) => {
            const isLast = groupIndex === lastGroup && index === entries.length - 1;
            const description = preview?.type === "code" ? [name, preview.code].filter(Boolean).join(" · ") : name;
            return <Tile key={value} ref={onLoadMore && isLast ? setLastTile : undefined}
              type="button" className={`${prefix}-btn`} aria-label={value} aria-description={description}
              onClick={() => onSelect(value)} title={description ?? value}>
              <CharacterGlyph prefix={prefix} value={value} name={name} preview={preview} />
            </Tile>;
          })}
        </div>
      </div>;
    })}
    {lastGroup < 0 && <div className={`${prefix}-empty`}>{empty}</div>}
    {footer}
  </div>;
}

function CharacterGlyph({ prefix, value, name, preview }: {
  prefix: string; value: string; name?: string; preview?: CharacterPreview;
}) {
  if (preview?.type === "sprite") {
    const { src, index, columns, rows } = preview;
    const x = index % columns / Math.max(1, columns - 1) * 100;
    const y = Math.floor(index / columns) / Math.max(1, rows - 1) * 100;
    return <span className={`${prefix}-glyph-sprite`} aria-hidden="true" style={{
      backgroundImage: `url("${src}")`, backgroundSize: `${columns * 100}% ${rows * 100}%`, backgroundPosition: `${x}% ${y}%`,
    }} />;
  }
  if (preview?.type === "code") {
    return <span className={`${prefix}-glyph-description`} aria-hidden="true">
      <span>{preview.code}</span>{name && <span className={`${prefix}-glyph-name`}>{name}</span>}
    </span>;
  }
  return preview?.type === "font" ? <span style={{ fontFamily: preview.family }}>{value}</span> : value;
}
