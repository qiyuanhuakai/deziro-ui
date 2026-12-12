package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// FloatingPanel paints the window tint and outline supplied by the active theme.
func (k Kit) FloatingPanel(c *ui.Context, shade style.Color, padding, gap float32) ui.Element {
	return k.FloatingPanelShade(c, func() style.Color { return shade }, padding, gap)
}

// FloatingPanelShade follows tint changes while keeping the content mounted.
func (k Kit) FloatingPanelShade(c *ui.Context, shade func() style.Color, padding, gap float32) ui.Element {
	return controls.FloatingPanelShade(c, theme.FloatingPanelAppearance{Square: k.floatingTheme == "retro", BackdropTintPower: k.backdropPower}, shade, padding, gap)
}
