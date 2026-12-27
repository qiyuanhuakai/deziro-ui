// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package knob_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/examples/knob"
	"testing"
)

func TestKnobUsesPublicSliderBehavior(t *testing.T) {
	kit, err := dui.New(dui.Options{Theme: "cove", Mode: dui.Light})
	if err != nil {
		t.Fatal(err)
	}
	value := ui.NewSignal(44.)
	disabled := ui.NewSignal(false)
	v := ui.NewTester(func() {
		kit.Scope(func() { knob.Volume(value, "Volume", nil).Disabled(disabled) })
	}, 140, 130)
	defer v.Close()
	if err := v.Focus("Volume"); err != nil {
		t.Fatal(err)
	}
	before := v.Image()
	v.Key(0, ui.KeyRight)
	v.Key(0, ui.KeyPageUp)
	if a, ok := v.AccessByRole(ui.RoleSlider, "Volume"); !ok || a.Min != 0 || a.Max != 100 || a.Step != 1 || a.Now != 65 || a.Value != "65%" {
		t.Fatalf("slider metadata %v %v", ok, a)
	}
	if bytes.Equal(before.Pix, v.Image().Pix) {
		t.Fatal("no repaint")
	}
	v.Key(0, ui.KeyHome)
	if value.Peek() != 0 {
		t.Fatal("Home")
	}
	v.Key(0, ui.KeyEnd)
	if value.Peek() != 100 {
		t.Fatal("End")
	}
	r, _ := v.Find("Volume")
	start := ui.Point{X: r.X + r.W - 1, Y: r.Y + 20}
	end := ui.Point{X: r.X + 1, Y: r.Y + 20}
	v.Drag(start, end)
	if value.Peek() != 0 {
		t.Fatalf("drag did not reach min %v", value.Peek())
	}
	disabled.Set(true)
	v.Frame()
	v.Drag(end, start)
	if a, _ := v.AccessNamed("Volume"); !a.Disabled || value.Peek() != 0 {
		t.Error("disabled")
	}
}

func TestIndicatorSlot(t *testing.T) {
	called := false
	v := ui.NewTester(func() {
		knob.Volume(ui.NewSignal(50.), "Gain", func(p *ui.Painter, r ui.Rect, a float64, face controls.PartStyle) {
			called = true
			if r.W <= 0 || a < 4.7 || a > 4.72 || face.Fill.A != 255 {
				t.Fatalf("slot %v %v %v", r, a, face)
			}
		})
	}, 120, 100)
	defer v.Close()
	_ = v.Image()
	if !called {
		t.Error("slot not drawn")
	}
}

func TestNeedleFollowsItsAngle(t *testing.T) {
	kit, err := dui.New(dui.Options{Theme: "cove", Mode: dui.Light})
	if err != nil {
		t.Fatal(err)
	}
	volume := ui.NewSignal(100. / 3) // points up and to the left
	view := ui.NewTester(func() {
		kit.Scope(func() { knob.Volume(volume, "Output", nil) })
	}, 120, 90)
	defer view.Close()
	bounds, _ := view.Find("Output")
	x, y := int(bounds.X+bounds.W/2), int(bounds.Y+bounds.H/2)
	for _, direction := range []int{-1, 1} {
		if direction == 1 {
			volume.Set(200. / 3)
			view.Frame()
		}
		img := view.Image()
		for r := 4; r <= 9; r++ {
			a, b := img.RGBAAt(x+direction*r, y-r), img.RGBAAt(x-direction*r, y-r)
			if int(a.R)+70 >= int(b.R) {
				t.Fatalf("at %d/%d, needle %v, opposite %v", direction, r, a, b)
			}
		}
	}
}
