package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func (k Kit) BackupDialog(c *ui.Context, open *bool, title string, busy bool, body, footer func()) {
	k.DialogView(c, open, DialogViewOptions{Title: title, Busy: busy, Layout: ScrollableDialog}, body, footer)
}

func (k Kit) paintScrollableDialog(c *ui.Context, backdrop, panel ui.Element, title string, body, footer func()) {
	style := k.style("backupDialog")
	backdrop.Background(styleColor(k.style("backupBackdrop").Fill))
	width, height := c.Size()
	paint(panel.Width(min(style.Width, max(0, width-40))), style)
	maxHeight := max(40, height-40-style.Padding[0]-style.Padding[2]-style.BorderWidth*2)
	ui.Column(c).FillWidth().MaxHeight(maxHeight).Children(func() {
		titleStyle := k.style("backupTitle")
		paint(ui.Row(c).AlignSelf(ui.Start).Shrink(0).Margin(0, 0, titleStyle.MarginBottom), titleStyle).
			Children(func() { text(c, title, titleStyle).Wrap() })
		ui.Scroll(c).FillWidth().MinHeight(0).Shrink(1).Children(func() {
			ui.Column(c).FillWidth().Children(body)
		})
		if footer != nil {
			footer()
		}
	})
}

func (k Kit) backupField(c *ui.Context, label string, content func()) {
	style, labelStyle := k.style("backupField"), k.style("backupLabel")
	ui.Column(c).FillWidth().Gap(labelStyle.MarginBottom).Margin(0, 0, style.MarginBottom).Children(func() {
		k.backupCaption(c, label, "backupLabel")
		content()
	})
}

func (k Kit) backupCaption(c *ui.Context, value, widget string) ui.Element {
	style := k.style(widget)
	var caption ui.Element
	paint(ui.Row(c).AlignSelf(ui.Start).MaxWidthPercent(100), style).Children(func() {
		caption = text(c, value, style).Wrap()
	})
	return caption
}

func (k Kit) BackupChoices(c *ui.Context, label string, selected *string, options []SelectOption, disabled bool) bool {
	style := k.style("backupChoices")
	changed := false
	k.backupField(c, label, func() {
		ui.RadioGroup(c, func() {
			for _, option := range options {
				radio := ui.RadioBase(c, selected, option.Value).Label(option.Label).
					Disabled(disabled || option.Disabled).FocusRing(true).AlignItems(ui.Center).Cursor(actionCursor(disabled || option.Disabled))
				widget := "backupChoice"
				if *selected == option.Value {
					widget += "Selected"
				}
				if radio.Hovered() && !disabled && !option.Disabled {
					widget += "Hover"
				}
				choice := k.style(widget)
				paint(radio.Gap(choice.ColumnGap), k.animatePaint(radio, choice)).Children(func() {
					widget := "backupRadio"
					if *selected == option.Value {
						widget += "Checked"
					}
					mark := k.style(widget)
					box := ui.Box(c).Size(mark.Width, mark.Height).Shrink(0).PassThrough()
					paint(box, k.animatePaint(box, mark)).Radius(mark.Width / 2)
					text(c, option.Label, choice).Wrap().PassThrough()
				})
				changed = radio.Changed() || changed
			}
		}).Label(label).Row().Wrap().Gap(style.ColumnGap)
	})
	return changed
}

