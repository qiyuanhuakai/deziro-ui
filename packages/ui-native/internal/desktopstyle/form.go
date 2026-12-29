// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Form() *patterns.Form {
	if k.design != nil {
		return patterns.NewForm(k.formAppearance(), k.interfaceFont, k.desktopOpacity()).WithRecipe(k.recipe)
	}
	return patterns.NewForm(k.formAppearance(), "", nil).WithRecipe(k.recipe)
}

func (k Styles) formAppearance() theme.FormAppearance {
	description := k.widget("helpText")
	if _, ok := k.widgets["settingsFieldHelpText"]; ok {
		description = k.widget("settingsFieldHelpText")
	}
	disabled, ok := k.widgets["settingsSwitchDisabled"]
	if !ok {
		disabled.Opacity = 0.56
	}
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; ok {
			skin := k.widget(name)
			return &skin
		}
		return nil
	}
	var status theme.StatusAppearance
	informationCard := k.widget("privacyRuleCard")
	if k.recipe != nil {
		status = k.recipe.StatusAppearance()
		// The legacy list row only has a top divider. A full card needs
		// the same inset on the sides as it has above and below its text.
		padding := &informationCard.Padding
		padding[1], padding[3] = padding[0], padding[2]
	}
	a := theme.FormAppearance{
		Status:              status,
		FooterButtonPressed: optional("settingsFooterCardPressed"),
		FooterLinkPressed:   optional("settingsFooterLinkPressed"),
		Readout:             k.widget("settingsDataBlock"),
		ReadoutHeading:      k.widget("settingsDataHeader"),
		ReadoutLabel:        k.widget("settingsDataLabel"),
		Value:               k.widget("settingsDataPath"),
		ValueHover:          k.widget("settingsDataPathHover"),
		ActionRow:           k.widget("settingsDataActions"),
		Action:              k.widget("settingsDataAction"),
		ActionHover:         k.widget("settingsDataActionHover"),
		Remove:              k.widget("settingsRemove"),
		RemoveIcon:          k.widget("settingsRemoveIcon"),
		FooterButton:        k.widget("settingsFooterCard"),
		FooterButtonHover:   optional("settingsFooterCardHover"),
		Caption:             k.widget("settingsFooterVersion"),
		FooterLink:          k.widget("settingsFooterLink"),
		FooterLinkHover:     optional("settingsFooterLinkHover"),
		Disclosure:          k.widget("disclosure"),
		DisclosureIcon:      k.widget("disclosureChevron"),
		Command:             k.widget("updateAction"),
		CommandHover:        k.widget("updateActionHover"),
		CommandDisabled:     k.widget("updateActionDisabled"),
		ShortcutEditor:      k.widget("hotkeyEditor"),
		ShortcutHeader:      k.widget("hotkeyEditorHeader"),
		ShortcutRemove:      k.widget("hotkeyRemove"),
		ShortcutRow:         k.widget("hotkeyRow"),
		ShortcutGroup:       k.widget("hotkeyGroup"),
		Keycap:              k.widget("hotkeyCap"),
		RecordingKeycap:     k.widget("hotkeyCapRecording"),
		ShortcutError:       k.widget("hotkeyError"),
		ListHeading:         k.widget("privacyRulesHeading"),
		ListHeadingLabel:    k.widget("privacyRulesHeadingLabel"),
		InlineAction:        k.widget("privacyRuleAction"),
		InlineCancel:        k.widget("privacyRuleCancel"),
		InformationCard:     informationCard,
		InformationTitle:    k.widget("privacyRuleTitle"),
		InformationDetail:   k.widget("privacyRuleSource"),
		InformationBody:     k.widget("privacyRuleScope"),
		TextArea:            k.widget("privacySourceExclusion"),
		TextAreaFocus:       k.widget("privacySourceExclusionFocus"),
		Indent:              k.widget("privacyPatternsContainer"),
		IndentedArea:        k.widget("privacyPatternsField"),
		IndentedAreaFocus:   k.widget("privacyPatternsFieldFocus"),
		SwitchGroup:         k.widget("privacyDetectionOptions"),
		SwitchItem:          k.widget("privacyDetectionOption"),
		SwitchLabel:         k.widget("privacyDetectionLabel"),
		PairLabel:           k.widget("updateVersion"),
		PairValue:           k.widget("updateVersionValue"),
		ProgressText:        k.widget("updateProgressText"),
		ProgressTrack:       k.widget("updateProgressTrack"),
		ProgressFill:        k.widget("updateProgressFill"),
		ProgressNote:        k.widget("updateProgressVerified"),
		Commands:            k.widget("updateActions"),
		Cards:               k.widget("settingsChoiceCards"),
		Card:                k.widget("settingsChoiceCard"),
		CardHover:           k.widget("settingsChoiceCardHover"),
		SelectedCard:        k.widget("settingsChoiceCardActive"),
		Segments:            k.widget("settingsSegments"),
		Segment:             k.widget("settingsSegment"),
		SegmentHover:        k.widget("settingsSegmentHover"),
		SelectedSegment:     k.widget("settingsSegmentActive"),
		SwitchDisabled:      disabled,
		Switch:              k.widget("settingsSwitch"),
		Track:               k.widget("settingsSwitchTrack"),
		TrackOn:             k.widget("settingsSwitchTrackOn"),
		Thumb:               k.widget("settingsSwitchThumb"),
		ThumbOn:             k.widget("settingsSwitchThumbOn"),
		Left:                k.widget("settingsSwitchLeft"),
		LeftOn:              k.widget("settingsSwitchLeftOn"),
		Right:               k.widget("settingsSwitchRight"),
		RightOn:             k.widget("settingsSwitchRightOn"),
		Frame:               k.widget("settingsGroup"),
		ExpandedFrame:       k.widget("settingsGroupOpen"),
		Heading:             k.widget("settingsGroupHeader"),
		ExpandedHeading:     k.widget("settingsGroupHeaderOpen"),
		Chevron:             k.widget("settingsGroupChevron"),
		Body:                k.widget("settingsGroupContent"),
		Label:               k.widget("settingsLabel"),
		Row:                 k.widget("settingsToggleRow"),
		Rail:                k.widget("settingsRail"),
		RailItem:            k.widget("settingsRailItem"),
		SelectedRailItem:    k.widget("settingsRailActive"),
		HelpButton:          k.widget("help"),
		HelpHover:           k.widget("helpActive"),
		HelpText:            k.widget("helpText"),
		Description:         description, TransitionMs: k.tokens.TransitionMs,
	}
	if k.design != nil {
		k.design.Form(&a)
		a.Status = status
	}
	if k.skin != nil {
		k.styleForm(&a)
	}
	k.glaze(&a.Frame)
	k.glaze(&a.ExpandedFrame)
	return a
}
