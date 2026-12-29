// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// PaletteColor returns a copy of a compiled role, including its alpha channel.
func (k Kit) PaletteColor(role string) ([4]uint8, bool) {
	k = k.resolved()
	if k.recipes == nil {
		return [4]uint8{}, false
	}
	c, ok := k.recipes.colors[role]
	return rgbaBytes(c), ok
}

func rgbaBytes(c style.Color) [4]uint8 { return [4]uint8{c.R, c.G, c.B, c.A} }

// DesktopState selects paint without changing the underlying interaction.
type DesktopState struct {
	Selected, Hovered, Pressed, Disabled bool
}

// DesktopPaint resolves the same roles as the basic controls. The supplied
// geometry, opacity and font bindings stay local to this widget.
func (k Kit) DesktopPaint(component string, base theme.WidgetStyle, state DesktopState) theme.WidgetStyle {
	k = k.resolved()
	if k.recipes == nil {
		return base
	}
	a := k.appearance
	fallback := paint{fill: a.Surface, text: a.Text, border: a.Border}
	switch component {
	case "card", "button", "tab":
		if state.Selected {
			fallback.fill, fallback.border = a.Selection, a.Focus
		}
		if state.Hovered {
			fallback.fill = a.SurfaceHover
		}
		if state.Pressed {
			fallback.fill = a.SurfacePressed
		}
	case "primaryButton":
		fallback.fill, fallback.text = a.Accent, a.AccentText
		if state.Disabled {
			fallback.text = a.TextMuted
		} else if state.Pressed {
			fallback.fill = a.AccentPressed
		} else if state.Hovered {
			fallback.fill = a.AccentHover
		}
	case "dialog", "menu":
		fallback.fill = k.recipes.colors["popup"]
	case "field", "menuItem":
	case "window":
		fallback.fill = a.Background
	default:
		return base
	}
	p := k.recipes.paint(component, fallback, controlState{selected: state.Selected, hovered: state.Hovered, pressed: state.Pressed, disabled: state.Disabled})
	// Explicit interactive paint wins. With no state paint, keep feedback
	// visible even when a default fill or gradient was authored.
	states := k.recipes.components[component]
	if state.Selected && !state.Hovered && !state.Pressed && !state.Disabled && states["selected"].Fill == "" && states["selected"].Gradient == nil {
		p.fill, p.gradient = a.Selection, nil
		if states["selected"].Border == "" {
			p.border = a.Focus
		}
	}
	if component != "primaryButton" && !state.Disabled && (state.Hovered || state.Pressed) {
		active, strength := states["hover"], float32(.4)
		if state.Pressed {
			active, strength = states["pressed"], .8
		}
		if active.Fill == "" && active.Gradient == nil {
			p.fill, p.gradient = p.fill.Mix(a.Selection, strength), nil
		}
	}
	// A component override owns its color at every opacity. Do not let a
	// previous face's material range replace the new fill while dragging.
	base.FillRange, base.BorderRange = nil, nil
	base.Fill, base.Text, base.Border = rgbaBytes(p.fill), rgbaBytes(p.text), rgbaBytes(p.border)
	base.Radius, base.BorderWidth = k.componentRadius(component, a.Radius), k.recipes.borderWidth
	base.BorderWidths, base.CornerRadii, base.Gradient, base.Shadows = nil, nil, nil, nil
	if t := states["default"].Typography; t != nil {
		base.Weight, base.LineHeight = t.Weight, t.LineHeight
	}
	if g := p.gradient; g != nil {
		base.Fill = [4]uint8{}
		base.Gradient = &theme.Gradient{Angle: *g.Angle, From: rgbaBytes(k.recipes.colors[g.From]), To: rgbaBytes(k.recipes.colors[g.To])}
	}
	if s := p.shadow; s != nil {
		base.Shadows = []theme.Shadow{{Color: rgbaBytes(k.recipes.colors[s.Color]), Values: [4]float32{*s.X, *s.Y, *s.Blur, 0}}}
	}
	if component == "dialog" || component == "menu" {
		roles := states["default"]
		base.BackdropBlur = k.recipes.blur
		if roles.BackdropBlur != nil {
			base.BackdropBlur = *roles.BackdropBlur
		}
		return k.DesktopOverlay(component, base, false)
	}
	return base
}

// DesktopOverlay resolves a dialog or menu fallback without changing its
// geometry, type or shadows. A host can request opacity for one window or
// pass its current reduced-transparency preference at the point of use.
func (k Kit) DesktopOverlay(component string, panel theme.WidgetStyle, reduceTransparency bool) theme.WidgetStyle {
	k = k.resolved()
	if k.recipes == nil || (!k.opaqueOverlays && !reduceTransparency) || (component != "dialog" && component != "menu") {
		return panel
	}
	panel.Fill = rgbaBytes(k.recipes.popupFallback)
	if fill, ok := k.PaletteColor(k.recipes.components[component]["default"].OpaqueFill); ok {
		panel.Fill = fill
	}
	panel.LiquidGlass = false
	panel.BackdropBlur, panel.BackdropBlurOpacity = 0, nil
	panel.Gradient, panel.FillRange = nil, nil
	return panel
}

// DesktopBlur returns the intensity and saturation for in-window artwork.
// A desktop adapter still decides whether the system can blur behind the window.
func (k Kit) DesktopBlur() (strength, saturation float32) {
	k = k.resolved()
	if k.recipes == nil {
		return 0, 1
	}
	saturation = k.recipes.backdropSaturation
	if authored := k.recipes.components["window"]["default"].BackdropSaturation; authored != nil {
		saturation = *authored
	}
	return k.recipes.blurStrength, saturation
}

// UsesWindowTint reports whether the window opted into the named,
// user-adjustable tint role rather than a fixed-alpha paint.
func (k Kit) UsesWindowTint() bool {
	k = k.resolved()
	return k.recipes != nil && k.recipes.components["window"]["default"].Fill == "windowTint"
}

// DesktopWindow resolves the window recipe, falling back to a solid color
// when desktop compositing is unavailable. It does not enable OS effects.
func (k Kit) DesktopWindow(composited bool) theme.WidgetStyle {
	k = k.resolved()
	if k.recipes == nil {
		return theme.WidgetStyle{}
	}
	window := k.DesktopPaint("window", theme.WidgetStyle{Opacity: 1}, DesktopState{})
	recipe := k.recipes.components["window"]["default"]
	if !composited {
		if fill, ok := k.PaletteColor(recipe.OpaqueFill); ok {
			window.Fill, window.Gradient = fill, nil
		} else if window.Gradient == nil && window.Fill[3] != 255 || window.Gradient != nil && (window.Gradient.From[3] != 255 || window.Gradient.To[3] != 255) {
			window.Fill, window.Gradient = rgbaBytes(k.recipes.popupFallback), nil
		}
		return window
	}
	window.BackdropBlur = k.recipes.blur
	if recipe.BackdropBlur != nil {
		window.BackdropBlur = *recipe.BackdropBlur
	}
	return window
}
