import React, { useRef, useImperativeHandle, useCallback, useMemo } from 'react';
import type { ListProps, ListRange, VirtuosoHandle } from 'react-virtuoso';
import { Reorder } from "framer-motion";
import { VirtualList, type VirtualListContext, type VirtualListPage } from "../../src/virtual-list.js";
export interface VirtualClipboardListProps<Row extends { id: number }> {
    pinnedIds: number[];
    onReorder: (ids: number[]) => void;
    draggingPinned: boolean;
    items: Row[];
    renderItem: (item: Row, index: number, isFirst: boolean) => React.ReactNode;
    onLoadMore?: () => void;
    hasMore: boolean;
    isLoading: boolean;
    page?: VirtualListPage;
    selectedIndex: number;
    isKeyboardMode: boolean;
    onScroll?: (offset: number) => void;
    onScrollFrame?: (offset: number) => void;
    compactMode: boolean;
}

export interface VirtualClipboardListHandle {
    scrollToItem: (index: number) => void;
    scrollToTop: () => void;
    resetAfterIndex: (index: number) => void;
}

type VirtuosoListContext = {
    pinnedIds: number[];
    onReorder: (ids: number[]) => void;
    draggingPinned: boolean;
    hasMore: boolean;
    isLoading: boolean;
};

const SortableList = React.forwardRef<HTMLDivElement, ListProps & { context?: VirtualListContext<VirtuosoListContext> }>(
    ({ context, style, children, ...props }, ref) => (
        <Reorder.Group as="div" ref={ref} axis="y" values={context?.layout?.pinnedIds ?? []}
            onReorder={ids => context?.layout?.onReorder(ids)} style={style} {...props}
            className={context?.layout?.draggingPinned ? "pinned-reorder dragging" : "pinned-reorder"}>
            {children}
        </Reorder.Group>
    )
);

const ListFooter = ({ context }: { context?: VirtualListContext<VirtuosoListContext> }) => {
    if (!context?.layout) return null;
    const { isLoading, hasMore } = context.layout;
    if (!isLoading && !hasMore) return null;

    return (
        <div style={{
            padding: '20px',
            textAlign: 'center',
            opacity: 0.6,
            fontSize: '12px',
            color: 'var(--text-secondary)'
        }}>
            {isLoading ? '加载中...' : '加载更多...'}
        </div>
    );
};

const slots = { List: SortableList, Footer: ListFooter };
const rowKey = (item: { id: number }) => item.id;

export function VirtualClipboardList<Row extends { id: number }>(
    { ref, ...props }: VirtualClipboardListProps<Row> & { ref?: React.Ref<VirtualClipboardListHandle> },
) {
    const {
        items,
        renderItem,
        onLoadMore,
        hasMore,
        isLoading,
        page,
        selectedIndex,
        isKeyboardMode,
        onScroll,
        onScrollFrame,
        compactMode, pinnedIds, onReorder, draggingPinned
    } = props;

    const virtuosoRef = useRef<VirtuosoHandle>(null);
    const visibleRangeRef = useRef<ListRange | null>(null);
    useImperativeHandle(ref, () => ({
        scrollToItem: (index: number) => {
            // `behavior: 'smooth'` animated this one-row keyboard step, and a
            // step is exactly the thing an animation is wrong for. The list
            // glided to the centre over roughly thirty frames, each one
            // dispatching a scroll event, each one running the coalescer's
            // listener, and each one reading `scrollTop` -- a forced layout,
            // because a frame's layout has not been computed yet when its
            // scroll event is delivered. Holding an arrow key overlapped
            // several of those animations, and the effect further down was
            // asking for an instant `scrollToIndex` on the very same keypress,
            // so the two were pulling against each other.
            //
            // The destination is unchanged: still this index, still
            // `align: 'center'`. Only the flight is gone, and the edge logic
            // below already keeps the selection on screen instantly, so
            // nothing scrolls that does not have to.
            virtuosoRef.current?.scrollIntoView({
                index,
                behavior: 'auto',
                align: 'center',
            });
        },
        scrollToTop: () => {
            virtuosoRef.current?.scrollTo({
                top: 0,
                behavior: 'auto'
            });
        },
        resetAfterIndex: (_index: number) => {
            // Not needed with Virtuoso as it handles dynamic heights automatically
        }
    }));

    // Keep keyboard selection visible even when the item is only in overscan
    React.useEffect(() => {
        if (!isKeyboardMode || selectedIndex < 0) return;

        const range = visibleRangeRef.current;
        const edgeBuffer = 1;

        if (!range) {
            virtuosoRef.current?.scrollToIndex({
                index: selectedIndex,
                behavior: 'auto',
                align: 'center',
            });
            return;
        }

        if (selectedIndex < range.startIndex + edgeBuffer) {
            virtuosoRef.current?.scrollToIndex({
                index: selectedIndex,
                behavior: 'auto',
                align: 'start',
            });
            return;
        }

        if (selectedIndex > range.endIndex - edgeBuffer) {
            virtuosoRef.current?.scrollToIndex({
                index: selectedIndex,
                behavior: 'auto',
                align: 'end',
            });
        }
    }, [selectedIndex, isKeyboardMode]);


    // Handle end reached for infinite loading
    const handleEndReached = useCallback(() => {
        if (hasMore && !isLoading && onLoadMore) {
            onLoadMore();
        }
    }, [hasMore, isLoading, onLoadMore]);

    const handleRangeChanged = useCallback((range: ListRange) => {
        visibleRangeRef.current = range;
    }, []);

    // Memoized item renderer for Virtuoso
    const itemContent = useCallback((item: Row, index: number) => {
        return (
            <div style={{ paddingBottom: compactMode ? 2 : 4 }}>
                {renderItem(item, index, index === 0)}
            </div>
        );
    }, [compactMode, renderItem]);

    const layout = useMemo(() => ({
        pinnedIds, onReorder, draggingPinned,
        hasMore,
        isLoading
    }), [hasMore, isLoading, pinnedIds, onReorder, draggingPinned]);

    return (
        <VirtualList ref={virtuosoRef} className="virtual-list-wrapper" items={items}
            itemKey={rowKey} renderItem={itemContent} components={slots} layout={layout}
            page={page} onEndReached={page ? undefined : handleEndReached}
            onRangeChange={handleRangeChanged} onScroll={onScroll} onScrollFrame={onScrollFrame}
            increaseViewportBy={320} overscan={120} />
    );
}
