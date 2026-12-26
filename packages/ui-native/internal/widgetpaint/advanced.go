// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func paintFace(w theme.WidgetStyle) paint.Face {
	f := face(w)
	return paint.Face{Fill: f.fill, Border: f.border, From: Color(f.gradient.From), To: Color(f.gradient.To), Angle: f.gradient.Angle, Gradient: f.hasGradient, Widths: f.widths}
}

// Advanced resolves live colors without storing non-comparable fields on a
// MyGo material. Each mounted surface keeps its own geometry cache and clock.
func Advanced(surface *paint.Surface, w theme.WidgetStyle, hover, pressed *theme.WidgetStyle, state paint.State, readOnly bool) paint.Frame {
	f := paint.Frame{Program: w.Program, Surface: surface, Normal: paintFace(w), State: state, ReadOnly: readOnly}
	f.Hover, f.Pressed = f.Normal, f.Normal
	if hover != nil {
		f.Hover = paintFace(*hover)
	}
	if pressed != nil {
		f.Pressed = paintFace(*pressed)
	}
	return f
}
