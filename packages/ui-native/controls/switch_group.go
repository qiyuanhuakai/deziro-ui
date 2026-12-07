package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SwitchOption struct {
	ID, Label string
	Checked   *ui.Signal[bool]
	Disabled  bool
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
func SwitchGroup(_ *ui.Context, options SwitchGroupOptions, appearance SwitchGroupAppearance) {
	group := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(8)).
		Role(ui.RoleGroup).Label(options.Label)
	if appearance.Group != nil {
		appearance.Group(group)
	}
	group.Children(func() {
		for _, option := range options.Options {
			option.Disabled = option.Disabled || options.Disabled
			if option.Checked == nil {
				option.Checked = ui.NewSignal(false)
			}
			configure := func(control ui.Element) {
				control.Label(option.Label).Disabled(option.Disabled).FocusRing(true)
				if !option.Disabled {
					control.Style(style.Cursor(style.CursorPointer))
				}
				if options.OnChange != nil {
					control.OnChange(func() { options.OnChange(option.ID, option.Checked.Peek()) })
				}
			}
			if appearance.Switch != nil {
				control := ui.SwitchBase(option.Checked).Key(option.ID)
				configure(control)
				appearance.Switch(control, option)
			} else {
				ui.Row().Key(option.ID).Style(style.Align(style.Center), style.Gap(5)).Children(func() {
					configure(ui.Switch(option.Checked, ""))
					ui.Text(option.Label).Style(style.Wrap(true)).PassThrough(true)
				})
			}
		}
	})
}
