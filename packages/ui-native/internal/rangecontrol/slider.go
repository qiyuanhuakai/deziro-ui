package rangecontrol

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Style struct {
	Track, Thumb  theme.WidgetStyle
	Progress      [4]uint8
	FocusRing     *theme.Outline
	FocusColor    style.Color
	InheritColors bool
}

func Slider(value *ui.Signal[float64], minimum, maximum, step float64, label string, appearance Style) ui.Element {
	return LiveSlider(value, minimum, maximum, step, label, func() *Style { return &appearance })
}

// LiveSlider follows the current colors and thumb metrics without
// reconstructing the focused slider, including during a pointer gesture.
func LiveSlider(value *ui.Signal[float64], minimum, maximum, step float64, label string, look func() *Style) ui.Element {
	c := ui.Current()
	slider := ui.SliderBase(value, minimum, maximum, ui.SliderOptions{Step: step}).
		Style(style.Height(func() float32 { return max(20, look().Thumb.Height) }), style.PaddingX(func() float32 { return look().Thumb.Width / 2 })).
		Label(label).FocusRing(false)
	var rtl bool
	var appearance *Style
	ui.Effect(func() {
		value.Get()
		appearance = look()
		rtl = c.Direction() == ui.RightToLeft
		slider.Repaint()
	})
	slider.Draw(func(p *ui.Painter, bounds ui.Rect) {
		track, thumb := appearance.Track, appearance.Thumb
		trackFill, progressFill := rgba(track.Fill), rgba(appearance.Progress)
		thumbFill, thumbBorder, focus := rgba(thumb.Fill), rgba(thumb.Border), appearance.FocusColor
		if appearance.InheritColors {
			// MyGo can repaint a nested palette without invalidating geometry.
			t := p.Theme()
			trackFill, progressFill = t.Border, t.Accent
			thumbFill, thumbBorder, focus = t.Surface, t.Border, t.Focus
		}
		var fraction float32
		if maximum > minimum {
			fraction = float32(min(1, max(0, (value.Peek()-minimum)/(maximum-minimum))))
		}
		rail := ui.Rect{X: bounds.X, Y: bounds.Y + (bounds.H-track.Height)/2, W: bounds.W, H: track.Height}
		progress := ui.Rect{X: rail.X, Y: rail.Y, W: rail.W * fraction, H: rail.H}
		thumbPosition := fraction
		if rtl {
			progress.X = rail.X + rail.W - progress.W
			thumbPosition = 1 - fraction
		}
		p.Fill(rail, trackFill, track.Radius)
		p.Clip(rail, track.Radius, func() { p.Fill(progress, progressFill, 0) })
		p.Border(rail, rgba(track.Border), track.BorderWidth, track.Radius)
		knob := ui.Rect{X: bounds.X + max(0, bounds.W-thumb.Width)*thumbPosition,
			Y: bounds.Y + (bounds.H-thumb.Height)/2, W: thumb.Width, H: thumb.Height}
		for _, shadow := range thumb.Shadows {
			if !shadow.Inset {
				v := shadow.Values
				p.Shadow(knob, thumb.Radius, v[0], v[1], v[2], v[3], rgba(shadow.Color))
			}
		}
		p.Fill(knob, thumbFill, thumb.Radius)
		p.Border(knob, thumbBorder, thumb.BorderWidth, thumb.Radius)
		if slider.FocusVisible() {
			if ring := appearance.FocusRing; ring != nil {
				offset := ring.Offset + ring.Width
				r := ui.Rect{X: rail.X - offset, Y: rail.Y - offset, W: rail.W + 2*offset, H: rail.H + 2*offset}
				p.Border(r, rgba(ring.Color), ring.Width, min(track.Radius, rail.H/2)+offset)
			} else {
				p.Border(knob, focus, 2, thumb.Radius)
			}
		}
	})
	return slider
}

func rgba(channels [4]uint8) style.Color {
	return style.RGBA(channels[0], channels[1], channels[2], float32(channels[3])/255)
}
