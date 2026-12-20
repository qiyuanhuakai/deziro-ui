// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package menutree

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

var branchIcon = glyphs.Load("ChevronRight")

// PaintedPopup gives the root and submenu their own authored geometry and
// paint. Actions are still loaded when the popup opens.
func PaintedPopup(c *ui.Context, menu *ui.MenuParts, placement ui.Placement, paint func() theme.ContextMenuAppearance, actions func() []Action) {
	menu.Popup(func(root ui.Element) {
		appearance := paint()
		level := func(submenu bool) theme.MenuLevelAppearance {
			if submenu {
				return appearance.Submenu
			}
			return appearance.Root
		}
		fit := FitPanels(c, root, appearance.Root.Panel.Width, appearance.Submenu.Panel.Width)
		Draw(menu, root, actions(), Skin{
			Panel: func(panel ui.Element, submenu, sideBySide bool) {
				widgetpaint.Paint(panel, level(submenu).Panel)
				fit(panel, submenu, sideBySide)
			},
			Item: func(item ui.Element, action Action, submenu bool) {
				paintItem(item, action, level(submenu), appearance.TransitionMs)
			},
		})
	}, placement)
}

func paintItem(item ui.Element, action Action, appearance theme.MenuLevelAppearance, transitionMs int) {
	normal, active := appearance.Item, appearance.ActiveItem
	cursor := style.CursorPointer
	if action.Unavailable() {
		cursor = style.CursorDefault
	}
	item.Style(style.Width(style.Percent(100)), style.MinHeight(normal.Height), style.Align(style.Center), style.Gap(4), style.Cursor(cursor))
	if transitionMs > 0 {
		item.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(transitionMs) * time.Millisecond}, Colors: true}))
	}
	widgetpaint.Paint(item, normal).Style(widgetpaint.State(style.Focused, active), widgetpaint.State(style.Hover, active)).Children(func() {
		color := func() style.Color {
			if action.Unavailable() {
				return style.Palette.TextMuted
			}
			return widgetpaint.Color(normal.Text)
		}
		label := action.Label
		if normal.Uppercase {
			label = strings.ToUpper(label)
		}
		ui.Text(label).Style(widgetpaint.Text(normal)).Style(style.Grow(1), style.MinWidth(0), style.TextColor(color)).PassThrough(true)
		if action.Branch() {
			ui.Icon(branchIcon).Style(style.Width(14), style.Height(14), style.Shrink(0), style.TextColor(color)).PassThrough(true)
		}
	})
}
