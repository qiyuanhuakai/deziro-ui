package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type FilterOption struct {
	ID    string
	Label string
}

type FilterGroupAppearance struct {
	Group  func(ui.Element)
	Choice func(ui.Element, FilterOption, func() bool)
}

// FilterGroup displays exclusive filters. Activating the selected option
// clears the bound filter to the empty value.
func FilterGroup(value *ui.Signal[string], options []FilterOption, appearance FilterGroupAppearance) {
	row := ui.Row().Style(style.Width(style.Percent(100)), style.Overflow(style.ScrollX), style.Align(style.Center))
	if appearance.Group != nil {
		appearance.Group(row)
	}
	row.Children(func() {
		for _, option := range options {
			active := func() bool { return value.Get() == option.ID }
			button := ui.ButtonBase().Key(option.ID).Label(option.Label).AccessSelected(active).
				Style(style.Cursor(style.CursorPointer))
			if appearance.Choice == nil {
				button.Children(func() { ui.Text(option.Label).PassThrough(true) })
			} else {
				appearance.Choice(button, option, active)
			}
			button.OnClick(func() {
				if active() {
					value.Set("")
				} else {
					value.Set(option.ID)
				}
			})
		}
	})
}

// FilterGroup applies the scoped recipe's button and selected paint.
func (k Kit) FilterGroup(c *ui.Context, value *ui.Signal[string], options []FilterOption) {
	FilterGroup(value, options, FilterGroupAppearance{
		Group: func(row ui.Element) { row.Style(style.Gap(6)) },
		Choice: func(button ui.Element, option FilterOption, active func() bool) {
			k.styleButtonPart(c, button, ButtonOptions{Label: option.Label}, false, false, active)
			button.Style(style.Shrink(0))
		},
	})
}
