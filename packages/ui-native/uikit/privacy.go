package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type PrivacyRuleCardOptions struct {
	Title, Source, Scope, Identifier, Created      string
	RemoveLabel, CancelLabel, ConfirmLabel, Prompt string
	Confirming, Disabled                           func() bool
	OnRequestRemove, OnCancel, OnConfirm           func()
}

func (k Kit) PrivacyRulesHeading(c *ui.Context, label string, count *int) {
	k.SettingsListHeading(c, label, count)
}

func (k Kit) SettingsListHeading(c *ui.Context, label string, count *int) {
	k.Form().ListHeading(c, label, count)
}

func (k Kit) PrivacyRuleGrid(c *ui.Context, columns int, content func()) {
	k.SettingsCardGrid(c, columns, content)
}

func (k Kit) SettingsCardGrid(c *ui.Context, columns int, content func()) {
	k.Form().CardGrid(c, columns, content)
}

func (k Kit) PrivacyRuleCard(c *ui.Context, options PrivacyRuleCardOptions) {
	k.SettingsInformationCard(c, SettingsInformationCardOptions{
		Title: options.Title, Detail: options.Source, Description: options.Scope,
		Metadata: []string{options.Identifier, options.Created},
		Actions: func() {
			k.SettingsInlineConfirmation(c, controls.InlineConfirmationOptions{
				Open: options.Confirming, Label: options.ConfirmLabel, Prompt: options.Prompt,
				TriggerLabel: options.RemoveLabel, OnRequest: options.OnRequestRemove,
				DialogActionsOptions: controls.DialogActionsOptions{
					CancelLabel: options.CancelLabel, ConfirmLabel: options.RemoveLabel,
					Busy: options.Disabled, OnCancel: options.OnCancel, OnConfirm: options.OnConfirm,
				},
			})
		},
	})
}

type SettingsInformationCardOptions = patterns.InformationCardOptions

func (k Kit) SettingsInformationCard(c *ui.Context, options SettingsInformationCardOptions) {
	k.Form().InformationCard(c, options)
}
func (k Kit) SettingsInlineConfirmation(c *ui.Context, options controls.InlineConfirmationOptions) {
	k.Form().InlineConfirmation(c, options)
}

// SourceExclusionField draws the full-width input used for application exclusions.
func (k Kit) SourceExclusionField(c *ui.Context, value *ui.Signal[string], label, placeholder string) ui.Element {
	input := k.SettingsResizableTextArea(c, value, controls.FieldOptions{Label: label, Placeholder: placeholder}, FullWidthTextArea)
	return input.Element
}

type PrivacyDetectionOption struct {
	Value, Label string
	Checked      *ui.Signal[bool]
}

// PrivacyDetectionOptions lays out labeled switches that wrap as a group.
func (k Kit) PrivacyDetectionOptions(c *ui.Context, options []PrivacyDetectionOption, disabled bool, change func(string, bool)) {
	switches := make([]controls.SwitchOption, 0, len(options))
	for _, option := range options {
		switches = append(switches, controls.SwitchOption{ID: option.Value, Label: option.Label, Checked: option.Checked})
	}
	k.SettingsSwitchGroup(c, controls.SwitchGroupOptions{Options: switches, Disabled: disabled, OnChange: change})
}

func (k Kit) SettingsSwitchGroup(c *ui.Context, options controls.SwitchGroupOptions) {
	k.Form().SwitchGroup(c, options)
}

// PrivacyPatternsField draws the indented multiline input for custom detection patterns.
func (k Kit) PrivacyPatternsField(c *ui.Context, value *ui.Signal[string], label, placeholder string) ui.Element {
	input := k.SettingsResizableTextArea(c, value, controls.FieldOptions{Label: label, Placeholder: placeholder}, IndentedTextArea)
	return input.Element
}

type SettingsTextAreaLayout = patterns.TextAreaLayout

const (
	FullWidthTextArea = patterns.FullWidthTextArea
	IndentedTextArea  = patterns.IndentedTextArea
)

func (k Kit) SettingsResizableTextArea(c *ui.Context, value *ui.Signal[string], options controls.FieldOptions, layout SettingsTextAreaLayout) *ui.TextAreaElement {
	return k.Form().ResizableTextArea(c, value, options, layout)
}
