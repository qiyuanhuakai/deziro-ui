// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func TestCommands(t *testing.T) {
	k := testKit(t, "scifi", dui.Dark)
	open := ui.NewSignal(false)
	var runs []string
	run := func(id string) func() {
		return func() {
			if open.Peek() {
				t.Error("dispatch before close")
			}
			runs = append(runs, id)
		}
	}
	v := ui.NewTester(func() {
		k.Scope(func() {
			k.Button("Launch").OnClick(func() { open.Set(true) })
			k.CommandPalette(open, "Commands", "Find a command", "No commands", []dui.Command{
				{ID: "locked", Label: "Unavailable", Disabled: true, Run: run("invalid")},
				{ID: "copy", Label: "Copy", Shortcut: "Ctrl+C", Run: run("copy")},
				{ID: "resume", Label: "Résumé", Keywords: "简历 文档", Run: run("resume")},
				{ID: "bad", Label: "Not connected"},
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 500, 370)
	defer v.Close()
	click(t, v, "Launch")
	v.Type("RESUME 文档")
	if v.HasText("Copy") || !v.HasText("Résumé") {
		t.Fatal("did not filter using keywords and accents")
	}
	v.Key(0, ui.KeyEnter)
	v.Advance(time.Second)
	if open.Peek() || !v.Focused("Launch") || len(runs) != 1 || runs[0] != "resume" {
		t.Fatalf("bad dispatch %v, open %v, focus %v", runs, open.Peek(), v.Focused("Launch"))
	}
	click(t, v, "Launch")
	if !v.HasText("Copy") {
		t.Error("old query restored")
	}
	_ = v.Click("Unavailable")
	if !open.Peek() || len(runs) != 1 {
		t.Fatal("disabled action")
	}
	v.Type("abcxyz")
	v.Key(0, ui.KeyEnter)
	if !open.Peek() || !v.HasText("No commands") {
		t.Fatalf("empty results")
	}
	v.Key(0, ui.KeyEscape)
	v.Advance(time.Second)
	if open.Peek() || !v.Focused("Launch") || len(runs) != 1 {
		t.Fatalf("Escape failed to dismiss")
	}
	click(t, v, "Launch")
	v.Key(0, ui.KeyDown)
	v.Key(0, ui.KeyEnter)
	if open.Peek() || len(runs) != 2 || runs[1] != "resume" {
		t.Fatalf("wrong keyboard selection %v", runs)
	}
}

func TestDrawerAndBreadcrumb(t *testing.T) {
	k := testKit(t, "macos", dui.Light)
	open := ui.NewSignal(false)
	visit := ""
	v := ui.NewTester(func() {
		k.Scope(func() {
			k.Breadcrumb("Location", []dui.Destination{{ID: "home", Label: "Root"}, {ID: "docs", Label: "Documents"}}, func(id string) { visit = id })
			k.Button("Settings").OnClick(func() { open.Set(true) })
			k.Drawer(open, "Options", "Close", 360, func() {
				if dui.Current().Name() != "macos" {
					t.Error("lost drawer scope")
				}
				k.Skeleton("Fetching", 3)
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 690, 450)
	defer v.Close()
	click(t, v, "Root")
	if visit != "home" {
		t.Error("bad destination")
	}
	click(t, v, "Documents")
	if visit != "home" {
		t.Fatal("current destination was activated")
	}
	click(t, v, "Settings")
	if a, ok := v.AccessNamed("Fetching"); !ok || !a.Busy {
		t.Error("missing busy status")
	}
	before, _ := v.Find("Options")
	if before.X < 330 || !v.Focused("Close") {
		t.Fatalf("drawer bounds %v, focused %v", before, v.Focused("Close"))
	}
	v.Resize(260, 210)
	v.Advance(time.Second)
	after, _ := v.Find("Close")
	if after.W <= 0 || after.X+after.W > 260 {
		t.Errorf("too wide %v", after)
	}
	v.Key(0, ui.KeyEscape)
	v.Advance(time.Second)
	if open.Peek() || !v.Focused("Settings") {
		t.Fatal("missing focus restoration")
	}
	click(t, v, "Settings")
	click(t, v, "Close")
	if open.Peek() {
		t.Fatal("still open")
	}
}

func TestSidebarAndPicker(t *testing.T) {
	k := testKit(t, "liquid-glass", dui.Light)
	selected := ui.NewSignal("one")
	color := ui.NewSignal(s.RGB(1, 2, 3))
	v := ui.NewTester(func() {
		k.Scope(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				k.Sidebar(selected, "Tabs", []dui.Destination{{ID: "one", Label: "Layers"}, {ID: "two", Label: "History"}}).Style(s.Width(170))
				k.ColorPicker(color, "Panel tint")
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 630, 490)
	defer v.Close()
	click(t, v, "History")
	if selected.Peek() != "two" {
		t.Fatalf("selection %v", selected.Peek())
	}
	v.Key(0, ui.KeyUp)
	if selected.Peek() != "one" {
		t.Fatalf("keyboard selection %v", selected.Peek())
	}
	if _, ok := v.AccessNamed("Panel tint"); !ok {
		t.Error("picker missing")
	}
	color.Set(s.RGB(251, 17, 43))
	v.Frame()
	if color.Peek() != s.RGB(251, 17, 43) {
		t.Fatal("picker rewrote external color")
	}
}

func TestCommandScrollInSmallWindow(t *testing.T) {
	k := testKit(t, "folio", dui.Dark)
	open := ui.NewSignal(true)
	last := -1
	commands := make([]dui.Command, 5000)
	for i := range commands {
		id := fmt.Sprintf("Action %04d", i)
		commands[i] = dui.Command{ID: id, Label: id, Run: func() { last = i }}
	}
	v := ui.NewTester(func() {
		k.Scope(func() { k.CommandPalette(open, "Actions", "Find", "Empty", commands) })
	}, 320, 200)
	defer v.Close()
	v.Advance(time.Second)
	for range 25 {
		v.Key(0, ui.KeyDown)
	}
	v.Advance(time.Second)
	rect, ok := v.Find("Action 0025")
	if !ok || rect.H <= 0 || rect.Y+rect.H > 200 || rect.Y <= 0 {
		t.Errorf("highlight not visible: %v %v", rect, ok)
	}
	v.Key(0, ui.KeyEnter)
	if open.Peek() || last != 25 {
		t.Errorf("highlight dispatched %d", last)
	}
}
