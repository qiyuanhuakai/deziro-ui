package uikit

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

type PrivacyRuleCardOptions struct {
	Title, Source, Scope, Identifier, Created      string
	RemoveLabel, CancelLabel, ConfirmLabel, Prompt string
	Confirming, Disabled                           bool
	OnRequestRemove, OnCancel, OnConfirm           func()
}

func (k Kit) PrivacyRulesHeading(c *ui.Context, label string, count *int) {
	k.SettingsListHeading(c, label, count)
}

func (k Kit) SettingsListHeading(c *ui.Context, label string, count *int) {
	style := k.style("privacyRulesHeading")
	paint(ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8), style).Children(func() {
		text(c, label, k.style("privacyRulesHeadingLabel")).Grow(1).Wrap()
		if count != nil {
			text(c, strconv.Itoa(*count), k.style("privacyRuleSource")).SingleLine()
		}
	})
}

func (k Kit) PrivacyRuleGrid(c *ui.Context, columns int, content func()) {
	k.SettingsCardGrid(c, columns, content)
}

func (k Kit) SettingsCardGrid(c *ui.Context, columns int, content func()) {
	ui.Grid(c).FillWidth().Columns(max(1, columns)).GapX(20).GapY(12).AlignItems(ui.Start).
		Margin(8, 0, 0, 0).Children(content)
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
	style := k.style("privacyRuleCard")
	paint(ui.Column(c).AlignSelf(ui.Stretch).MinWidth(0).Gap(8), style).Children(func() {
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).GapX(10).GapY(4).Children(func() {
			text(c, options.Title, k.style("privacyRuleTitle")).Wrap()
			text(c, options.Detail, k.style("privacyRuleSource")).MinWidth(0).Wrap()
		})
		body := k.style("privacyRuleScope")
		text(c, options.Description, body).Wrap()
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			for _, line := range options.Metadata {
				text(c, line, body).Wrap()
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
		Message: func() { text(c, options.Prompt, k.style("privacyRuleScope")).Wrap() },
		Actions: controls.DialogActionsAppearance{
			Row: func(row ui.Element) { row.Wrap().Gap(6).AlignItems(ui.Center).Justify(ui.Start) },
			Button: func(button ui.Element, label string, confirm, _ bool) {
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
	style := k.style(widget)
	paint(button.Height(style.Height).AlignSelf(ui.Start).Center(), k.interactive(c, button, style, false)).
		Children(func() { text(c, label, style).SingleLine().PassThrough() })
}

// SourceExclusionField draws the full-width input used for application exclusions.
func (k Kit) SourceExclusionField(c *ui.Context, value *string, label, placeholder string) ui.Element {
	return k.SettingsResizableTextArea(c, value, controls.FieldOptions{Label: label, Placeholder: placeholder}, FullWidthTextArea)
}

type PrivacyDetectionOption struct {
	Value, Label string
	Checked      bool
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
	ui.Column(c).FillWidth().MinWidth(0).Padding(group.Margin[:]...).Children(func() {
		controls.SwitchGroup(c, options, controls.SwitchGroupAppearance{
			Group: func(row ui.Element) { row.GapX(group.ColumnGap).GapY(group.RowGap) },
			Switch: func(control ui.Element, option controls.SwitchOption) {
				control.AlignItems(ui.Center).Gap(optionStyle.ColumnGap).Children(func() {
					track := ui.Box(c).Size(switchStyle.Width, switchStyle.Height).Shrink(0).PassThrough()
					if option.Disabled {
						track.Opacity(k.style("settingsSwitchDisabled").Opacity)
					}
					k.paintSettingsSwitch(c, track, option.Checked)
					text(c, option.Label, labelStyle).Wrap().PassThrough()
				})
			},
		})
	})
}

// PrivacyPatternsField draws the indented multiline input for custom detection patterns.
func (k Kit) PrivacyPatternsField(c *ui.Context, value *string, label, placeholder string) ui.Element {
	return k.SettingsResizableTextArea(c, value, controls.FieldOptions{Label: label, Placeholder: placeholder}, IndentedTextArea)
}

type SettingsTextAreaLayout uint8

const (
	FullWidthTextArea SettingsTextAreaLayout = iota
	IndentedTextArea
)

func (k Kit) SettingsResizableTextArea(c *ui.Context, value *string, options controls.FieldOptions, layout SettingsTextAreaLayout) ui.Element {
	widget, minimum := "privacySourceExclusion", float32(88)
	if layout == IndentedTextArea {
		widget, minimum = "privacyPatternsField", 0
	}
	style := k.style(widget)
	color := styleColor(style.Text).Alpha(0.55)
	render := func() ui.Element {
		return controls.ResizableTextAreaView(c, value, controls.ResizableTextAreaOptions{
			FieldOptions: options, InitialHeight: style.Height, MinHeight: max(minimum, style.MinHeight),
		}, controls.ResizableTextAreaAppearance{
			Field: func(field ui.Element) { k.styleField(c, field, widget) }, GripColor: &color,
		})
	}
	if layout != IndentedTextArea {
		return render()
	}
	var field ui.Element
	padding := k.style("privacyPatternsContainer").Padding
	ui.Column(c).FillWidth().MinWidth(0).Padding(padding[:]...).Children(func() { field = render() })
	return field
}
