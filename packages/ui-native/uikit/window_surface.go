package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WindowContent paints the material behind the main panel of a desktop window.
func (k Kit) WindowContent(_ *ui.Context, body func()) ui.Element {
	material := k.style("windowContent")
	background := style.Background(styleColor(material.Fill))
	if fill := materialPaintColor(material.Fill, material.FillRange, material.MaterialOpacity()); fill != nil {
		background = style.Background(fill)
	}
	panel := ui.Column().Style(style.Width(style.Percent(100)), style.Grow(1), style.MinHeight(0),
		background)
	panel.Children(body)
	return panel
}
