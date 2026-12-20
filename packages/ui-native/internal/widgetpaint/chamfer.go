// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// The retained material holds values only. In particular, it must not keep
// a WidgetStyle (its live opacity reader and shadow slice aren't comparable).
type frameFace struct {
	fill, border, mark style.Color
	size               float32
	widths             [4]float32
	gradient           theme.Gradient
	hasGradient        bool
}

func face(w theme.WidgetStyle) frameFace {
	w = Live(w)
	f := frameFace{fill: Color(w.Fill), border: Color(w.Border)}
	if w.BorderWidths != nil {
		f.widths = *w.BorderWidths
	} else {
		for i := range f.widths {
			f.widths[i] = w.BorderWidth
		}
	}
	if w.Chamfer != nil {
		f.size, f.mark = w.Chamfer.Size, Color(w.Chamfer.Color)
	}
	if w.Gradient != nil {
		f.gradient, f.hasGradient = *w.Gradient, true
	}
	return f
}

type frameMaterial struct {
	normal, hover, pressed frameFace
	focused                bool
}

// FrameMaterial keeps the layout, focus ring and pointer handling on the
// original element. The form can change its frame without remounting rows.
func FrameMaterial(w theme.WidgetStyle, hover, pressed *theme.WidgetStyle, focused bool) ui.Material {
	if w.Chamfer == nil && (hover == nil || hover.Chamfer == nil) && (pressed == nil || pressed.Chamfer == nil) {
		return nil
	}
	m := frameMaterial{normal: face(w), focused: focused}
	m.hover, m.pressed = m.normal, m.normal
	if hover != nil {
		m.hover = face(*hover)
	}
	if pressed != nil {
		m.pressed = face(*pressed)
	}
	return m
}

func (m frameMaterial) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	f := m.normal
	if m.pressed != m.normal && p.Pressed() {
		f = m.pressed
	} else if m.hover != m.normal && (m.focused || p.Hovered()) {
		f = m.hover
	}
	if r.W < 2 || r.H < 2 {
		return
	}
	gradient := ui.LinearGradient{From: Color(f.gradient.From), To: Color(f.gradient.To), Angle: f.gradient.Angle}
	if f.size == 0 {
		if f.hasGradient {
			p.FillGradient(r, gradient, radii[0])
		} else {
			p.FillRadii(r, radii, f.fill)
		}
		return
	}
	for i := range f.widths {
		f.widths[i] = min(f.widths[i], r.W/3, r.H/3)
	}
	top, rightWidth, bottomWidth, left := f.widths[0], f.widths[1], f.widths[2], f.widths[3]
	x, y := r.X+left/2, r.Y+top/2
	right, bottom := r.X+r.W-rightWidth/2, r.Y+r.H-bottomWidth/2
	cut := min(f.size, (bottom-y)*.27, (right-x)*.18)
	var path ui.Path
	path.MoveTo(x, y).LineTo(right-cut, y).LineTo(right, y+cut).
		LineTo(right, bottom).LineTo(x+cut, bottom).LineTo(x, bottom-cut).Close()
	if f.hasGradient {
		p.FillPathGradient(&path, gradient)
	} else {
		p.FillPath(&path, f.fill)
	}
	if top == rightWidth && top == bottomWidth && top == left {
		if top > 0 {
			p.StrokePath(&path, top, f.border)
		}
	} else {
		// A skin may combine a cut frame with a selected side stripe.
		// Adjacent edges meet halfway along the diagonal.
		edge := func(width, ax, ay, bx, by, cx, cy float32) {
			if width > 0 {
				var side ui.Path
				side.MoveTo(ax, ay).LineTo(bx, by).LineTo(cx, cy)
				p.StrokePath(&side, width, f.border)
			}
		}
		edge(top, x, y, right-cut, y, right-cut/2, y+cut/2)
		edge(rightWidth, right-cut/2, y+cut/2, right, y+cut, right, bottom)
		edge(bottomWidth, right, bottom, x+cut, bottom, x+cut/2, bottom-cut/2)
		edge(left, x+cut/2, bottom-cut/2, x, bottom-cut, x, y)
	}
	// Short registration marks stay on the perimeter even on compact rows.
	if r.W >= 64 && r.H >= 16 && f.mark.A > 0 {
		length := min(r.W*.18, cut*2.8)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: length, H: 2}, f.mark, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 2, H: min(cut, 8)}, f.mark, 0)
		for i := range 3 {
			p.Fill(ui.Rect{X: r.X + r.W - 5 - float32(i)*7, Y: r.Y + r.H - 2, W: 5, H: 2}, f.mark, 0)
		}
	}
}
