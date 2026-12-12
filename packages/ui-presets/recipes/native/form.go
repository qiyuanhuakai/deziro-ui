// SPDX-License-Identifier: MIT

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/formappearance"
)

// Form returns independent section, navigation, field and help paint.
// Unknown names and modes resolve to Mica and light, respectively.
func Form(id, mode string) theme.FormAppearance {
	catalog := formappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	return theme.FormAppearance{
		Cards:            cloneWidgetStyle(a.Cards),
		Card:             cloneWidgetStyle(a.Card),
		CardHover:        cloneWidgetStyle(a.CardHover),
		SelectedCard:     cloneWidgetStyle(a.SelectedCard),
		Segments:         cloneWidgetStyle(a.Segments),
		Segment:          cloneWidgetStyle(a.Segment),
		SegmentHover:     cloneWidgetStyle(a.SegmentHover),
		SelectedSegment:  cloneWidgetStyle(a.SelectedSegment),
		Switch:           cloneWidgetStyle(a.Switch),
		SwitchDisabled:   cloneWidgetStyle(a.SwitchDisabled),
		Track:            cloneWidgetStyle(a.Track),
		TrackOn:          cloneWidgetStyle(a.TrackOn),
		Thumb:            cloneWidgetStyle(a.Thumb),
		ThumbOn:          cloneWidgetStyle(a.ThumbOn),
		Left:             cloneWidgetStyle(a.Left),
		LeftOn:           cloneWidgetStyle(a.LeftOn),
		Right:            cloneWidgetStyle(a.Right),
		RightOn:          cloneWidgetStyle(a.RightOn),
		Frame:            cloneWidgetStyle(a.Frame),
		ExpandedFrame:    cloneWidgetStyle(a.ExpandedFrame),
		Heading:          cloneWidgetStyle(a.Heading),
		ExpandedHeading:  cloneWidgetStyle(a.ExpandedHeading),
		Chevron:          cloneWidgetStyle(a.Chevron),
		Body:             cloneWidgetStyle(a.Body),
		Label:            cloneWidgetStyle(a.Label),
		Row:              cloneWidgetStyle(a.Row),
		Description:      cloneWidgetStyle(a.Description),
		Rail:             cloneWidgetStyle(a.Rail),
		RailItem:         cloneWidgetStyle(a.RailItem),
		SelectedRailItem: cloneWidgetStyle(a.SelectedRailItem),
		HelpButton:       cloneWidgetStyle(a.HelpButton),
		HelpHover:        cloneWidgetStyle(a.HelpHover),
		HelpText:         cloneWidgetStyle(a.HelpText),
		TransitionMs:     a.TransitionMs,
	}
}
