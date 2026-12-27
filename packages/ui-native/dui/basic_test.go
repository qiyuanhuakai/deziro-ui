// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func TestInputAndChip(t *testing.T) {
	value := ui.NewSignal(2.)
	exact := ui.NewSignal("1.01")
	selected := ui.NewSignal(false)
	removed := 0
	var number, decimal *ui.NumberInputElement
	kit := testKit(t, "liquid-glass", dui.Light)
	v := ui.NewTester(func() {
		kit.Scope(func() {
			k := dui.Current()
			number = k.NumberInput(value, "Count", 0, 4, 2)
			decimal = k.DecimalInput(exact, "Cost", "0.00", "10.00", "0.01")
			k.Chip(dui.ChipOptions{Label: "News", Selected: selected, RemoveLabel: "Remove News", OnRemove: func() { removed++ }})
			k.Chip(dui.ChipOptions{Label: "Locked", Disabled: true, Selected: selected})
			k.Switch(ui.NewSignal(false), "Sound")
		})
	}, 320, 290)
	defer v.Close()
	number.Focus()
	v.Frame()
	v.Key(0, ui.KeyUp)
	v.Key(0, ui.KeyUp)
	if value.Peek() != 4 {
		t.Fatalf("not bounded %v", value.Peek())
	}
	v.Key(0, ui.KeyDown)
	if value.Peek() != 2 {
		t.Fatal("missing step")
	}
	decimal.Focus()
	v.Frame()
	v.Key(0, ui.KeyUp)
	if exact.Peek() != "1.02" {
		t.Fatal(exact.Peek())
	}
	v.Key(ui.Cmd, ui.KeyA)
	v.Type("14.00")
	if exact.Peek() != "1.02" {
		t.Fatal("invalid text committed")
	}
	invalid := false
	for _, a := range v.AccessAll() {
		invalid = invalid || a.Invalid
	}
	if !invalid {
		t.Error("invalid draft not reported")
	}
	if err := v.Click("News"); err != nil {
		t.Fatal(err)
	}
	if !selected.Peek() || removed != 0 {
		t.Fatal("chip toggle")
	}
	if err := v.Click("Remove News"); err != nil {
		t.Fatal(err)
	}
	if removed != 1 || !selected.Peek() {
		t.Fatal("removal toggled selection")
	}
	_ = v.Click("Locked")
	if !selected.Peek() {
		t.Fatal("disabled chip toggled")
	}
}

func TestPopoverAndTooltip(t *testing.T) {
	k, err := dui.New(dui.Options{Theme: "folio", Mode: dui.Dark, TooltipDelay: 250 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	open := ui.NewSignal(false)
	v := ui.NewTester(func() {
		k.Scope(func() {
			anchor := k.Button("Actions").OnClick(func() { open.Update(func(b bool) bool { return !b }) })
			k.Tooltip(anchor, "More actions")
			k.Popover(anchor, open, func() {
				if dui.Current().Name() != "folio" {
					t.Error("wrong popover theme")
				}
				dui.Current().Button("Dismiss").OnClick(func() { open.Set(false) })
			})
		})
	}, 280, 180)
	defer v.Close()
	if err := v.Hover("Actions"); err != nil {
		t.Fatal(err)
	}
	v.Advance(120 * time.Millisecond)
	if v.HasText("More actions") {
		t.Fatal("early tip")
	}
	v.Advance(250 * time.Millisecond)
	if !v.HasText("More actions") {
		t.Error("missing tip")
	}
	if a, _ := v.AccessNamed("Actions"); a.Description != "More actions" {
		t.Errorf("description %q", a.Description)
	}
	if err := v.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
	if !open.Peek() || v.HasText("More actions") {
		t.Fatal("tip did not yield to popup")
	}
	if err := v.Focus("Dismiss"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, ui.KeyEscape)
	v.Advance(time.Second)
	if open.Peek() || !v.Focused("Actions") {
		t.Error("Escape should restore focus")
	}
	if err := v.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	v.ClickAt(ui.Point{X: 265, Y: 158})
	if open.Peek() {
		t.Error("outside press did not close popup")
	}
}

func TestFeedbackAndSplitPane(t *testing.T) {
	k := testKit(t, "cove", dui.Dark)
	size := ui.NewSignal[float32](170)
	v := ui.NewTester(func() {
		k.Scope(func() {
			p := k.SplitPane(size, dui.SplitOptions{Label: "Navigation width", Limits: ui.SplitLimits{FirstMin: 100, SecondMin: 130}}, func() {
				k.Spinner("Working")
				k.Separator(false, "Library")
			}, func() {
				k.Alert("Offline", dui.Danger)
				k.EmptyState("Nothing here", "Add a document", func() { k.Button("Add") })
			})
			p.Style(s.Width(s.Fill), s.Height(s.Fill))
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 500, 320)
	defer v.Close()
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	if a, ok := v.AccessByRole(ui.RoleStatus, "Working"); !ok || !a.Busy {
		t.Error("loading status")
	}
	if _, ok := v.AccessByRole(ui.RoleAlert, "Offline"); !ok {
		t.Error("alert")
	}
	if _, ok := v.Find("Add"); !ok {
		t.Error("missing empty state action")
	}
	if err := v.Focus("Navigation width"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, ui.KeyRight)
	if size.Peek() <= 170 {
		t.Errorf("split keyboard size %v", size.Peek())
	}
	for range 80 {
		v.Key(0, ui.KeyLeft)
	}
	if size.Peek() != 100 {
		t.Errorf("split clamp %v", size.Peek())
	}
}

func TestCenteredSearchAndLargeNumberInputs(t *testing.T) {
	kit := testKit(t, "macos", dui.Light)
	query := ui.NewSignal("")
	var number *ui.NumberInputElement
	v := ui.NewTester(func() {
		kit.Scope(func() {
			k := dui.Current()
			ui.Column().Style(s.Width(280), s.Align(s.Center), s.Gap(8)).Children(func() {
				k.SearchField(query, "Search collection")
				number = k.DecimalInput(ui.NewSignal("12.50"), "Price", "0", "99", "0.01")
			})
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 320, 224)
	defer v.Close()
	bounds, ok := v.Find("Search collection")
	if !ok || bounds.W < 260 {
		t.Errorf("collapsed search input %v", bounds)
	}
	if err := v.Focus("Search collection"); err != nil {
		t.Fatal(err)
	}
	v.Type("tide")
	initial := number.Input().Element.Bounds()
	v.SetPreferences(ui.Preferences{TextScale: 1.8, HighContrast: true})
	after, ok := v.Find("Search collection")
	if !ok || after.H <= bounds.H || !v.Focused("Search collection") || query.Peek() != "tide" {
		t.Errorf("search after scaling %v, text=%q", after, query.Peek())
	}
	enlarged := number.Input().Element.Bounds()
	if enlarged.H <= initial.H || enlarged.H != number.Increase().Bounds().H || enlarged.H != number.Decrease().Bounds().H {
		t.Fatalf("number field before=%v, after=%v, step=%v", initial, enlarged, number.Increase().Bounds())
	}
}
