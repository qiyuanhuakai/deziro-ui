package uikit

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestContextMenuKeepsSubmenuInSameSurface(t *testing.T) {
	open := ui.NewSignal(false)
	var selected int
	view := ui.NewTester(func() {
		c := ui.Current()
		k := Kit{}
		anchor := k.Button(c, ButtonOptions{Label: "Clipboard entry"}).
			Style(style.Position(style.Absolute), style.Right(9), style.Bottom(9))
		k.AttachContextMenu(c, anchor, open, func() []MenuAction {
			return []MenuAction{
				{Label: "Text processing", Children: []MenuAction{{Label: "Uppercase", Run: func() { selected += 10 }}}},
				{Label: "Privacy", Children: []MenuAction{{Label: "Manage rules", Run: func() { selected++ }}}},
				{Label: "Delete", Run: func() { selected += 100 }},
			}
		})
	}, 260, 310)
	if err := view.RightClick("Clipboard entry"); err != nil || !open.Peek() {
		t.Fatalf("right-click did not open the themed surface: %v", err)
	}
	deleteBefore, ok := view.Find("Delete")
	if !ok {
		t.Fatal("the later root item is missing")
	}
	privacy, ok := view.Find("Privacy")
	if !ok {
		t.Fatal("the privacy menu is missing")
	}
	view.MoveTo(ui.Point{X: privacy.X + privacy.W/2, Y: privacy.Y + privacy.H/2})
	manage, ok := view.Find("Manage rules")
	if !ok || manage.X < 0 || manage.X+manage.W > 260 || manage.Y+manage.H > 310 ||
		(manage.X+manage.W > privacy.X && manage.X < privacy.X+privacy.W) {
		t.Fatalf("the submenu did not fit beside the root: parent=%+v child=%+v", privacy, manage)
	}
	if after, _ := view.Find("Delete"); after != deleteBefore {
		t.Fatalf("opening the submenu moved Delete: %+v -> %+v", deleteBefore, after)
	}
	if err := view.Click("Manage rules"); err != nil || selected != 1 || open.Peek() {
		t.Fatalf("submenu did not dispatch exactly one action: selected=%d active=%t, %v", selected, open.Peek(), err)
	}
	if err := view.RightClick("Clipboard entry"); err != nil {
		t.Fatal(err)
	}
	text, ok := view.Find("Text processing")
	if !ok {
		t.Fatal("text processing menu is missing")
	}
	view.MoveTo(ui.Point{X: text.X + text.W/2, Y: text.Y + text.H/2})
	if _, ok := view.Find("Uppercase"); !ok {
		t.Fatal("text processing submenu is missing")
	}
	if err := view.Click("Delete"); err != nil || selected != 101 {
		t.Fatalf("a lower root item was inaccessible with the submenu open: selected=%d, %v", selected, err)
	}
}

