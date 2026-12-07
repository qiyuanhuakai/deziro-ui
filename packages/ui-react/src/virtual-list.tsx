import { Component, useCallback, useEffect, useImperativeHandle, useMemo, useRef, type Key, type ReactNode, type Ref, type RefObject } from "react";
import { Virtuoso, type Components, type ListRange, type VirtuosoHandle, type VirtuosoProps } from "react-virtuoso";
import { createScrollCoalescer } from "./scroll-coalesce.js";
import { useThemeLayout } from "./theme.js";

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
  /** Change when caller-owned styling changes row geometry. Scoped theme changes are detected automatically. */
  layoutKey?: string | number;
  /** Set false when an ancestor hides the mounted viewport. */
  visible?: boolean;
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

interface ReadingPositionProps<Row> {
  scroller: RefObject<HTMLElement | null>;
  viewport: RefObject<VirtualListHandle | null>;
  themeLayout: string;
  layoutKey: VirtualListProps<unknown>["layoutKey"];
  visible: boolean;
  items: readonly Row[];
  itemKey(item: Row): Key;
  children: ReactNode;
}

interface ReadingPosition {
  index: number;
  key: Key;
  fraction: number;
}

// Read the old row before React applies the new scope styles. Only rendered
// rows are visited, and ordinary scrolling does not take snapshots.
class KeepReadingPosition<Row> extends Component<ReadingPositionProps<Row>, object, ReadingPosition | null> {
  private cancelRestore?: () => void;
  private restoringAnchor: ReadingPosition | null = null;
  private hiddenAnchor: ReadingPosition | null = null;

  getSnapshotBeforeUpdate(previous: ReadingPositionProps<Row>): ReadingPosition | null {
    if (!previous.visible || (this.props.visible && previous.themeLayout === this.props.themeLayout &&
      previous.layoutKey === this.props.layoutKey)) return null;
    if (this.restoringAnchor) return this.restoringAnchor;
    const scroller = this.props.scroller.current;
    if (!scroller?.scrollTop) return null;
    const top = scroller.getBoundingClientRect().top + scroller.clientTop;
    for (const row of this.rows(scroller)) {
      const bounds = row.getBoundingClientRect();
      if (bounds.bottom > top && bounds.height > 0) {
        const index = Number(row.dataset.itemIndex);
        if (!Number.isInteger(index) || index < 0 || index >= previous.items.length) return null;
        return { index, key: previous.itemKey(previous.items[index]),
          fraction: Math.max(0, (top - bounds.top) / bounds.height) };
      }
    }
    return null;
  }

  componentDidUpdate(previous: ReadingPositionProps<Row>, _state: object, snapshot: ReadingPosition | null) {
    if (!this.props.visible) {
      if (previous.visible) this.hiddenAnchor = snapshot;
      this.cancelRestore?.();
      return;
    }
    const anchor = previous.visible ? snapshot : this.hiddenAnchor;
    this.hiddenAnchor = null;
    const scroller = this.props.scroller.current;
    if (!anchor || !scroller) return;
    this.cancelRestore?.();
    const view = scroller.ownerDocument.defaultView;
    if (!this.props.items.length || !view) return;
    const inputEvents = ["wheel", "pointerdown", "keydown"] as const;
    const started = view.performance.now();
    let lastChange = started;
    let lastOffset = scroller.scrollTop;
    let nextSeek = started;
    let indexedItems: readonly Row[] | undefined;
    let indexedItemKey: typeof this.props.itemKey | undefined;
    let index = -1;
    let frame: number;
    const cancel = () => {
      view.cancelAnimationFrame(frame);
      for (const event of inputEvents) scroller.removeEventListener(event, cancel, true);
      this.restoringAnchor = null;
      this.cancelRestore = undefined;
    };
    // ResizeObserver and Virtuoso can move the range again after an initial
    // correction. Keep the anchor until the viewport settles or input takes over.
    const restore = (now: number) => {
      if (now - started >= 400 || !scroller.isConnected) {
        cancel();
        return;
      }
      if (lastOffset !== scroller.scrollTop) lastChange = now;
      const { items, itemKey } = this.props;
      if (items !== indexedItems || itemKey !== indexedItemKey) {
        indexedItems = items;
        indexedItemKey = itemKey;
        const currentIndex = anchor.index < items.length && itemKey(items[anchor.index]) === anchor.key
          ? anchor.index : items.findIndex(item => itemKey(item) === anchor.key);
        index = currentIndex >= 0 ? currentIndex : Math.min(anchor.index, items.length - 1);
      }
      if (index < 0) {
        cancel();
        return;
      }
      const row = this.rows(scroller, index)[0];
      if (row) {
        const bounds = row.getBoundingClientRect();
        const top = scroller.getBoundingClientRect().top + scroller.clientTop;
        const adjustment = bounds.top + bounds.height * anchor.fraction - top;
        if (bounds.height > 0 && Math.abs(adjustment) >= 1) {
          scroller.scrollTop += adjustment;
          lastChange = now;
        }
      } else if (now >= nextSeek) {
        this.props.viewport.current?.scrollToIndex({ index, align: "start" });
        nextSeek = now + 50;
        lastChange = now;
      }
      lastOffset = scroller.scrollTop;
      if (now - lastChange < 120) frame = view.requestAnimationFrame(restore);
      else cancel();
    };
    this.restoringAnchor = anchor;
    frame = view.requestAnimationFrame(restore);
    for (const event of inputEvents) scroller.addEventListener(event, cancel, { passive: true, capture: true });
    this.cancelRestore = cancel;
  }

