// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"os"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func desktopTheme(name string) []byte {
	data, err := os.ReadFile(name + ".json")
	if err != nil {
		panic(err)
	}
	return data
}

func desktopStyles(kit controls.Kit) desktop.Styles {
	base := theme.Select("light")
	base.TransitionMs = 0
	return desktop.FromRecipe(kit, base, desktop.Options{}, nil)
}

func desktopBounds(t *ui.Tester, label string) ui.Rect {
	rect, visible := t.Find(label)
	if !visible || rect.W <= 0 || rect.H <= 0 {
		panic("missing desktop element: " + label)
	}
	return rect
}

func rgb(value string) color.RGBA {
	ink := s.Hex(value)
	return color.RGBA{ink.R, ink.G, ink.B, ink.A}
}

func requireInk(img *image.RGBA, rect ui.Rect, ink color.RGBA, name string) {
	for y := int(rect.Y + 3); y < int(rect.Y+rect.H-3); y++ {
		for x := int(rect.X + 4); x < int(rect.X+rect.W-4); x++ {
			if img.RGBAAt(x, y) == ink {
				return
			}
		}
	}
	panic(fmt.Sprintf("%s lost text color %v at %v", name, ink, rect))
}

func verifyDesktopSkins() {
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(desktopTheme("station")))
	if err != nil {
		panic(err)
	}
	raw := []byte(`{"material":"blur","density":"relaxed","controls":{"toggle":"split","toolbar":"circle","tabs":"pill","search":"capsule","cards":"floating"},"layers":[{"target":"card","paint":{"type":"corners","radii":[14,14,14,3]}}]}`)
	skin, err := desktop.CompileSkin(recipe, raw, nil)
	if err != nil {
		panic(err)
	}
	for _, mode := range []string{"light", "dark"} {
		styles, err := desktop.FromSkin(skin, mode, theme.Select(mode), desktop.Options{}, nil)
		if err != nil {
			panic(err)
		}
		backdrop, err := skin.Backdrop(mode, false)
		if err != nil {
			panic(err)
		}
		on := ui.NewSignal(false)
		renderer := ui.NewTester(func() {
			c := ui.Current()
			ui.Column().Style(s.Width(320), s.Height(160)).Material(backdrop).Children(func() {
				styles.Toolbar().Header(c, func() patterns.ToolbarOptions { return patterns.ToolbarOptions{Title: "Reading room"} }, nil)
				styles.Form().Toggle(c, on, "Show annotations")
				styles.Cards().ItemCard(c, patterns.ContentCardOptions{Width: 310, Summary: "Reading list"})
			})
		}, 320, 160)
		desktopBounds(renderer, "Reading list")
		if err := renderer.Click("Show annotations"); err != nil || !on.Peek() {
			panic("skin changed toggle behavior")
		}
	}
}

func verifyDesktopRecipes() {
	verifyDesktopSkins()
	// Exercise the guide's loader with its own minimal JSON, not a preset.
	for _, mode := range []string{"light", "dark"} {
		if _, _, err := loadScope(bytes.NewReader(desktopTheme("paper")), mode); err != nil {
			panic(err)
		}
	}
	original := builtinKit(desktopTheme("switchyard"), "light")
	custom := builtinKit(desktopTheme("station"), "light")
	appearance := ui.NewSignal(original)
	view := recipeView(appearance, 380, 440, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Style(s.Background(s.Hex("#152434")), s.Width(s.Fill), s.Height(s.Fill), s.Gap(12)).Children(func() {
			styles := desktopStyles(kit)
			for _, compact := range []bool{false, true} {
				label := "Station notice"
				if compact {
					label = "Compact notice"
				}
				styles.Cards().ItemCard(c, patterns.ContentCardOptions{
					Compact: compact, Selected: compact, Summary: label, Width: 350,
				}).Style(s.Width(350), s.Height(52))
			}
			styles.Inputs().Button(c, controls.CommandOptions{Label: "Input action", Primary: true})
			styles.Dialogs().Button(c, controls.CommandOptions{Label: "Dialog action", Primary: true})
			styles.Form().ChoiceCard(func() string { return "" }, controls.RadioOption{Label: "Route card", Value: "r"}, nil, nil)
			styles.Form().InformationCard(c, patterns.InformationCardOptions{
				Title: "Station information", Description: "Open all year",
			})
		})
	})
	first := desktopBounds(view, "Station notice")
	if got := view.Image().RGBAAt(int(first.X+first.W-24), int(first.Y+first.H/2)); got != rgb("#e6f0a2") {
		panic(fmt.Sprintf("desktop card did not use Switchyard fill: %v", got))
	}
	appearance.Set(custom)
	view.Frame()
	for _, label := range []string{"Station notice", "Compact notice", "Route card"} {
		rect := desktopBounds(view, label)
		img := view.Image()
		left, right := img.RGBAAt(int(rect.X+rect.W/4), int(rect.Y+rect.H-7)), img.RGBAAt(int(rect.X+rect.W*3/4), int(rect.Y+rect.H-7))
		if left.R <= right.R || left.B >= right.B || img.RGBAAt(int(rect.X+2), int(rect.Y+2)) != rgb("#152434") {
			panic(fmt.Sprintf("%s lost card gradient or radius: %v %v %v, %v", label, left, right, img.RGBAAt(int(rect.X+2), int(rect.Y+2)), rect))
		}
		requireInk(img, rect, rgb("#52153b"), label)
	}
	info := desktopBounds(view, "Station information")
	if info.X < 12 || desktopBounds(view, "Open all year").X < 12 {
		panic(fmt.Sprintf("information text touches the card border: %+v", info))
	}
	requireInk(view.Image(), info, rgb("#52153b"), "information title")
	row := int(info.Y + info.H/2)
	left, right := view.Image().RGBAAt(205, row), view.Image().RGBAAt(350, row)
	if left.R <= right.R || left.B >= right.B {
		panic(fmt.Sprintf("information card lost gradient: %v %v", left, right))
	}
	for _, label := range []string{"Input action", "Dialog action"} {
		checkAction(view, label, "#f6cf53", "#132642")
	}
	for _, layout := range []patterns.DialogLayout{patterns.EditorDialog, patterns.ConfirmationDialog, patterns.ScrollableDialog} {
		verifyDesktopDialog(custom, layout)
	}
	verifyDesktopContrast()
	fmt.Println("Verified Native desktop cards, dialog materials, live busy state and primary actions through a scoped author recipe")
}

