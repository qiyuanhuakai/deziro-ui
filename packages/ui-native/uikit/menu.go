package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type MenuAction struct {
	Label       string
	Disabled    bool
	Run         func()
	Children    []MenuAction
	ChildrenFor func() []MenuAction
}

// ContextMenu keeps the open state of a menu independently of its window view.
type ContextMenu struct {
	open *ui.Signal[bool]
}

func (m *ContextMenu) Active() bool { return m.open != nil && m.open.Get() }

func (m *ContextMenu) Close() {
	if m.open != nil {
		m.open.Set(false)
	}
}

// AttachContextMenu requests the current actions only when the context menu opens.
func (k Kit) AttachContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], actions func() []MenuAction) {
	k.menuPopup(c, ui.ContextMenuBase(target, open), actions, ui.Placement{EdgeMargin: 6})
}

// TagToolbarMenu opens the shared two-level menu below the existing toolbar button.
func (k Kit) TagToolbarMenu(c *ui.Context, state *ContextMenu, action HeaderAction, actions func() []MenuAction) {
	if state.open == nil {
		state.open = ui.NewSignal(false)
	}
	menu := ui.MenuBase(state.open)
	k.paintTagToolbarButton(c, menu.Trigger, action)
	k.menuPopup(c, menu, actions, ui.Placement{Offset: 4, EdgeMargin: 6})
}

func (k Kit) menuPopup(c *ui.Context, menu *ui.MenuParts, actions func() []MenuAction, place ui.Placement) {
	menutree.PaintedPopup(c, menu, place, func() theme.ContextMenuAppearance {
		return theme.ContextMenuAppearance{
			Root: theme.MenuLevelAppearance{
				Panel: k.style("contextMenu"), Item: k.style("contextMenuItem"), ActiveItem: k.style("contextMenuItemActive"),
			},
			Submenu: theme.MenuLevelAppearance{
				Panel: k.style("contextSubmenu"), Item: k.style("contextSubmenuItem"), ActiveItem: k.style("contextSubmenuItemActive"),
			},
			TransitionMs: k.palette().TransitionMs,
		}
	}, func() []menutree.Action { return attachedMenuActions(actions()) })
}

func attachedMenuActions(actions []MenuAction) []menutree.Action {
	if actions == nil {
		return nil
	}
	rows := make([]menutree.Action, len(actions))
	for i, action := range actions {
		rows[i] = menutree.Action{
			Label: action.Label, Disabled: action.Disabled, Children: attachedMenuActions(action.Children), Run: action.Run,
		}
		if action.ChildrenFor != nil {
			rows[i].ChildrenFor = func() []menutree.Action { return attachedMenuActions(action.ChildrenFor()) }
		}
	}
	return rows
}
