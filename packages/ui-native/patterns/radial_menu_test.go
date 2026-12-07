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

func TestRadialHighlightRespectsLocalMotionPreference(t *testing.T) {
	tint := style.RGB(39, 61, 87)
	selected := ui.NewSignal(false)
	const width, height = 160, 150
	view := ui.NewTester(func() {
		ui.Row().Style(style.Width(width*2), style.Height(height)).Children(func() {
			for _, menu := range []func(RadialMenuOptions){RadialMenuWithReducedMotion, RadialMenu} {
				ui.Column().Style(style.Width(width), style.Height(height)).Children(func() {
					menu(RadialMenuOptions{Fill: tint, Inner: RadialBand{Slots: 4,
						Items: func() []RadialItem { return []RadialItem{{Label: "Item", Active: selected.Get}} },
					}})
				})
			}
		})
	}, width*2, height)
	view.Frame()
	sector := makeRadialSector(0, 4, false, RadialFull, width, height)
	x, y := int(sector.bounds.X+sector.label.X), int(sector.bounds.Y+sector.label.Y+9)
	pixels := func() (color.RGBA, color.RGBA) {
		image := view.Image()
		return image.RGBAAt(x, y), image.RGBAAt(x+width, y)
	}
	before, neighbor := pixels()
	if before != neighbor || before != (color.RGBA{39, 61, 87, 255}) {
		t.Fatalf("rings didn't start on the same unselected paint: %v and %v", before, neighbor)
	}
	selected.Set(true)
	view.Frame()
	left, right := pixels()
	if left == before || right == left || right.G < before.G || right.G > left.G {
		t.Fatalf("the local preference should settle one ring immediately: %v and %v", left, right)
	}
	view.Advance(150 * time.Millisecond)
	_, right = pixels()
	if right != left {
		t.Fatalf("the animated sibling should reach the same color: %v want %v", right, left)
	}
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	selected.Set(false)
	view.Frame()
	left, right = pixels()
	if left != before || right != before {
		t.Fatalf("both rings should settle immediately when the OS requests reduced motion: %v and %v", left, right)
	}
}
