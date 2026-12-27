// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// MyGo's software input events expose the editor's actual marked range.
// Regaining focus on a new editor is not sufficient to preserve a composition.
func TestSystemScopeKeepsIMEComposition(t *testing.T) {
	for _, tt := range []struct {
		name        string
		mode        dui.Mode
		dark, prefs bool
	}{
		{"light-to-dark", dui.System, false, false},
		{"dark-to-light", dui.System, true, false},
		{"fixed-light", dui.Light, false, false},
		{"fixed-dark", dui.Dark, true, false},
		{"preferences", dui.System, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			kit := testKit(t, "cove", tt.mode)
			for _, field := range []string{"direct", "current", "inherited", "search", "multiline", "dialog", "desktop"} {
				t.Run(field, func(t *testing.T) {
					value := ui.NewSignal("ab")
					const label = "Name"
					builds := 0
					v := ui.NewTester(func() {
						kit.Scope(func() {
							builds++
							switch field {
							case "direct":
								kit.TextField(value, label)
							case "current":
								dui.Current().TextField(value, label)
							case "inherited":
								controls.Kit{}.Field(ui.Current(), value, controls.FieldOptions{Label: label})
							case "search":
								dui.Current().SearchField(value, label)
							case "dialog":
								kit.Dialog(ui.NewSignal(true), "Edit", func() {
									dui.Current().TextField(value, label)
								})
							case "desktop":
								kit.Desktop().Inputs().TextField(ui.Current(), value, label)
							case "multiline":
								kit.Controls().TextArea(ui.Current(), value, controls.FieldOptions{Label: label})
							}
						})
					}, 360, 240)
					defer v.Close()
					v.SetDark(tt.dark)
					if err := v.Focus(label); err != nil {
						t.Fatal(err)
					}
					v.Key(0, ui.KeyEnd)
					v.Key(0, ui.KeyLeft)
					v.Compose("ni", 2)
					before := v.TextInputState()
					want := ui.TextInputRange{Start: 1, End: 3}
					if !before.Active || before.Client == nil {
						t.Fatalf("no input client before transition: %+v", before)
					}
					if r, ok := before.Client.MarkedRange(); !ok || r != want {
						t.Fatalf("preedit before transition: %+v, %v", r, ok)
					}
					selection := before.Client.Selection()
					if tt.prefs {
						v.SetPreferences(ui.Preferences{TextScale: 1.3, HighContrast: true})
					} else {
						v.SetDark(!tt.dark)
					}
					v.Frame()
					after := v.TextInputState()
					if !v.Focused(label) || !after.Active || after.Client == nil {
						t.Fatalf("lost editor focus after transition")
					}
					if builds != 1 || after.Client != before.Client {
						t.Errorf("editor replaced: %d builds", builds)
					}
					if r, ok := after.Client.MarkedRange(); !ok || r != want || value.Peek() != "ab" {
						t.Errorf("preedit after transition: %+v, %v, value=%q", r, ok, value.Peek())
					}
					if text, r := after.Client.TextForRange(want); r != want || text != "ni" || after.Client.Selection() != selection {
						t.Errorf("marked text or caret changed: %q at %+v; selection=%+v want %+v", text, r, after.Client.Selection(), selection)
					}
					v.Type("你")
					if got := value.Peek(); got != "a你b" {
						t.Errorf("committed %q, want a你b", got)
					}
					if selection := v.TextInputState().Client.Selection().Range; selection != (ui.TextInputRange{Start: 2, End: 2}) {
						t.Errorf("expected insertion point following 你: %+v", selection)
					}
					if r, ok := v.TextInputState().Client.MarkedRange(); ok {
						t.Errorf("preedit survived commit: %v", r)
					}
				})
			}
		})
	}
}

