package uikit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestInterfaceFontOverridesCatalogAndFallbackControls(t *testing.T) {
	catalog := map[string]theme.WidgetStyle{
		"headerTitle": {Font: "Theme UI, sans-serif"},
		"progress":    {Font: "Theme Mono, monospace"},
	}
	original := NewKit("light", theme.Select("light"), catalog)
	kit := original.WithInterfaceFont(" Custom UI ")
	for widget, want := range map[string]string{
		"headerTitle": "Custom UI", "progress": "Theme Mono, monospace", "select": "Custom UI",
	} {
		if got := kit.style(widget).Font; got != want {
			t.Errorf("%s font = %q, want %q", widget, got, want)
		}
	}
	if got := original.style("headerTitle").Font; got != "Theme UI, sans-serif" {
		t.Errorf("original header font = %q", got)
	}
}

func TestSettingsSliderFillsFromTheLogicalStart(t *testing.T) {
	style := map[string]theme.WidgetStyle{
		"settingsRangeTrack": {Height: 6, Fill: [4]uint8{24, 24, 24, 255}},
		"settingsRangeFill":  {Fill: [4]uint8{220, 30, 100, 255}},
		"settingsRangeThumb": {Width: 12, Height: 12, Fill: [4]uint8{255, 255, 255, 255}},
	}
	kit := Kit{widgets: style}
	for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		value := ui.NewSignal(25.0)
		view := ui.NewTester(func() {
			ui.Column().Direction(direction).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				kit.Slider(value, 0, 100, 1, "Signal").Style(s.Width(s.Fill))
			})
		}, 200, 30)
		start, end := 15, 185
		if direction == ui.RightToLeft {
			start, end = end, start
		}
		img := view.Image()
		if got, empty := img.RGBAAt(start, 10), img.RGBAAt(end, 10); got.R != 220 || empty.R != 24 {
			t.Errorf("direction %v: logical start = %v and end = %v", direction, got, empty)
		}
	}
}

func TestSelectReportsChoiceAndRejectsDisabledOption(t *testing.T) {
	kit := Kit{}
	choice := ui.NewSignal("a")
	changes := 0
	options := []SelectOption{
		{Value: "a", Label: "First"},
		{Value: "b", Label: "Unavailable", Disabled: true},
		{Value: "c", Label: "Last"},
	}
	tester := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		kit.Select(c, choice, "Choice", options, false).OnChange(func() { changes++ })
	}, 240, 180)
	mustClick := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	mustClick("Choice")
	mustClick("Unavailable")
	if choice.Get() != "a" || changes != 0 {
		t.Fatal("disabled option updated selection")
	}
	mustClick("Last")
	if choice.Get() != "c" || changes != 1 {
		t.Fatal("choosing an enabled option failed")
	}
}

func TestComboCommitsKeyboardChoice(t *testing.T) {
	kit := Kit{}
	choice := ui.NewSignal("")
	tester := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			kit.Combo(c, choice, "Font", "Default", []string{"Example Sans", "Example Serif"}, false).Style(s.Width(s.Fill))
		})
	}, 260, 220)
	tester.ClickAt(ui.Point{X: 20, Y: 16})
	tester.Key(0, ui.KeyDown)
	tester.Key(0, ui.KeyEnter)
	if choice.Peek() != "Example Sans" {
		t.Fatalf("keyboard choice = %q, texts %v", choice.Peek(), tester.Texts())
	}
}

func TestSettingsNavigationAndFooterUseApplicationActions(t *testing.T) {
	kit := Kit{}
	active, action := ui.NewSignal("appearance"), ""
	tester := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			kit.SettingsRail(c, "Settings", active.Get, []SettingsSection{
				{ID: "appearance", Label: "Appearance"},
				{ID: "general", Label: "General"},
			}, active.Set)
			kit.SettingsFooter(c, SettingsFooterOptions{
				ProductName: "DezirClip", Feedback: "Feedback", Reset: "Reset defaults", Website: "Official website",
				OnFeedback: func() { action = "feedback" },
				OnReset:    func() { action = "reset" },
				OnWebsite:  func() { action = "website" },
			})
		})
	}, 560, 420)
	if err := tester.Click("General"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != "general" {
		t.Fatalf("selected %q", active.Peek())
	}
	for _, item := range []struct{ label, expected string }{
		{"Feedback", "feedback"}, {"Reset defaults", "reset"},
		{"Official website", "website"}, {"GitHub", "website"},
	} {
		action = ""
		if err := tester.Click(item.label); err != nil {
			t.Fatal(err)
		}
		if action != item.expected {
			t.Fatalf("%s called %q", item.label, action)
		}
	}
}

func TestDisclosureAndModalKeyboardBehavior(t *testing.T) {
	kit := Kit{Mode: "dark"}
	open, dialog, busy := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	tester := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		kit.SettingsDisclosure(c, "Settings", open, func() { ui.Text("Preferences") })
		kit.Dialog(c, dialog, "Create tag", "Close", busy.Get, func() { ui.Text("Name") })
	}, 420, 360)
	tester.Key(0, ui.KeyEscape)
	if !dialog.Peek() {
		t.Fatal("busy dialog accepted Escape")
	}
	busy.Set(false)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	if dialog.Peek() {
		t.Fatal("dialog did not accept Escape")
	}
	if err := tester.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() || !tester.HasText("Preferences") {
		t.Fatal("expanded disclosure did not render its content")
	}
}

func TestTagDialogCloseButtonAndNameField(t *testing.T) {
	kit := Kit{}
	open, busy, name := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal("Work")
	tester := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		kit.Dialog(c, open, "Create tag", "Close", busy.Get, func() {
			kit.TagNameField(c, name, "Name", busy.Get)
		})
	}, 420, 360)
	pressClose := func() {
		t.Helper()
		bounds, ok := tester.Find("Close")
		if !ok || bounds.W < 24 || bounds.H < 24 {
			t.Fatalf("close button has no usable hit area: %+v", bounds)
		}
		tester.ClickAt(bounds.Center())
	}
	pressClose()
	if !open.Peek() {
		t.Fatal("busy tag dialog closed")
	}
	busy.Set(false)
	tester.Frame()
	if !tester.HasText("Name") {
		t.Fatal("tag name field did not render")
	}
	pressClose()
	if open.Peek() {
		t.Fatal("close button did not dismiss the tag dialog")
	}
}
