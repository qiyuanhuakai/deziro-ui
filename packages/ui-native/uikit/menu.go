package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type MenuAction = controls.ContextAction
type ContextMenu = controls.MenuState

func (k Kit) AttachContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], actions func() []MenuAction) {
	controls.AttachStyledContextMenu(c, target, open, controls.ContextMenuOptions{Appearance: k.ContextMenuAppearance}, actions)
}

func (k Kit) TagToolbarMenu(c *ui.Context, state *ContextMenu, action HeaderAction, actions func() []MenuAction) {
	k.Toolbar().NavigationMenu(c, state, toolbarAction(action), actions)
}

// ContextMenuAppearance preserves styles supplied by imported catalogs.
func (k Kit) ContextMenuAppearance() theme.ContextMenuAppearance {
	return k.cssStyles().ContextMenuAppearance()
}
