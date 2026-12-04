package menutree

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type Action struct {
	Label    string
	Selected bool
	Disabled bool
	Children []Action
	Run      func()
}

func (action Action) Unavailable() bool {
	return action.Disabled || action.Children != nil && len(action.Children) == 0
}

type Skin struct {
	Panel func(panel ui.Element, submenu, sideBySide bool)
	Item  func(item ui.Element, action Action, submenu bool)
}

// Draw paints the currently open levels. MyGo owns navigation, focus and
// pointer dismissal for both button and context menus.
func Draw(c *ui.Context, menu ui.MenuParts, panel ui.Element, actions []Action, skin Skin) {
	sideBySide := slices.ContainsFunc(actions, func(action Action) bool { return len(action.Children) != 0 })
	draw(c, menu, panel, actions, skin, false, sideBySide)
}

func draw(c *ui.Context, menu ui.MenuParts, panel ui.Element, actions []Action, skin Skin, submenu, sideBySide bool) {
	skin.Panel(panel, submenu, sideBySide)
	ui.Column(c).Children(func() {
		for _, action := range actions {
			var row ui.Element
			switch {
			case action.Children != nil:
				row = menu.SubmenuItem()
			case action.Selected:
				row = menu.RadioItem(true)
			default:
				row = menu.Item()
			}
			row.Label(action.Label).Disabled(action.Unavailable())
			skin.Item(row, action, submenu)
			if action.Children != nil {
				menu.Submenu(row, func(child ui.Element) {
					draw(c, menu, child, action.Children, skin, true, true)
				})
			} else if row.Clicked() && action.Run != nil {
				action.Run()
			}
		}
	})
}
