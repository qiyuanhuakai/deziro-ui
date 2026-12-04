package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type QuickPasteRingItem = patterns.RadialItem

// QuickPasteRings retains the historical quick-paste parameters.
func (k Kit) QuickPasteRings(c *ui.Context, dock string, slots int, tint ui.Color, categories, entries []QuickPasteRingItem) {
	patterns.RadialMenu(c, patterns.RadialMenuOptions{
		Dock: patterns.RadialDock(dock), Fill: tint,
		Inner: patterns.RadialBand{Items: categories, Slots: len(categories)},
		Outer: patterns.RadialBand{Items: entries, Slots: slots},
	})
}
