import { useCallback, useEffect, useMemo, useRef, type Key, type ReactNode, type Ref } from "react";
import { Virtuoso, type Components, type ListRange, type VirtuosoHandle, type VirtuosoProps } from "react-virtuoso";
import { createScrollCoalescer } from "./scroll-coalesce.js";

export type VirtualListHandle = VirtuosoHandle;

export interface VirtualListPage {
  /** Opaque identity for the next page of the current collection. */
  key: string | number;
  phase: "ready" | "loading" | "failed";
  onRequest(): void | Promise<void>;
}

export interface VirtualListContext<Context> {
  layout: Context | undefined;
  page: VirtualListPage | undefined;
  renderStatus?: (phase: VirtualListPage["phase"], retry: () => void) => ReactNode;
  retry(): void;
}

export interface VirtualListProps<Row, Context = undefined> {
  ref?: Ref<VirtualListHandle>;
  label?: string;
  className?: string;
  items: readonly Row[];
  itemKey(item: Row): Key;
  renderItem(item: Row, index: number): ReactNode;
  layout?: Context;
  components?: Components<Row, VirtualListContext<Context>>;
  overscan?: VirtuosoProps<Row, Context>["overscan"];
  increaseViewportBy?: VirtuosoProps<Row, Context>["increaseViewportBy"];
  page?: VirtualListPage;
  renderStatus?: (phase: VirtualListPage["phase"], retry: () => void) => ReactNode;
  onRangeChange?: (range: ListRange) => void;
  onScroll?: (offset: number) => void;
  onScrollFrame?: (offset: number) => void;
  /** Unfiltered end notification for compatibility consumers. */
  onEndReached?: (index: number) => void;
}

function PageStatus<Context>({ context }: { context?: VirtualListContext<Context> }) {
  if (!context?.page) return null;
  const { page: { phase }, renderStatus, retry } = context;
  if (renderStatus) return renderStatus(phase, retry);
  return <div className="deziro-virtual-list-status">
    <span role="status">{phase === "failed" ? "Could not load more." : phase === "loading" ? "Loading…" : "Load more…"}</span>
    {phase === "failed" && <button className="deziro-button" type="button" onClick={retry}>Retry</button>}
  </div>;
}

/**
 * A bounded viewport for caller-owned items. Selection is independent of
 * viewport movement. The caller may use the handle to reveal a chosen row.
 */
export function VirtualList<Row, Context = undefined>({
  ref, label, className, items, itemKey, renderItem, layout, components, overscan = 0, increaseViewportBy = 0,
  page, renderStatus, onRangeChange, onScroll, onScrollFrame, onEndReached,
}: VirtualListProps<Row, Context>) {
  const wrapper = useRef<HTMLDivElement>(null);
  const lastRange = useRef<ListRange | null>(null);
  const requested = useRef<VirtualListPage["key"] | null>(null);
  const retrying = useRef<VirtualListPage["key"] | null>(null);

  const demand = useCallback((last: number) => {
    if (!page || page.phase !== "ready" || items.length === 0 || last < items.length - 1 ||
        requested.current === page.key) return;
    requested.current = page.key;
    Promise.resolve(page.onRequest()).catch(() => undefined);
  }, [items.length, page]);

  useEffect(() => {
    if (!page) requested.current = null;
    if (lastRange.current) demand(lastRange.current.endIndex);
  }, [demand, page]);

  const retry = useCallback(() => {
    if (!page || page.phase !== "failed" || retrying.current === page.key) return;
    retrying.current = page.key;
    requested.current = page.key;
    const release = () => {
      if (retrying.current === page.key) retrying.current = null;
    };
    try {
      Promise.resolve(page.onRequest()).then(release, release);
    } catch (error) {
      release();
      throw error;
    }
  }, [page]);

  useEffect(() => {
    if (!onScroll && !onScrollFrame) return;
    const scroller = wrapper.current?.querySelector<HTMLElement>('[data-testid="virtuoso-scroller"]');
    if (!scroller) return;
    const coalescer = createScrollCoalescer(offset => onScroll?.(offset), offset => onScrollFrame?.(offset));
    coalescer.attach(scroller);
    return () => coalescer.detach();
  }, [onScroll, onScrollFrame]);

  const render = useCallback((index: number, item: Row) => renderItem(item, index), [renderItem]);
  const key = useCallback((_index: number, item: Row) => itemKey(item), [itemKey]);
  const rangeChanged = useCallback((range: ListRange) => {
    lastRange.current = range;
    onRangeChange?.(range);
    demand(range.endIndex);
  }, [demand, onRangeChange]);
  const endReached = useCallback((index: number) => {
    onEndReached?.(index);
    demand(index);
  }, [demand, onEndReached]);
  const slots = useMemo(() => ({ Footer: PageStatus, ...components }), [components]);
  const context = useMemo(() => ({ layout, page, renderStatus, retry }), [layout, page, renderStatus, retry]);

  return <div ref={wrapper} role={label ? "region" : undefined} aria-label={label} className={className}
    style={{ height: "100%", width: "100%" }}>
    <Virtuoso ref={ref} data={items} computeItemKey={key} itemContent={render} components={slots} context={context}
      style={{ height: "100%" }} endReached={endReached} rangeChanged={rangeChanged}
      increaseViewportBy={increaseViewportBy} overscan={overscan} />
  </div>;
}
