package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type glassMaterial struct {
	radius, strength float32
	tint             style.Color
	gradient         *theme.Gradient
}

func (m glassMaterial) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	material.PaintBlur(p, box, radii[0], m.radius, m.strength)
	if gradient := m.gradient; gradient != nil {
		p.FillGradient(box, ui.LinearGradient{
			From: styleColor(gradient.From), To: styleColor(gradient.To), Angle: gradient.Angle,
		}, radii[0])
		return
	}
	p.Fill(box, m.tint, radii[0])
}
