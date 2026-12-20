// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// CardAppearance describes regular and compact cards. Optional interaction
// states may be omitted for a palette-derived highlight.
type CardAppearance struct {
	Filename, CompactFilename, FileIcon WidgetStyle

	Frame, Selected, Compact                                      WidgetStyle
	Hover, Pressed, CompactHover, CompactPressed, CompactSelected *WidgetStyle

	Meta, CompactMeta, Heading, Detail, Marker WidgetStyle
	PlainMeta                                  *WidgetStyle
	Badges, Badge, CompactBadges, CompactBadge WidgetStyle

	Content, CompactContent, Muted, Placeholder WidgetStyle
	Rich, CompactRich, Code, Highlight          WidgetStyle
	Positive, Pending, Negative, Neutral        WidgetStyle
	Section, Trigger, Body                      WidgetStyle

	Inset, Check, Checked                                                           WidgetStyle
	Image, ImageLoading, ImageMissing, ImageUnavailable                             WidgetStyle
	CompactImage, CompactImageLoading, CompactImageMissing, CompactImageUnavailable WidgetStyle
	TransitionMs                                                                    int
}
