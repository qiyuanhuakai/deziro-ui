package uikit

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// QuickPastePanel keeps the theme's tint legible across the window opacity range.
func (k Kit) QuickPastePanel(background style.Color) ui.Element {
	background.A = uint8(0.82*255 + 0.18*float32(background.A) + 0.5)
	return k.FloatingPanel(ui.Current(), background, 12, 8)
}

// PickerStyle adapts the current desktop palette for the generic picker.
func (k Kit) PickerStyle() patterns.PickerStyle {
	palette := k.palette()
	return patterns.PickerStyle{
		Radius: k.style("tag").Radius, Selection: style.Hex(palette.Selected),
		Transition: time.Duration(palette.TransitionMs) * time.Millisecond,
	}
}

// QuickPasteSearch binds the search field to the caller's query.
func (k Kit) QuickPasteSearch(value *ui.Signal[string], label string) *ui.TextInputElement {
	return patterns.PickerQuery(value, label, k.PickerStyle())
}

// QuickPasteRow paints a result using the current picker style.
func (k Kit) QuickPasteRow(label, source string, selected func() bool) ui.Element {
	return patterns.PickerRow(patterns.PickerItem{Label: label, Detail: source}, selected, k.PickerStyle())
}
