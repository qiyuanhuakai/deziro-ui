// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCompactActionsLeaveInputAndAccessTreesWhileHidden(t *testing.T) {
	keyboard := ui.NewSignal(false)
	earlier, commands := 0, 0
	v := ui.NewTester(func() {
		ui.Column().Style(style.Width(280)).Children(func() {
			ui.Row().Style(style.Height(50), style.Width(280)).Label("Previous").OnClick(func() { earlier++ })
			card := ui.Row().Style(style.Height(50), style.Width(280)).Label("Current")
			card.Children(func() {
				CompactCardActions(card, []CardAction{{Label: "Archive", OnActivate: func() { commands++ }}},
					CardActionOverlay{Top: -16, Right: 0, Transition: 100 * time.Millisecond, KeyboardFocus: keyboard.Get, KeepFocus: true},
					CardActionsAppearance{Button: func(b ui.Element, _ int) { b.Style(style.Width(60), style.Height(24)) }})
			})
		})
	}, 300, 180)
	assertVisible := func(want bool) {
		t.Helper()
		v.Advance(time.Second)
		b, found := v.AccessNamed("Archive")
		if found != want || found && b.Disabled {
			t.Fatalf("Archive visible=%v disabled=%v, want visible=%v", found, b.Disabled, want)
		}
	}
	assertVisible(false)
	point := ui.Point{X: 250, Y: 42}
	v.Press(point, 0)
	v.Release(point)
	if earlier != 1 || commands != 0 {
		t.Fatal("invisible command blocked the preceding row")
	}
	v.MoveTo(ui.Point{X: 50, Y: 78})
	assertVisible(true)
	v.MoveTo(point)
	assertVisible(true)
	v.Press(point, 0)
	v.Release(point)
	if commands != 1 {
		t.Fatal("hovered command did not fire once")
	}
	v.MoveTo(ui.Point{X: 290, Y: 160})
	if err := v.Click("Previous"); err != nil {
		t.Fatal(err)
	}
	assertVisible(false)
	keyboard.Set(true)
	assertVisible(true)
	keyboard.Set(false)
	assertVisible(false)
}
