package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type QuickPasteRingItem = patterns.RadialItem

// QuickPasteRings shows the category ring and updates content independently.
func (k Kit) QuickPasteRings(dock string, slots int, tint style.Color, categories []QuickPasteRingItem, entries func() []QuickPasteRingItem) {
	patterns.RadialMenu(patterns.RadialMenuOptions{
		Dock: patterns.RadialDock(dock), Fill: tint,
		Inner: patterns.RadialBand{Items: func() []patterns.RadialItem { return categories }, Slots: len(categories)},
		Outer: patterns.RadialBand{Items: entries, Slots: slots},
	})
}
