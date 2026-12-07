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

func TestWindowSurfaceFollowsPreferencesWithoutReplacingFocusedInput(t *testing.T) {
	corner, blur := float32(6), float32(2)
	tint, fallback := style.Hex("#ff223380"), style.Hex("#203040")
	kit := Kit{appearance: ui.DarkTheme(), recipes: &recipeBook{
		colors: map[string]style.Color{"tint": tint, "fallback": fallback},
		components: map[string]map[string]paintRoles{
			"window": {"default": {Fill: "tint", OpaqueFill: "fallback", Radius: &corner, BackdropBlur: &blur}},
		},
		borderWidth: 1, blurStrength: 1, backdropSaturation: 1, controlHeight: 30, controlPadding: 6,
	}}
	value := ui.NewSignal("")
	builds := 0
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Row().Style(style.Gap(4)).Children(func() {
			ui.Box().Style(style.Width(140), style.Height(85), style.Background(style.Hex("#ffffff"))).Children(func() {
				kit.WindowSurface(c).Style(style.Width(140), style.Height(85), style.Padding(8)).Children(func() {
					builds++
					kit.Field(c, value, FieldOptions{Label: "Project"}).Style(style.Width(115))
				})
			})
			ui.Box().Style(style.Width(40), style.Height(85), style.Background(style.Hex("#477fa1")))
		})
	}, 200, 100)
	if err := view.Focus("Project"); err != nil {
		t.Fatal(err)
	}
	view.Type("River")
	sample := func(x int) color.RGBA { return view.Image().RGBAAt(x, 65) }
	initial := sample(80)
	outside := sample(161)
	check := func(preferences ui.Preferences, want color.RGBA) {
		t.Helper()
		view.SetPreferences(preferences)
		if got := sample(80); got != want {
			t.Fatalf("surface with preferences %+v painted %v, want %v", preferences, got, want)
		}
		if sample(161) != outside || builds != 1 || !view.Focused("Project") || value.Peek() != "River" {
			t.Fatal("changing preferences replaced the field, moved focus or recolored the sibling surface")
		}
	}
	if initial == (color.RGBA{R: fallback.R, G: fallback.G, B: fallback.B, A: 255}) {
		t.Fatal("the normal surface must use the translucent tint")
	}
	check(ui.Preferences{ReduceTransparency: true, ReduceMotion: true}, color.RGBA{R: fallback.R, G: fallback.G, B: fallback.B, A: 255})
	check(ui.Preferences{HighContrast: true, TextScale: 1.2}, color.RGBA{A: 255})
	check(ui.Preferences{}, initial)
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
