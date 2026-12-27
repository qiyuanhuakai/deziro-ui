// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package knob is an independent example of a Deziro third-party control.
// It uses only public packages. Copy it and change the namespace to build
// your own control without registering anything with the application.
package knob

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

const Name = "community.audio.knob"

// Indicator is the replaceable needle. The angle is in radians, clockwise
// from the positive X axis, in the coordinate system of box.
type Indicator func(p *ui.Painter, box ui.Rect, angle float64, face controls.PartStyle)

func needle(p *ui.Painter, box ui.Rect, angle float64, face controls.PartStyle) {
	x, y := box.X+box.W/2, box.Y+box.H/2
	dx, dy := float32(math.Cos(angle))*box.W/2, float32(math.Sin(angle))*box.H/2
	p.StrokePolyline([][2]float32{{x + .28*dx, y + .28*dy}, {x + .76*dx, y + .76*dy}}, 3, face.Fill)
}

func inset(r ui.Rect, amount float32) ui.Rect {
	return ui.Rect{X: r.X + amount, Y: r.Y + amount, W: r.W - 2*amount, H: r.H - 2*amount}
}

// Volume uses MyGo's horizontal stepped slider for pointer capture, RTL,
// Home/End, arrows, Page Up/Down and accessibility. Drag left or right.
// The host owns a 0–100 percentage. A nil indicator draws a simple needle.
func Volume(value *ui.Signal[float64], label string, indicator Indicator) ui.Element {
	kit := dui.Current().Controls()
	size := kit.Part(Name, controls.PartStyle{Size: 56}, controls.PartState{}).Size
	size = max(44, size)
	if indicator == nil {
		indicator = needle
	}
	dial := ui.StepSlider(value, 0, 100, 1).Label(label).Value(func() string { return fmt.Sprintf("%.0f%%", value.Get()) }).
		Style(s.Width(size), s.MinWidth(size), s.Height(size), s.NoShrink(true), s.Radius(size/2),
			s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault))).FocusRing(true)
	dial.OnFocus(func(bool) { dial.Repaint() })
	return dial.Draw(func(p *ui.Painter, box ui.Rect) {
		state := controls.PartState{Hovered: p.Hovered(), Pressed: p.Pressed(), Focused: dial.Focused(), Disabled: p.Disabled()}
		t := p.Theme()
		base := controls.PartStyle{Fill: t.Surface, Text: t.Accent, Border: t.Border, Radius: size / 2}
		switch {
		case state.Disabled:
			base.Text = t.TextMuted
		case state.Pressed:
			base.Fill = t.SurfacePressed
		case state.Hovered:
			base.Fill = t.SurfaceHover
		}
		face := kit.Part(Name, base, state)
		pointer := kit.Part(Name+".pointer", controls.PartStyle{Fill: face.Text}, state)
		// A tick fan gives a separate non-color cue to the current value.
		value := max(0., min(100., value.Peek()))
		angle := func(f float64) float64 { return math.Pi * (.75 + 1.5*f) }
		for i := range 21 {
			a := angle(float64(i) / 20)
			x, y := box.X+box.W/2, box.Y+box.H/2
			dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
			r := size/2 - 1
			length, ink := float32(2), face.Border
			if float64(i)*5 <= value {
				length, ink = 5, face.Text
			}
			p.StrokePolyline([][2]float32{{x + dx*(r-length), y + dy*(r-length)}, {x + dx*r, y + dy*r}}, 1.65, ink)
		}
		body := inset(box, 8)
		corner := min(body.W/2, face.Radius)
		p.Fill(body, face.Border, corner)
		p.Fill(inset(body, 1.5), face.Fill, max(0, corner-1.5))
		indicator(p, body, angle(value/100), pointer)
	})
}
