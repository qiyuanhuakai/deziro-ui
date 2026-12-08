package menutree

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Action struct {
	Label       string
	Selected    bool
	Disabled    bool
	Children    []Action
	ChildrenFor func() []Action
	Run         func()
}

func (action Action) Unavailable() bool {
	return action.Disabled || action.ChildrenFor == nil && action.Children != nil && len(action.Children) == 0
}

func (action Action) Branch() bool { return action.Children != nil || action.ChildrenFor != nil }

type Skin struct {
	Panel func(panel ui.Element, submenu, sideBySide bool)
	Item  func(item ui.Element, action Action, submenu bool)
}

// FitPanels reserves space beside a parent for submenus and bounds the
// scrollable height of both levels by the owning window.
func FitPanels(c *ui.Context, root ui.Element, rootWidth, childWidth float32) func(ui.Element, bool, bool) {
	size, rootLayout := c.Size(), root.Size()
	return func(panel ui.Element, submenu, sideBySide bool) {
		panel.Style(style.Overflow(style.Scroll), style.Width(func() float32 {
			space := max(0, size.Get().Width-12)
			if !sideBySide {
				return min(rootWidth, space)
			}
			remaining := max(0, space-4)
			width := rootWidth
			if width+childWidth > remaining {
				width = min(width, remaining/2)
			}
			if submenu {
				actual := rootLayout.Get()
				bounds := root.Bounds()
				right := size.Get().Width - bounds.X - actual.Width - 10
				left := bounds.X - 10
				return min(childWidth, remaining-width, max(0, left, right))
			}
			return width
		}), style.MaxHeight(func() float32 {
			limit := size.Get().Height
			if submenu {
				limit = min(332, limit)
			}
			return max(0, limit-12)
		}))
	}
}

// Draw paints the currently open levels. MyGo owns navigation, focus and
// pointer dismissal for both button and context menus.
func Draw(menu *ui.MenuParts, panel ui.Element, actions []Action, skin Skin) {
	sideBySide := slices.ContainsFunc(actions, func(action Action) bool { return action.Branch() && !action.Unavailable() })
	draw(menu, panel, actions, skin, false, sideBySide)
}

func draw(menu *ui.MenuParts, panel ui.Element, actions []Action, skin Skin, submenu, sideBySide bool) {
	skin.Panel(panel, submenu, sideBySide)
	drawItems(menu, actions, skin, submenu)
}

func drawItems(menu *ui.MenuParts, actions []Action, skin Skin, submenu bool) {
	ui.Column().Children(func() {
		for _, action := range actions {
			var row ui.Element
			var nested *ui.MenuParts
			switch {
			case action.Branch():
				nested = menu.Submenu()
				row = nested.Trigger
			case action.Selected:
				row = menu.Item().Role(ui.RoleMenuItemRadio).Checked(true)
			default:
				row = menu.Item()
			}
			row.Label(action.Label).Disabled(action.Unavailable())
			skin.Item(row, action, submenu)
			if nested != nil {
				nested.Popup(func(child ui.Element) {
					skin.Panel(child, true, true)
					if action.ChildrenFor == nil {
						drawItems(nested, action.Children, skin, true)
					} else {
						ui.Dynamic(func() { drawItems(nested, action.ChildrenFor(), skin, true) })
					}
				})
			} else if action.Run != nil {
				row.OnClick(action.Run)
			}
		}
	})
}
