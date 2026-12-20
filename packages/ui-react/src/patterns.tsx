import type { ComponentPropsWithRef, ReactNode } from "react";
import { useFrameTrace, useRecipeStyle } from "./recipe.js";

export { VirtualList } from "./virtual-list.js";
export type { VirtualListContext, VirtualListHandle, VirtualListPage, VirtualListProps } from "./virtual-list.js";
export { Header, type HeaderProps } from "./header.js";
export { FilterGroup, SearchField } from "./search.js";
export { ChoiceButtons, type ButtonChoice, type ChoiceButtonsProps } from "./choice-buttons.js";
export type { FilterGroupProps, SearchFieldProps, SearchSuggestionHandle, SearchSuggestionSlot } from "./search.js";

export type FieldGroupProps = ComponentPropsWithRef<"fieldset"> & { label: ReactNode };

export function FieldGroup({ label, children, className, ...props }: FieldGroupProps) {
  return <fieldset {...props} className={["deziro-field-group", className].filter(Boolean).join(" ")}>
    <legend>{label}</legend>
    {children}
  </fieldset>;
}

export type CardProps = ComponentPropsWithRef<"article">;

export function Card({ className, style, ...props }: CardProps) {
  const paint = useRecipeStyle("card");
  const trace = useFrameTrace();
  return <article data-deziro-frame={trace ? "chamfer" : undefined} {...props}
    className={["deziro-card", className].filter(Boolean).join(" ")}
    style={paint ? { ...paint, ...trace, ...style } : style} />;
}

export { RadialMenu, type RadialBand, type RadialDock, type RadialItem, type RadialMenuProps } from "./radial-menu.js";

export { SearchablePicker, type PickerItem, type SearchablePickerProps } from "./searchable-picker.js";
export { StatusActions, type StatusActionsProps } from "./status-actions.js";
export { ShortcutKeys, ShortcutRemove, type ShortcutKeysProps } from "./shortcut-keys.js";
export {
  ToastStack, ProgressToastStack, type ToastStackProps, type ToastItem,
  type ProgressToastStackProps, type ProgressToastItem,
} from "./notifications.js";
export { InlineConfirmation, type InlineConfirmationProps } from "./inline-confirmation.js";
export { ViewerAction, ViewerMagnification, ViewerPercentage, ViewerToolbar } from "./viewer-toolbar.js";
export type { ViewerActionProps, ViewerMagnificationProps, ViewerPercentageProps, ViewerToolbarProps, ViewerZoom } from "./viewer-toolbar.js";
export { BatchToolbar, SelectableRow, type BatchToolbarProps, type RowSelection, type SelectableRowProps } from "./selection.js";
export { VirtualPicker, type VirtualPickerItem, type VirtualPickerProps } from "./virtual-picker.js";
export { AttachmentGallery, type AttachmentGalleryProps } from "./attachment-gallery.js";
export { ImageViewer, type ImageViewerProps } from "./image-viewer.js";
export { VideoPlayer, type VideoPlayerProps, type VideoPlayerLabels } from "./video-player.js";
export { CharacterGrid, type CharacterGridProps, type CharacterGroup, type CharacterPreview } from "./character-grid.js";
export { attachmentKind, type AttachmentTile } from "./attachment-gallery-layout.js";
export {
  ItemCard, ItemCardAction, ItemCardActions, ItemCardBadge, ItemCardBadges, ItemCardContent, ItemCardImage,
  ItemCardMeta, ItemCardPlaceholder, type ItemCardActionProps, type ItemCardImageProps, type ItemCardMetaProps, type ItemCardProps,
} from "./item-card.js";
