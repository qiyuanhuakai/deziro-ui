package uikit

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestOptionalHotkeyClearRequiresExpandedHelp(t *testing.T) {
	const label, clear = "Privacy session shortcut", "Clear shortcut"
	const help, description = "Setting help: " + label, "Leave empty to disable the shortcut."
	value, disabled := ui.NewSignal("Ctrl+Alt+P"), ui.NewSignal(true)
	tester := ui.NewTester(func() {
		c := ui.Current()
		kit := Kit{}
		options := HotkeyRowOptions{
			HelpLabel: help, Description: description, ClearLabel: clear, DisabledWhen: disabled.Get,
			CanClear: func() bool { return value.Get() != "" },
			OnClear:  func() { value.Set("") },
		}
		kit.HotkeyRowWithOptions(c, label, options, func() {
			kit.HotkeyBindingWithOptions(c, HotkeyBindingOptions{
				Label: label, Value: value.Get, Placeholder: "Not set", Disabled: disabled.Get,
			})
		})
	}, 330, 200)
	if tester.HasText(clear) || tester.HasText(description) {
		t.Fatal("optional shortcut help starts open")
	}
	if err := tester.Click(help); err != nil || !tester.HasText(description) {
		t.Fatalf("help did not open: %v", err)
	}
	if err := tester.Click(clear); err != nil || value.Peek() != "Ctrl+Alt+P" {
		t.Fatalf("disabled clear changed the binding: %v, value %q", err, value.Peek())
	}
	disabled.Set(false)
	tester.Frame()
	if err := tester.Click(clear); err != nil || value.Peek() != "" {
		t.Fatalf("clear did not empty the optional binding: %v, value %q", err, value.Peek())
	}
	tester.Frame()
	if tester.HasText(clear) || !tester.HasText("NOT SET") {
		t.Fatalf("unexpected shortcut controls after clear: %v", tester.Texts())
	}
}

func TestPrivacyTextAreasResizeVerticallyWithoutChangingTheText(t *testing.T) {
	for _, fixture := range []struct {
		name string
		draw func(Kit, *ui.Context, *ui.Signal[string], string, string) ui.Element
	}{
		{"Excluded applications", Kit.SourceExclusionField},
		{"Custom patterns", Kit.PrivacyPatternsField},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			const original = "First line\nSecond line"
			value := ui.NewSignal(original)
			tester := ui.NewTester(func() {
				fixture.draw(Kit{}, ui.Current(), value, fixture.name, "")
			}, 230, 300)
			bounds := func() ui.Rect {
				rect, ok := tester.Find(fixture.name)
				if !ok {
					t.Fatal("textarea missing")
				}
				return rect
			}
			initial := bounds()
			x, y := initial.X+initial.W-5, initial.Y+initial.H-5
			tester.PressButton(ui.Point{X: x, Y: y}, 0, 1)
			tester.MoveTo(ui.Point{X: x - 32, Y: y + 28})
			tester.MoveTo(ui.Point{X: x - 46, Y: y + 52})
			tester.ReleaseButton(ui.Point{X: x - 46, Y: y + 52}, 0)
			expanded := bounds()
			if expanded.H != initial.H+52 || expanded.W != initial.W || value.Get() != original {
				t.Fatalf("drag result %+v, initial %+v, text %q", expanded, initial, value.Get())
			}
			x, y = expanded.X+expanded.W-5, expanded.Y+expanded.H-5
			tester.PressButton(ui.Point{X: x, Y: y}, 0, 1)
			tester.MoveTo(ui.Point{X: x, Y: y - 100})
			tester.ReleaseButton(ui.Point{X: x, Y: y - 100}, 0)
			if reduced := bounds(); reduced != initial {
				t.Fatalf("resized textarea below its original height: %+v", reduced)
			}
			tester.ClickAt(ui.Point{X: initial.X + 15, Y: initial.Y + 15})
			tester.Type("Edited ")
			if value.Get() == original {
				t.Fatal("textarea could not be edited after resizing")
			}
		})
	}
}

