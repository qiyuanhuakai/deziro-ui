// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Cards() *patterns.Cards {
	a := k.cardsAppearance()
	if k.design != nil {
		host := patterns.CardHost{InterfaceFont: k.interfaceFont, MonospaceFont: k.monospaceFont, SurfaceOpacity: k.desktopOpacity()}
		return patterns.NewCards(a, host).WithSkinRecipe(k.recipe)
	}
	if k.skin != nil {
		return patterns.NewCards(a, patterns.CardHost{}).WithSkinRecipe(k.recipe)
	}
	return patterns.NewCards(a, patterns.CardHost{}).WithRecipe(k.recipe)
}

func (k Styles) cardsAppearance() theme.CardAppearance {
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; !ok {
			return nil
		}
		style := k.widget(name)
		return &style
	}
	a := theme.CardAppearance{
		TransitionMs: k.tokens.TransitionMs, CompactSelected: optional("historyCardCompactSelected"),
		Filename:                k.widget("attachmentName"),
		CompactFilename:         k.widget("attachmentNameCompact"),
		FileIcon:                k.widget("attachmentIcon"),
		Frame:                   k.widget("historyCard"),
		Selected:                k.widget("historyCardSelected"),
		Hover:                   optional("historyCardHover"),
		Pressed:                 optional("historyCardPressed"),
		Compact:                 k.widget("historyCardCompact"),
		CompactHover:            optional("historyCardCompactHover"),
		CompactPressed:          optional("historyCardCompactPressed"),
		Badges:                  k.widget("historyTags"),
		Badge:                   k.widget("historyTag"),
		CompactBadges:           k.widget("historyTagsCompact"),
		CompactBadge:            k.widget("historyTagCompact"),
		Meta:                    k.widget("historyMeta"),
		CompactMeta:             k.widget("historyMetaCompact"),
		Heading:                 k.widget("historySource"),
		Detail:                  k.widget("historyTime"),
		Content:                 k.widget("historyContent"),
		CompactContent:          k.widget("historyContentCompact"),
		Muted:                   k.widget("historyConcealed"),
		Marker:                  k.widget("historyCompactPin"),
		Placeholder:             k.widget("historyPreviewPlaceholder"),
		Rich:                    k.widget("historyRichContent"),
		CompactRich:             k.widget("historyRichContentCompact"),
		Code:                    k.widget("historyCode"),
		Positive:                k.widget("historyOCRBadgeDone"),
		Pending:                 k.widget("historyOCRBadgeProcessing"),
		Negative:                k.widget("historyOCRBadgeFailed"),
		Neutral:                 k.widget("historyOCRBadgeUnsupported"),
		Section:                 k.widget("historyOCRSection"),
		Trigger:                 k.widget("historyOCRButton"),
		Body:                    k.widget("historyOCRContent"),
		Inset:                   k.widget("tagHistoryEntry"),
		Check:                   k.widget("tagHistorySelection"),
		Checked:                 k.widget("tagHistorySelectionChecked"),
		PlainMeta:               optional("historyMetaWithoutActions"),
		Highlight:               k.widget("mark"),
		Image:                   k.widget("attachmentImage"),
		ImageLoading:            k.widget("attachmentImagePending"),
		ImageMissing:            k.widget("attachmentImageMissing"),
		ImageUnavailable:        k.widget("attachmentImageUnavailable"),
		CompactImage:            k.widget("attachmentImageCompact"),
		CompactImageLoading:     k.widget("attachmentImageCompactPending"),
		CompactImageMissing:     k.widget("attachmentImageCompactMissing"),
		CompactImageUnavailable: k.widget("attachmentImageCompactUnavailable"),
	}
	if k.design != nil {
		k.design.Cards(&a, k.recipe.MonospaceFont())
	}
	if k.skin != nil {
		k.styleCards(&a)
		typeface := k.skin.spec.Typography
		typeface["card"].apply(&a.Content)
		typeface["card"].apply(&a.CompactContent)
		typeface["heading"].apply(&a.Heading)
		typeface["detail"].apply(&a.Detail)
		if len(typeface) != 0 {
			a.Meta.Height = max(a.Meta.Height, a.Heading.Size*max(1, a.Heading.LineHeight), a.Detail.Size*max(1, a.Detail.LineHeight))
		}
	}
	k.glaze(&a.Frame)
	k.glaze(&a.Compact)
	k.glaze(&a.Selected)
	k.glaze(a.CompactSelected)
	return a
}
