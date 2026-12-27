package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CheckboxOptions struct {
	Label    string
	Disabled func() bool
	OnChange func()
}

// Checkbox binds a focusable checkbox to a boolean signal.
// An appearance can paint the entire row without changing keyboard handling.
func Checkbox(value *ui.Signal[bool], options CheckboxOptions, appearance func(ui.Element)) ui.Element {
	var control ui.Element
	if appearance == nil {
		control = ui.Checkbox(value, options.Label)
	} else {
		control = ui.CheckboxBase(value).Label(options.Label).FocusRing(true)
		appearance(control)
	}
	if options.Disabled != nil {
		control.Disabled(options.Disabled)
	}
	if options.OnChange != nil {
		control.OnChange(options.OnChange)
	}
	return control.Style(style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
}

// Checkbox draws a check mark and label in this kit's local theme.
func (k Kit) Checkbox(c *ui.Context, value *ui.Signal[bool], options CheckboxOptions) ui.Element {
	k = k.inherit(c)
	return Checkbox(value, options, func(control ui.Element) {
		control.Style(style.Width(style.Fill), style.Padding(4), style.Align(style.Center), style.Gap(8),
			style.Radius(4), style.Hover(style.Background(style.Palette.SurfaceHover)))
		control.Children(func() {
			ui.Box().Style(style.Width(16), style.Height(16), style.Shrink(0), style.Align(style.Center), style.Justify(style.Center),
				style.Radius(4), style.Dynamic(func() style.Attr {
					palette := k.styleTheme(c)
					if value.Get() {
						return style.Of(style.Background(palette.Accent), style.TextColor(palette.AccentText))
					}
					return style.Of(style.Background(palette.Surface), style.BorderWidth(1), style.BorderColor(palette.Border))
				})).PassThrough(true).Children(func() {
				ui.Show(value.Get, func() { ui.Text("✓").PassThrough(true) })
			})
			ui.Text(options.Label).Style(style.Wrap(true), style.Grow(1), style.MinWidth(0),
				k.textStyle("button")).PassThrough(true)
		})
	})
}