func TestResizedPrivacyTextAreaKeepsFollowingSettingsReachable(t *testing.T) {
	value := ui.NewSignal("One pattern")
	tester := ui.NewTester(func() {
		c := ui.Current()
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill), style.Padding(6), style.Gap(10)).Children(func() {
				(Kit{}).PrivacyPatternsField(c, value, "Patterns", "")
				ui.ButtonBase().Style(style.Height(32)).Label("Following setting")
			})
		})
	}, 245, 145)
	field, ok := tester.Find("Patterns")
	if !ok {
		t.Fatal("privacy textarea missing")
	}
	x, y := field.X+field.W-5, field.Y+field.H-5
	tester.PressButton(ui.Point{X: x, Y: y}, 0, 1)
	tester.MoveTo(ui.Point{X: x, Y: y + 51})
	tester.ReleaseButton(ui.Point{X: x, Y: y + 51}, 0)
	before, _ := tester.Find("Following setting")
	if before.Y+before.H <= 145 {
		t.Fatal("the expanded settings did not create scrollable overflow")
	}
	tester.Scroll(ui.Point{X: 4, Y: 90}, 0, 300)
	tester.Frame()
	tail, found := tester.Find("Following setting")
	if !found || tail.Y >= before.Y || tail.Y+tail.H > 145 {
		t.Fatalf("could not scroll to the setting below the expanded textarea: %+v -> %+v", before, tail)
	}
}

func TestHotkeyLabelUsesThePlatformModifier(t *testing.T) {
	for _, tt := range []struct{ platform, value, want string }{
		{"windows", "Super+V", "Win+V"},
		{"linux", "Win+V", "Super+V"},
		{"windows", "Ctrl+Meta+V", "Ctrl+Win+V"},
		{"windows", "Ctrl+V", "Ctrl+V"},
		{"darwin", "Super+V", "Super+V"},
	} {
		if got := (Kit{}).WithHotkeyPlatform(tt.platform).hotkeyLabel(tt.value); got != tt.want {
			t.Errorf("%s %q displays as %q, want %q", tt.platform, tt.value, got, tt.want)
		}
	}
}

func TestHotkeyListProtectsOnlyTheSystemBinding(t *testing.T) {
	removed := ""
	view := ui.NewTester(func() {
		(Kit{}).WithHotkeyPlatform("windows").HotkeyListWithOptions(ui.Current(), HotkeyListOptions{
			Values: []string{"Super+V", "Alt+C"}, RemoveLabel: "Remove",
			CanRemove: func(value string) bool { return value != "Super+V" },
			OnRemove:  func(value string) { removed = value },
		})
	}, 420, 180)
	if _, exists := view.Find("Remove Win+V"); exists {
		t.Fatal("the protected Win+V binding has a remove control")
	}
	if err := view.Click("Remove Alt+C"); err != nil || removed != "Alt+C" {
		t.Fatalf("the ordinary binding could not be removed: %v, removed=%q", err, removed)
	}
}

func TestHotkeyListRemoveKeepsSingleBindingAndDoesNotClose(t *testing.T) {
	bindings := ui.NewSignalFunc([]string{"Ctrl+Shift+V", "Alt+F8"}, slices.Equal)
	closed := false
	kit := (Kit{}).WithHotkeyPlatform("linux")
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Button(c, ButtonOptions{Label: "Close Settings"}).OnClick(func() { closed = true })
		kit.HotkeyListWithOptions(c, HotkeyListOptions{
			ReadValues: bindings.Get, Placeholder: "Not set", RemoveLabel: "Remove",
			OnRemove: func(value string) {
				next := slices.DeleteFunc(slices.Clone(bindings.Peek()), func(binding string) bool { return binding == value })
				bindings.Set(next)
			},
		})
	}, 420, 180)

	if err := view.Click("Remove Alt+F8"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !slices.Equal(bindings.Peek(), []string{"Ctrl+Shift+V"}) || closed {
		t.Fatalf("shortcut removal changed the wrong state: bindings=%v closed=%t", bindings.Peek(), closed)
	}
	if _, ok := view.Find("Remove Ctrl+Shift+V"); ok {
		t.Fatal("the remaining shortcut still displays a removal button")
	}
	if err := view.Click("Close Settings"); err != nil || !closed {
		t.Fatalf("settings close did not remain independently clickable: %v", err)
	}
}
