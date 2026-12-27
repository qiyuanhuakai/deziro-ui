// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package paint

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Face keeps the base component recipe and its four independent edges.
// All fields in a retained material are comparable, including the program
// and clock pointers. MyGo compares the material when live opacity changes.
type Face struct {
	Fill, Border, From, To style.Color
	Angle                  float32
	Gradient               bool
	Widths                 [4]float32
}

// Surface belongs to one mounted control. Resizing or re-tinting it does not
// restart a loop or reset the pointer transition.
type Surface struct {
	motion     Motion
	outline    ui.Path
	bounds     ui.Rect
	radii      [4]float32
	definition *Program
}

type Frame struct {
	Reduced                bool
	Program                *Program
	Surface                *Surface
	Normal, Hover, Pressed Face
	State                  State
	ReadOnly               bool
}

// Bind follows visibility and system motion changes even when the element
// is idle and the static frame was cached. The material owns no timer.
func Bind(c *ui.Context, el ui.Element, resolve func(*Surface) Frame) {
	local := new(Surface)
	hidden := c.WindowHidden()
	el.MaterialFunc(func() ui.Material {
		frame := resolve(local)
		frame.Surface = local
		frame.State.Hidden = hidden.Get()
		frame.Reduced = c.Preferences().ReduceMotion
		return frame
	})
}

func (s *Surface) shape(p *Program, b ui.Rect, r [4]float32) *ui.Path {
	path := &s.outline
	if b == s.bounds && r == s.radii && s.definition == p {
		return path
	}
	s.bounds, s.radii, s.definition = b, r, p
	path.Reset()
	x, y, right, bottom := b.X, b.Y, b.X+b.W, b.Y+b.H
	if len(p.items) > 0 && p.items[0].phase == geometry {
		l := &p.items[0]
		switch l.kind {
		case "corners":
			r = l.data
		case "chamfer":
			cut := min(l.data[0], b.H*.27, b.W*.18)
			return path.MoveTo(x, y).LineTo(right-cut, y).LineTo(right, y+cut).LineTo(right, bottom).LineTo(x+cut, bottom).LineTo(x, bottom-cut).Close()
		case "path":
			for _, cmd := range l.commands {
				c := cmd.coords
				for i := 0; i < 6; i += 2 {
					c[i] = x + c[i]*b.W
					c[i+1] = y + c[i+1]*b.H
				}
				switch cmd.op {
				case 'M':
					path.MoveTo(c[0], c[1])
				case 'L':
					path.LineTo(c[0], c[1])
				case 'Q':
					path.QuadTo(c[0], c[1], c[2], c[3])
				case 'C':
					path.CubeTo(c[0], c[1], c[2], c[3], c[4], c[5])
				case 'Z':
					path.Close()
				}
			}
			return path
		}
	}
	for i := range r {
		r[i] = max(0, min(r[i], b.H/2, b.W/2))
	}
	a, tr, br, bl := r[0], r[1], r[2], r[3]
	const k = 1 - .55228475
	return path.MoveTo(x+a, y).
		LineTo(right-tr, y).CubeTo(right-k*tr, y, right, y+k*tr, right, y+tr).
		LineTo(right, bottom-br).CubeTo(right, bottom-k*br, right-k*br, bottom, right-br, bottom).
		LineTo(x+bl, bottom).CubeTo(x+k*bl, bottom, x, bottom-k*bl, x, bottom-bl).
		LineTo(x, y+a).CubeTo(x, y+k*a, x+k*a, y, x+a, y).Close()
}

func (l *item) level(v values, elapsed time.Duration, reduce bool, fixed float32, sample bool) (float32, bool) {
	weight := v.weights[l.state]
	if weight <= 0 {
		return 0, false
	}
	q, gain, animating := float32(1), float32(1), false
	if a := l.anim; a != nil {
		if reduce {
			return weight * l.opacity, false
		}
		if sample {
			q = fixed
		} else {
			duration := time.Duration(a.Duration) * time.Millisecond
			animating = elapsed < duration || a.Loop
			if a.Loop {
				elapsed %= duration
			}
			q = min(1, max(0, float32(elapsed)/float32(duration)))
		}
		gain = a.at(q)
		v.t = ease(a.Easing, q)
	} else if sample {
		v.t = fixed
	} else {
		v.t = weight
	}
	opacity := l.expr.run(v, l.opacity)
	return weight * gain * opacity, animating
}

