// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The grid is confined to the toolbar. It never covers document text or
// introduces another pointer target in the draggable part of a window.
type consoleGrid struct{ base, ink style.Color }

func (m consoleGrid) PaintMaterial(p *ui.Painter, r ui.Rect, radii [4]float32) {
	if p.Preferences().HighContrast || r.W < 2 || r.H < 2 {
		p.FillRadii(r, radii, m.base)
		return
	}
	p.FillGradient(r, ui.LinearGradient{From: m.base.Mix(m.ink, .105), To: m.base, Angle: 118}, 0)
	line := m.ink
	line.A = 14
	for x := float32(10); x < r.W; x += 22 {
		p.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: 1, H: r.H}, line, 0)
	}
	for y := float32(6); y < r.H; y += 22 {
		p.Fill(ui.Rect{X: r.X, Y: r.Y + y, W: r.W, H: 1}, line, 0)
	}
	line.A = 78
	p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, line, 0)
	p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 2, W: min(76, r.W*.18), H: 2}, m.ink, 0)
}

type consoleMark struct{ ink style.Color }

func (m consoleMark) PaintMaterial(p *ui.Painter, r ui.Rect, _ [4]float32) {
	for i := range 3 {
		c := m.ink
		c.A = uint8(255 - i*68)
		x := r.X + float32(i)*6
		var slash ui.Path
		slash.MoveTo(x+6, r.Y).LineTo(x+10, r.Y).LineTo(x+4, r.Y+r.H).LineTo(x, r.Y+r.H).Close()
		p.FillPath(&slash, c)
	}
}
