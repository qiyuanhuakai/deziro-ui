// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package material

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// Diffuse the artwork once, beneath all controls. MyGo supplies a Gaussian
// prefilter. A wider, slightly horizontal lobe scatters light across the
// surface without washing out the dominant colors. Normalize at the artwork
// boundary so that the outside of a rounded surface cannot darken its edge.
var diffusion = shader.MustCompile(`package main
var Spread float
var Strength float
var Saturation float

func sample(pos vec2) vec4 {
	edge := vec2(0.5 / pixelScale())
	return backdropSample(clamp(pos, edge, rectSize() - edge))
}

func Fragment(dst vec4, pos vec2) vec4 {
	x := vec2(Spread, 0)
	y := vec2(0, Spread * 0.72)
	p := sample(pos) * 0.40
	p += (sample(pos-x) + sample(pos+x) + sample(pos-y) + sample(pos+y)) * 0.15
	luminance := dot(p.rgb, vec3(0.2126, 0.7152, 0.0722))
	rgb := clamp(mix(vec3(luminance), p.rgb, Saturation), vec3(0.0), vec3(p.a))
	return vec4(rgb, p.a) * Strength
}
`)

func PaintDiffusion(p *ui.Painter, bounds ui.Rect, corner, sigma, strength, saturation float32) {
	diffusion.Draw(p, bounds, shader.Options{
		Radius: corner, BackdropBlur: sigma * 0.78,
		Uniforms: map[string]any{"Strength": strength, "Saturation": saturation, "Spread": sigma},
	})
}
