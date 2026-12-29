// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktop

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GlassRim lights an existing rounded border. Attach it once, inside the
// element's view. The host supplies the border width and a live 0..100
// intensity (nil means full). It does not capture input or read the screen.
func GlassRim(c *ui.Context, panel ui.Element, dark bool, intensity func() int) style.Attr {
	direction := ui.NewSignal(0)
	panel.OnPointerMove(func(x, y float32) {
		box := panel.Bounds()
		if box.W > 0 && box.H > 0 {
			// Quantize light, not input. Avoid a new gradient for subpixel motion.
			direction.Set(int(120*(x/box.W-.5) + 32*(y/box.H-.5)))
		}
	}).OnHover(func(in bool) {
		if !in {
			direction.Set(0)
		}
	})
	return style.Dynamic(func() style.Attr {
		prefs := c.Preferences()
		if prefs.ReduceTransparency || prefs.HighContrast {
			return style.Attr{}
		}
		strength := 100
		if intensity != nil {
			strength = min(100, max(0, intensity()))
		}
		if strength == 0 {
			return style.Attr{}
		}
		angle := float32(-36)
		if !prefs.ReduceMotion && prefs.AnyHover() {
			angle += float32(direction.Get())
		}
		peak, shade := style.Hex("#fffffffa"), style.Hex("#23355336")
		if dark {
			peak, shade = style.Hex("#ffffffbc"), style.Hex("#06152b88")
		}
		gain := min(float32(1), float32(strength)/18)
		return ui.BorderGradient(ui.ConicGradient{Angle: angle, Stops: []ui.GradientStop{
			{At: 0, Color: peak.Alpha(gain)}, {At: .074, Color: peak.Alpha(.54 * gain)},
			{At: .23, Color: shade.Alpha(gain)}, {At: .425, Color: peak.Alpha(.36 * gain)},
			{At: .5, Color: peak.Alpha(.84 * gain)}, {At: .575, Color: peak.Alpha(.36 * gain)},
			{At: .77, Color: shade.Alpha(gain)}, {At: .926, Color: peak.Alpha(.54 * gain)},
			{At: 1, Color: peak.Alpha(gain)},
		}})
	})
}
