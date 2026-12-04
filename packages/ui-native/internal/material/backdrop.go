package material

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var backdrop = shader.MustCompile(`package main
var Strength float

func Fragment(dst vec4, pos vec2) vec4 {
	return backdropSample(pos) * Strength
}
`)

func PaintBlur(p *ui.Painter, bounds ui.Rect, corner, sigma, strength float32) {
	backdrop.Draw(p, bounds, shader.Options{
		Radius: corner, BackdropBlur: sigma,
		Uniforms: map[string]any{"Strength": strength},
	})
}

type Frosted struct {
	Blur, Strength float32
	Tint           ui.Color
}

func (m Frosted) PaintMaterial(p *ui.Painter, bounds ui.Rect, radii [4]float32) {
	PaintBlur(p, bounds, radii[0], m.Blur, m.Strength)
	p.Fill(bounds, m.Tint, radii[0])
}
