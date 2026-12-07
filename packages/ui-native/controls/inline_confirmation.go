package controls

import "github.com/egoist/mygo/ui"

type InlineConfirmationOptions struct {
	Open         bool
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
func InlineConfirmation(c *ui.Context, options InlineConfirmationOptions, appearance InlineConfirmationAppearance) {
	type focusState struct {
		panel ui.Handle
		open  bool
	}
	container := ui.Column(c)
	state := ui.Local(container, "inline-confirmation-focus", func() focusState { return focusState{} })
	restoreFocus := state.open && !options.Open && c.FocusWithin(state.panel)
	state.open = options.Open
	container.Children(func() {
		if !options.Open {
			trigger := ui.ButtonBase(c.Key("inline-confirm-trigger")).Label(options.TriggerLabel).
				Disabled(options.Busy).FocusRing(true)
			if options.Busy {
				trigger.Cursor(ui.CursorDefault)
			} else {
				trigger.Cursor(ui.CursorPointer)
			}
			if appearance.Trigger != nil {
				appearance.Trigger(trigger)
			} else {
				trigger.Children(func() { ui.Text(c, options.TriggerLabel) })
			}
			if restoreFocus && !options.Busy {
				trigger.Focus()
			}
			if !options.Busy && trigger.Clicked() && options.OnRequest != nil {
				options.OnRequest()
			}
			return
		}

		panel := ui.Column(c.Key("inline-confirm-panel")).FillWidth().Gap(8).Role(ui.RoleGroup).
			Label(options.Label).Description(options.Prompt).Bind(&state.panel)
		if appearance.Panel != nil {
			appearance.Panel(panel)
		}
		if panel.Shortcut(0, ui.KeyEscape) && !options.Busy && options.OnCancel != nil {
			options.OnCancel()
		}
		panel.Children(func() {
			if appearance.Message != nil {
				appearance.Message()
			} else {
				ui.Text(c, options.Prompt).Wrap()
			}
			actions := options.DialogActionsOptions
			actions.FocusCancel = true
			DialogActions(c, actions, appearance.Actions)
		})
	})
}
