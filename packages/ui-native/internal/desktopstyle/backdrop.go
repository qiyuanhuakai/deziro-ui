// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// MaterialFunc compares material values with ==. Keep only the paint data
// here: a full WidgetStyle also contains slices and callbacks.
type backdropPaint struct {
	fill        [4]uint8
	blur        float32
	gradient    theme.Gradient
	hasGradient bool
}

func windowPaint(w theme.WidgetStyle) backdropPaint {
	paint := backdropPaint{fill: w.Fill, blur: w.BackdropBlur}
	if w.Gradient != nil {
		paint.gradient, paint.hasGradient = *w.Gradient, true
	}
	return paint
}

// Backdrop is a per-window MyGo material. The host supplies a composited
// underlay, if available. Only in-window artwork needs a local blur pass.
type Backdrop struct {
	Opacity              int
	OverImage            bool
	TranslucentImage     bool
	solid, system, dark  bool
	diffuse, liquid      bool
	accent               [4]uint8
	normal, fallback     backdropPaint
	strength, saturation float32
}

// Backdrop resolves both paths once. Copy the result in a MaterialFunc to
// change Opacity (0..100) or OverImage without recompiling the skin.
func (s Skin) Backdrop(mode string, systemAvailable bool) (Backdrop, error) {
	kit, err := s.recipe.Kit(mode)
	if err != nil {
		return Backdrop{}, err
	}
	strength, saturation := kit.DesktopBlur()
	accent, _ := kit.PaletteColor("accent")
	normal := windowPaint(kit.DesktopWindow(true))
	if kit.UsesWindowTint() {
		normal.fill[3] = 255
	}
	return Backdrop{Opacity: 100, solid: s.material == "opaque", system: systemAvailable, dark: mode == "dark",
		diffuse: s.material == "blur", liquid: s.material == "liquid-glass", accent: accent,
		normal: normal, fallback: windowPaint(kit.DesktopWindow(false)),
		strength: strength, saturation: saturation}, nil
}

func (m Backdrop) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	prefs := p.Preferences()
	corner := radii[0]
	if prefs.HighContrast {
		fill := style.Hex("#ffffff")
		if m.dark {
			fill = style.Hex("#000000")
		}
		p.Fill(box, fill, corner)
		return
	}
	w := m.normal
	opacity := float32(min(100, max(0, m.Opacity))) / 100
	opaque := m.solid || prefs.ReduceTransparency || (!m.system && !m.OverImage)
	if opaque {
		w, opacity = m.fallback, 1
	} else if m.liquid && m.OverImage && !w.hasGradient {
		// The shader samples only this window. A transparent desktop window
		// must leave the compositor visible rather than sample empty pixels.
		if m.TranslucentImage {
			p.FillRadii(box, radii, widgetpaint.Color(w.fill).Alpha(opacity))
		} else if opacity > 0 {
			glass.Glass{Tint: widgetpaint.Color(w.fill).Alpha(.40 * opacity), Clarity: 1 - .65*opacity}.PaintMaterial(p, box, radii)
		}
		return
	} else if m.OverImage && w.blur > 0 && m.strength > 0 {
		if m.diffuse {
			material.PaintDiffusion(p, box, corner, w.blur, m.strength, m.saturation)
		} else {
			blur := material.Frosted{Blur: w.blur, Strength: m.strength, Saturation: m.saturation}
			blur.PaintMaterial(p, box, radii)
		}
	}
	if gradient := w.gradient; w.hasGradient {
		p.FillGradient(box, ui.LinearGradient{From: widgetpaint.Color(gradient.From).Alpha(opacity),
			To: widgetpaint.Color(gradient.To).Alpha(opacity), Angle: gradient.Angle}, corner)
		return
	}
	fill := widgetpaint.Color(w.fill).Alpha(opacity)
	if m.diffuse && !opaque && w.blur > 0 {
		// A quiet top light and a cooler far edge, both derived from the
		// author's palette. Keep alpha under the opacity control, including 0.
		accent := widgetpaint.Color(m.accent)
		accent.A = fill.A
		light := style.RGB(255, 255, 255)
		light.A = fill.A
		shine := float32(0.32)
		if m.dark {
			shine = 0.035
		}
		p.FillGradient(box, ui.LinearGradient{
			From: fill.Mix(light, shine), To: fill.Mix(accent, 0.055), Angle: 126,
		}, corner)
		return
	}
	p.Fill(box, fill, corner)
}
