import { useLayoutEffect, useMemo, useRef, useState, type PointerEventHandler } from "react";

export type RadialDock = "" | "left" | "right" | "top";

export interface RadialItem {
    id: string | number;
    label: string;
    compactLabel?: string;
    detail?: string;
    active?: boolean;
    onSelect: () => void;
    onPointerEnter?: PointerEventHandler<HTMLButtonElement>;
    onPointerMove?: PointerEventHandler<HTMLButtonElement>;
}

export interface RadialBand {
    label: string;
    items: readonly RadialItem[];
    slots?: number;
}

export interface RadialMenuProps {
    dock?: RadialDock;
    inner: RadialBand;
    outer: RadialBand;
    classNames?: Partial<Record<"root" | "inner" | "outer" | "label" | "empty", string>>;
}

function ringSector(index: number, count: number, outer: boolean, dock: RadialDock, width: number, height: number) {
    const horizontal = dock === "left" || dock === "right";
    const radius = Math.max(0, Math.min(dock === "top" ? height - 4 : height / 2 - 4, horizontal ? width - 4 : width / 2 - 4));
    const cx = dock === "left" ? 0 : dock === "right" ? width : width / 2;
    const cy = dock === "top" ? 0 : height / 2;
    const direction = dock === "right" || dock === "top" ? -1 : 1;
    const inner = radius * (outer ? .69 : .28);
    const edge = radius * (outer ? 1 : .66);
    const step = (dock ? Math.PI : 2 * Math.PI) / count;
    const middle = (dock === "top" ? 0 : -Math.PI / 2) + step * (index + (dock ? .5 : 0));
    const halfAngle = step / 2 - Math.min(.018, step / 4);
    const point = (r: number, angle: number) => ({
        x: cx + direction * r * Math.cos(angle),
        y: cy + r * Math.sin(angle),
    });
    const label = point((inner + edge) / 2, middle);
    const samples = 18;
    const arc = Array.from({ length: samples + 1 }, (_, i) => middle - halfAngle + 2 * halfAngle * i / samples);
    const points = [...arc.map(a => point(edge, a)), ...arc.reverse().map(a => point(inner, a))];
    const left = Math.min(...points.map(p => p.x));
    const top = Math.min(...points.map(p => p.y));
    const sectorWidth = Math.max(...points.map(p => p.x)) - left;
    const sectorHeight = Math.max(...points.map(p => p.y)) - top;
    let halfWidth = outer ? 54 : 36;
    const halfHeight = outer ? 12 : 7;
    const contains = (x: number, y: number) => {
        const dx = direction * (x - cx);
        const dy = y - cy;
        const distance = Math.hypot(dx, dy);
        const angle = Math.atan2(dy, dx) - middle;
        return distance >= inner + 2 && distance <= edge - 2 &&
            Math.abs(Math.atan2(Math.sin(angle), Math.cos(angle))) <= halfAngle;
    };
    while (halfWidth > 2 && ![-halfWidth, halfWidth].every(dx =>
        [-halfHeight, halfHeight].every(dy => contains(label.x + dx, label.y + dy)))) {
        halfWidth--;
    }
    return {
        bounds: {
            left, top, width: sectorWidth, height: sectorHeight,
            clipPath: "polygon(" + points.map(p => (p.x - left) + "px " + (p.y - top) + "px").join(",") + ")",
        },
        label: { left: label.x - left, top: label.y - top, width: halfWidth * 2 },
    };
}

export function RadialMenu({ dock = "", inner, outer, classNames = {} }: RadialMenuProps) {
    const view = useRef<HTMLDivElement>(null);
    const [size, setSize] = useState({ width: 0, height: 0 });
    useLayoutEffect(() => {
        const node = view.current;
        if (!node) return;
        const resize = () => {
            const { clientWidth: width, clientHeight: height } = node;
            setSize(current => current.width === width && current.height === height ? current : { width, height });
        };
        resize();
        const observer = new ResizeObserver(resize);
        observer.observe(node);
        return () => observer.disconnect();
    }, []);

    const innerSlots = inner.slots ?? inner.items.length;
    const outerSlots = outer.slots ?? outer.items.length;
    const sectors = useMemo(() => {
        if (size.width <= 0 || size.height <= 0) return null;
        const layout = (slots: number, outer: boolean) => Array.from({ length: slots },
            (_, index) => ringSector(index, slots, outer, dock, size.width, size.height));
        return { inner: layout(innerSlots, false), outer: layout(outerSlots, true) };
    }, [dock, innerSlots, outerSlots, size]);

    const renderBand = (position: "inner" | "outer", band: RadialBand) => (
        <div role="group" aria-label={band.label} data-radial-band={position}>
            {sectors?.[position].map((geometry, index) => {
                const item = band.items[index];
                if (!item) return <span key={index} aria-hidden="true"
                    className={classes("deziro-radial-empty", classNames.empty)} style={geometry.bounds} />;
                const label = dock ? item.compactLabel ?? item.label : item.label;
                return <button type="button" key={item.id} style={geometry.bounds}
                    className={classes("deziro-radial-item", classNames[position])}
                    aria-label={item.label} aria-pressed={item.active ?? false}
                    onClick={item.onSelect} onPointerEnter={item.onPointerEnter} onPointerMove={item.onPointerMove}
                    title={item.detail ? item.label + " · " + item.detail : item.label}>
                    <span className={classes("deziro-radial-label", classNames.label)} style={geometry.label}>
                        <span>{label}</span>
                        {item.detail && <small>{item.detail}</small>}
                    </span>
                </button>;
            })}
        </div>
    );
    return <div ref={view} data-radial-dock={dock} className={classes("deziro-radial-menu", classNames.root)}>
        {sectors && <>{renderBand("inner", inner)}{renderBand("outer", outer)}</>}
    </div>;
}

function classes(base: string, extra?: string) {
    return extra ? base + " " + extra : base;
}
