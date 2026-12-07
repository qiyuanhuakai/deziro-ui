package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

type DialogLayout uint8

const (
	EditorDialog DialogLayout = iota
	ConfirmationDialog
	ScrollableDialog
)

type DialogViewOptions struct {
	Title, CloseLabel string
	Busy              bool
	Layout            DialogLayout
}

// DialogView preserves preset geometry for editor, confirmation and scrollable
// layouts. The caller supplies the content, open state and application actions.
func (k Kit) DialogView(c *ui.Context, open *bool, options DialogViewOptions, body, footer func()) ui.Element {
	return controls.DialogView(c, open, controls.DialogOptions{Title: options.Title, Busy: options.Busy}, func(backdrop, panel ui.Element) {
		if options.Layout == ScrollableDialog {
			k.paintScrollableDialog(c, backdrop, panel, options.Title, body, footer)
			return
		}

		widget := "tag"
		if options.Layout == ConfirmationDialog {
			widget = "confirm"
		}
		style := k.style(widget)
		backdrop.Background(styleColor(k.style(widget + "Backdrop").Fill))
		width, _ := c.Size()
		paint(panel.Width(min(max(0, width-24), style.Width)).MinHeight(style.Height), style)
		ui.Column(c).Gap(12).Children(func() {
			if options.CloseLabel == "" {
				ui.Row(c).AlignItems(ui.Center).Children(func() { text(c, options.Title, k.style(widget+"Title")).Grow(1) })
			} else {
				k.dialogHeading(c, open, options.Title, options.CloseLabel, options.Busy)
			}
			body()
			if footer != nil {
				footer()
			}
		})
	})
}

func (k Kit) dialogHeading(c *ui.Context, open *bool, title, label string, busy bool) {
	heading := k.style("tagHeading")
	ui.Row(c).FillWidth().MinHeight(heading.Height).AlignItems(ui.Start).Gap(heading.ColumnGap).Children(func() {
		text(c, title, k.style("tagTitle")).Grow(1)
		style, symbol := k.style("tagClose"), k.style("tagCloseIcon")
		button := ui.ButtonBase(c).Label(label).Tooltip(label).Size(style.Width, style.Height).
			Center().Disabled(busy).Cursor(actionCursor(busy))
		paint(button, style).Children(func() {
			ui.Icon(c, closeIcon).Size(symbol.Width, symbol.Height).TextColor(styleColor(symbol.Text)).PassThrough()
		})
		if button.Clicked() {
			*open = false
		}
	})
}

// DialogActions gives a cancel/confirm pair the selected layout's style.
func (k Kit) DialogActions(c *ui.Context, layout DialogLayout, options controls.DialogActionsOptions) {
	appearance := controls.DialogActionsAppearance{
		Row: func(row ui.Element) { row.Gap(6).Wrap() },
		Button: func(button ui.Element, label string, _, disabled bool) {
			k.paintStandardButton(c, button, ButtonOptions{Label: label, Disabled: disabled})
		},
	}
	if layout == ScrollableDialog {
		style := k.style("backupActions")
		appearance = controls.DialogActionsAppearance{
			Row: func(row ui.Element) {
				row.FillWidth().Shrink(0).Margin(style.MarginTop, 0, 0).Gap(style.ColumnGap).Wrap()
			},
			Button: func(button ui.Element, label string, confirm, disabled bool) {
				widget := "backupCancel"
				if confirm {
					widget = "backupSubmit"
				}
				k.paintBackupButton(c, button, widget, label, disabled)
			},
		}
	}
	controls.DialogActions(c, options, appearance)
}

type ConfirmationOptions struct {
	DialogViewOptions
	Message, CancelLabel, ConfirmLabel string
	Confirm                            func()
}

// Confirmation draws a safe, initially focused cancel action. Confirm may
// leave the dialog open while an application completes the requested work.
func (k Kit) Confirmation(c *ui.Context, open *bool, options ConfirmationOptions) {
	k.DialogView(c, open, options.DialogViewOptions, func() {
		gap := float32(12)
		prefix := "confirm"
		if options.Layout == EditorDialog {
			prefix = "tagConfirm"
			gap = k.style("tagConfirmActions").ColumnGap
			message := k.style("tagConfirmMessage")
			text(c, options.Message, message).Wrap().Margin(0, 0, max(0, message.MarginBottom-12))
		} else {
			text(c, options.Message, k.style("confirmMessage")).Wrap()
			ui.Box(c).Height(0)
		}
		controls.DialogActions(c, controls.DialogActionsOptions{
			CancelLabel: options.CancelLabel, ConfirmLabel: options.ConfirmLabel,
			Busy: options.Busy, FocusCancel: true, OnCancel: func() { *open = false }, OnConfirm: options.Confirm,
		}, controls.DialogActionsAppearance{
			Row: func(row ui.Element) { row.FillWidth().Gap(gap) },
			Button: func(button ui.Element, label string, confirm, _ bool) {
				widget := prefix + "Cancel"
				if confirm {
					widget = prefix + "Primary"
				}
				k.paintButton(c, button, label, widget)
			},
		})
	}, nil)
}