func stroke(p *ui.Painter, b ui.Rect, path *ui.Path, widths [4]float32, ink style.Color) {
	if ink.A == 0 {
		return
	}
	if widths[0] == widths[1] && widths[1] == widths[2] && widths[2] == widths[3] {
		if widths[0] > 0 {
			p.StrokePath(path, widths[0]*2, ink)
		}
		return
	}
	// Clip an inset stroke into four non-overlapping edge regions. All
	// regions use the exact same contour, including curved corner joins.
	x, y := b.X, b.Y
	corners := [4]ui.Point{{X: x, Y: y}, {X: x + b.W, Y: y}, {X: x + b.W, Y: y + b.H}, {X: x, Y: y + b.H}}
	for i, w := range widths {
		if w <= 0 {
			continue
		}
		a, c := corners[i], corners[(i+1)%4]
		var region ui.Path
		region.MoveTo(a.X, a.Y).LineTo(c.X, c.Y).LineTo(x+b.W/2, y+b.H/2).Close()
		p.ClipPath(&region, func() { p.StrokePath(path, w*2, ink) })
	}
}

// A small bounded set of feathered contour strokes follows arbitrary paths.
// It avoids drawing a rectangular shadow behind a path or sampling the screen.
func (l *item) shade(p *ui.Painter, path *ui.Path, amount float32) {
	x, y, blur, spread := l.data[0], l.data[1], l.data[2], l.data[3]
	p.Transform(ui.Translation(x, y), func() {
		steps := min(8, 1+int(blur*.5))
		c := l.color.Alpha(amount)
		for i := steps; i > 0; i-- {
			q := float32(i) / float32(steps)
			w := max(0, spread+blur*q)
			if w > 0 {
				p.StrokePath(path, 2*w, c.Alpha((1.35-q)/float32(steps)))
			}
		}
		if l.phase == outer {
			if blur == 0 && spread >= 0 {
				p.FillPath(path, c)
			} else if spread >= 0 {
				p.FillPath(path, c.Alpha(.6))
			}
		}
	})
}

func (l *item) draw(p *ui.Painter, path *ui.Path, b ui.Rect, amount float32, edge *[4]float32) {
	if amount <= 0 {
		return
	}
	ink := l.color.Alpha(amount)
	switch l.kind {
	case "shadow", "innerGlow":
		l.shade(p, path, amount)
	case "stroke":
		stroke(p, b, path, *edge, ink)
	case "linear", "radial":
		var buf [MaxStops]ui.GradientStop
		stops := l.stops
		if amount < 1 {
			for i, s := range l.stops {
				buf[i] = ui.GradientStop{Color: s.Color.Alpha(amount), At: s.At}
			}
			stops = buf[:len(l.stops)]
		}
		if l.kind == "linear" {
			p.FillPathGradient(path, ui.LinearGradient{Stops: stops, Angle: l.data[0]})
		} else {
			x, y := l.data[0], l.data[1]
			if x == 0 && y == 0 {
				x = 1e-6
			}
			p.FillPathRadialGradient(path, ui.RadialGradient{Stops: stops, Center: ui.Point{X: x, Y: y}, Radius: max(b.W, b.H) * l.data[2]})
		}
	case "grid", "stripes":
		// Bound work even for a huge virtual row.
		step, w := max(l.data[0], (b.W+b.H)/512), l.data[1]
		if l.kind == "grid" {
			for i := float32(0); i < b.W; i += step {
				p.Line(b.X+i, b.Y, b.X+i, b.Y+b.H, w, ink)
			}
			for i := float32(0); i < b.H; i += step {
				p.Line(b.X, b.Y+i, b.X+b.W, b.Y+i, w, ink)
			}
		} else {
			for i := float32(0); i < b.W+b.H; i += step {
				// Painter.Line only supports the two axes. Clip each diagonal
				// to the frame before stroking so large virtual canvases stay bounded.
				top, bottom := max(0, i-b.W), min(b.H, i)
				p.StrokePolyline([][2]float32{{b.X + i - top, b.Y + top}, {b.X + i - bottom, b.Y + bottom}}, w, ink)
			}
		}
	case "noise", "texture":
		tint := ui.ImageOptions{Tint: style.RGBA(255, 255, 255, amount)}
		if l.kind == "texture" {
			p.ImageRegion(l.resource.Bitmap, ui.Rect{}, b, tint)
			return
		}
		side := max(float32(128), b.W/16, b.H/16)
		for y := float32(0); y < b.H; y += side {
			for x := float32(0); x < b.W; x += side {
				p.ImageRegion(l.resource.Bitmap, ui.Rect{}, ui.Rect{X: b.X + x, Y: b.Y + y, W: side, H: side}, tint)
			}
		}
	case "icon":
		size := min(b.W, b.H, l.data[2])
		p.Icon(l.resource.Icon, ui.Rect{X: b.X + (b.W-size)*l.data[0], Y: b.Y + (b.H-size)*l.data[1], W: size, H: size}, ink)
	}
}

