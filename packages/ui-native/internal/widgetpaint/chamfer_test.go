// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestChamferKeepsSideStrokeAndComparablePaint(t *testing.T) {
	frame := theme.WidgetStyle{
		Chamfer: &theme.Chamfer{Size: 10},
		Fill:    [4]uint8{8, 21, 36, 255}, Border: [4]uint8{68, 229, 255, 255},
		BorderWidths: &[4]float32{0, 0, 0, 3},
		Shadows:      []theme.Shadow{{}},
	}.WithMaterialOpacity(func() int { return 65 })
	makePaint := func() ui.Material { return FrameMaterial(frame, nil, nil, false) }
	first := makePaint()
	if first != makePaint() {
		t.Fatal("equivalent frame values must compare equal on repaint")
	}
	frame.BorderWidths[3] = 0
	if first == makePaint() {
		t.Fatal("the retained frame must own its side widths")
	}
	view := ui.NewTester(func() {
		ui.Box().Style(style.Width(110), style.Height(52), style.Background(style.Hex("#112233"))).Children(func() {
			ui.Box().Style(style.Width(100), style.Height(40)).Material(first)
		})
	}, 110, 52)
	img := view.Image()
	stripe, fill := color.RGBA{68, 229, 255, 255}, color.RGBA{8, 21, 36, 255}
	if img.RGBAAt(1, 18) != stripe || img.RGBAAt(50, 18) != fill {
		t.Fatalf("missing stripe or face: %v %v", img.RGBAAt(1, 18), img.RGBAAt(50, 18))
	}
	for _, pixel := range []color.RGBA{img.RGBAAt(98, 1), img.RGBAAt(1, 38)} {
		if pixel != img.RGBAAt(104, 48) {
			t.Fatalf("cut corner did not expose the canvas: %v", pixel)
		}
	}
}
