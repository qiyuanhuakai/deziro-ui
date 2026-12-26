// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestSegmentedChoicesReserveTheLongestLabelInBothStates(t *testing.T) {
	item := theme.WidgetStyle{Size: 12, Weight: 500, Height: 28, Opacity: 1, Padding: [4]float32{6, 12, 6, 12}}
	selected := item
	selected.Size, selected.Weight = 13, 700
	look := theme.FormAppearance{
		Segments: theme.WidgetStyle{Padding: [4]float32{2, 2, 2, 2}, ColumnGap: 2, Opacity: 1},
		Segment:  item, SelectedSegment: selected, SegmentHover: item,
	}
	options := []controls.RadioOption{{Value: "one", Label: "LTS"}, {Value: "two", Label: "Early preview"}}
	for _, width := range []int{400, 164} {
		active := ui.NewSignal("one")
		view := ui.NewTester(func() {
			ui.Row().Style(s.Width(s.Fill)).Children(func() {
				NewForm(look, "", nil).Choices(ui.Current(), "Channel", active.Get, options, true, nil, active.Set)
			})
		}, float32(width), 160)
		for _, value := range []string{"one", "two"} {
			active.Set(value)
			view.Frame()
			for _, option := range options {
				button, ok := view.AccessByRole(ui.RoleToggleButton, option.Label)
				bounds := button.Bounds
				if !ok || button.Checked != (option.Value == value) || bounds.X < 0 || bounds.X+bounds.W > float32(width) {
					t.Fatalf("option %q at %d: %+v", option.Label, width, button)
				}
				if width == 400 && bounds.H > 33 {
					t.Errorf("unnecessary second line in %q at %d: %+v", option.Label, width, bounds)
				}
			}
		}
	}
}
