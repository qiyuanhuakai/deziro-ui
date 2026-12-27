package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktoprecipe"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/rangecontrol"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SliderOptions struct {
	Label          string
	Min, Max, Step float64
	Disabled       bool
}

func (k Kit) Slider(value *ui.Signal[float64], options SliderOptions) ui.Element {
	k = k.inherit(ui.Current())
	palette := k.Theme(ui.Current())
	size := float32(16)
	if k.compact {
		size = 14
	}
	rgba := func(color style.Color) [4]uint8 { return [4]uint8{color.R, color.G, color.B, color.A} }
	appearance := rangecontrol.Style{
		Track:    theme.WidgetStyle{Height: 4, Radius: 2, Fill: rgba(palette.Border)},
		Progress: rgba(palette.Accent),
		Thumb: theme.WidgetStyle{
			Width: size, Height: size, Radius: size / 2,
			Fill: rgba(palette.Surface), Border: rgba(palette.Border), BorderWidth: 1,
		},
		FocusColor: palette.Focus,
	}
	id, mode := k.DesktopPreset()
	if design := desktoprecipe.Resolve(id, mode, ""); design != nil && !ui.Current().Preferences().HighContrast {
		track, thumb, progress := design.Slider()
		appearance.Track, appearance.Thumb, appearance.Progress = track, thumb, progress.Fill
	}
	return rangecontrol.Slider(value, options.Min, options.Max, options.Step, options.Label, appearance).
		Disabled(options.Disabled)
}
