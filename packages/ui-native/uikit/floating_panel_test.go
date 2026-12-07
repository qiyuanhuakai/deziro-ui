package uikit

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFloatingPanelRespondsToVibrancy(t *testing.T) {
	shade := style.RGBA(242, 207, 230, 0.36)
	kit := Kit{}.WithFloatingTheme("liquid-glass").WithBackdropTintPower(0.5)
	builds := 0
	view := ui.NewTester(func() {
		builds++
		c := ui.Current()
		c.Root().Style(style.Background(style.Transparent))
		kit.FloatingPanel(c, shade, 10, 8)
	}, 96, 72)
	alpha := func() uint8 { return view.Image().RGBAAt(48, 36).A }
	if got := alpha(); got != shade.A {
		t.Fatalf("non-vibrant shade alpha = %d, want %d", got, shade.A)
	}
	view.SetVibrancy(true)
	view.Frame()
	if got := alpha(); got != 55 || builds != 1 {
		t.Fatalf("vibrant shade alpha = %d after %d view builds", got, builds)
	}
}
