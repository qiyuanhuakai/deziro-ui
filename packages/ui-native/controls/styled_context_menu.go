// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// MenuState keeps the open state of a menu independently of its window view.
type MenuState struct {
	open *ui.Signal[bool]
}

func (m *MenuState) Active() bool { return m.open != nil && m.open.Get() }

func (m *MenuState) Close() {
	if m.open != nil {
		m.open.Set(false)
	}
}

// ButtonMenu opens a styled menu from a caller-painted trigger.
func (m *MenuState) ButtonMenu(c *ui.Context, trigger func(ui.Element), paint func() theme.ContextMenuAppearance, actions func() []ContextAction) {
	if m.open == nil {
		m.open = ui.NewSignal(false)
	}
	menu := ui.MenuBase(m.open)
	trigger(menu.Trigger)
	menutree.PaintedPopup(c, menu, ui.Placement{Offset: 4, EdgeMargin: 6}, paint, func() []menutree.Action { return contextActions(actions()) })
}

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
				*widget = widgetpaint.WithHost(*widget, font, options.SurfaceOpacity)
			}
		}
		return appearance
	}
	menutree.PaintedPopup(c, ui.ContextMenuBase(target, open), ui.Placement{EdgeMargin: 6}, paint,
		func() []menutree.Action { return contextActions(actions()) })
}
