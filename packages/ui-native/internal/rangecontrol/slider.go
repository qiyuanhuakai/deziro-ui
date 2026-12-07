package rangecontrol

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Style struct {
	Track, Thumb theme.WidgetStyle
	Progress     [4]uint8
	FocusRing    *theme.Outline
	FocusColor   ui.Color
}

func Slider(c *ui.Context, value *float64, minimum, maximum float64, label string, style Style) ui.Element {
	track, thumb := style.Track, style.Thumb
	slider := ui.SliderBase(c, value, minimum, maximum).Height(max(20, thumb.Height)).
		PaddingX(thumb.Width / 2).Label(label)
	focused := slider.FocusVisible()
	rtl := c.Direction() == ui.RightToLeft
	slider.Draw(func(p *ui.Painter, bounds ui.Rect) {
		var fraction float32
		if maximum > minimum {
			fraction = float32(min(1, max(0, (*value-minimum)/(maximum-minimum))))
		}
		rail := ui.Rect{X: bounds.X, Y: bounds.Y + (bounds.H-track.Height)/2, W: bounds.W, H: track.Height}
		progress := ui.Rect{X: rail.X, Y: rail.Y, W: rail.W * fraction, H: rail.H}
		thumbPosition := fraction
		if rtl {
			progress.X = rail.X + rail.W - progress.W
			thumbPosition = 1 - fraction
		}
		p.Fill(rail, color(track.Fill), track.Radius)
		p.Clip(rail, track.Radius, func() { p.Fill(progress, color(style.Progress), 0) })
		p.Stroke(rail, color(track.Border), track.Radius, track.BorderWidth)
		knob := ui.Rect{X: bounds.X + max(0, bounds.W-thumb.Width)*thumbPosition,
			Y: bounds.Y + (bounds.H-thumb.Height)/2, W: thumb.Width, H: thumb.Height}
		for _, shadow := range thumb.Shadows {
			if !shadow.Inset {
				v := shadow.Values
				p.Shadow(knob, thumb.Radius, v[0], v[1], v[2], v[3], color(shadow.Color))
			}
		}
		p.Fill(knob, color(thumb.Fill), thumb.Radius)
		p.Stroke(knob, color(thumb.Border), thumb.Radius, thumb.BorderWidth)
		if focused {
			if ring := style.FocusRing; ring != nil {
				offset := ring.Offset + ring.Width
				r := ui.Rect{X: rail.X - offset, Y: rail.Y - offset, W: rail.W + 2*offset, H: rail.H + 2*offset}
				p.Stroke(r, color(ring.Color), min(track.Radius, rail.H/2)+offset, ring.Width)
			} else {
				p.Stroke(knob, style.FocusColor, thumb.Radius, 2)
			}
		}
	})
	return slider
}

func color(rgba [4]uint8) ui.Color {
	return ui.Color{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}
}