  componentWillUnmount() {
    this.cancelRestoration();
  }

  cancelRestoration() {
    this.cancelRestore?.();
  }

  private rows(scroller: HTMLElement, index?: number) {
    const item = index === undefined ? "[data-item-index]" : `[data-item-index="${index}"]`;
    return Array.from(scroller.querySelectorAll<HTMLElement>(`${item}[data-known-size]`))
      .filter(row => row.closest("[data-virtuoso-scroller]") === scroller);
  }

  render() {
    return this.props.children;
  }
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
  ref, label, className, items, itemKey, renderItem, layout, layoutKey, visible = true, components,
  overscan = 0, increaseViewportBy = 0,
  page, renderStatus, onRangeChange, onScroll, onScrollFrame, onEndReached,
}: VirtualListProps<Row, Context>) {
  const wrapper = useRef<HTMLDivElement>(null);
  const scrollerRef = useRef<HTMLElement>(null);
  const viewport = useRef<VirtualListHandle>(null);
  const readingPosition = useRef<KeepReadingPosition<Row>>(null);
  useImperativeHandle(ref, () => {
    const scroll = (action: (handle: VirtualListHandle) => void) => {
      readingPosition.current?.cancelRestoration();
      if (viewport.current) action(viewport.current);
    };
    return {
      autoscrollToBottom: () => scroll(handle => handle.autoscrollToBottom()),
      getState: receive => viewport.current?.getState(receive),
      scrollBy: location => scroll(handle => handle.scrollBy(location)),
      scrollIntoView: location => scroll(handle => handle.scrollIntoView(location)),
      scrollTo: location => scroll(handle => handle.scrollTo(location)),
      scrollToIndex: location => scroll(handle => handle.scrollToIndex(location)),
    };
  }, []);
  const themeLayout = useThemeLayout();
  const bindScroller = useCallback((scroller: HTMLElement | Window | null) => {
    scrollerRef.current = scroller && "scrollTop" in scroller ? scroller : null;
  }, []);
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
    <KeepReadingPosition ref={readingPosition} scroller={scrollerRef} viewport={viewport} themeLayout={themeLayout} layoutKey={layoutKey}
      visible={visible} items={items} itemKey={itemKey}>
      <Virtuoso ref={viewport} data={items} computeItemKey={key} itemContent={render} components={slots} context={context}
        style={{ height: "100%" }} endReached={endReached} rangeChanged={rangeChanged} scrollerRef={bindScroller}
        increaseViewportBy={increaseViewportBy} overscan={overscan} />
    </KeepReadingPosition>
  </div>;
}
