package patterns

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type RadialDock string

const (
	RadialFull  RadialDock = ""
	RadialLeft  RadialDock = "left"
	RadialRight RadialDock = "right"
	RadialTop   RadialDock = "top"
)

type RadialBand struct {
	Items func() []RadialItem
	Slots int
}

type RadialMenuOptions struct {
	Label        string
	Dock         RadialDock
	Fill         style.Color
	Inner, Outer RadialBand
}

type RadialItem struct {
	Key, Label, CompactLabel, Detail string
	Active                           func() bool
	Select, Hover                    func()
}

type radialSector struct {
	bounds ui.Rect
	label  ui.Point
	width  float32
	path   ui.Path
}

// RadialMenu lays out two bands of clipped button sectors. The caller supplies
// the items and actions and chooses whether the ring sits against a surface edge.
func RadialMenu(options RadialMenuOptions) {
	radialMenu(options, false)
}

// RadialMenuWithReducedMotion applies highlight colors immediately in this menu.
func RadialMenuWithReducedMotion(options RadialMenuOptions) {
	radialMenu(options, true)
}

func radialMenu(options RadialMenuOptions, reduceMotion bool) {
	ring := ui.Box().Style(style.Width(style.Percent(100)), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip))
	if options.Label != "" {
		ring.Role(ui.RoleGroup).Label(options.Label)
	}
	size := ring.Size()
	ring.Children(func() {
		for index, band := range []RadialBand{options.Inner, options.Outer} {
			ui.Dynamic(func() {
				bounds := size.Get()
				if bounds.Width > 0 && bounds.Height > 0 {
					drawRadialBand(options, bounds, band, index == 1, reduceMotion)
				}
			})
		}
	})
}

func drawRadialBand(options RadialMenuOptions, size ui.Size, band RadialBand, outer, reduceMotion bool) {
	context := ui.Current()
	dock, tint := options.Dock, options.Fill
	var items []RadialItem
	if band.Items != nil {
		items = band.Items()
	}
	for index := range band.Slots {
		sector := makeRadialSector(index, band.Slots, outer, dock, size.Width, size.Height)
		if index >= len(items) {
			ui.Box().Style(radialPlacement(sector.bounds)).PassThrough(true).Draw(func(p *ui.Painter, rect ui.Rect) {
				drawRadialSector(p, rect, sector, tint.Alpha(float32(tint.A)*.42/255))
			})
			continue
		}

		item := items[index]
		active := func() bool { return item.Active != nil && item.Active() }
		hovered, focused := ui.NewSignal(false), ui.NewSignal(false)
		button := ui.ButtonBase().Style(radialPlacement(sector.bounds), style.Cursor(style.CursorPointer)).
			Label(item.Label).Tooltip(item.Label).AccessSelected(active).KeepFocus().FocusRing(false).
			HitTest(func(x, y float32, rect ui.Rect) bool {
				return sector.path.Contains(x-rect.X, y-rect.Y)
			}).OnFocus(focused.Set).OnHover(hovered.Set).OnClick(func() {
			if context.Modifiers() == 0 && item.Select != nil {
				item.Select()
			}
		})
		target := func() style.Color {
			if active() {
				return style.Palette.Accent
			}
			if hovered.Get() || focused.Get() {
				return style.Palette.SurfaceHover
			}
			return tint
		}
		fill := ui.NewAnimatedColor(ui.Untrack(target), ui.Animation{Duration: 140 * time.Millisecond})
		type highlight struct {
			color  style.Color
			reduce bool
		}
		ui.Watch(func() highlight {
			return highlight{target(), reduceMotion || context.Preferences().ReduceMotion}
		}, func(now, _ highlight) {
			if now.reduce {
				fill.Jump(now.color)
			} else {
				fill.Set(now.color)
			}
		})
		ui.Watch(fill.Get, func(_, _ style.Color) { button.Repaint() })
		text := func() style.Color {
			if active() {
				return style.Palette.AccentText
			}
			return style.Palette.Text
		}
		button.Draw(func(p *ui.Painter, rect ui.Rect) {
			drawRadialSector(p, rect, sector, fill.Peek())
		}).Children(func() {
			label, font, height := item.Label, float32(12), float32(15)
			if outer {
				font, height = 13, 26
			} else if dock != "" {
				font = 10
				if item.CompactLabel != "" {
					label = item.CompactLabel
				}
			}
			labelBounds := ui.Rect{X: sector.label.X - sector.width/2, Y: sector.label.Y - height/2, W: sector.width, H: height}
			ui.Column().Style(radialPlacement(labelBounds), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
				textStyle := style.Of(style.Width(style.Percent(100)), style.SingleLine(true), style.TextAlign(style.Center))
				ui.Text(label).Style(textStyle, style.TextColor(text), style.FontSize(font)).PassThrough(true)
				if item.Detail != "" {
					ui.Text(item.Detail).Style(textStyle, style.TextColor(func() style.Color { return text().Alpha(.82) }), style.FontSize(10)).PassThrough(true)
				}
			})
			if item.Hover != nil {
				button.OnPointerMove(func(_, _ float32) { item.Hover() })
			}
		})
	}
}

