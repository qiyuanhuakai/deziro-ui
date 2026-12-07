package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/menutree"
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
	size := c.Size()
	rootStyle, childStyle := k.style("contextMenu"), k.style("contextSubmenu")
	menu.Popup(func(rootPanel ui.Element) {
		rootLayout := rootPanel.Size()
		menutree.Draw(menu, rootPanel, attachedMenuActions(actions()), menutree.Skin{
			Panel: func(panel ui.Element, submenu, sideBySide bool) {
				appearance := rootStyle
				if submenu {
					appearance = childStyle
				}
				paint(panel, appearance).Style(s.Overflow(s.Scroll), s.Width(func() float32 {
					space := max(0, size.Get().Width-12)
					if !sideBySide {
						return min(rootStyle.Width, space)
					}
					remaining := max(0, space-4)
					root := rootStyle.Width
					if root+childStyle.Width > remaining {
						root = min(root, remaining/2)
					}
					if submenu {
						actual := rootLayout.Get()
						bounds := rootPanel.Bounds()
						right := size.Get().Width - bounds.X - actual.Width - 10
						left := bounds.X - 10
						return min(childStyle.Width, remaining-root, max(0, left, right))
					}
					return root
				}), s.MaxHeight(func() float32 {
					limit := size.Get().Height
					if submenu {
						limit = min(332, limit)
					}
					return max(0, limit-12)
				}))
			},
			Item: func(row ui.Element, action menutree.Action, submenu bool) {
				k.paintContextMenuItem(c, row, action, submenu)
			},
		})
	}, place)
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

func (k Kit) paintContextMenuItem(c *ui.Context, item ui.Element, action menutree.Action, submenu bool) {
	widget := "contextMenuItem"
	if submenu {
		widget = "contextSubmenuItem"
	}
	normal, active := k.style(widget), k.style(widget+"Active")
	item.Style(s.Width(s.Percent(100)), s.MinHeight(normal.Height), s.Align(s.Center), s.Gap(4), s.Cursor(actionCursor(action.Unavailable())))
	k.animatePaint(item, normal)
	paint(item, normal).Style(widgetStatePaint(s.Focused, active), widgetStatePaint(s.Hover, active)).Children(func() {
		color := func() s.Color {
			if action.Unavailable() {
				return s.Palette.TextMuted
			}
			return styleColor(normal.Text)
		}
		text(c, action.Label, normal).Style(s.Grow(1), s.MinWidth(0), s.TextColor(color)).PassThrough(true)
		if action.Branch() {
			ui.Icon(chevronRight).Style(s.Width(14), s.Height(14), s.Shrink(0), s.TextColor(color)).PassThrough(true)
		}
	})
}
