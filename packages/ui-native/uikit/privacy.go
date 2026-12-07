package uikit

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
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
	appearance := k.style("privacyRulesHeading")
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8))
	paint(row, appearance).Children(func() {
		text(c, label, k.style("privacyRulesHeadingLabel")).Style(style.Grow(1))
		if count != nil {
			text(c, strconv.Itoa(*count), k.style("privacyRuleSource")).Style(style.SingleLine(true))
		}
	})
}

func (k Kit) PrivacyRuleGrid(c *ui.Context, columns int, content func()) {
	k.SettingsCardGrid(c, columns, content)
}

func (k Kit) SettingsCardGrid(_ *ui.Context, columns int, content func()) {
	ui.Box().Style(style.Width(style.Fill), style.Columns(style.Repeat(max(1, columns), style.Fr(1))),
		style.GapX(20), style.GapY(12), style.Align(style.Start), style.MarginTop(8)).Children(content)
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

type SettingsInformationCardOptions struct {
	Title, Detail, Description string
	Metadata                   []string
	Actions                    func()
}

// SettingsInformationCard displays metadata with caller-supplied actions.
func (k Kit) SettingsInformationCard(c *ui.Context, options SettingsInformationCardOptions) {
	card := ui.Column().Style(style.AlignSelf(style.Stretch), style.MinWidth(0), style.Gap(8))
	paint(card, k.style("privacyRuleCard")).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.GapX(10), style.GapY(4)).Children(func() {
			text(c, options.Title, k.style("privacyRuleTitle"))
			text(c, options.Detail, k.style("privacyRuleSource")).Style(style.MinWidth(0))
		})
		body := k.style("privacyRuleScope")
		text(c, options.Description, body)
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			for _, line := range options.Metadata {
				text(c, line, body)
			}
		})
		if options.Actions != nil {
			options.Actions()
		}
	})
}

func (k Kit) SettingsInlineConfirmation(c *ui.Context, options controls.InlineConfirmationOptions) {
	controls.InlineConfirmation(c, options, controls.InlineConfirmationAppearance{
		Trigger: func(button ui.Element) {
			k.paintSettingsInlineAction(c, button, options.TriggerLabel, "privacyRuleAction")
		},
		Message: func() { text(c, options.Prompt, k.style("privacyRuleScope")) },
		Actions: controls.DialogActionsAppearance{
			Row: func(row ui.Element) {
				row.Style(style.Wrap(true), style.Gap(6), style.Align(style.Center), style.Justify(style.Start))
			},
			Button: func(button ui.Element, label string, confirm bool) {
				if confirm {
					k.paintRemoveButton(c, button, label, false)
				} else {
					k.paintSettingsInlineAction(c, button, label, "privacyRuleCancel")
				}
			},
		},
	})
}

func (k Kit) paintSettingsInlineAction(c *ui.Context, button ui.Element, label, widget string) {
	appearance := k.style(widget)
	button.Style(style.Height(appearance.Height), style.AlignSelf(style.Start), style.Align(style.Center), style.Justify(style.Center))
	k.paintButton(c, button, label, widget)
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
	group, optionStyle, labelStyle := k.style("privacyDetectionOptions"), k.style("privacyDetectionOption"), k.style("privacyDetectionLabel")
	switchStyle := k.style("settingsSwitch")
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(group.Margin[0], group.Margin[1:]...)).Children(func() {
		controls.SwitchGroup(c, options, controls.SwitchGroupAppearance{
			Group: func(row ui.Element) { row.Style(style.GapX(group.ColumnGap), style.GapY(group.RowGap)) },
			Switch: func(control ui.Element, option controls.SwitchOption) {
				control.Style(style.Align(style.Center), style.Gap(optionStyle.ColumnGap)).Children(func() {
					track := ui.Box().PassThrough(true).
						Style(style.Width(switchStyle.Width), style.Height(switchStyle.Height), style.Shrink(0))
					k.paintSettingsSwitch(track, option.Checked.Get)
					if option.Disabled {
						track.Style(style.Opacity(k.style("settingsSwitchDisabled").Opacity))
					}
					text(c, option.Label, labelStyle).PassThrough(true)
				})
			},
		})
	})
}

// PrivacyPatternsField draws the indented multiline input for custom detection patterns.
func (k Kit) PrivacyPatternsField(c *ui.Context, value *ui.Signal[string], label, placeholder string) ui.Element {
	input := k.SettingsResizableTextArea(c, value, controls.FieldOptions{Label: label, Placeholder: placeholder}, IndentedTextArea)
	return input.Element
}

type SettingsTextAreaLayout uint8

const (
	FullWidthTextArea SettingsTextAreaLayout = iota
	IndentedTextArea
)

// SettingsResizableTextArea returns the typed input for composition-aware clients.
func (k Kit) SettingsResizableTextArea(c *ui.Context, value *ui.Signal[string], options controls.FieldOptions, layout SettingsTextAreaLayout) *ui.TextAreaElement {
	widget, minimum := "privacySourceExclusion", float32(88)
	if layout == IndentedTextArea {
		widget, minimum = "privacyPatternsField", 0
	}
	appearance := k.style(widget)
	color := styleColor(appearance.Text).Alpha(0.55)
	var input *ui.TextAreaElement
	render := func() {
		controls.ResizableTextAreaView(c, value, controls.ResizableTextAreaOptions{
			FieldOptions: options, InitialHeight: appearance.Height, MinHeight: max(minimum, appearance.MinHeight),
		}, controls.ResizableTextAreaAppearance{
			Field: func(field ui.Element) { k.styleField(c, field, widget) },
			Input: func(field *ui.TextAreaElement) { input = field }, GripColor: &color,
		})
	}
	if layout == IndentedTextArea {
		padding := k.style("privacyPatternsContainer").Padding
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(padding[0], padding[1:]...)).Children(render)
	} else {
		render()
	}
	return input
}