func radialPlacement(bounds ui.Rect) style.Attr {
	return style.Of(style.Position(style.Absolute), style.Left(bounds.X), style.Top(bounds.Y), style.Width(bounds.W), style.Height(bounds.H))
}

func drawRadialSector(p *ui.Painter, rect ui.Rect, sector radialSector, fill style.Color) {
	p.Transform(ui.Translation(rect.X, rect.Y), func() {
		p.FillPath(&sector.path, fill)
	})
}

func makeRadialSector(index, count int, outer bool, dock RadialDock, width, height float32) radialSector {
	radius := max(0, min(float64(height)/2-4, float64(width)/2-4))
	cx, cy := float64(width)/2, float64(height)/2
	direction, span, offset, start := 1.0, 2*math.Pi, 0.0, -math.Pi/2
	switch dock {
	case RadialTop:
		radius = max(0, min(float64(height)-4, float64(width)/2-4))
		cy, direction, span, offset, start = 0, -1, math.Pi, .5, 0
	case RadialLeft, RadialRight:
		radius = max(0, min(float64(height)/2-4, float64(width)-8))
		cx, span, offset = 0, math.Pi, .5
		if dock == RadialRight {
			cx, direction = float64(width), -1
		}
	}
	inner, edge := .28*radius, .66*radius
	halfWidth, halfHeight := 36.0, 7.0
	if outer {
		inner, edge = .69*radius, radius
		halfWidth, halfHeight = 54, 12
	}
	step := span / float64(count)
	middle := start + step*(float64(index)+offset)
	halfAngle := step/2 - min(.018, step/4)
	point := func(r, angle float64) ui.Point {
		return ui.Point{X: float32(cx + direction*r*math.Cos(angle)), Y: float32(cy + r*math.Sin(angle))}
	}
	label := point((inner+edge)/2, middle)
	const samples = 18
	points := [2 * (samples + 1)]ui.Point{}
	for i := range samples + 1 {
		angle := middle - halfAngle + 2*halfAngle*float64(i)/samples
		points[i] = point(edge, angle)
		points[len(points)-1-i] = point(inner, angle)
	}
	left, top, right, bottom := points[0].X, points[0].Y, points[0].X, points[0].Y
	for _, p := range points[1:] {
		left, top, right, bottom = min(left, p.X), min(top, p.Y), max(right, p.X), max(bottom, p.Y)
	}

	// Keep the horizontal label within the curved sides of the sector.
	contains := func(dx, dy float64) bool {
		x, y := direction*(float64(label.X)+dx-cx), float64(label.Y)+dy-cy
		angle := math.Atan2(y, x) - middle
		distance := math.Hypot(x, y)
		return distance >= inner+2 && distance <= edge-2 &&
			math.Abs(math.Atan2(math.Sin(angle), math.Cos(angle))) <= halfAngle
	}
	for halfWidth > 2 && !(contains(-halfWidth, -halfHeight) && contains(halfWidth, -halfHeight) &&
		contains(-halfWidth, halfHeight) && contains(halfWidth, halfHeight)) {
		halfWidth--
	}

	sector := radialSector{
		bounds: ui.Rect{X: left, Y: top, W: right - left, H: bottom - top},
		label:  ui.Point{X: label.X - left, Y: label.Y - top},
		width:  float32(2 * halfWidth),
	}
	sector.path.MoveTo(points[0].X-left, points[0].Y-top)
	for _, p := range points[1:] {
		sector.path.LineTo(p.X-left, p.Y-top)
	}
	sector.path.Close()
	return sector
}
