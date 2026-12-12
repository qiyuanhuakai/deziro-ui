// SPDX-License-Identifier: MIT

// Package csscompat translates saved CSS widget overrides into scoped Native patterns.
// New themes should use controls or typed recipes directly.
package csscompat

import (
	"strings"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Options binds imported widget data to a single mounted surface.
// SurfaceOpacity takes precedence over a fixed Opacity.
type Options struct {
	InterfaceFont, MonospaceFont string
	SurfaceOpacity               func() int
	Opacity                      *int
}

// Styles adapts a read-only catalog of saved CSS widget overrides. It has
// no global state. A missing role uses the supplied semantic palette.
type Styles struct {
	tokens                       theme.Tokens
	widgets                      map[string]theme.WidgetStyle
	interfaceFont, monospaceFont string
	surfaceOpacityReader         func() int
	surfaceOpacity               *int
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
		tokens: tokens, widgets: widgets,
		interfaceFont: font, monospaceFont: strings.TrimSpace(host.MonospaceFont),
		surfaceOpacityReader: host.SurfaceOpacity, surfaceOpacity: host.Opacity,
	}
}

// Widget returns independent paint data with the host font and opacity.
func (k Styles) Widget(widget string) theme.WidgetStyle { return k.widget(widget).Clone() }

func (k Styles) widget(widget string) theme.WidgetStyle {
	style, catalog := k.widgets[widget]
	if !catalog {
		style = DefaultWidgetStyle(widget, k.tokens)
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
