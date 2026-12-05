package controls

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/rangecontrol"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SliderOptions struct {
	Label          string
	Min, Max, Step float64
	Disabled       bool
}

func (k Kit) Slider(c *ui.Context, value *float64, options SliderOptions) ui.Element {
	palette := k.Theme(c)
	size := float32(16)
	if k.compact {
		size = 14
	}
	rgba := func(color ui.Color) [4]uint8 { return [4]uint8{color.R, color.G, color.B, color.A} }
	style := rangecontrol.Style{
		Track:    theme.WidgetStyle{Height: 4, Radius: 2, Fill: rgba(palette.Border)},
		Progress: rgba(palette.Accent),
		Thumb: theme.WidgetStyle{
			Width: size, Height: size, Radius: size / 2,
			Fill: rgba(palette.Surface), Border: rgba(palette.Border), BorderWidth: 1,
		},
		FocusColor: palette.Focus,
	}
	return rangecontrol.Slider(c, value, options.Min, options.Max, options.Label, style).
		Step(options.Step).Disabled(options.Disabled)
}