// BackupReplaceConfirmation is the explicit opt-in before replacing clipboard history.
func (k Kit) BackupReplaceConfirmation(c *ui.Context, checked *bool, label string, disabled bool) ui.Element {
	widget := "backupReplaceConfirmation"
	if *checked {
		widget += "Checked"
	}
	style := k.style(widget)
	row := ui.CheckboxBase(c, checked).Label(label).FillWidth().Disabled(disabled).FocusRing(true).
		MinHeight(style.MinHeight).Margin(0, 0, style.MarginBottom).Gap(style.ColumnGap).AlignItems(ui.Center).Cursor(actionCursor(disabled))
	paint(row, k.animatePaint(row, style)).Children(func() {
		widget := "backupReplaceMark"
		if *checked {
			widget += "Checked"
		} else if row.Hovered() && !disabled {
			widget += "Hover"
		}
		mark := k.style(widget)
		box := ui.Box(c).Size(mark.Width, mark.Height).Shrink(0).Center().PassThrough()
		paint(box, k.animatePaint(box, mark))
		if *checked {
			box.Children(func() {
				ui.Icon(c, backupConfirmationCheck).Size(12, 12).TextColor(styleColor(mark.Text)).PassThrough()
			})
		}
		text(c, label, style).Grow(1).Wrap().PassThrough()
	})
	return row
}

var backupConfirmationCheck = icon("Check")

type BackupFieldOptions struct {
	Label, Placeholder, Error, BrowseLabel string
	Value                                  *string
	Password, ReadOnly, Disabled           bool
	OnBrowse                               func()
}

func (k Kit) BackupField(c *ui.Context, options BackupFieldOptions) {
	k.backupField(c, options.Label, func() {
		var input ui.Element
		field := func() ui.Element {
			edit := ui.TextInputBase(c, options.Value).Label(options.Label).Placeholder(options.Placeholder).
				ReadOnly(options.ReadOnly || options.Disabled).Disabled(options.Disabled)
			edit.Invalid(options.Error != "")
			if options.Password {
				edit.Password()
			}
			return k.styleField(c, edit, "backupInput").MinWidth(0)
		}
		if options.BrowseLabel == "" {
			input = field().FillWidth()
		} else {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(k.style("backupPathRow").ColumnGap).Children(func() {
				input = field().Grow(1)
				if *options.Value != "" {
					input.Tooltip(*options.Value)
				}
				if k.backupButton(c, "backupBrowse", options.BrowseLabel, options.Disabled).Shrink(0).Clicked() && options.OnBrowse != nil {
					options.OnBrowse()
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
		style := k.style("backupPreview")
		paint(ui.Column(c).FillWidth(), style).Children(func() {
			ui.Scroll(c).FillWidth().MaxHeight(style.Height).Children(func() {
				ui.Column(c).FillWidth().Children(func() {
					for i, entry := range entries {
						row := k.style("backupPreviewRow")
						if i == len(entries)-1 {
							row.BorderWidth, row.BorderWidths = 0, nil
						}
						paint(text(c, entry, row).FillWidth().SingleLine().Tooltip(entry), row)
					}
				})
			})
		})
	})
}

func (k Kit) BackupActions(c *ui.Context, cancel, submit string, busy, disabled bool, onCancel, onSubmit func()) {
	k.DialogActions(c, ScrollableDialog, controls.DialogActionsOptions{
		CancelLabel: cancel, ConfirmLabel: submit, Busy: busy, ConfirmDisabled: disabled, OnCancel: onCancel, OnConfirm: onSubmit,
	})
}

func (k Kit) backupButton(c *ui.Context, widget, label string, disabled bool) ui.Element {
	button := ui.ButtonBase(c).Label(label).Disabled(disabled).FocusRing(true).Cursor(actionCursor(disabled))
	return k.paintBackupButton(c, button, widget, label, disabled)
}

func (k Kit) paintBackupButton(c *ui.Context, button ui.Element, widget, label string, disabled bool) ui.Element {
	button.AlignItems(ui.Center)
	style := k.style(widget)
	if disabled {
		if disabledStyle, themed := k.widgets[widget+"Disabled"]; themed {
			style = disabledStyle
		}
		// MyGo's disabled state already paints the control at half opacity.
		style.Opacity = 1
	} else if button.Hovered() {
		style = k.style(widget + "Hover")
	}
	style = k.animatePaint(button, style)
	paint(button.Height(style.Height), style).Children(func() {
		text(c, label, style).Wrap().PassThrough()
	})
	return button
}
