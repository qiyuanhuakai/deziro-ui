package patterns

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRadialMenuSelectionAndResize(t *testing.T) {
	for _, dock := range []RadialDock{RadialFull, RadialTop, RadialLeft, RadialRight} {
		t.Run(string(dock), func(t *testing.T) {
			selected := ui.NewSignal(false)
			activated, hovered := 0, 0
			background := style.RGB(255, 255, 255)
			tint := style.RGB(39, 61, 87)
			tester := ui.NewTester(func() {
				ui.Column().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100)), style.Background(background)).Children(func() {
					RadialMenu(RadialMenuOptions{Dock: dock, Fill: tint, Inner: RadialBand{Slots: 4, Items: func() []RadialItem {
						return []RadialItem{{Label: "Text", Active: selected.Get, Select: func() { activated++ }, Hover: func() { hovered++ }}}
					}}})
				})
			}, 240, 220)
			tester.Frame()
			point := func(width, height float32) ui.Point {
				sector := makeRadialSector(0, 4, false, dock, width, height)
				// Sample inside the sector but away from its centered label.
				return ui.Point{X: sector.bounds.X + sector.label.X, Y: sector.bounds.Y + sector.label.Y + 10}
			}
			pixel := func(p ui.Point) color.RGBA { return tester.Image().RGBAAt(int(p.X), int(p.Y)) }
			first := point(240, 220)
			before := pixel(first)
			if before != (color.RGBA{R: tint.R, G: tint.G, B: tint.B, A: 255}) {
				t.Fatalf("unselected sector paint = %v", before)
			}
			if corner := pixel(ui.Point{X: 1, Y: 1}); corner != (color.RGBA{255, 255, 255, 255}) {
				t.Fatalf("corner outside ring = %v", corner)
			}
			selected.Set(true)
			tester.Frame()
			tester.Advance(150 * time.Millisecond)
			if after := pixel(first); after == before {
				t.Fatal("selection did not repaint the sector")
			}
			tester.Resize(360, 320)
			tester.Frame()
			resized := point(360, 320)
			tester.MoveTo(resized)
			tester.ClickAt(resized)
			if hovered == 0 || activated != 1 {
				t.Fatalf("resized sector hover=%d activations=%d", hovered, activated)
			}
			tester.ClickAt(ui.Point{X: 1, Y: 1})
			if activated != 1 {
				t.Fatal("point outside ring activated the sector")
			}
		})
	}
}
