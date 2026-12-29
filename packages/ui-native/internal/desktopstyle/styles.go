// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package desktopstyle binds semantic defaults and optional per-widget paint to typed patterns.
package desktopstyle

import (
	"strings"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktoprecipe"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Options binds imported widget data to a single mounted surface.
// SurfaceOpacity takes precedence over a fixed Opacity.
type Options struct {
	InterfaceFont, MonospaceFont string
	SurfaceOpacity               func() int
	Opacity                      *int
	// TransparentCanvas reports when the OS compositor, rather than opaque
	// in-window artwork, supplies the background. Read at paint time.
	TransparentCanvas func() bool
}

// Styles adapts a read-only catalog of saved CSS widget overrides. It has
// no global state. A missing role uses the supplied semantic palette.
type Styles struct {
	paint                        widgetPalette
	design                       ControlSet
	liquid                       bool
	skin                         *skinMode
	recipe                       *controls.Kit
	tokens                       theme.Tokens
	widgets                      map[string]theme.WidgetStyle
	interfaceFont, monospaceFont string
	surfaceOpacityReader         func() int
	surfaceOpacity               *int
	transparentCanvas            func() bool
	cardActionTheme              *controls.Kit
	cardActionFocus              func() bool
}

func New(tokens theme.Tokens, widgets map[string]theme.WidgetStyle, host Options) Styles {
	font := strings.TrimSpace(host.InterfaceFont)
	if font != "" {
		tokens.FontFamilies = []string{font}
	}
	if host.SurfaceOpacity != nil {
		host.Opacity = nil
	}
	return Styles{
		tokens: tokens, paint: widgetColors(tokens), widgets: widgets,
		interfaceFont: font, monospaceFont: strings.TrimSpace(host.MonospaceFont),
		surfaceOpacityReader: host.SurfaceOpacity, surfaceOpacity: host.Opacity,
		transparentCanvas: host.TransparentCanvas,
	}
}

// Widget returns independent paint data with the host font and opacity.
func (k Styles) Widget(widget string) theme.WidgetStyle { return k.widget(widget).Clone() }

func (k Styles) widget(widget string) theme.WidgetStyle {
	style, catalog := k.widgets[widget]
	if !catalog {
		style = k.paint.widget(widget, k.tokens)
		if k.recipe != nil {
			switch widget {
			case "textField", "numberField", "headerInput", "searchInput", "characterInput", "tagInput", "backupInput", "select", "settingsDataPath":
				style = k.recipe.DesktopField(style)
			case "settingsDataAction", "confirmCancel", "backupCancel":
				style = k.recipe.DesktopButton(style, false)
			case "settingsDataActionHover", "backupCancelHover":
				style = k.recipe.DesktopButton(style, true)
			}
		}
	}
	if k.surfaceOpacityReader != nil && (style.FillRange != nil || style.BorderRange != nil) {
		style = style.WithMaterialOpacity(k.surfaceOpacityReader)
	} else if k.surfaceOpacity != nil && *k.surfaceOpacity != 65 {
		style.Fill = widgetpaint.MaterialColor(style.Fill, style.FillRange, *k.surfaceOpacity)
		style.Border = widgetpaint.MaterialColor(style.Border, style.BorderRange, *k.surfaceOpacity)
	}
	if style.UsesMonoFont {
		if k.monospaceFont != "" {
			style.Font = k.monospaceFont
		}
	} else if catalog && k.interfaceFont != "" && style.Font != "monospace" && !strings.HasSuffix(style.Font, ", monospace") {
		style.Font = k.interfaceFont
	}
	return style
}

// Native recipes can provide ranges after the fallback styles have been
// resolved. Bind those ranges at paint time, just like a host opacity signal.
func (k Styles) desktopOpacity() func() int {
	if k.surfaceOpacityReader != nil {
		return k.surfaceOpacityReader
	}
	if k.surfaceOpacity != nil {
		n := min(100, max(0, *k.surfaceOpacity))
		return func() int { return n }
	}
	return nil
}

// FromRecipe never constructs a selector catalog.
func FromRecipe(kit controls.Kit, base theme.Tokens, host Options) Styles {
	id, mode := kit.DesktopPreset()
	if id != "" {
		if skin, ok := builtinSkins()[id]; ok {
			return skin.bind(kit, mode, base, host)
		}
	}
	return recipeStyles(kit, base, host)
}

func recipeStyles(kit controls.Kit, base theme.Tokens, host Options) Styles {
	if host.Opacity == nil && host.SurfaceOpacity == nil {
		if opacity, ok := kit.SurfaceOpacity(); ok {
			host.Opacity = &opacity
		}
	}
	s := New(kit.DesktopTokens(base), nil, host)
	// DesktopTokens is an RGB projection. Keep the original component
	// colors for every recipe, including custom themes and nested defaults.
	resolve := func(role string, fallback [4]uint8) [4]uint8 {
		if c, ok := kit.PaletteColor(role); ok {
			return c
		}
		return fallback
	}
	s.paint.panel = resolve("surface", s.paint.panel)
	s.paint.border = resolve("border", s.paint.border)
	s.paint.accent = resolve("accent", s.paint.accent)
	s.paint.selected = resolve("selected", s.paint.selected)
	s.paint.muted = resolve("muted", s.paint.muted)
	s.paint.text = resolve("text", s.paint.text)
	id, mode := kit.DesktopPreset()
	if design := desktoprecipe.Resolve(id, mode, strings.Join(s.tokens.FontFamilies, ", ")); design != nil {
		s.design = design
		s.liquid = id == "liquid-glass"
	}
	if s.interfaceFont != "" {
		kit = kit.WithInterfaceFont(s.interfaceFont)
	}
	if s.monospaceFont != "" {
		kit = kit.WithMonospaceFont(s.monospaceFont)
	}
	s.recipe = &kit
	return s
}

// The plugin owns the rim and refraction. Keep depth shadows but do not
// superimpose the legacy inset highlights or blur a second time.
func (k Styles) glaze(w *theme.WidgetStyle) {
	if !k.liquid || w == nil || w.Program != nil || w.Gradient != nil || w.Chamfer != nil {
		return
	}
	w.LiquidGlass = true
	w.TransparentCanvas = k.transparentCanvas
	// Selected cards keep a fixed highlight, but their outer shadow must
	// still follow the opacity of the surrounding glass.
	if w.TransparentCanvas != nil && len(w.Shadows) > 0 && w.MaterialOpacity() == nil {
		*w = w.WithMaterialOpacity(k.desktopOpacity())
	}
	w.BackdropBlur, w.BackdropBlurOpacity = 0, nil
	var depth []theme.Shadow
	for _, shadow := range w.Shadows {
		if !shadow.Inset {
			depth = append(depth, shadow)
		}
	}
	w.Shadows = depth
}
