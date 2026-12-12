import type { PointerEvent } from "react";
import { Blend, Pin, X } from "lucide-react";
import { ViewerAction, ViewerMagnification, ViewerPercentage, ViewerToolbar, type ViewerZoom } from "../../src/viewer-toolbar.js";

export type PreviewZoom = ViewerZoom;

type ToolbarLabels = {
    preview_toolbar_actual: string;
    preview_toolbar_close: string;
    preview_toolbar_drag: string;
    preview_toolbar_fit: string;
    preview_toolbar_fit_label: string;
    preview_toolbar_opacity: string;
    preview_toolbar_pin: string;
    preview_toolbar_title: string;
    preview_toolbar_zoom: string;
    preview_toolbar_zoom_in: string;
    preview_toolbar_zoom_out: string;
};

export interface PreviewToolbarProps {
    pinned: boolean;
    pinPending?: boolean;
    opacity: number;
    image: boolean;
    zoom: PreviewZoom;
    fitZoom?: number;
    labels: ToolbarLabels;
    dragRegionAttributes?: Record<string, string | boolean>;
    onPin: (pinned: boolean) => void;
    onClose: () => void;
    onOpacityChange: (opacity: number) => void;
    onZoomChange: (zoom: PreviewZoom) => void;
    onDrag?: () => void;
}

export function PreviewToolbar({ pinned, pinPending = false, opacity, image, zoom, fitZoom, labels: text, dragRegionAttributes,
    onPin, onClose, onOpacityChange, onZoomChange, onDrag }: PreviewToolbarProps) {
    const drag = (event: PointerEvent<HTMLDivElement>) => {
        if (event.button !== 0 || !onDrag) return;
        event.preventDefault();
        onDrag();
    };
    return <ViewerToolbar label={text.preview_toolbar_title} draggable={pinned}
        titleProps={pinned ? { ...(!onDrag ? dragRegionAttributes : undefined), title: text.preview_toolbar_drag, onPointerDown: drag } : undefined}
        actions={<>
            <ViewerAction label={pinned ? text.preview_toolbar_close : text.preview_toolbar_pin}
                pressed={pinned} disabled={pinPending} onClick={() => pinned ? onClose() : onPin(true)}><Pin size={14} /></ViewerAction>
            {!pinned && <ViewerAction label={text.preview_toolbar_close} onClick={onClose}><X size={14} /></ViewerAction>}
        </>}>
        <ViewerPercentage label={text.preview_toolbar_opacity} icon={<Blend size={14} aria-hidden="true" />} value={opacity} onChange={onOpacityChange} />
        {image && <ViewerMagnification label={text.preview_toolbar_zoom} labels={{ decrease: text.preview_toolbar_zoom_out,
            increase: text.preview_toolbar_zoom_in, fit: text.preview_toolbar_fit, fitValue: text.preview_toolbar_fit_label,
            actual: text.preview_toolbar_actual }} value={zoom} fitScale={fitZoom} onChange={onZoomChange} />}
    </ViewerToolbar>;
}

const directions = ["North", "NorthEast", "East", "SouthEast", "South", "SouthWest", "West", "NorthWest"] as const;
export type PreviewResizeDirection = typeof directions[number];

export function PreviewResizeHandles({ label, onResize }: { label: string; onResize: (direction: PreviewResizeDirection) => void }) {
    return <div className="preview-resize-handles" aria-hidden="true">
        {directions.map(direction => <div key={direction} className={`preview-resize-handle preview-resize-${direction.toLowerCase()}`}
            title={label} onPointerDown={event => {
                if (event.button !== 0) return;
                event.preventDefault();
                event.stopPropagation();
                onResize(direction);
            }} />)}
    </div>;
}
