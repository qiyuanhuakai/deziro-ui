// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// FloatingPanelShade follows tint changes while keeping the content mounted.
func FloatingPanelShade(c *ui.Context, frame theme.FloatingPanelAppearance, shade func() style.Color, padding, gap float32) ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(padding), style.Gap(gap),
		style.Dynamic(func() style.Attr {
			fill := shade()
			if frame.BackdropTintPower > 0 && c.Vibrancy().Get() {
				fill = fill.Alpha(float32(math.Pow(float64(fill.A)/255, frame.BackdropTintPower)))
			}
			palette := c.Theme()
			if frame.Square {
				return style.Of(style.Background(fill), style.Radius(0), style.BorderWidth(2, 4, 4, 2), style.BorderColor(palette.Border))
			}
			return style.Of(style.Background(fill), style.Radius(palette.Radius), style.BorderWidth(1), style.BorderColor(palette.Border))
		}))
}