func checkAction(view *ui.Tester, label, fill, ink string) {
	rect := desktopBounds(view, label)
	img := view.Image()
	got := img.RGBAAt(int(rect.X+7), int(rect.Y+rect.H/2))
	if got != rgb(fill) || rect.H != 38 || img.RGBAAt(int(rect.X+3), int(rect.Y+3)) == got {
		panic(fmt.Sprintf("%s lost recipe fill/size/radius: got %v in %v, want %s", label, got, rect, fill))
	}
	requireInk(img, rect, rgb(ink), label)
}

func verifyDesktopDialog(kit controls.Kit, layout patterns.DialogLayout) {
	open, busy := ui.NewSignal(false), ui.NewSignal(false)
	appearance := ui.NewSignal(kit)
	calls := 0
	view := recipeView(appearance, 560, 300, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(300)).Children(func() {
				for _, color := range []string{"#cc3722", "#1122ee"} {
					ui.Box().Style(s.Width(280), s.Height(s.Fill), s.Background(s.Hex(color)))
				}
			})
			desktopStyles(kit).Dialogs().Confirmation(c, open, patterns.ConfirmationOptions{
				DialogViewOptions: patterns.DialogViewOptions{Layout: layout, Title: "Review route", Busy: busy.Get},
				Message:           "Check destination", CancelLabel: "Cancel", ConfirmLabel: "Apply route", Confirm: func() { calls++ },
			})
		})
	})
	open.Set(true)
	view.Frame()
	panel := desktopBounds(view, "Review route")
	if !view.Focused("Cancel") {
		panic("recipe confirmation lost safe initial focus")
	}
	y := int(panel.Y + panel.H - 8)
	glass := view.Image()
	left, boundary, right := glass.RGBAAt(190, y), glass.RGBAAt(279, y), glass.RGBAAt(360, y)
	if left.R <= right.R || boundary.B <= left.B || boundary.B >= right.B {
		panic(fmt.Sprintf("layout %d lost dialog backdrop blur: %v %v %v", layout, left, boundary, right))
	}
	for _, change := range []struct {
		preferences ui.Preferences
		fill, ink   string
	}{
		{ui.Preferences{ReduceTransparency: true}, "#fbebcf", "#52153b"},
		{ui.Preferences{HighContrast: true}, "#ffffff", "#000000"},
	} {
		view.SetPreferences(change.preferences)
		img := view.Image()
		if img.RGBAAt(190, y) != rgb(change.fill) || img.RGBAAt(360, y) != rgb(change.fill) || !view.Focused("Cancel") {
			panic(fmt.Sprintf("layout %d lost fallback or focus for %+v: %v", layout, change.preferences, img.RGBAAt(190, y)))
		}
		requireInk(img, ui.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: 42}, rgb(change.ink), "accessible dialog heading")
	}
	view.SetPreferences(ui.Preferences{})
	if view.Image().RGBAAt(190, y) != left {
		panic("desktop dialog did not restore its original material")
	}
	appearance.Set(kit.WithOpaqueOverlays())
	view.Frame()
	fallback := view.Image()
	if fallback.RGBAAt(190, y) != rgb("#fbebcf") || fallback.RGBAAt(360, y) != rgb("#fbebcf") ||
		fallback.RGBAAt(int(panel.X+3), int(panel.Y+3)) == rgb("#fbebcf") {
		panic(fmt.Sprintf("layout %d lost dialog opaqueFill/radius: %v", layout, fallback.RGBAAt(190, y)))
	}
	requireInk(fallback, ui.Rect{X: panel.X, Y: panel.Y, W: panel.W, H: 42}, rgb("#52153b"), "dialog heading")
	const action = "Apply route"
	checkAction(view, action, "#f6cf53", "#132642")
	rect := desktopBounds(view, action)
	point := ui.Point{X: rect.X + 12, Y: rect.Y + rect.H/2}
	view.MoveTo(point)
	checkAction(view, action, "#f2b970", "#52153b")
	view.Press(point, 0)
	checkAction(view, action, "#efa379", "#132642")
	view.Release(point)
	busy.Set(true)
	view.Frame()
	checkAction(view, action, "#bab9da", "#352659")
	view.SetPreferences(ui.Preferences{HighContrast: true})
	if fill := view.Image().RGBAAt(int(rect.X+7), int(point.Y)); fill != rgb("#000000") {
		panic(fmt.Sprintf("high-contrast busy button lost background: %v", fill))
	}
	requireInk(view.Image(), ui.Rect{X: rect.X + 12, Y: rect.Y + 4, W: rect.W - 24, H: rect.H - 8},
		rgb("#ffffff"), "high-contrast busy button")
	view.SetPreferences(ui.Preferences{})
	view.Press(point, 0)
	view.Release(point)
	view.Key(0, ui.KeyEscape)
	if calls != 1 || !open.Peek() {
		panic("busy desktop dialog accepted an action or dismissal")
	}
	busy.Set(false)
	view.Frame()
	view.Key(0, ui.KeyEscape)
	if open.Peek() {
		panic("desktop dialog did not release its busy guard")
	}
}

