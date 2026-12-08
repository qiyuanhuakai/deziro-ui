package controls

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAttachedScopedContextMenuKeepsRootAndLiveSubmenuReachable(t *testing.T) {
	open := ui.NewSignal(false)
	ready := ui.NewSignal(false)
	rootReads, childReads, selected := 0, 0, 0
	view := ui.NewTester(func() {
		c := ui.Current()
		kit := Kit{}
		target := kit.Button(c, ButtonOptions{Label: "Entry"}).
			Style(style.Position(style.Absolute), style.Bottom(9), style.Right(9)).AutoFocus()
		kit.AttachContextMenu(c, target, open, func() []ContextAction {
			rootReads++
			return []ContextAction{
				{Label: "Copy"},
				{Label: "Text processing", ChildrenFor: func() []ContextAction {
					childReads++
					if !ready.Get() {
						return []ContextAction{{Label: "Loading", Disabled: true}}
					}
					return []ContextAction{{Label: "Uppercase", Run: func() { selected++ }}}
				}},
				{Label: "Delete", Run: func() { selected += 10 }},
			}
		})
	}, 260, 155)
	if rootReads != 0 || childReads != 0 {
		t.Fatal("a closed menu loaded actions")
	}
	if err := view.RightClick("Entry"); err != nil {
		t.Fatal(err)
	}
	before, ok := view.Find("Delete")
	if !ok || childReads != 0 || rootReads != 1 {
		t.Fatalf("opening the root loaded the wrong menu: root=%d child=%d Delete=%t", rootReads, childReads, ok)
	}
	branch, ok := view.Find("Text processing")
	if !ok {
		t.Fatal("the submenu trigger is missing")
	}
	view.MoveTo(branch.Center())
	if childReads == 0 {
		t.Fatal("opening the visible submenu did not load actions")
	}
	ready.Set(true)
	view.Frame()
	child, ok := view.Find("Uppercase")
	if !ok || child.X < 6 || child.X+child.W > 254 || child.Y < 6 || child.Y+child.H > 149 {
		t.Fatalf("live submenu action is outside the window: %+v", child)
	}
	if after, ok := view.Find("Delete"); !ok || after != before {
		t.Fatal("the submenu displaced a root action")
	}
	if err := view.Click("Uppercase"); err != nil || selected != 1 || open.Peek() {
		t.Fatalf("submenu did not dispatch exactly once: bounds=%+v, selected=%d, %v", child, selected, err)
	}
	if err := view.RightClick("Entry"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyHome)
	view.Key(0, ui.KeyDown)
	view.Key(0, ui.KeyRight)
	if !view.Focused("Uppercase") {
		t.Fatal("keyboard did not enter the submenu")
	}
	view.Key(0, ui.KeyEscape)
	if !open.Peek() || !view.Focused("Text processing") {
		t.Fatal("Escape failed to return focus to the root menu")
	}
	view.Key(0, ui.KeyDown)
	view.Key(0, ui.KeyEnter)
	if selected != 11 || open.Peek() {
		t.Fatalf("keyboard could not dispatch the remaining root action: %d", selected)
	}
}