func TestSystemScopeKeepsPickerQuery(t *testing.T) {
	kit := testKit(t, "folio", dui.System)
	selected := ui.NewSignal("old")
	picked := 0
	v := ui.NewTester(func() {
		kit.Scope(func() {
			kit.SearchSelect(patterns.SearchSelectOptions{
				Label: "People", Value: selected,
				Choices:  []dui.Choice{{Value: "old", Label: "Old"}, {Value: "new", Label: "a你b"}},
				OnChange: func(string) { picked++ },
			})
		})
	}, 340, 260)
	defer v.Close()
	if err := v.Click("People"); err != nil {
		t.Fatal(err)
	}
	v.Type("ab")
	v.Key(0, ui.KeyLeft)
	v.Compose("ni", 2)
	before := v.TextInputState()
	if before.Client == nil {
		t.Fatal("no picker editor")
	}
	if r, ok := before.Client.MarkedRange(); !ok || r != (ui.TextInputRange{Start: 1, End: 3}) {
		t.Fatalf("preedit before: %+v %v", r, ok)
	}
	for _, dark := range []bool{true, false, true} {
		v.SetDark(dark)
		after := v.TextInputState()
		if !after.Active || before.Client != after.Client || !v.Focused("People") {
			t.Fatal("picker lost focus")
		}
		if r, ok := after.Client.MarkedRange(); !ok || r != (ui.TextInputRange{Start: 1, End: 3}) {
			t.Fatalf("lost preedit: %+v %v", r, ok)
		}
	}
	v.Type("你")
	if !v.HasExactText("a你b") || selected.Peek() != "old" || picked != 0 {
		t.Fatalf("query changed selection or lost its match: %q, %d", selected.Peek(), picked)
	}
	v.Key(0, ui.KeyEnter)
	if selected.Peek() != "new" || picked != 1 {
		t.Fatalf("choice event count %d, value %q", picked, selected.Peek())
	}
}

// A cancelled input at a UTF-16 boundary must not be committed implicitly.
// Reusing one System kit below fixed and changing parents must be local.
func TestSystemScopeKeepsNestedEditorsIndependent(t *testing.T) {
	system, fixed := testKit(t, "cove", dui.System), testKit(t, "folio", dui.Light)
	peer, draft := ui.NewSignal("left"), ui.NewSignal("😀b")
	var first, second dui.Mode
	view := ui.NewTester(func() {
		fixed.Scope(func() {
			system.Scope(func() {
				local := dui.Current()
				ui.Watch(local.Mode, func(mode, _ dui.Mode) { first = mode })
				local.TextField(peer, "Sibling")
			})
		})
		system.Scope(func() {
			local := dui.Current()
			ui.Watch(local.Mode, func(mode, _ dui.Mode) { second = mode })
			local.TextField(draft, "Draft")
		})
	}, 360, 220)
	defer view.Close()
	if err := view.Focus("Draft"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyEnd)
	view.Key(0, ui.KeyLeft)
	view.Compose("ni", 1)
	client := view.TextInputState().Client
	if client == nil {
		t.Fatal("missing input client")
	}
	selection := client.Selection()
	for _, dark := range []bool{true, false, true} {
		view.SetDark(dark)
		want := dui.Light
		if dark {
			want = dui.Dark
		}
		if first != dui.Light || second != want {
			t.Fatalf("leaked local modes: %q, %q", first, second)
		}
		if !view.Focused("Draft") || client != view.TextInputState().Client || client.Selection() != selection {
			t.Fatal("editor or preedit cursor changed")
		}
		if r, ok := client.MarkedRange(); !ok || r != (ui.TextInputRange{Start: 2, End: 4}) {
			t.Fatalf("marked UTF-16 range %+v %t", r, ok)
		}
	}
	view.Compose("", 0)
	if draft.Peek() != "😀b" || peer.Peek() != "left" {
		t.Fatal("cancelling composition changed committed text")
	}
	view.Type("x")
	if draft.Peek() != "😀xb" {
		t.Fatalf("lost insertion point: %q", draft.Peek())
	}
}
