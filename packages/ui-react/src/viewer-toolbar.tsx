import { useId, type ComponentPropsWithRef, type ReactNode } from "react";
import { GripHorizontal, Minus, Plus, Scan } from "lucide-react";

export type ViewerZoom = number | "fit";

export interface ViewerToolbarProps {
    label: string;
    draggable?: boolean;
    titleProps?: Omit<ComponentPropsWithRef<"div">, "children">;
    actions: ReactNode;
    children?: ReactNode;
}

export function ViewerToolbar({ label, draggable, titleProps, actions, children }: ViewerToolbarProps) {
    return <div className="preview-toolbar" role="toolbar" aria-label={label}>
        <div className="preview-toolbar-title-row">
            <div {...titleProps} className="preview-toolbar-drag" data-draggable={draggable || undefined}>
                <GripHorizontal size={14} aria-hidden="true" />
                <span>{label}</span>
            </div>
            <div className="preview-toolbar-actions">{actions}</div>
        </div>
        {children && <div className="preview-toolbar-controls">{children}</div>}
    </div>;
}

export type ViewerActionProps = Omit<ComponentPropsWithRef<"button">, "aria-label" | "aria-pressed" | "title" | "type"> & {
    label: string;
    pressed?: boolean;
};

export function ViewerAction({ label, pressed, className, ...props }: ViewerActionProps) {
    return <button {...props} type="button" title={label} aria-label={label} aria-pressed={pressed}
        className={["btn-icon preview-toolbar-button", pressed && "active", className].filter(Boolean).join(" ")} />;
}

export interface ViewerPercentageProps {
    label: string;
    icon?: ReactNode;
    value: number;
    onChange: (value: number) => void;
}

export function ViewerPercentage({ label, icon, value, onChange }: ViewerPercentageProps) {
    const id = useId();
    const percentage = Math.round(Math.min(100, Math.max(0, Number.isFinite(value) ? value : 100)));
    return <label className="preview-toolbar-opacity" htmlFor={id} title={label}>
        {icon}
        <input id={id} type="range" min={0} max={100} step={1} value={percentage}
            aria-label={label} aria-valuetext={`${percentage}%`}
            onChange={event => onChange(event.currentTarget.valueAsNumber)} />
        <output htmlFor={id}>{percentage}%</output>
    </label>;
}

export interface ViewerMagnificationProps {
    label: string;
    labels: { decrease: string; increase: string; fit: string; fitValue: string; actual: string };
    value: ViewerZoom;
    fitScale?: number;
    onChange: (value: ViewerZoom) => void;
}

const boundedZoom = (value: number) => Math.min(8, Math.max(0.1, Number.isFinite(value) ? value : 1));

export function ViewerMagnification({ label, labels, value, fitScale = 1, onChange }: ViewerMagnificationProps) {
    const factor = boundedZoom(value === "fit" ? fitScale : value);
    const zoomBy = (multiplier: number) => onChange(Math.round(boundedZoom(factor * multiplier) * 10000) / 10000);
    return <div className="preview-toolbar-zoom" role="group" aria-label={label}>
        <ViewerAction label={labels.decrease} disabled={factor <= 0.1} onClick={() => zoomBy(0.8)}><Minus size={14} /></ViewerAction>
        <output className="preview-toolbar-zoom-value">{value === "fit" ? labels.fitValue : `${Math.round(factor * 100)}%`}</output>
        <ViewerAction label={labels.increase} disabled={factor >= 8} onClick={() => zoomBy(1.25)}><Plus size={14} /></ViewerAction>
        <ViewerAction label={labels.fit} pressed={value === "fit"} onClick={() => onChange("fit")}><Scan size={14} /></ViewerAction>
        <ViewerAction label={labels.actual} className="preview-toolbar-actual" onClick={() => onChange(1)}>100%</ViewerAction>
    </div>;
}
