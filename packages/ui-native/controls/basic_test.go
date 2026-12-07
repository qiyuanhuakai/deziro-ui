package controls

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonAndFieldUseRetainedState(t *testing.T) {
	palette := ui.LightTheme()
	palette.Surface = style.Hex("#eff3f8")
	palette.SurfaceHover = style.Hex("#4da0e1")
	palette.SurfacePressed = style.Hex("#2874be")
	kit := Kit{appearance: palette}
	name := ui.NewSignal("")
	builds, clicks := 0, 0
	view := ui.NewTester(func() {
		builds++
		c := ui.Current()
		kit.Scope(c).Children(func() {
			kit.Button(c, ButtonOptions{Label: "Apply"}).Style(style.Width(130)).OnClick(func() { clicks++ })
			kit.Field(c, name, FieldOptions{Label: "Name"}).Style(style.Width(130))
		})
	}, 200, 110)
	bounds, found := view.Find("Apply")
	if !found {
		t.Fatal("button has no accessible name")
	}
	mid := int(bounds.Y + bounds.H/2)
	sampleX := int(bounds.X + 12)
	check := func(want style.Color) {
		t.Helper()
		if got := view.Image().RGBAAt(sampleX, mid); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: want.A}) {
			t.Fatalf("button paint = %v, want %v", got, want)
		}
	}
	check(palette.Surface)
	if err := view.Hover("Apply"); err != nil {
		t.Fatal(err)
	}
	check(palette.SurfaceHover)
	view.Press(bounds.Center(), 0)
	check(palette.SurfacePressed)
	view.Release(bounds.Center())
	if clicks != 1 {
		t.Fatalf("button callback ran %d times", clicks)
	}

	if err := view.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	view.Type("Design")
	if name.Peek() != "Design" || !view.Focused("Name") || builds != 1 {
		t.Fatalf("field value = %q, focus = %t, view built %d times", name.Peek(), view.Focused("Name"), builds)
	}
}

func TestTabsRetainTriggersAndRestoreFocus(t *testing.T) {
	selected := ui.NewSignal("emoji")
	var picks []string
	builds := 0
	view := ui.NewTester(func() {
		builds++
		Kit{}.Tabs(ui.Current(), TabsOptions{
			Label: "Characters",
			Value: selected,
			Tabs: []TabOption{
				{ID: "emoji", Label: "Emoji", Content: func() { ui.Button("Emoji search") }},
				{ID: "disabled", Label: "Disabled", Disabled: true},
				{ID: "symbols", Label: "Symbols", Content: func() { ui.Button("Symbol search") }},
			},
			OnChange: func(id string) {
				picks = append(picks, id)
				selected.Set(id)
			},
		})
	}, 320, 160)
	if err := view.Focus("Emoji"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyRight)
	if !view.Focused("Symbols") || selected.Peek() != "emoji" {
		t.Fatal("arrow navigation should skip disabled tabs without selecting a tab")
	}
	view.Key(0, ui.KeyEnter)
	if selected.Peek() != "symbols" || len(picks) != 1 || picks[0] != "symbols" {
		t.Fatalf("confirming the focused tab chose %q with callbacks %v", selected.Peek(), picks)
	}
	if err := view.Focus("Symbol search"); err != nil {
		t.Fatal(err)
	}
	selected.Set("emoji")
	view.Frame()
	if !view.Focused("Emoji") || builds != 1 {
		t.Fatalf("switching a focused panel left focus on Emoji = %t after %d builds", view.Focused("Emoji"), builds)
	}
}

func TestDisclosureKeepsTriggerOnCollapse(t *testing.T) {
	expanded := ui.NewSignal(false)
	toggles := 0
	view := ui.NewTester(func() {
		DisclosureView(ui.Current(),
			DisclosureOptions{Label: "Details", Expanded: expanded.Get, Content: func() { ui.Button("Copy details") },
				OnToggle: func() { toggles++; expanded.Set(!expanded.Peek()) }},
			DisclosureAppearance{})
	}, 200, 140)
	if err := view.Focus("Details"); err != nil {
		t.Fatal(err)
	}
	if !view.Focused("Details") {
		access, _ := view.AccessByRole(ui.RoleDisclosure, "Details")
		t.Fatalf("details could not take focus: %+v", access)
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	if !expanded.Peek() {
		access, _ := view.AccessByRole(ui.RoleDisclosure, "Details")
		t.Fatalf("activating the disclosure reported %d toggles and %v", toggles, access)
	}
	if err := view.Focus("Copy details"); err != nil {
		t.Fatal(err)
	}
	expanded.Set(false)
	view.Frame()
	if _, found := view.Find("Copy details"); found || !view.Focused("Details") {
		t.Fatal("collapsing focused details did not hide the body and restore focus")
	}
}
