package uikit

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/csscompat"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// DefaultWidgetStyle returns the native geometry and paint for a palette.
func DefaultWidgetStyle(widget string, palette theme.Tokens) theme.WidgetStyle {
	return csscompat.DefaultWidgetStyle(widget, palette)
}