// Check actual glyphs and both sides of the painted background. This also
// covers gradient and translucent fills that cannot be inferred from accent.
func verifyDesktopContrast() {
	minimum := 100.0
	for _, id := range []string{"retro", "mica", "acrylic", "macos", "liquid-glass", "scifi", "cove", "folio"} {
		data := desktopTheme(id)
		var src struct {
			Modes map[string]struct {
				Tokens  struct{ OnAccent string }
				Colors  map[string]string
				Recipes map[string]map[string]struct{ Text string }
			}
		}
		if err := json.Unmarshal(data, &src); err != nil {
			panic(err)
		}
		for _, mode := range []string{"light", "dark"} {
			m := src.Modes[mode]
			kit := builtinKit(data, mode)
			ink := m.Tokens.OnAccent
			open := ui.NewSignal(true)
			view := ui.NewTester(func() {
				c := ui.Current()
				kit.Scope(c).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(kit.Theme(c).Background)).Children(func() {
					dialogs := desktopStyles(kit).Dialogs()
					dialogs.DialogView(c, open, patterns.DialogViewOptions{Layout: patterns.ScrollableDialog, Title: "Options"},
						func() { ui.Text("Choose a route") }, func() {
							dialogs.DialogActions(c, patterns.ScrollableDialog, controls.DialogActionsOptions{
								CancelLabel: "Discard", ConfirmLabel: "Save changes", OnConfirm: func() {},
							})
						})
				})
			}, 560, 280)
			rect := desktopBounds(view, "Save changes")
			point := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			for _, state := range []string{"default", "hover", "pressed"} {
				if role := m.Recipes["primaryButton"][state].Text; role != "" {
					ink = m.Colors[role]
				}
				switch state {
				case "hover":
					view.MoveTo(point)
				case "pressed":
					view.Press(point, 0)
				}
				img := view.Image()
				name := id + "/" + mode + "/" + state
				requireInk(img, rect, rgb(ink), name)
				for _, x := range []float32{rect.X + 7, rect.X + rect.W - 7} {
					fill := img.RGBAAt(int(x), int(point.Y))
					ratio := pixelContrast(rgb(ink), fill)
					if ratio < 4.5 {
						panic(fmt.Sprintf("%s desktop primary contrast %.3f for %s over %v", name, ratio, ink, fill))
					}
					minimum = min(minimum, ratio)
				}
			}
			view.Release(point)
		}
	}
	fmt.Printf("Verified desktop submit text across eight light/dark recipes, rest/hover/pressed (minimum sampled %.2f:1)\n", minimum)
}
