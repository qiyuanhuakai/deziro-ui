// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/material"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Backdrop is a per-window MyGo material. System effects are enabled by the
// host. The local blur shader only runs for artwork painted inside the app.
type Backdrop struct {
	Opacity              int
	OverImage            bool
	solid, system, dark  bool
	normal, fallback     theme.WidgetStyle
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
	return Backdrop{Opacity: 100, solid: s.material == "opaque", system: systemAvailable, dark: mode == "dark",
		normal: kit.DesktopWindow(true), fallback: kit.DesktopWindow(false), strength: strength, saturation: saturation}, nil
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
	if m.solid || prefs.ReduceTransparency || (!m.system && !m.OverImage) {
		w, opacity = m.fallback, 1
	} else if m.OverImage && w.BackdropBlur > 0 && m.strength > 0 {
		blur := material.Frosted{Blur: w.BackdropBlur, Strength: m.strength, Saturation: m.saturation}
		blur.PaintMaterial(p, box, radii)
	}
	if gradient := w.Gradient; gradient != nil {
		p.FillGradient(box, ui.LinearGradient{From: widgetpaint.Color(gradient.From).Alpha(opacity),
			To: widgetpaint.Color(gradient.To).Alpha(opacity), Angle: gradient.Angle}, corner)
		return
	}
	p.Fill(box, widgetpaint.Color(w.Fill).Alpha(opacity), corner)
}
