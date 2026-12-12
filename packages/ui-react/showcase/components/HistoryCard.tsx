import type { ButtonHTMLAttributes, ComponentPropsWithoutRef, ReactNode, Ref } from "react";
import { isMotionValue, motion, type HTMLMotionProps } from "framer-motion";
import { FileText } from "lucide-react";
import {
  ItemCard, ItemCardAction, ItemCardActions, ItemCardBadge, ItemCardBadges, ItemCardContent,
  ItemCardImage, ItemCardMeta, ItemCardPlaceholder, type ItemCardImageProps,
} from "../../src/item-card.js";

const AnimatedItemCard = motion.create(ItemCard);

export interface HistoryCardProps extends HTMLMotionProps<"div"> {
  selected?: boolean;
  compact?: boolean;
  pinned?: boolean;
  pinnedLabel?: string;
  disableLayout?: boolean;
  ref?: Ref<HTMLDivElement>;
}

export function HistoryCard({ selected, compact, pinned, pinnedLabel, disableLayout, className = "", children, ...props }: HistoryCardProps) {
  const content = compact && pinned ? <>
    <span className="compact-pinned-indicator" title={pinnedLabel} aria-hidden="true" />
    {isMotionValue(children) ? <motion.span>{children}</motion.span> : children}
  </> : children;
  return <AnimatedItemCard {...props} appearance="desktop" data-test-clipboard-item selected={selected} compact={compact}
    className={[pinned && "pinned", className].filter(Boolean).join(" ")}
    layout={!disableLayout} initial={false} animate={disableLayout ? undefined : { marginBottom: 0 }}
    exit={disableLayout ? undefined : { opacity: 0, scale: 0.95 }}
    transition={disableLayout ? undefined : { duration: 0.1 }}>{content}</AnimatedItemCard>;
}

export function HistoryPreviewPlaceholder({ label }: { label: string }) {
  return <ItemCardPlaceholder appearance="desktop" icon={<FileText size={14} aria-hidden="true" />}>{label}</ItemCardPlaceholder>;
}

export function HistoryCardContent({ rich, concealed, className = "", children, ...props }: ComponentPropsWithoutRef<"div"> & {
  rich?: boolean;
  concealed?: boolean;
}) {
  return <ItemCardContent {...props} appearance="desktop"
    className={[rich && "rich-text", concealed && "privacy-concealed", className].filter(Boolean).join(" ")}>
    {concealed ? <div className="privacy-hidden-content">{children}</div> : children}
  </ItemCardContent>;
}

export function HistoryRichTextPreview({ compact, children }: { compact?: boolean; children: ReactNode }) {
  return <div className={compact ? "history-rich-preview history-rich-preview--compact" : "history-rich-preview"}>
    {children}
  </div>;
}

export function HistoryImagePreview(props: Omit<ItemCardImageProps, "appearance">) {
  return <ItemCardImage {...props} appearance="desktop" />;
}

export function HistoryCardTags({ children }: { children?: ReactNode }) {
  return <ItemCardBadges appearance="desktop">{children}</ItemCardBadges>;
}

export function HistoryCardTag({ color, children }: { color: string; children?: ReactNode }) {
  return <ItemCardBadge appearance="desktop" color={color}>{children}</ItemCardBadge>;
}

export function HistoryCardActions({ children }: { children?: ReactNode }) {
  return <ItemCardActions appearance="desktop">{children}</ItemCardActions>;
}

export interface HistoryCardActionProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  active?: boolean;
}

export function HistoryCardAction(props: HistoryCardActionProps) {
  return <ItemCardAction {...props} appearance="desktop" />;
}

export interface HistoryCardMetaProps {
  source: string;
  sourceIcon?: ReactNode;
  leading?: ReactNode;
  actions?: ReactNode;
  status?: ReactNode;
  time?: string;
}

export function HistoryCardMeta({ source, sourceIcon, time, ...props }: HistoryCardMetaProps) {
  return <ItemCardMeta {...props} appearance="desktop" heading={source} icon={sourceIcon} detail={time} />;
}
