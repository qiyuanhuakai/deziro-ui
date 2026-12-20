// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package csscompat adapts saved CSS widget overrides. Use desktop for compiled recipes.
package csscompat

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktopstyle"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Options = desktopstyle.Options
type Styles = desktopstyle.Styles

func New(tokens theme.Tokens, widgets map[string]theme.WidgetStyle, host Options) Styles {
	return desktopstyle.New(tokens, widgets, host)
}

func DefaultWidgetStyle(widget string, palette theme.Tokens) theme.WidgetStyle {
	return desktopstyle.DefaultWidgetStyle(widget, palette)
}
