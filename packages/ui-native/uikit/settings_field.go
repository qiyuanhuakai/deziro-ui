package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SettingsFieldOptions = patterns.FormRowOptions

// Form adapts an existing widget catalog, including imported CSS themes.
func (k Kit) Form() *patterns.Form {
	description := k.style("helpText")
	if _, ok := k.widgets["settingsFieldHelpText"]; ok {
		description = k.style("settingsFieldHelpText")
	}
	disabled, ok := k.widgets["settingsSwitchDisabled"]
	if !ok {
		disabled.Opacity = 0.56
	}
	optional := func(name string) *theme.WidgetStyle {
		if _, ok := k.widgets[name]; ok {
			skin := k.style(name)
			return &skin
		}
		return nil
	}
	return patterns.NewForm(theme.FormAppearance{
		FooterButtonPressed: optional("settingsFooterCardPressed"),
		FooterLinkPressed:   optional("settingsFooterLinkPressed"),
		Readout:             k.style("settingsDataBlock"),
		ReadoutHeading:      k.style("settingsDataHeader"),
		ReadoutLabel:        k.style("settingsDataLabel"),
		Value:               k.style("settingsDataPath"),
		ValueHover:          k.style("settingsDataPathHover"),
		ActionRow:           k.style("settingsDataActions"),
		Action:              k.style("settingsDataAction"),
		ActionHover:         k.style("settingsDataActionHover"),
		Remove:              k.style("settingsRemove"),
		RemoveIcon:          k.style("settingsRemoveIcon"),
		FooterButton:        k.style("settingsFooterCard"),
		FooterButtonHover:   optional("settingsFooterCardHover"),
		Caption:             k.style("settingsFooterVersion"),
		FooterLink:          k.style("settingsFooterLink"),
		FooterLinkHover:     optional("settingsFooterLinkHover"),
		Disclosure:          k.style("disclosure"),
		DisclosureIcon:      k.style("disclosureChevron"),
		Command:             k.style("updateAction"),
		CommandHover:        k.style("updateActionHover"),
		CommandDisabled:     k.style("updateActionDisabled"),
		ShortcutEditor:      k.style("hotkeyEditor"),
		ShortcutHeader:      k.style("hotkeyEditorHeader"),
		ShortcutRemove:      k.style("hotkeyRemove"),
		ShortcutRow:         k.style("hotkeyRow"),
		ShortcutGroup:       k.style("hotkeyGroup"),
		Keycap:              k.style("hotkeyCap"),
		RecordingKeycap:     k.style("hotkeyCapRecording"),
		ShortcutError:       k.style("hotkeyError"),
		ListHeading:         k.style("privacyRulesHeading"),
		ListHeadingLabel:    k.style("privacyRulesHeadingLabel"),
		InlineAction:        k.style("privacyRuleAction"),
		InlineCancel:        k.style("privacyRuleCancel"),
		InformationCard:     k.style("privacyRuleCard"),
		InformationTitle:    k.style("privacyRuleTitle"),
		InformationDetail:   k.style("privacyRuleSource"),
		InformationBody:     k.style("privacyRuleScope"),
		TextArea:            k.style("privacySourceExclusion"),
		TextAreaFocus:       k.style("privacySourceExclusionFocus"),
		Indent:              k.style("privacyPatternsContainer"),
		IndentedArea:        k.style("privacyPatternsField"),
		IndentedAreaFocus:   k.style("privacyPatternsFieldFocus"),
		SwitchGroup:         k.style("privacyDetectionOptions"),
		SwitchItem:          k.style("privacyDetectionOption"),
		SwitchLabel:         k.style("privacyDetectionLabel"),
		PairLabel:           k.style("updateVersion"),
		PairValue:           k.style("updateVersionValue"),
		ProgressText:        k.style("updateProgressText"),
		ProgressTrack:       k.style("updateProgressTrack"),
		ProgressFill:        k.style("updateProgressFill"),
		ProgressNote:        k.style("updateProgressVerified"),
		Commands:            k.style("updateActions"),
		Cards:               k.style("settingsChoiceCards"),
		Card:                k.style("settingsChoiceCard"),
		CardHover:           k.style("settingsChoiceCardHover"),
		SelectedCard:        k.style("settingsChoiceCardActive"),
		Segments:            k.style("settingsSegments"),
		Segment:             k.style("settingsSegment"),
		SegmentHover:        k.style("settingsSegmentHover"),
		SelectedSegment:     k.style("settingsSegmentActive"),
		SwitchDisabled:      disabled,
		Switch:              k.style("settingsSwitch"),
		Track:               k.style("settingsSwitchTrack"),
		TrackOn:             k.style("settingsSwitchTrackOn"),
		Thumb:               k.style("settingsSwitchThumb"),
		ThumbOn:             k.style("settingsSwitchThumbOn"),
		Left:                k.style("settingsSwitchLeft"),
		LeftOn:              k.style("settingsSwitchLeftOn"),
		Right:               k.style("settingsSwitchRight"),
		RightOn:             k.style("settingsSwitchRightOn"),
		Frame:               k.style("settingsGroup"),
		ExpandedFrame:       k.style("settingsGroupOpen"),
		Heading:             k.style("settingsGroupHeader"),
		ExpandedHeading:     k.style("settingsGroupHeaderOpen"),
		Chevron:             k.style("settingsGroupChevron"),
		Body:                k.style("settingsGroupContent"),
		Label:               k.style("settingsLabel"),
		Row:                 k.style("settingsToggleRow"),
		Rail:                k.style("settingsRail"),
		RailItem:            k.style("settingsRailItem"),
		SelectedRailItem:    k.style("settingsRailActive"),
		HelpButton:          k.style("help"),
		HelpHover:           k.style("helpActive"),
		HelpText:            k.style("helpText"),
		Description:         description, TransitionMs: k.palette().TransitionMs,
	}, "", nil)
}

func (k Kit) SettingsField(c *ui.Context, options SettingsFieldOptions) ui.Element {
	return k.Form().Row(c, options)
}
func (k Kit) SettingsFieldLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	return k.Form().FieldLabel(c, label, helpLabel, description)
}
func (k Kit) SettingsInlineLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	return k.Form().InlineLabel(c, label, helpLabel, description)
}

// SettingsNumberField selects the value on focus and commits on Enter or blur.
func (k Kit) SettingsNumberField(c *ui.Context, value *ui.Signal[string], label string, readOnly func() bool, onCommit func(string)) *ui.TextInputElement {
	return controls.BindFieldCommit(c, k.NumberField(c, value, label), value, readOnly, onCommit)
}

func (k Kit) SettingHelp(c *ui.Context, label string, open *ui.Signal[bool], help string) {
	k.Form().Help(c, label, open, help)
}
