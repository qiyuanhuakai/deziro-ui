package uikit

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingPanel paints the window tint and outline supplied by the active theme.
func (k Kit) FloatingPanel(c *ui.Context, shade style.Color, padding, gap float32) ui.Element {
	return k.FloatingPanelShade(c, func() style.Color { return shade }, padding, gap)
}

// FloatingPanelShade follows tint changes while keeping the content mounted.
func (k Kit) FloatingPanelShade(c *ui.Context, shade func() style.Color, padding, gap float32) ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(padding), style.Gap(gap),
		style.Dynamic(func() style.Attr {
			fill := shade()
			if k.backdropPower > 0 && c.Vibrancy().Get() {
				fill = fill.Alpha(float32(math.Pow(float64(fill.A)/255, k.backdropPower)))
			}
			palette := c.Theme()
			if k.floatingTheme == "retro" {
				return style.Of(style.Background(fill), style.Radius(0), style.BorderWidth(2, 4, 4, 2), style.BorderColor(palette.Border))
			}
			return style.Of(style.Background(fill), style.Radius(palette.Radius), style.BorderWidth(1), style.BorderColor(palette.Border))
		}))
}
