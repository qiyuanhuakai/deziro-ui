package menutree

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

type Action struct {
	Label    string
	Selected bool
	Disabled bool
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
