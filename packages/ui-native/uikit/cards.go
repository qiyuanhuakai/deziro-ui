// SPDX-License-Identifier: MIT

package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Cards translates imported styles for the shared card renderer.
func (k Kit) Cards() *patterns.Cards {
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; !ok {
			return nil
		}
		style := k.style(name)
		return &style
	}
	return patterns.NewCards(theme.CardAppearance{
		TransitionMs: k.palette().TransitionMs, CompactSelected: optional("historyCardCompactSelected"),
		Filename:                k.style("attachmentName"),
		CompactFilename:         k.style("attachmentNameCompact"),
		FileIcon:                k.style("attachmentIcon"),
		Frame:                   k.style("historyCard"),
		Selected:                k.style("historyCardSelected"),
		Hover:                   optional("historyCardHover"),
		Pressed:                 optional("historyCardPressed"),
		Compact:                 k.style("historyCardCompact"),
		CompactHover:            optional("historyCardCompactHover"),
		CompactPressed:          optional("historyCardCompactPressed"),
		Badges:                  k.style("historyTags"),
		Badge:                   k.style("historyTag"),
		CompactBadges:           k.style("historyTagsCompact"),
		CompactBadge:            k.style("historyTagCompact"),
		Meta:                    k.style("historyMeta"),
		CompactMeta:             k.style("historyMetaCompact"),
		Heading:                 k.style("historySource"),
		Detail:                  k.style("historyTime"),
		Content:                 k.style("historyContent"),
		CompactContent:          k.style("historyContentCompact"),
		Muted:                   k.style("historyConcealed"),
		Marker:                  k.style("historyCompactPin"),
		Placeholder:             k.style("historyPreviewPlaceholder"),
		Rich:                    k.style("historyRichContent"),
		CompactRich:             k.style("historyRichContentCompact"),
		Code:                    k.style("historyCode"),
		Positive:                k.style("historyOCRBadgeDone"),
		Pending:                 k.style("historyOCRBadgeProcessing"),
		Negative:                k.style("historyOCRBadgeFailed"),
		Neutral:                 k.style("historyOCRBadgeUnsupported"),
		Section:                 k.style("historyOCRSection"),
		Trigger:                 k.style("historyOCRButton"),
		Body:                    k.style("historyOCRContent"),
		Inset:                   k.style("tagHistoryEntry"),
		Check:                   k.style("tagHistorySelection"),
		Checked:                 k.style("tagHistorySelectionChecked"),
		PlainMeta:               optional("historyMetaWithoutActions"),
		Highlight:               k.style("mark"),
		Image:                   k.style("attachmentImage"),
		ImageLoading:            k.style("attachmentImagePending"),
		ImageMissing:            k.style("attachmentImageMissing"),
		ImageUnavailable:        k.style("attachmentImageUnavailable"),
		CompactImage:            k.style("attachmentImageCompact"),
		CompactImageLoading:     k.style("attachmentImageCompactPending"),
		CompactImageMissing:     k.style("attachmentImageCompactMissing"),
		CompactImageUnavailable: k.style("attachmentImageCompactUnavailable"),
	}, patterns.CardHost{})
}

func (k Kit) cardCommands(c *ui.Context, actions []HeaderAction) *patterns.CardCommands {
	return k.CardCommands(c, legacyCardActions(actions))
}

// CardCommands renders toolbar actions with the imported theme.
func (k Kit) CardCommands(c *ui.Context, actions []patterns.ToolbarAction) *patterns.CardCommands {
	if k.cardActionRecipe != nil {
		return patterns.StyledCardCommands(c, actions, k.cardActionRecipe, k.interfaceFont, k.cardActionFocus)
	}

	if len(actions) == 0 {
		return nil
	}
	return &patterns.CardCommands{
		Inline: func() { k.inlineCardActions(c, actions, false) },
		Overlay: func(card ui.Element, first, selected bool) {
			k.compactItemCardActions(c, card, actions, first, selected)
		},
	}
}
