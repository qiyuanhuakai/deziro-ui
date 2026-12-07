package rangecontrol

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestSliderRepaintsFromRetainedValue(t *testing.T) {
	value := ui.NewSignal(25.0)
	progressColor := color.RGBA{R: 35, G: 126, B: 201, A: 255}
	appearance := Style{
		Track:    theme.WidgetStyle{Height: 4, Radius: 2, Fill: [4]uint8{235, 235, 235, 255}},
		Thumb:    theme.WidgetStyle{Height: 16, Width: 16, Radius: 8, Fill: [4]uint8{255, 255, 255, 255}},
		Progress: [4]uint8{progressColor.R, progressColor.G, progressColor.B, progressColor.A},
	}
	builds := 0
	view := ui.NewTester(func() {
		builds++
		Slider(value, 0, 100, 5, "Opacity", appearance).Style(style.Width(160))
	}, 180, 50)
	bounds, found := view.Find("Opacity")
	if !found {
		t.Fatal("slider has no accessible name")
	}
	sample := func() color.RGBA {
		return view.Image().RGBAAt(int(bounds.X+bounds.W/2), int(bounds.Y+bounds.H/2))
	}
	if sample() == progressColor {
		t.Fatal("initial progress spans the midpoint")
	}
	value.Set(75)
	view.Frame()
	if sample() != progressColor || builds != 1 {
		t.Fatalf("changing the value yielded midpoint paint %v after %d view builds", sample(), builds)
	}
	if err := view.Focus("Opacity"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyLeft)
	if value.Peek() != 70 || builds != 1 {
		t.Fatalf("keyboard step left value %v after %d view builds", value.Peek(), builds)
	}
}
