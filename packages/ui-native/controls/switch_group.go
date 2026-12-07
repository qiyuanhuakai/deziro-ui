package controls

import "github.com/egoist/mygo/ui"

type SwitchOption struct {
	ID, Label         string
	Checked, Disabled bool
}

type SwitchGroupOptions struct {
	Label    string
	Options  []SwitchOption
	Disabled bool
	OnChange func(id string, checked bool)
}

type SwitchGroupAppearance struct {
	Group  func(ui.Element)
	Switch func(control ui.Element, option SwitchOption)
}

// SwitchGroup draws independent switches. The caller owns all checked values.
func SwitchGroup(c *ui.Context, options SwitchGroupOptions, appearance SwitchGroupAppearance) {
	group := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).Role(ui.RoleGroup).Label(options.Label)
	if appearance.Group != nil {
		appearance.Group(group)
	}
	group.Children(func() {
		for _, option := range options.Options {
			option.Disabled = option.Disabled || options.Disabled
			checked := option.Checked
			configure := func(control ui.Element) {
				control.Label(option.Label).Disabled(option.Disabled).FocusRing(true)
				if !option.Disabled {
					control.Cursor(ui.CursorPointer)
				}
			}
			var control ui.Element
			if appearance.Switch != nil {
				control = ui.SwitchBase(c.Key(option.ID), &checked)
				configure(control)
				option.Checked = checked
				appearance.Switch(control, option)
			} else {
				ui.Row(c.Key(option.ID)).AlignItems(ui.Center).Gap(5).Children(func() {
					control = ui.Switch(c, &checked)
					configure(control)
					ui.Text(c, option.Label).Wrap().PassThrough()
				})
			}
			if !option.Disabled && control.Changed() && options.OnChange != nil {
				options.OnChange(option.ID, checked)
			}
		}
	})
}
