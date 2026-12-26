// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
	"testing"
)

func TestCardOrderRetainsControlsAndGroups(t *testing.T) {
	order := patterns.CardOrder{"detail", "actions", "leading", "heading", "body", "badges"}
	if !order.Valid() || order[:5].Valid() || append(order[:5:5], patterns.CardSlotBody).Valid() {
		t.Fatal("slot permutation required")
	}
	for _, reorder := range []bool{false, true} {
		var commands [3]ui.Element
		d := native.Desktop("macos", "light", desktop.Options{}, nil)
		screen := ui.NewTester(func() {
			c := ui.Current()
			d.Toolbar().Header(c, func() patterns.ToolbarOptions {
				return patterns.ToolbarOptions{Title: "Shelf", GroupStarts: []int{2}, Dense: true, ActionMounted: func(i int, b ui.Element) { commands[i] = b }, Actions: []patterns.ToolbarAction{{Label: "A"}, {Label: "B"}, {Label: "C"}}}
			}, nil)
			entry := patterns.ContentCardOptions{Width: 380, Heading: "Title", Detail: "10:05", Summary: "Excerpt", Leading: func() { ui.Text("Icon") }, Actions: &patterns.CardCommands{Inline: func() { ui.Text("Save") }}, Details: func() { ui.Text("Info") }}
			if reorder {
				entry.Order = order
			}
			d.Cards().ItemCard(c, entry)
		}, 380, 250)
		screen.Frame()
		find := func(label string) ui.Rect {
			r, ok := screen.Find(label)
			if !ok {
				t.Fatalf("missing %s in %v", label, screen.Texts())
			}
			return r
		}
		if (find("Save").X < find("Icon").X) != reorder || find("Info").Y <= find("Excerpt").Y {
			t.Fatalf("incorrect reading order %v", screen.Texts())
		}
		a, b, c := commands[0].Bounds(), commands[1].Bounds(), commands[2].Bounds()
		if c.X-b.X <= b.X-a.X {
			t.Fatalf("actions were not grouped: %v %v %v", a, b, c)
		}
	}
}
