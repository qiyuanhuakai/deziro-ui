// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	plugin "github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type blurMaterial struct {
	radius, strength float32
	tint             s.Color
	gradient         *theme.Gradient
}

func (m blurMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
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
	return PaintSurface(element, style, false)
}

func PaintSurface(element ui.Element, style theme.WidgetStyle, interactive bool) ui.Element {
	element.Style(Bound(style, nil))
	if style.LiquidGlass || style.BackdropBlur > 0 {
		element.MaterialFunc(func() ui.Material {
			m := Material(style)
			if lens, ok := m.(plugin.Glass); ok && interactive {
				lens.Interactive = true
				return lens
			}
			return m
		})
	}
	return element
}

// PaintFunc changes both the attributes and the material of a retained
// element. The caller supplies the active appearance in the local scope.
func PaintFunc(element ui.Element, read func() theme.WidgetStyle) ui.Element {
	element.Style(s.Dynamic(func() s.Attr { return Attrs(read()) }))
	element.MaterialFunc(func() ui.Material { return Material(read()) })
	return element
}

// MyGo Glass outputs alpha 1 even when its input is transparent. Never
// tone-map the empty pixels above the host compositor. Retain a light rim
// and the authored tint over the desktop blur.
type hostGlass struct{ tint s.Color }

func (m hostGlass) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if prefs := p.Preferences(); prefs.ReduceTransparency || prefs.HighContrast {
		c := m.tint
		c.A = 255
		p.FillRadii(box, radii, c)
		return
	}
	p.FillRadii(box, radii, m.tint)
	if radii[0] > 0 && radii == [4]float32{radii[0], radii[0], radii[0], radii[0]} {
		rim := float32(.24)
		if p.Theme().Dark {
			rim = .12
		}
		if p.Hovered() {
			rim += .16
		}
		if p.Pressed() {
			rim += .12
		}
		p.Border(box, s.RGBA(255, 255, 255, rim), 1, radii[0])
	}
}

func Material(style theme.WidgetStyle) ui.Material {
	if style.LiquidGlass {
		tint := Color(style.Fill)
		if live := MaterialColorReader(style.Fill, style.FillRange, style.MaterialOpacity()); live != nil {
			tint = live()
		}
		if style.TransparentCanvas != nil && style.TransparentCanvas() {
			// The window itself can be fully clear. Keep text on a light
			// wash of its own pigment. Clear stops may have zero RGB.
			if style.FillRange != nil {
				base := Color(style.Fill)
				minimum := base.Alpha(.68)
				if tint.A < minimum.A {
					tint = minimum
				}
			}
			return hostGlass{tint: tint}
		}
		return plugin.Glass{Tint: tint.Alpha(.38), Clarity: .45}
	}
	if style.BackdropBlur <= 0 {
		return nil
	}
	strength := float32(1)
	if style.BackdropBlurOpacity != nil {
		strength = *style.BackdropBlurOpacity
	}
	material := blurMaterial{
		radius: style.BackdropBlur, strength: strength, tint: Color(style.Fill), gradient: style.Gradient,
	}
	if tint := MaterialColorReader(style.Fill, style.FillRange, style.MaterialOpacity()); tint != nil && material.gradient == nil {
		material.tint = tint()
	}
	return material
}
