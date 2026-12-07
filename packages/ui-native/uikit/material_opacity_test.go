package uikit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestMaterialRangeSaturatesBeforeTheSliderEnds(t *testing.T) {
	clear := [4]uint8{}
	neutral := [4]uint8{255, 255, 255, 209}
	opaque := [4]uint8{255, 255, 255, 255}
	catalog := map[string]theme.WidgetStyle{
		"selectMenu": {Fill: neutral, FillRange: &theme.ColorRange{
			Clear: clear, Full: opaque,
			Stops: []theme.ColorStop{{Percent: 0, RGBA: clear}, {Percent: 65, RGBA: neutral},
				{Percent: 80, RGBA: opaque}, {Percent: 100, RGBA: opaque}},
		}},
	}
	kit := NewKit("light", theme.Select("light"), catalog)
	for _, test := range []struct {
		percent int
		alpha   uint8
	}{{-5, 0}, {20, 64}, {65, 209}, {75, 240}, {80, 255}, {92, 255}, {105, 255}} {
		got := kit.WithSurfaceOpacity(test.percent).style("selectMenu").Fill
		if got[3] != test.alpha || test.alpha > 0 && got[0] != 255 {
			t.Errorf("opacity %d%% paints %v, want alpha %d", test.percent, got, test.alpha)
		}
	}
	legacy := &theme.ColorRange{Clear: clear, Full: opaque}
	if alpha := materialColor(neutral, legacy, 80)[3]; alpha != 229 {
		t.Fatalf("legacy catalog interpolation returned alpha %d", alpha)
	}
}

func TestLiveMaterialOpacityRepaintsMountedFillAndBorder(t *testing.T) {
	white := [4]uint8{255, 255, 255, 130}
	material := &theme.ColorRange{Full: [4]uint8{255, 255, 255, 255}}
	catalog := map[string]theme.WidgetStyle{
		"surface": {Fill: white, FillRange: material, Opacity: 1},
		"hover":   {Fill: [4]uint8{255, 255, 255, 195}, FillRange: material, Opacity: 1},
		"border":  {Border: white, BorderRange: material, BorderWidth: 4, Opacity: 1},
	}
	opacity := ui.NewSignal(0)
	kit := NewKit("light", theme.Select("light"), catalog).WithSurfaceOpacityReader(opacity.Get)
	mounts := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		palette := *c.Theme()
		palette.Background = s.Transparent
		c.SetTheme(&palette)
		ui.Row().Children(func() {
			button := ui.ButtonBase().Style(s.Width(40), s.Height(40), widgetStatePaint(s.Hover, kit.style("hover")))
			paint(button, kit.style("surface"))
			paint(ui.Box().Style(s.Width(40), s.Height(40)), kit.style("border"))
			mounts++
		})
	}, 80, 40)
	alpha := func() (uint8, uint8) {
		frame := view.Image()
		return frame.RGBAAt(20, 20).A, frame.RGBAAt(42, 20).A
	}
	if fill, border := alpha(); fill != 0 || border != 0 {
		t.Fatalf("initial paint alpha is %d/%d, want 0/0", fill, border)
	}
	opacity.Set(65)
	view.Frame()
	if fill, border := alpha(); fill != 130 || border != 130 {
		t.Fatalf("live paint alpha is %d/%d, want 130/130", fill, border)
	}
	view.MoveTo(ui.Point{X: 20, Y: 20})
	if fill, _ := alpha(); fill != 195 {
		t.Fatalf("hover paint alpha is %d, want 195", fill)
	}
	opacity.Set(100)
	view.Frame()
	if fill, border := alpha(); fill != 255 || border != 255 {
		t.Fatalf("live hovered paint alpha is %d/%d, want 255/255", fill, border)
	}
	if mounts != 1 {
		t.Fatalf("changing opacity mounted the painted elements %d times", mounts)
	}
}
