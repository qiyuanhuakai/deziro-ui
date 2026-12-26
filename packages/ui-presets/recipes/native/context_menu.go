// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/menuappearance"
)

// ContextMenu returns owned paint for a built-in theme and mode. The
// default theme and mode are Mica and light.
func ContextMenu(id, mode string) theme.ContextMenuAppearance {
	a := skinAppearance(id, mode)
	return a.ContextMenu()
}

func authoredContextMenu(id, mode string) theme.ContextMenuAppearance {
	catalog := menuappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	menu := catalog[id][mode]
	return theme.ContextMenuAppearance{
		Root: theme.MenuLevelAppearance{
			Panel: cloneWidgetStyle(menu.ContextMenu), Item: cloneWidgetStyle(menu.ContextMenuItem),
			ActiveItem: cloneWidgetStyle(menu.ContextMenuItemActive),
		},
		Submenu: theme.MenuLevelAppearance{
			Panel: cloneWidgetStyle(menu.ContextSubmenu), Item: cloneWidgetStyle(menu.ContextSubmenuItem),
			ActiveItem: cloneWidgetStyle(menu.ContextSubmenuItemActive),
		},
		TransitionMs: menu.TransitionMs,
	}
}
