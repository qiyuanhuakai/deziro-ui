package uikit

import (
	"github.com/egoist/mygo/style"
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
	Busy              func() bool
	Layout            DialogLayout
}

// DialogView preserves preset geometry for editor, confirmation and scrollable
// layouts. The caller supplies the content, open state and application actions.
func (k Kit) DialogView(c *ui.Context, open *ui.Signal[bool], options DialogViewOptions, body, footer func()) {
	controls.DialogView(open, controls.DialogOptions{Title: options.Title, Busy: options.Busy}, func(backdrop, panel ui.Element) {
		if options.Layout == ScrollableDialog {
			k.paintScrollableDialog(c, backdrop, panel, options.Title, body, footer)
			return
		}

		widget := "tag"
		if options.Layout == ConfirmationDialog {
			widget = "confirm"
		}
		appearance := k.style(widget)
		backdrop.Style(style.Background(styleColor(k.style(widget + "Backdrop").Fill)))
		panel.Style(style.Width(func() float32 {
			return min(max(0, c.Size().Get().Width-24), appearance.Width)
		}), style.MinHeight(appearance.Height))
		paint(panel, appearance)
		ui.Column().Style(style.Gap(12)).Children(func() {
			if options.CloseLabel == "" {
				ui.Row().Style(style.Align(style.Center)).Children(func() {
					text(c, options.Title, k.style(widget+"Title")).Style(style.Grow(1))
				})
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

func (k Kit) dialogHeading(c *ui.Context, open *ui.Signal[bool], title, label string, busy func() bool) {
	heading := k.style("tagHeading")
	ui.Row().Style(style.Width(style.Fill), style.MinHeight(heading.Height), style.Align(style.Start), style.Gap(heading.ColumnGap)).Children(func() {
		text(c, title, k.style("tagTitle")).Style(style.Grow(1))
		appearance, symbol := k.style("tagClose"), k.style("tagCloseIcon")
		disabled := func() bool { return busy != nil && busy() }
		button := ui.ButtonBase().Label(label).Tooltip(label).Disabled(disabled).
			Style(style.Width(appearance.Width), style.Height(appearance.Height), style.Align(style.Center), style.Justify(style.Center),
				style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
		paint(button, appearance).Children(func() {
			ui.Icon(closeIcon).Style(style.Width(symbol.Width), style.Height(symbol.Height), style.TextColor(styleColor(symbol.Text))).PassThrough(true)
		})
		button.OnClick(func() {
			if !disabled() {
				open.Set(false)
			}
		})
	})
}

// DialogActions gives a cancel/confirm pair the selected layout's style.
func (k Kit) DialogActions(c *ui.Context, layout DialogLayout, options controls.DialogActionsOptions) {
	appearance := controls.DialogActionsAppearance{
		Row: func(row ui.Element) { row.Style(style.Gap(6), style.Wrap(true)) },
		Button: func(button ui.Element, label string, _ bool) {
			k.paintStandardButton(c, button, ButtonOptions{Label: label})
		},
	}
	if layout == ScrollableDialog {
		actions := k.style("backupActions")
		appearance = controls.DialogActionsAppearance{
			Row: func(row ui.Element) {
				row.Style(style.Width(style.Fill), style.Shrink(0), style.MarginTop(actions.MarginTop),
					style.Gap(actions.ColumnGap), style.Wrap(true))
			},
			Button: func(button ui.Element, label string, confirm bool) {
				widget := "backupCancel"
				if confirm {
					widget = "backupSubmit"
				}
				k.paintBackupButton(c, button, widget, label)
			},
		}
	}
	controls.DialogActions(options, appearance)
}

type ConfirmationOptions struct {
	DialogViewOptions
	Message, CancelLabel, ConfirmLabel string
	Confirm                            func()
}

// Confirmation draws a safe, initially focused cancel action. Confirm may
// leave the dialog open while an application completes the requested work.
func (k Kit) Confirmation(c *ui.Context, open *ui.Signal[bool], options ConfirmationOptions) {
	k.DialogView(c, open, options.DialogViewOptions, func() {
		gap := float32(12)
		prefix := "confirm"
		if options.Layout == EditorDialog {
			prefix = "tagConfirm"
			gap = k.style("tagConfirmActions").ColumnGap
			message := k.style("tagConfirmMessage")
			text(c, options.Message, message).Style(style.MarginBottom(max(0, message.MarginBottom-12)))
		} else {
			text(c, options.Message, k.style("confirmMessage"))
			ui.Box().Style(style.Height(0))
		}
		controls.DialogActions(controls.DialogActionsOptions{
			CancelLabel: options.CancelLabel, ConfirmLabel: options.ConfirmLabel,
			Busy: options.Busy, FocusCancel: true, OnCancel: func() { open.Set(false) }, OnConfirm: options.Confirm,
		}, controls.DialogActionsAppearance{
			Row: func(row ui.Element) { row.Style(style.Width(style.Fill), style.Gap(gap)) },
			Button: func(button ui.Element, label string, confirm bool) {
				widget := prefix + "Cancel"
				if confirm {
					widget = prefix + "Primary"
				}
				k.paintButton(c, button, label, widget)
			},
		})
	}, nil)
}
