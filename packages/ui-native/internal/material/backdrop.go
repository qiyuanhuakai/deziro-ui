package material

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var backdrop = shader.MustCompile(`package main
var Strength float
var Saturation float

func Fragment(dst vec4, pos vec2) vec4 {
	pixel := backdropSample(pos)
	gray := dot(pixel.rgb, vec3(0.213, 0.715, 0.072))
	rgb := clamp(mix(vec3(gray), pixel.rgb, Saturation), vec3(0.0), vec3(pixel.a))
	return vec4(rgb, pixel.a) * Strength
}
`)

func PaintBlur(p *ui.Painter, bounds ui.Rect, corner, sigma, strength float32) {
	paintBackdrop(p, bounds, corner, sigma, strength, 1)
}

func paintBackdrop(p *ui.Painter, bounds ui.Rect, corner, sigma, strength, saturation float32) {
	backdrop.Draw(p, bounds, shader.Options{
		Radius: corner, BackdropBlur: sigma,
		Uniforms: map[string]any{"Strength": strength, "Saturation": saturation},
	})
}

type Frosted struct {
	Blur, Strength   float32
	Saturation       float32
	Tint             style.Color
	OpaqueFallback   style.Color
	ContrastFallback style.Color
}

func (m Frosted) PaintMaterial(p *ui.Painter, bounds ui.Rect, radii [4]float32) {
	preferences := p.Preferences()
	if preferences.HighContrast && m.ContrastFallback.A == 255 {
		p.Fill(bounds, m.ContrastFallback, radii[0])
		return
	}
	if preferences.ReduceTransparency && m.OpaqueFallback.A == 255 {
		p.Fill(bounds, m.OpaqueFallback, radii[0])
		return
	}
	paintBackdrop(p, bounds, radii[0], m.Blur, m.Strength, m.Saturation)
	p.Fill(bounds, m.Tint, radii[0])
}
