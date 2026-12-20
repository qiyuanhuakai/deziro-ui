// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func Interactive(c *ui.Context, control ui.Element, style theme.WidgetStyle, active bool, ms int) theme.WidgetStyle {
	control.Style(s.Dynamic(func() s.Attr {
		palette := c.Theme()
		style := Live(style)
		tint := func(strength float32) s.Attr {
			fill := Color(style.Fill)
			if fill.A == 0 {
				fill = palette.Surface
			}
			background := s.Background(fill.Mix(palette.Selection, strength))
			if style.BorderWidth <= 0 {
				return background
			}
			border := Color(style.Border).Mix(palette.Accent, strength)
			return s.Of(background, s.BorderColor(border))
		}
		strength := float32(0.45)
		if active {
			strength = 0.25
		}
		return s.Of(s.Hover(tint(strength)), s.Pressed(tint(0.8)), s.FocusVisible(tint(strength)))
	}))
	return Animate(control, style, ms)
}

func Animate(control ui.Element, style theme.WidgetStyle, ms int) theme.WidgetStyle {
	if ms > 0 {
		control.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Colors: true}))
	}
	return style
}
