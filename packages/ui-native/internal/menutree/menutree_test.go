package menutree

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNestedMenuKeepsKeyboardActions(t *testing.T) {
	open := ui.NewSignal(false)
	picks := 0
	view := ui.NewTester(func() {
		menu := ui.MenuBase(open)
		menu.Trigger.Label("Actions").Style(style.Width(100), style.Height(24))
		menu.Popup(func(panel ui.Element) {
			actions := []Action{
				{Label: "Format", Children: []Action{
					{Label: "Unavailable", Disabled: true},
					{Label: "Uppercase", Selected: true, Run: func() { picks++ }},
				}},
				{Label: "Copy"},
			}
			Draw(menu, panel, actions, Skin{
				Panel: func(panel ui.Element, _, _ bool) { panel.Style(style.Width(110)) },
				Item: func(row ui.Element, action Action, _ bool) {
					row.Style(style.Height(24)).Children(func() { ui.Text(action.Label) })
				},
			})
		})
	}, 360, 240)
	if err := view.Focus("Actions"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyDown)
	view.Key(0, ui.KeyRight)
	if !view.Focused("Uppercase") {
		t.Fatal("submenu focus did not skip the unavailable item")
	}
	if _, found := view.AccessByRole(ui.RoleMenuItemRadio, "Uppercase"); !found {
		t.Fatal("selected menu choice lost its radio role")
	}
	view.Key(0, ui.KeyEscape)
	if !open.Peek() || !view.Focused("Format") || picks != 0 {
		t.Fatal("Escape did not close just the submenu")
	}
	view.Key(0, ui.KeyRight)
	view.Key(0, ui.KeyEnter)
	if open.Peek() || !view.Focused("Actions") || picks != 1 {
		t.Fatal("keyboard selection did not run the leaf action once and restore focus")
	}
}
