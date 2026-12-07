package patterns

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPickerRowsReduceMotionIndependently(t *testing.T) {
	selected := ui.NewSignal(false)
	const width, height = 110, 60
	view := ui.NewTester(func() {
		ui.Row().Style(style.Width(width*2), style.Height(height), style.Background(style.Hex("#ffffff"))).Children(func() {
			appearance := PickerStyle{Selection: style.Hex("#265687"), Transition: 140 * time.Millisecond}
			for _, rowStyle := range []PickerStyle{appearance.WithReducedMotion(), appearance} {
				ui.Column().Style(style.Width(width), style.Height(height)).Children(func() {
					PickerRow(PickerItem{Label: "File"}, selected.Get, rowStyle)
				})
			}
		})
	}, width*2, height)
	pixels := func() (color.RGBA, color.RGBA) {
		image := view.Image()
		return image.RGBAAt(width-8, height/2), image.RGBAAt(width*2-8, height/2)
	}

	white := color.RGBA{255, 255, 255, 255}
	picked := color.RGBA{38, 86, 135, 255}
	selected.Set(true)
	view.Frame()
	left, right := pixels()
	if left != picked || right == picked {
		t.Fatalf("only the reduced-motion row should immediately settle: %v and %v", left, right)
	}
	view.Advance(160 * time.Millisecond)
	_, right = pixels()
	if right != picked {
		t.Fatalf("animated row finished at %v", right)
	}
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	selected.Set(false)
	view.Frame()
	left, right = pixels()
	if left != white || right != white {
		t.Fatalf("the OS preference should settle both rows immediately: %v and %v", left, right)
	}
}
