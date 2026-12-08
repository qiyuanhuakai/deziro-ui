// SPDX-License-Identifier: MIT

package controls

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// ContextMenuOptions resolves both levels' appearance when the menu opens.
type ContextMenuOptions struct {
	Appearance     func() theme.ContextMenuAppearance
	InterfaceFont  string
	SurfaceOpacity func() int
}

// AttachStyledContextMenu attaches an independently styled two-level context
// menu to the target. Each level scrolls within the owning window.
func AttachStyledContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], options ContextMenuOptions, actions func() []ContextAction) {
	font := strings.TrimSpace(options.InterfaceFont)
	paint := func() theme.ContextMenuAppearance {
		appearance := options.Appearance()
		for _, level := range []*theme.MenuLevelAppearance{&appearance.Root, &appearance.Submenu} {
			for _, widget := range []*theme.WidgetStyle{&level.Panel, &level.Item, &level.ActiveItem} {
				if font != "" && !widget.UsesMonoFont && widget.Font != "monospace" && !strings.HasSuffix(widget.Font, ", monospace") {
					widget.Font = font
				}
				if options.SurfaceOpacity != nil && (widget.FillRange != nil || widget.BorderRange != nil) {
					*widget = widget.WithMaterialOpacity(options.SurfaceOpacity)
				}
			}
		}
		return appearance
	}
	menutree.PaintedPopup(c, ui.ContextMenuBase(target, open), ui.Placement{EdgeMargin: 6}, paint,
		func() []menutree.Action { return contextActions(actions()) })
}
