package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func (k Kit) BackupDialog(c *ui.Context, open *ui.Signal[bool], title string, busy func() bool, body, footer func()) {
	k.DialogView(c, open, DialogViewOptions{Title: title, Busy: busy, Layout: ScrollableDialog}, body, footer)
}

func (k Kit) paintScrollableDialog(c *ui.Context, backdrop, panel ui.Element, title string, body, footer func()) {
	appearance := k.style("backupDialog")
	backdrop.Style(style.Background(styleColor(k.style("backupBackdrop").Fill)))
	paint(panel, appearance).Style(style.Width(func() float32 {
		return min(appearance.Width, max(0, c.Size().Get().Width-40))
	}))
	ui.Column().Style(style.Width(style.Fill), style.MaxHeight(func() float32 {
		return max(40, c.Size().Get().Height-40-appearance.Padding[0]-appearance.Padding[2]-appearance.BorderWidth*2)
	})).Children(func() {
		titleStyle := k.style("backupTitle")
		paint(ui.Row().Style(style.AlignSelf(style.Start), style.Shrink(0), style.MarginBottom(titleStyle.MarginBottom)), titleStyle).
			Children(func() { text(c, title, titleStyle) })
		ui.ScrollView().Style(style.Width(style.Fill), style.MinHeight(0), style.Shrink(1)).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(body)
		})
		if footer != nil {
			footer()
		}
	})
}

func (k Kit) backupField(c *ui.Context, label string, content func()) {
	field, labelStyle := k.style("backupField"), k.style("backupLabel")
	ui.Column().Style(style.Width(style.Fill), style.Gap(labelStyle.MarginBottom), style.MarginBottom(field.MarginBottom)).Children(func() {
		k.backupCaption(c, label, "backupLabel")
		content()
	})
}

func (k Kit) backupCaption(c *ui.Context, value, widget string) ui.Element {
	appearance := k.style(widget)
	var caption ui.Element
	paint(ui.Row().Style(style.AlignSelf(style.Start), style.MaxWidth(style.Percent(100))), appearance).Children(func() {
		caption = text(c, value, appearance)
	})
	return caption
}

func (k Kit) BackupChoices(c *ui.Context, label string, selected *ui.Signal[string], options []SelectOption, disabled bool, onChange func()) {
	layout := k.style("backupChoices")
	choices := make([]controls.RadioOption, 0, len(options))
	for _, option := range options {
		choices = append(choices, controls.RadioOption{Value: option.Value, Label: option.Label, Disabled: option.Disabled})
	}
	k.backupField(c, label, func() {
		controls.RadioGroup(selected, controls.RadioGroupOptions{Label: label, Options: choices, Disabled: disabled, OnChange: onChange},
			controls.RadioGroupAppearance{Choice: func(radio ui.Element, option controls.RadioOption, active func() bool) {
				rest, chosen := k.style("backupChoice"), k.style("backupChoiceSelected")
				hover, chosenHover := k.style("backupChoiceHover"), k.style("backupChoiceSelectedHover")
				paint(radio, rest).Style(style.Align(style.Center), style.Dynamic(func() style.Attr {
					if active() {
						return style.Of(widgetPaint(chosen), style.Gap(chosen.ColumnGap), style.Hover(widgetPaint(chosenHover)))
					}
					return style.Of(style.Gap(rest.ColumnGap), style.Hover(widgetPaint(hover)))
				}))
				k.animatePaint(radio, rest)
				radio.Children(func() {
					mark, checked := k.style("backupRadio"), k.style("backupRadioChecked")
					box := ui.Box().Style(style.Width(mark.Width), style.Height(mark.Height), style.Shrink(0)).
						PassThrough(true)
					paint(box, mark).Style(style.Radius(mark.Width/2), style.Dynamic(func() style.Attr {
						if active() {
							return style.Of(widgetPaint(checked), style.Radius(checked.Width/2))
						}
						return style.Attr{}
					}))
					k.animatePaint(box, mark)
					text(c, option.Label, rest).PassThrough(true).
						Style(style.TextColor(func() style.Color {
							if active() {
								return styleColor(chosen.Text)
							}
							return styleColor(rest.Text)
						}))
				})
			},
				Group: func(group ui.Element) { group.Style(style.Gap(layout.ColumnGap)) },
			})
	})
}

