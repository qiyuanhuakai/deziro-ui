// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type glassMaterial struct {
	radius, strength float32
	tint             s.Color
	gradient         *theme.Gradient
}

func (m glassMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	material.PaintBlur(p, box, radii[0], m.radius, m.strength)
	if gradient := m.gradient; gradient != nil {
		p.FillGradient(box, ui.LinearGradient{
			From: Color(gradient.From), To: Color(gradient.To), Angle: gradient.Angle,
		}, radii[0])
		return
	}
	p.Fill(box, m.tint, radii[0])
}

func MaterialColorReader(base [4]uint8, values *theme.ColorRange, read func() int) func() s.Color {
	if values == nil || read == nil {
		return nil
	}
	return func() s.Color {
		percent := min(100, max(0, read()))
		if percent == 65 {
			return Color(base)
		}
		return Color(MaterialColor(base, values, percent))
	}
}

func Paint(element ui.Element, style theme.WidgetStyle) ui.Element {
	element.Style(Bound(style, nil))
	if style.BackdropBlur > 0 {
		strength := float32(1)
		if style.BackdropBlurOpacity != nil {
			strength = *style.BackdropBlurOpacity
		}
		material := glassMaterial{
			radius: style.BackdropBlur, strength: strength, tint: Color(style.Fill), gradient: style.Gradient,
		}
		if tint := MaterialColorReader(style.Fill, style.FillRange, style.MaterialOpacity()); tint != nil && material.gradient == nil {
			ui.Effect(func() {
				material.tint = tint()
				element.Material(material)
			})
		} else {
			element.Material(material)
		}
	}
	return element
}
