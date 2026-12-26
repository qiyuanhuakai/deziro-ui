// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/cardappearance"
)

// Cards returns independent styles for regular and compact cards.
func Cards(id, mode string) theme.CardAppearance {
	a := skinAppearance(id, mode)
	return a.Cards()
}

func authoredCards(id, mode string) theme.CardAppearance {
	catalog := cardappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	optional := func(part *theme.WidgetStyle) *theme.WidgetStyle {
		if part == nil {
			return nil
		}
		style := cloneWidgetStyle(*part)
		return &style
	}
	return theme.CardAppearance{TransitionMs: a.TransitionMs, CompactSelected: optional(a.CompactSelected),
		Filename:                cloneWidgetStyle(a.Filename),
		CompactFilename:         cloneWidgetStyle(a.CompactFilename),
		FileIcon:                cloneWidgetStyle(a.FileIcon),
		Frame:                   cloneWidgetStyle(a.Frame),
		Selected:                cloneWidgetStyle(a.Selected),
		Hover:                   optional(a.Hover),
		Pressed:                 optional(a.Pressed),
		Compact:                 cloneWidgetStyle(a.Compact),
		CompactHover:            optional(a.CompactHover),
		CompactPressed:          optional(a.CompactPressed),
		Badges:                  cloneWidgetStyle(a.Badges),
		Badge:                   cloneWidgetStyle(a.Badge),
		CompactBadges:           cloneWidgetStyle(a.CompactBadges),
		CompactBadge:            cloneWidgetStyle(a.CompactBadge),
		Meta:                    cloneWidgetStyle(a.Meta),
		CompactMeta:             cloneWidgetStyle(a.CompactMeta),
		Heading:                 cloneWidgetStyle(a.Heading),
		Detail:                  cloneWidgetStyle(a.Detail),
		Content:                 cloneWidgetStyle(a.Content),
		CompactContent:          cloneWidgetStyle(a.CompactContent),
		Muted:                   cloneWidgetStyle(a.Muted),
		Marker:                  cloneWidgetStyle(a.Marker),
		Placeholder:             cloneWidgetStyle(a.Placeholder),
		Rich:                    cloneWidgetStyle(a.Rich),
		CompactRich:             cloneWidgetStyle(a.CompactRich),
		Code:                    cloneWidgetStyle(a.Code),
		Positive:                cloneWidgetStyle(a.Positive),
		Pending:                 cloneWidgetStyle(a.Pending),
		Negative:                cloneWidgetStyle(a.Negative),
		Neutral:                 cloneWidgetStyle(a.Neutral),
		Section:                 cloneWidgetStyle(a.Section),
		Trigger:                 cloneWidgetStyle(a.Trigger),
		Body:                    cloneWidgetStyle(a.Body),
		Inset:                   cloneWidgetStyle(a.Inset),
		Check:                   cloneWidgetStyle(a.Check),
		Checked:                 cloneWidgetStyle(a.Checked),
		PlainMeta:               optional(a.PlainMeta),
		Highlight:               cloneWidgetStyle(a.Highlight),
		Image:                   cloneWidgetStyle(a.Image),
		ImageLoading:            cloneWidgetStyle(a.ImageLoading),
		ImageMissing:            cloneWidgetStyle(a.ImageMissing),
		ImageUnavailable:        cloneWidgetStyle(a.ImageUnavailable),
		CompactImage:            cloneWidgetStyle(a.CompactImage),
		CompactImageLoading:     cloneWidgetStyle(a.CompactImageLoading),
		CompactImageMissing:     cloneWidgetStyle(a.CompactImageMissing),
		CompactImageUnavailable: cloneWidgetStyle(a.CompactImageUnavailable),
	}
}
