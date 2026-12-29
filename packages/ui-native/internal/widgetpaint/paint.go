// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package widgetpaint applies authored widget paint to MyGo attributes.
package widgetpaint

import (
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func MaterialColor(current [4]uint8, values *theme.ColorRange, percent int) [4]uint8 {
	if values == nil {
		return current
	}
	if stops := values.Stops; len(stops) != 0 {
		end := sort.Search(len(stops), func(i int) bool { return stops[i].Percent >= percent })
		if end == len(stops) {
			return stops[end-1].RGBA
		}
		if end == 0 || stops[end].Percent == percent {
			return stops[end].RGBA
		}
		from, to := stops[end-1], stops[end]
		return interpolateMaterial(from.RGBA, to.RGBA, float32(percent-from.Percent)/float32(to.Percent-from.Percent))
	}
	from, to := values.Clear, current
	progress := float32(percent) / 65
	if percent > 65 {
		from, to = current, values.Full
		progress = float32(percent-65) / 35
	}
	return interpolateMaterial(from, to, progress)
}

func interpolateMaterial(from, to [4]uint8, progress float32) (color [4]uint8) {
	if from[3] == 0 {
		from[0], from[1], from[2] = to[0], to[1], to[2]
	}
	if to[3] == 0 {
		to[0], to[1], to[2] = from[0], from[1], from[2]
	}
	for i := range color {
		a, b := float32(from[i]), float32(to[i])
		color[i] = uint8(a + (b-a)*progress + 0.5)
	}
	return color
}

func Color(rgba [4]uint8) s.Color {
	return s.RGBA(rgba[0], rgba[1], rgba[2], float32(rgba[3])/255)
}

func Bound(style theme.WidgetStyle, state func(s.Attr) s.Attr) s.Attr {
	paint := func(style theme.WidgetStyle) s.Attr {
		attrs := Attrs(style)
		if state != nil {
			return state(attrs)
		}
		return attrs
	}
	if read := style.MaterialOpacity(); read != nil {
		return s.Dynamic(func() s.Attr { return paint(style) })
	}
	return paint(style)
}

// StateAttrs resets an underlying gradient when a state uses a flat fill.
// MyGo keeps a gradient above the background until it is explicitly cleared.
func StateAttrs(w theme.WidgetStyle) s.Attr {
	attrs := Attrs(w)
	if w.Gradient == nil {
		attrs = s.Of(attrs, ui.GradientFill(nil))
	}
	return attrs
}

func State(state func(...s.Attr) s.Attr, style theme.WidgetStyle, extras ...s.Attr) s.Attr {
	return Bound(style, func(paint s.Attr) s.Attr {
		return state(paint, s.Of(extras...))
	})
}

func Attrs(style theme.WidgetStyle) s.Attr {
	style = Live(style)
	if style.Program != nil {
		// Layout still reserves the authored edges. All visual passes use
		// one contour instead of leaving a second rectangular background.
		style.Fill, style.Border = [4]uint8{}, [4]uint8{}
		style.Gradient, style.Outline, style.Shadows = nil, nil, nil
	}
	borderWidth, border := style.BorderWidth, style.Border
	if style.Chamfer != nil {
		// Reserve the same inset. The frame material strokes the cut path.
		border = [4]uint8{}
	}
	if outline := style.Outline; outline != nil && style.BorderWidths == nil && outline.Width > borderWidth {
		// A CSS inset outline covers the outer edge without adding to the box size.
		for i := range style.Padding {
			style.Padding[i] = max(0, style.Padding[i]+borderWidth-outline.Width)
		}
		borderWidth, border = outline.Width, outline.Color
	}
	attrs := []s.Attr{
		s.Background(Color(style.Fill)), s.BorderWidth(borderWidth), s.BorderColor(Color(border)),
		s.Radius(style.Radius), s.Padding(style.Padding[0], style.Padding[1:]...), s.Opacity(style.Opacity),
	}
	if style.BorderWidths != nil {
		attrs = append(attrs, s.BorderWidth(style.BorderWidths[0], style.BorderWidths[1:]...))
	}
	if style.CornerRadii != nil {
		attrs = append(attrs, s.Radius(style.CornerRadii[0], style.CornerRadii[1:]...))
	}
	if style.Dashed {
		attrs = append(attrs, s.BorderStyle(s.Dashed))
	}
	if gradient := style.Gradient; style.BackdropBlur <= 0 && gradient != nil {
		attrs = append(attrs, ui.GradientFill(ui.LinearGradient{
			From: Color(gradient.From), To: Color(gradient.To), Angle: gradient.Angle,
		}))
	}
	shadows := make([]s.BoxShadow, 0, len(style.Shadows))
	for _, shadow := range style.Shadows {
		shadows = append(shadows, s.BoxShadow{
			X: shadow.Values[0], Y: shadow.Values[1], Blur: shadow.Values[2], Spread: shadow.Values[3],
			Color: Color(shadow.Color), Inset: shadow.Inset,
		})
	}
	if len(shadows) > 0 {
		attrs = append(attrs, s.Shadow(shadows))
	}
	return s.Of(attrs...)
}

func Live(style theme.WidgetStyle) theme.WidgetStyle {
	if read := style.MaterialOpacity(); read != nil {
		if percent := min(100, max(0, read())); percent != 65 {
			// A host-backed glass surface has its own translucent base.
			// Fade the pigment to clear below the neutral stop, including
			// recipes whose original clear stop still had a visible wash.
			if percent < 65 && style.LiquidGlass && style.TransparentCanvas != nil && style.TransparentCanvas() {
				if style.FillRange != nil {
					style.Fill[3] = uint8((int(style.Fill[3])*percent + 32) / 65)
				}
				if percent == 0 {
					style.Shadows = nil
				}
			} else {
				style.Fill = MaterialColor(style.Fill, style.FillRange, percent)
			}
			style.Border = MaterialColor(style.Border, style.BorderRange, percent)
		}
	}
	return style
}

// WithHost applies the host font and live opacity to paint roles that use them.
func WithHost(style theme.WidgetStyle, font string, opacity func() int) theme.WidgetStyle {
	if font != "" && !style.UsesMonoFont && style.Font != "monospace" && !strings.HasSuffix(style.Font, ", monospace") {
		style.Font = font
	}
	if opacity != nil && (style.FillRange != nil || style.BorderRange != nil) {
		style = style.WithMaterialOpacity(opacity)
	}
	return style
}

// FieldPadding preserves room for text and the caret in single-line editors.
func FieldPadding(style theme.WidgetStyle) s.Attr {
	padding := style.Padding
	padding[1] = max(8, padding[1])
	padding[3] = max(8, padding[3])
	return s.Padding(padding[0], padding[1:]...)
}

func Text(style theme.WidgetStyle) s.Attr {
	return s.Of(s.TextColor(Color(style.Text)), Typography(style))
}

// Typography keeps the surrounding surface's inherited text color.
func Typography(style theme.WidgetStyle) s.Attr {
	attrs := s.Of(s.Font(style.Font), s.FontSize(style.Size),
		s.FontWeight(s.Weight(style.Weight)), s.LetterSpacing(style.LetterSpacing))
	if style.LineHeight > 0 {
		return s.Of(attrs, s.LineHeight(style.LineHeight))
	}
	return attrs
}