func TestContextPrivacyActionsAreReachableByKeyboard(t *testing.T) {
	open := ui.NewSignal(false)
	var selected []string
	view := ui.NewTester(func() {
		c := ui.Current()
		kit := Kit{}
		anchor := kit.Button(c, ButtonOptions{Label: "Clipboard entry"}).
			Style(style.Position(style.Absolute), style.Right(9), style.Bottom(9)).AutoFocus()
		kit.AttachContextMenu(c, anchor, open, func() []MenuAction {
				return []MenuAction{
					{Label: "Copy"},
					{Label: "Not available", Disabled: true},
					{Label: "Privacy", Children: []MenuAction{
						{Label: "Keep this entry"},
						{Label: "Protected action", Disabled: true},
						{Label: "Ignore this source"},
						{Label: "Protect this source"},
						{Label: "Manage privacy rules", Run: func() { selected = append(selected, "rules") }},
					}},
					{Label: "Delete", Run: func() { selected = append(selected, "delete") }},
				}
		})
	}, 260, 125)

	openPrivacy := func() {
		t.Helper()
		if err := view.RightClick("Clipboard entry"); err != nil {
			t.Fatal(err)
		}
		view.Key(0, ui.KeyHome)
		view.Key(0, ui.KeyDown)
		if !view.Focused("Privacy") {
			t.Fatal("Down did not skip the disabled root action")
		}
		view.Key(0, ui.KeyRight)
		if !view.Focused("Keep this entry") {
			t.Fatal("Right did not open the privacy submenu at its first action")
		}
	}

	openPrivacy()
	view.Key(0, ui.KeyDown)
	if !view.Focused("Ignore this source") {
		t.Fatal("Down did not skip the disabled privacy action")
	}
	view.Key(0, ui.KeyUp)
	view.Key(0, ui.KeyUp)
	bounds, visible := view.Find("Manage privacy rules")
	if !view.Focused("Manage privacy rules") || !visible || bounds.Y < 6 || bounds.Y+bounds.H > 119 {
		t.Fatalf("wrapping to the last action did not scroll it into view: %+v", bounds)
	}
	view.Key(0, ui.KeyEnter)
	if open.Peek() || len(selected) != 1 || selected[0] != "rules" {
		t.Fatalf("Enter did not dispatch the highlighted submenu action once: %v", selected)
	}

	openPrivacy()
	view.Key(0, ui.KeyLeft)
	if view.HasText("Keep this entry") || !view.Focused("Privacy") {
		t.Fatal("Left did not close the submenu and return focus to its parent")
	}
	view.Key(0, ui.KeyDown)
	if !view.Focused("Delete") {
		t.Fatal("the lower root action was not reachable after closing the submenu")
	}
	view.Key(0, ui.KeyEnter)
	if open.Peek() || len(selected) != 2 || selected[1] != "delete" {
		t.Fatalf("Enter did not dispatch the highlighted root action once: %v", selected)
	}

	openPrivacy()
	view.Key(0, ui.KeyEscape)
	if !open.Peek() || !view.Focused("Privacy") {
		t.Fatal("first Escape should close only the submenu")
	}
	view.Key(0, ui.KeyEscape)
	if open.Peek() || !view.Focused("Clipboard entry") || len(selected) != 2 {
		t.Fatalf("Escape did not dismiss the root menu and restore focus: open=%t anchor focused=%t actions=%v", open.Peek(), view.Focused("Clipboard entry"), selected)
	}
}

func TestAttachedContextMenuKeepsRootReachableAndLoadsActionsOnOpen(t *testing.T) {
	open := ui.NewSignal(false)
	loadedTools := ui.NewSignal(false)
	var loaded, chosen int
	view := ui.NewTester(func() {
		c := ui.Current()
		kit := Kit{}
		anchor := kit.Button(c, ButtonOptions{Label: "Clipboard entry"}).
			Style(style.Position(style.Absolute), style.Right(9), style.Bottom(9))
		kit.AttachContextMenu(c, anchor, open, func() []MenuAction {
			loaded++
			return []MenuAction{
				{Label: "Copy", Disabled: true},
				{Label: "Privacy", ChildrenFor: func() []MenuAction {
					if !loadedTools.Get() {
						return []MenuAction{{Label: "Loading", Disabled: true}}
					}
					return []MenuAction{{Label: "Manage rules", Run: func() { chosen++ }}}
				}},
				{Label: "Delete", Run: func() { chosen += 10 }},
			}
		})
	}, 260, 170)
	view.Frame()
	if loaded != 0 {
		t.Fatal("the closed menu built its actions")
	}
	if err := view.RightClick("Clipboard entry"); err != nil || !open.Peek() || loaded == 0 {
		t.Fatalf("right-click did not open and populate the menu: %v", err)
	}
	root, ok := view.Find("Delete")
	if !ok {
		t.Fatal("the final root action is missing")
	}
	view.Key(0, ui.KeyHome)
	view.Key(0, ui.KeyRight)
	if _, ok := view.Find("Loading"); !ok {
		t.Fatal("the submenu did not open while actions were loading")
	}
	loadedTools.Set(true)
	view.Frame()
	child, ok := view.Find("Manage rules")
	if !ok {
		t.Fatal("the open submenu did not receive the loaded actions")
	}
	view.Key(0, ui.KeyHome)
	if !view.Focused("Manage rules") {
		t.Fatal("the new submenu item was unreachable by keyboard")
	}
	if child.X+child.W > root.X+1 && child.X < root.X+root.W-1 {
		t.Fatalf("the submenu overlaps the root: root=%+v child=%+v", root, child)
	}
	view.Key(0, ui.KeyEscape)
	if !open.Peek() || !view.Focused("Privacy") {
		t.Fatal("Escape did not close only the submenu and restore its parent")
	}
	if err := view.Click("Delete"); err != nil || chosen != 10 || open.Peek() {
		t.Fatalf("the final root action did not dispatch exactly once: actions=%d open=%t, %v", chosen, open.Peek(), err)
	}
}
