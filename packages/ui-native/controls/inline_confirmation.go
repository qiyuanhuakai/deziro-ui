package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type InlineConfirmationOptions struct {
	Open         func() bool
	Label        string
	Prompt       string
	TriggerLabel string
	OnRequest    func()
	DialogActionsOptions
}

type InlineConfirmationAppearance struct {
	Trigger func(ui.Element)
	Panel   func(ui.Element)
	Message func()
	Actions DialogActionsAppearance
}

// InlineConfirmation keeps a confirmation within its row and returns focus to
// its trigger when closing a focused confirmation. The caller owns Open.
func InlineConfirmation(_ *ui.Context, options InlineConfirmationOptions, appearance InlineConfirmationAppearance) {
	open := func() bool { return options.Open != nil && options.Open() }
	busy := func() bool { return options.Busy != nil && options.Busy() }
	ui.Column().Children(func() {
		trigger := ui.ButtonBase().Key("inline-confirm-trigger").Label(options.TriggerLabel).
			Disabled(busy).Busy(busy).Hidden(open).FocusRing(true).OnClick(options.OnRequest).
			Style(style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
		if appearance.Trigger != nil {
			appearance.Trigger(trigger)
		} else {
			trigger.Children(func() { ui.Text(options.TriggerLabel) })
		}

		var panel ui.Element
		ui.Watch(open, func(now, previous bool) {
			if previous && !now && panel.FocusWithin() && !busy() {
				trigger.Focus()
			}
		})
		ui.Show(open, func() {
			panel = ui.Column().Key("inline-confirm-panel").Style(style.Width(style.Fill), style.Gap(8)).
				Role(ui.RoleGroup).Label(options.Label).Description(options.Prompt).Busy(busy)
			if appearance.Panel != nil {
				appearance.Panel(panel)
			}
			if options.OnCancel != nil {
				panel.OnShortcut(0, ui.KeyEscape, func() {
					if !busy() {
						options.OnCancel()
					}
				})
			}
			panel.Children(func() {
				if appearance.Message != nil {
					appearance.Message()
				} else {
					ui.Text(options.Prompt).Style(style.Wrap(true))
				}
				actions := options.DialogActionsOptions
				actions.FocusCancel = true
				DialogActions(actions, appearance.Actions)
			})
		})
	})
}
