package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type RadioOption struct {
	Value, Label string
	Disabled     bool
}

type RadioGroupOptions struct {
	Label    string
	Options  []RadioOption
	Disabled bool
	OnChange func()
}

type RadioGroupAppearance struct {
	Group  func(ui.Element)
	Choice func(ui.Element, RadioOption, func() bool)
}

// RadioGroup attaches single-selection keyboard navigation to the caller's value.
// An appearance can decorate each radio without replacing its behavior.
func RadioGroup(value *ui.Signal[string], options RadioGroupOptions, appearance RadioGroupAppearance) ui.Element {
	group := ui.RadioGroup(func() {
		for _, option := range options.Options {
			option.Disabled = option.Disabled || options.Disabled
			control := ui.RadioBase(value, option.Value).Key(option.Value).Label(option.Label).
				Disabled(option.Disabled).FocusRing(true).
				Style(style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
			if options.OnChange != nil {
				control.OnChange(options.OnChange)
			}
			if appearance.Choice != nil {
				appearance.Choice(control, option, func() bool { return value.Get() == option.Value })
			} else {
				control.Style(style.Padding(6), style.Radius(4), style.Hover(style.Background(style.Palette.SurfaceHover)),
					style.Checked(style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))).
					Children(func() { ui.Text(option.Label).Style(style.Wrap(true)).PassThrough(true) })
			}
		}
	}).Label(options.Label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(8))
	if appearance.Group != nil {
		appearance.Group(group)
	}
	return group
}

// RadioGroup paints mutually exclusive choices with the current theme's buttons.
func (k Kit) RadioGroup(c *ui.Context, value *ui.Signal[string], options RadioGroupOptions) ui.Element {
	return RadioGroup(value, options, RadioGroupAppearance{Choice: func(control ui.Element, option RadioOption, checked func() bool) {
		k.styleButtonPart(c, control, ButtonOptions{Label: option.Label}, option.Disabled, false, checked)
	}})
}
