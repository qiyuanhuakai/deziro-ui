import type { ButtonHTMLAttributes, ComponentPropsWithRef, ComponentPropsWithoutRef, ReactNode } from "react";
import { ImageOff } from "lucide-react";
import { useFrameTrace, useRecipeStyle } from "./recipe.js";

type Appearance = { appearance?: "default" | "desktop" };
type ContainerProps = ComponentPropsWithoutRef<"div"> & Appearance;

export interface ItemCardProps extends ComponentPropsWithRef<"div">, Appearance {
  selected?: boolean;
  compact?: boolean;
}

export function ItemCard({ selected, compact, appearance, className = "", style, ...props }: ItemCardProps) {
  const paint = useRecipeStyle("card");
  const trace = useFrameTrace();
  const desktop = appearance === "desktop";
  const classes = [desktop ? "history-item" : "deziro-card deziro-item-card",
    desktop && selected && "selected", desktop && compact && "compact", className].filter(Boolean).join(" ");
  return <div data-deziro-frame={!desktop && trace ? "chamfer" : undefined} {...props}
    className={classes} data-selected={selected || undefined} data-compact={compact || undefined}
    style={desktop || !paint ? style : { ...paint, ...trace, ...style }} />;
}

export function ItemCardContent({ appearance, className = "", ...props }: ContainerProps) {
  return <div {...props} className={[appearance === "desktop" ? "content-preview" : "deziro-item-card-content", className]
    .filter(Boolean).join(" ")} />;
}

export interface ItemCardMetaProps extends Appearance {
  heading: ReactNode;
  icon?: ReactNode;
  leading?: ReactNode;
  actions?: ReactNode;
  status?: ReactNode;
  detail?: ReactNode;
}

export function ItemCardMeta({ appearance, heading, icon, leading, actions, status, detail }: ItemCardMetaProps) {
  const desktop = appearance === "desktop";
  return <div className={desktop ? "item-meta" : "deziro-item-card-meta"}>
    <div className={desktop ? "item-meta-left" : "deziro-item-card-heading"}>
      {leading}
      <div className={desktop ? "app-info" : "deziro-item-card-label"}>{icon}<span>{heading}</span></div>
    </div>
    <div className={desktop ? "history-card-meta-right" : "deziro-item-card-meta-end"} style={{ display: "flex", alignItems: "center", gap: "8px" }}>
      {actions && <ItemCardActions appearance={appearance}>{actions}</ItemCardActions>}
      <div className={desktop ? "app-info" : "deziro-item-card-detail"}
        style={desktop ? { opacity: 0.6, fontSize: "10px", display: "flex", gap: "6px", alignItems: "center" } : undefined}>
        {status}<span>{detail}</span>
      </div>
    </div>
  </div>;
}

export function ItemCardActions({ appearance, children }: Appearance & { children?: ReactNode }) {
  return <div className={appearance === "desktop" ? "item-actions" : "deziro-item-card-actions"}>{children}</div>;
}

export interface ItemCardActionProps extends ButtonHTMLAttributes<HTMLButtonElement>, Appearance {
  active?: boolean;
}

export function ItemCardAction({ appearance, active, className = "", ...props }: ItemCardActionProps) {
  const paint = useRecipeStyle("button");
  const desktop = appearance === "desktop";
  return <button type="button" aria-pressed={active} {...props}
    style={desktop || !paint ? props.style : { ...paint, ...props.style }}
    className={[desktop ? "btn-icon" : "deziro-button", desktop && active && "active", className].filter(Boolean).join(" ")} />;
}

export function ItemCardBadges({ appearance, children }: Appearance & { children?: ReactNode }) {
  return <div className={appearance === "desktop" ? "item-tags-container" : "deziro-item-card-badges"}>{children}</div>;
}

export function ItemCardBadge({ appearance, color, foreground, children }: Appearance & {
  color?: string; foreground?: string; children?: ReactNode;
}) {
  return <span className={appearance === "desktop" ? "tag-chip" : "deziro-item-card-badge"}
    style={{ background: color, color: foreground }}>{children}</span>;
}

export function ItemCardPlaceholder({ appearance, icon, children }: Appearance & { icon?: ReactNode; children: ReactNode }) {
  return <div className={appearance === "desktop" ? "history-preview-placeholder" : "deziro-item-card-placeholder"} role="status">
    {icon}<span>{children}</span>
  </div>;
}

export type ItemCardImageProps = Appearance & {
  source?: string | null;
  missing?: string;
  pending?: boolean;
  unavailable?: string;
  alt: string;
} & Pick<ComponentPropsWithoutRef<"img">, "draggable" | "onError">;

export function ItemCardImage({ appearance, source, missing, pending, unavailable, alt, ...props }: ItemCardImageProps) {
  const desktop = appearance === "desktop";
  const imageClass = desktop ? "image-preview" : "deziro-item-card-image";
  if (missing) return <div className={desktop ? "image-preview error-placeholder history-image-missing" : "deziro-item-card-placeholder"}
    role="status"><ImageOff size={24} aria-hidden="true" /><span>{missing}</span></div>;
  if (pending) return <div className={desktop ? "image-preview image-preview-pending" : "deziro-item-card-image-pending"} aria-hidden="true" />;
  if (source) return <img className={imageClass} src={source} alt={alt} loading="lazy" {...props} />;
  return <div className={desktop ? "image-preview image-preview-unavailable" : "deziro-item-card-placeholder"} role="status">
    <ImageOff size={20} aria-hidden="true" /><span>{unavailable}</span>
  </div>;
}
