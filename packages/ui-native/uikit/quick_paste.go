package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// QuickPastePanel keeps the theme's tint legible across the window opacity range.
func (k Kit) QuickPastePanel(c *ui.Context, background ui.Color) ui.Element {
	background.A = uint8(0.82*255 + 0.18*float32(background.A) + 0.5)
	return k.FloatingPanel(c, background, 12, 8)
}

// PickerStyle adapts the current desktop palette for the generic picker.
func (k Kit) PickerStyle() patterns.PickerStyle {
	palette := k.palette()
	return patterns.PickerStyle{
		Radius: k.style("tag").Radius, Selection: ui.Hex(palette.Selected),
		Transition: time.Duration(palette.TransitionMs) * time.Millisecond,
	}
}

// QuickPasteSearch retains the legacy search field API.
func (k Kit) QuickPasteSearch(c *ui.Context, value *string, label string) ui.Element {
	return patterns.PickerQuery(c, value, label, k.PickerStyle())
}

// QuickPasteRow retains the legacy result row API.
func (k Kit) QuickPasteRow(c *ui.Context, label, source string, selected bool) ui.Element {
	return patterns.PickerRow(c, patterns.PickerItem{Label: label, Detail: source}, selected, k.PickerStyle())
}