func mixFace(f, g Face, q float32) Face {
	if q <= 0 {
		return f
	}
	if q >= 1 {
		return g
	}
	f.Fill = f.Fill.Mix(g.Fill, q)
	f.Border = f.Border.Mix(g.Border, q)
	if f.Gradient || g.Gradient {
		if !f.Gradient {
			f.From, f.To, f.Angle = f.Fill, f.Fill, g.Angle
		}
		if !g.Gradient {
			g.From, g.To = g.Fill, g.Fill
		}
		f.Gradient = true
		f.From, f.To = f.From.Mix(g.From, q), f.To.Mix(g.To, q)
	}
	return f
}

func (m Frame) PaintMaterial(p *ui.Painter, b ui.Rect, radii [4]float32) {
	prog, s := m.Program, m.Surface
	if prog == nil || s == nil || b.W < 1 || b.H < 1 || !finite(b.W) || !finite(b.H) || b.Intersect(p.Visible()).Empty() {
		return
	}
	opts := prog.options
	if p.Preferences().HighContrast {
		p.FillRadii(b, radii, p.Theme().Surface)
		p.Border(b, p.Theme().Text, 1, radii[0])
		return
	}
	active := !m.State.Hidden && (opts.Active == nil || opts.Active())
	fixed, sample := float32(0), false
	if opts.Sample != nil {
		fixed, sample = opts.Sample()
		sample = sample && unit(fixed)
	}
	reduce := m.Reduced || !active || p.ReduceMotion() || opts.ReduceMotion != nil && opts.ReduceMotion()
	state := m.State
	state.Hover, state.Pressed = !m.ReadOnly && p.Hovered(), !m.ReadOnly && p.Pressed()
	state.Disabled = state.Disabled || p.Disabled()
	now := p.Now()
	duration := prog.duration
	if reduce || sample {
		duration = 0
	}
	weights, more := s.motion.sample(now, state, duration, prog.easing)
	f := mixFace(m.Normal, m.Hover, weights[hover])
	f = mixFace(f, m.Pressed, weights[pressed])
	v := values{width: b.W, height: b.H, weights: weights}
	path := s.shape(prog, b, radii)
	var levels [MaxLayers]float32
	mask, edges := false, [4]float32{}
	for i := range prog.items {
		l := &prog.items[i]
		elapsed := max(0, now.Sub(s.motion.tracks[l.state].start))
		alpha, loop := l.level(v, elapsed, reduce, fixed, sample)
		levels[i] = alpha
		more = more || loop
		if l.phase == outer && alpha > 0 {
			l.shade(p, path, alpha)
		}
		mask = mask || l.kind == "stroke" && l.state == rest
	}
	if f.Gradient {
		p.FillPathGradient(path, ui.LinearGradient{From: f.From, To: f.To, Angle: f.Angle})
	} else if f.Fill.A > 0 {
		p.FillPath(path, f.Fill)
	}
	p.ClipPath(path, func() {
		for i := range prog.items {
			l := &prog.items[i]
			if l.phase >= base && l.phase < lines {
				l.draw(p, path, b, levels[i], &edges)
			}
		}
		if !mask {
			stroke(p, b, path, f.Widths, f.Border)
		}
		// For each state, lay down the widest inset band first. Narrower
		// outer colors remain visible, and focus is always the last pass.
		var bands [MaxLayers][4]float32
		for _, which := range [stateCount]int{rest, selected, hover, pressed, dragging, disabled, focus} {
			edges = [4]float32{}
			for i := range prog.items {
				l := &prog.items[i]
				if l.phase < lines || l.state != which || levels[i] <= 0 {
					continue
				}
				for side, w := range l.data {
					if w > 0 {
						edges[side] += w
						bands[i][side] = edges[side]
					}
				}
			}
			for i := len(prog.items) - 1; i >= 0; i-- {
				l := &prog.items[i]
				if l.phase >= lines && l.state == which {
					l.draw(p, path, b, levels[i], &bands[i])
				}
			}
		}
		if state.Focus {
			stroke(p, b, path, [4]float32{2, 2, 2, 2}, p.Theme().Focus)
		}
	})
	if more && !reduce && !sample {
		p.RepaintNext()
	}
}

var _ ui.Material = Frame{}
