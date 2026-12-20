// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package desktoprecipe contains the Native drawing rules for original
// Deziro designs. It has no dependency on CSS or a preset catalog.
package desktoprecipe

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type color = [4]uint8
type box = [4]float32
type widget = theme.WidgetStyle

// Design is the Native companion to a portable color and component recipe.
// All paints returned to callers are independent values, including ranges
// and decorations. A consumer never needs to parse CSS or load a catalog.
type Design struct {
	Glass, Dark                      bool
	font                             string
	ink, muted, blue, paper, divider color
}

func HasDesign(id string) bool { return id == "macos" || id == "liquid-glass" }

func Resolve(id, mode, font string) *Design {
	if !HasDesign(id) {
		return nil
	}
	d := &Design{Glass: id == "liquid-glass", Dark: mode == "dark", font: font}
	d.blue = rgb("#0a84ff")
	d.ink = d.tone("#1d1d1f", "#f5f5f7")
	d.muted = d.tone("#636366", "#a8abb4")
	d.paper = d.tone("#ffffff", "#f4f5f7f5")
	d.divider = d.tone("#3a3a421f", "#ffffff2e")
	if d.Glass {
		d.muted = d.tone("#636366", "#a1a1a6")
		d.paper = d.tone("#ffffff", "#e0e0e5")
		d.divider = d.tone("#40404014", "#ffffff0f")
	}
	return d
}

// Window supplies the opaque application palette used by ordinary MyGo
// nodes. Widget-specific translucent faces remain in the component recipes.
func (d Design) Window(p *ui.Theme) {
	p.Radius = 8
	p.Surface, p.Border = style.Hex("#ffffff"), style.Hex("#d3d6dd")
	if d.Dark {
		p.Surface, p.Border = style.Hex("#303036"), style.Hex("#4f4f57")
	}
	if d.Glass {
		p.Border = style.Hex("#c9d3e6")
		if d.Dark {
			p.Surface, p.Border = style.Hex("#27334b"), style.Hex("#455875")
		}
	}
	p.Inverse, p.InverseText = p.Text, p.Background
	p.SurfaceHover, p.SurfacePressed = p.Selection, p.Selection
}

func rgb(hex string) color {
	c := style.Hex(hex)
	return color{c.R, c.G, c.B, c.A}
}

func (d Design) tone(day, night string) color {
	if d.Dark {
		return rgb(night)
	}
	return rgb(day)
}

func (d Design) label(size float32, weight int) widget {
	return widget{Opacity: 1, Text: d.ink, Size: size, Weight: weight, Font: d.font}
}

func panel(fill, border color, r float32) widget {
	return widget{Fill: fill, Border: border, BorderWidth: 1, Radius: r, Opacity: 1}
}

func depth(c color, x, y, blur, spread float32) theme.Shadow {
	return theme.Shadow{Color: c, Values: box{x, y, blur, spread}}
}

func inset(c color, x, y, blur, spread float32) theme.Shadow {
	return theme.Shadow{Color: c, Values: box{x, y, blur, spread}, Inset: true}
}

// Default paint describes the design at 65% surface opacity. Zero shows
// the backdrop through the interior without hiding the label or outline.
func glass(w *widget, full color) {
	w.FillRange = &theme.ColorRange{Full: full}
	// Above the reference level saturated faces reach full coverage before
	// the window does. A single lerp to 100 washed out buttons and changed
	// the text renderer at the upper end of the opacity slider.
	const base = 65
	if full[3] == 255 && int(w.Fill[3])*100 > 255*base {
		end := (255*base + int(w.Fill[3]) - 1) / int(w.Fill[3])
		w.FillRange.Stops = []theme.ColorStop{
			{Percent: 0}, {Percent: base, RGBA: w.Fill},
			{Percent: end, RGBA: full}, {Percent: 100, RGBA: full},
		}
	}
}

// darkGlass models the original premultiplied sRGB surface. On dark tints
// even one unit of rounding at a translucent edge changes the apparent color.
// Sample the bends of each material's curve, then let widgetpaint interpolate
// between them. Coverage is specified at the 65% reference level.
func darkGlass(w *widget, pigment string, coverage int, samples ...int) {
	base := rgb(pigment)
	stops := make([]theme.ColorStop, 1, len(samples)+1)
	for _, pct := range samples {
		alpha := min(255, (coverage*pct*255+3250)/6500)
		c := color{3: uint8(alpha)}
		for i := range 3 {
			premultiplied := (int(base[i])*alpha + 127) / 255
			c[i] = uint8(math.RoundToEven(float64(premultiplied*255) / float64(alpha)))
		}
		if pct == 65 {
			w.Fill = c
		}
		stops = append(stops, theme.ColorStop{Percent: pct, RGBA: c})
	}
	w.FillRange = &theme.ColorRange{Full: stops[len(stops)-1].RGBA, Stops: stops}
}

func (d Design) well() widget {
	if !d.Glass {
		return panel(d.tone("#ffffffe6", "#3a3c44b3"), d.tone("#3b3b433d", "#ffffff29"), 10)
	}
	w := panel(d.tone("#ffffff8c", "#2c313ab8"), d.tone("#3a3a421f", "#ffffff14"), 10)
	if d.Dark {
		darkGlass(&w, "#2d303a", 72, 37, 44, 48, 61, 65, 76, 80, 90, 100)
	} else {
		glass(&w, rgb("#ffffffd8"))
	}
	w.Shadows = []theme.Shadow{
		inset(d.tone("#ffffff4d", "#ffffff08"), 0, 1, 0, 0),
		inset(d.tone("#1a1a330a", "#0000001f"), 0, 1, 2, 0),
	}
	return w
}

func (d Design) section() widget {
	if d.Glass {
		w := panel(d.tone("#ffffff80", "#1d212ac7"), d.tone("#3b3b451a", "#ffffff0f"), 14)
		if d.Dark {
			darkGlass(&w, "#1e212a", 78, 40, 46, 48, 49, 52, 54, 57, 59, 65, 71, 83, 100)
		} else {
			glass(&w, rgb("#ffffffc4"))
		}
		w.Shadows = []theme.Shadow{
			inset(d.tone("#ffffff66", "#ffffff0a"), 0, 1, 0, 0),
			depth(d.tone("#14273b0d", "#0000002e"), 0, 2, 10, 0),
		}
		return w
	}
	w := panel(d.tone("#ffffff9e", "#30323a99"), d.tone("#3e3e4429", "#ffffff1f"), 14)
	if d.Dark {
		w.Shadows = []theme.Shadow{depth(rgb("#00000038"), 0, 8, 22, 0)}
	} else {
		w.Shadows = []theme.Shadow{depth(rgb("#0d1a2614"), 0, 6, 18, 0)}
	}
	return w
}