// BackupReplaceConfirmation is the explicit opt-in before replacing clipboard history.
func (k Kit) BackupReplaceConfirmation(c *ui.Context, checked *ui.Signal[bool], label string, disabled bool) ui.Element {
	return controls.Checkbox(checked, controls.CheckboxOptions{Label: label, Disabled: func() bool { return disabled }}, func(row ui.Element) {
		rest, selected := k.style("backupReplaceConfirmation"), k.style("backupReplaceConfirmationChecked")
		row.Style(style.Width(style.Fill), style.Align(style.Center),
			style.MinHeight(rest.MinHeight), style.MarginBottom(rest.MarginBottom), style.Gap(rest.ColumnGap),
			widgetStatePaint(style.Checked, selected))
		paint(row, rest)
		k.animatePaint(row, rest)
		row.Children(func() {
			mark, checkedMark := k.style("backupReplaceMark"), k.style("backupReplaceMarkChecked")
			box := ui.Box().Style(style.Width(mark.Width), style.Height(mark.Height), style.Shrink(0),
				style.Align(style.Center), style.Justify(style.Center)).PassThrough(true)
			paint(box, mark).Style(style.Dynamic(func() style.Attr {
				if checked.Get() {
					return widgetPaint(checkedMark)
				}
				return style.Hover(widgetPaint(k.style("backupReplaceMarkHover")))
			}))
			k.animatePaint(box, mark)
			box.Children(func() {
				ui.Show(checked, func() {
					ui.Icon(backupConfirmationCheck).Style(style.Width(12), style.Height(12), style.TextColor(styleColor(checkedMark.Text))).
						PassThrough(true)
				})
			})
			text(c, label, rest).Style(style.Grow(1), style.TextColor(func() style.Color {
				if checked.Get() {
					return styleColor(selected.Text)
				}
				return styleColor(rest.Text)
			})).PassThrough(true)
		})
	})
}

var backupConfirmationCheck = icon("Check")

type BackupFieldOptions struct {
	Label, Placeholder, Error, BrowseLabel string
	Value                                  *ui.Signal[string]
	Password, ReadOnly, Disabled           bool
	OnBrowse, OnChange                     func()
}

func (k Kit) BackupField(c *ui.Context, options BackupFieldOptions) {
	k.backupField(c, options.Label, func() {
		var input ui.Element
		field := func() ui.Element {
			edit := ui.TextInputBase(options.Value)
			edit.Placeholder(options.Placeholder)
			edit.Password(options.Password)
			edit.ReadOnly(options.ReadOnly || options.Disabled)
			control := edit.Element.Label(options.Label).Disabled(options.Disabled).Invalid(options.Error != "")
			if options.OnChange != nil {
				control.OnChange(options.OnChange)
			}
			return k.styleField(c, control, "backupInput").Style(style.MinWidth(0))
		}
		if options.BrowseLabel == "" {
			input = field().Style(style.Width(style.Fill))
		} else {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(k.style("backupPathRow").ColumnGap)).Children(func() {
				input = field().Style(style.Grow(1)).Tooltip(options.Value)
				button := ui.ButtonBase().Label(options.BrowseLabel).Disabled(options.Disabled).FocusRing(true).
					Style(style.Shrink(0))
				k.paintBackupButton(c, button, "backupBrowse", options.BrowseLabel)
				if options.OnBrowse != nil {
					button.OnClick(options.OnBrowse)
				}
			})
		}
		if options.Error != "" {
			input.ErrorMessage(k.backupCaption(c, options.Error, "backupError"))
		}
	})
}

func (k Kit) BackupError(c *ui.Context, message string) {
	k.backupCaption(c, message, "backupError")
}

func (k Kit) BackupPreview(c *ui.Context, label string, entries []string) {
	if len(entries) == 0 {
		return
	}
	k.backupField(c, label, func() {
		appearance := k.style("backupPreview")
		paint(ui.Column().Style(style.Width(style.Fill)), appearance).Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(appearance.Height)).Children(func() {
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					for i, entry := range entries {
						row := k.style("backupPreviewRow")
						if i == len(entries)-1 {
							row.BorderWidth, row.BorderWidths = 0, nil
						}
						paint(text(c, entry, row).Style(style.Width(style.Fill), style.SingleLine(true)).Tooltip(entry), row)
					}
				})
			})
		})
	})
}

func (k Kit) BackupActions(c *ui.Context, cancel, submit string, busy, disabled bool, onCancel, onSubmit func()) {
	k.DialogActions(c, ScrollableDialog, controls.DialogActionsOptions{
		CancelLabel: cancel, ConfirmLabel: submit,
		Busy: func() bool { return busy }, ConfirmDisabled: func() bool { return disabled },
		OnCancel: onCancel, OnConfirm: onSubmit,
	})
}

func (k Kit) paintBackupButton(c *ui.Context, button ui.Element, widget, label string) ui.Element {
	rest, hover := k.style(widget), k.style(widget+"Hover")
	disabled := rest
	if appearance, themed := k.widgets[widget+"Disabled"]; themed {
		disabled = appearance
	}
	// The native disabled state already dims the entire control.
	disabled.Opacity = 1
	paint(button, rest).Style(style.Height(rest.Height), style.Align(style.Center), style.Cursor(style.CursorPointer),
		widgetStatePaint(style.Hover, hover), widgetStatePaint(style.Disabled, disabled, style.Cursor(style.CursorDefault)))
	k.animatePaint(button, rest)
	button.Children(func() {
		text(c, label, rest).PassThrough(true)
	})
	return button
}
