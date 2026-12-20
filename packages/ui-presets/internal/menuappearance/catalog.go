// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package menuappearance

import (
	_ "embed"
	"encoding/json"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

//go:embed appearance.json
var compiled []byte

var catalog = decode()

type Menu struct {
	ContextMenu, ContextMenuItem, ContextMenuItemActive          theme.WidgetStyle
	ContextSubmenu, ContextSubmenuItem, ContextSubmenuItemActive theme.WidgetStyle
	TransitionMs                                                 int
}

func decode() map[string]map[string]Menu {
	var result map[string]map[string]Menu
	if err := json.Unmarshal(compiled, &result); err != nil {
		panic(err)
	}
	return result
}

// Catalog returns the shared, read-only menu appearance catalog.
func Catalog() map[string]map[string]Menu { return catalog }
