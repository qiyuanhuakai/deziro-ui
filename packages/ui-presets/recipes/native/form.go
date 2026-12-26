// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/formappearance"
)

// Form returns independent section, navigation, field and help paint.
// Unknown names and modes resolve to Mica and light, respectively.
func Form(id, mode string) theme.FormAppearance {
	a := skinAppearance(id, mode)
	return a.Form()
}

func authoredForm(id, mode string) theme.FormAppearance {
	catalog := formappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	optional := func(part *theme.WidgetStyle) *theme.WidgetStyle {
		if part == nil {
			return nil
		}
		style := cloneWidgetStyle(*part)
		return &style
	}
	return theme.FormAppearance{
		Status:              a.Status,
		FooterButtonPressed: optional(a.FooterButtonPressed), FooterLinkPressed: optional(a.FooterLinkPressed),
		Readout:           cloneWidgetStyle(a.Readout),
		ReadoutHeading:    cloneWidgetStyle(a.ReadoutHeading),
		ReadoutLabel:      cloneWidgetStyle(a.ReadoutLabel),
		Value:             cloneWidgetStyle(a.Value),
		ValueHover:        cloneWidgetStyle(a.ValueHover),
		ActionRow:         cloneWidgetStyle(a.ActionRow),
		Action:            cloneWidgetStyle(a.Action),
		ActionHover:       cloneWidgetStyle(a.ActionHover),
		Remove:            cloneWidgetStyle(a.Remove),
		RemoveIcon:        cloneWidgetStyle(a.RemoveIcon),
		FooterButton:      cloneWidgetStyle(a.FooterButton),
		FooterButtonHover: optional(a.FooterButtonHover),
		Caption:           cloneWidgetStyle(a.Caption),
		FooterLink:        cloneWidgetStyle(a.FooterLink),
		FooterLinkHover:   optional(a.FooterLinkHover),
		Disclosure:        cloneWidgetStyle(a.Disclosure),
		DisclosureIcon:    cloneWidgetStyle(a.DisclosureIcon),
		Command:           cloneWidgetStyle(a.Command),
		CommandHover:      cloneWidgetStyle(a.CommandHover),
		CommandDisabled:   cloneWidgetStyle(a.CommandDisabled),
		ShortcutEditor:    cloneWidgetStyle(a.ShortcutEditor),
		ShortcutHeader:    cloneWidgetStyle(a.ShortcutHeader),
		ShortcutRemove:    cloneWidgetStyle(a.ShortcutRemove),
		ShortcutRow:       cloneWidgetStyle(a.ShortcutRow),
		ShortcutGroup:     cloneWidgetStyle(a.ShortcutGroup),
		Keycap:            cloneWidgetStyle(a.Keycap),
		RecordingKeycap:   cloneWidgetStyle(a.RecordingKeycap),
		ShortcutError:     cloneWidgetStyle(a.ShortcutError),
		ListHeading:       cloneWidgetStyle(a.ListHeading),
		ListHeadingLabel:  cloneWidgetStyle(a.ListHeadingLabel),
		InlineAction:      cloneWidgetStyle(a.InlineAction),
		InlineCancel:      cloneWidgetStyle(a.InlineCancel),
		InformationCard:   cloneWidgetStyle(a.InformationCard),
		InformationTitle:  cloneWidgetStyle(a.InformationTitle),
		InformationDetail: cloneWidgetStyle(a.InformationDetail),
		InformationBody:   cloneWidgetStyle(a.InformationBody),
		TextArea:          cloneWidgetStyle(a.TextArea),
		TextAreaFocus:     cloneWidgetStyle(a.TextAreaFocus),
		Indent:            cloneWidgetStyle(a.Indent),
		IndentedArea:      cloneWidgetStyle(a.IndentedArea),
		IndentedAreaFocus: cloneWidgetStyle(a.IndentedAreaFocus),
		SwitchGroup:       cloneWidgetStyle(a.SwitchGroup),
		SwitchItem:        cloneWidgetStyle(a.SwitchItem),
		SwitchLabel:       cloneWidgetStyle(a.SwitchLabel),
		PairLabel:         cloneWidgetStyle(a.PairLabel),
		PairValue:         cloneWidgetStyle(a.PairValue),
		ProgressText:      cloneWidgetStyle(a.ProgressText),
		ProgressTrack:     cloneWidgetStyle(a.ProgressTrack),
		ProgressFill:      cloneWidgetStyle(a.ProgressFill),
		ProgressNote:      cloneWidgetStyle(a.ProgressNote),
		Commands:          cloneWidgetStyle(a.Commands),
		Cards:             cloneWidgetStyle(a.Cards),
		Card:              cloneWidgetStyle(a.Card),
		CardHover:         cloneWidgetStyle(a.CardHover),
		SelectedCard:      cloneWidgetStyle(a.SelectedCard),
		Segments:          cloneWidgetStyle(a.Segments),
		Segment:           cloneWidgetStyle(a.Segment),
		SegmentHover:      cloneWidgetStyle(a.SegmentHover),
		SelectedSegment:   cloneWidgetStyle(a.SelectedSegment),
		Switch:            cloneWidgetStyle(a.Switch),
		SwitchDisabled:    cloneWidgetStyle(a.SwitchDisabled),
		Track:             cloneWidgetStyle(a.Track),
		TrackOn:           cloneWidgetStyle(a.TrackOn),
		Thumb:             cloneWidgetStyle(a.Thumb),
		ThumbOn:           cloneWidgetStyle(a.ThumbOn),
		Left:              cloneWidgetStyle(a.Left),
		LeftOn:            cloneWidgetStyle(a.LeftOn),
		Right:             cloneWidgetStyle(a.Right),
		RightOn:           cloneWidgetStyle(a.RightOn),
		Frame:             cloneWidgetStyle(a.Frame),
		ExpandedFrame:     cloneWidgetStyle(a.ExpandedFrame),
		Heading:           cloneWidgetStyle(a.Heading),
		ExpandedHeading:   cloneWidgetStyle(a.ExpandedHeading),
		Chevron:           cloneWidgetStyle(a.Chevron),
		Body:              cloneWidgetStyle(a.Body),
		Label:             cloneWidgetStyle(a.Label),
		Row:               cloneWidgetStyle(a.Row),
		Description:       cloneWidgetStyle(a.Description),
		Rail:              cloneWidgetStyle(a.Rail),
		RailItem:          cloneWidgetStyle(a.RailItem),
		SelectedRailItem:  cloneWidgetStyle(a.SelectedRailItem),
		HelpButton:        cloneWidgetStyle(a.HelpButton),
		HelpHover:         cloneWidgetStyle(a.HelpHover),
		HelpText:          cloneWidgetStyle(a.HelpText),
		TransitionMs:      a.TransitionMs,
	}
}
