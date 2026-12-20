package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func verifyRecipe() {
	data, err := os.ReadFile("switchyard.json")
	if err != nil {
		panic(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	if _, err := recipe.Kit("unknown"); err == nil {
		panic("unknown theme mode was accepted")
	}
	bad := bytes.Replace(data, []byte(`"border":"danger"`), []byte(`"border":"missingColor"`), 1)
	if _, err := controls.ReadCompiledTheme(bytes.NewReader(bad)); err == nil {
		panic("broken recipe reference was accepted")
	}
	var compiled map[string]json.RawMessage
	if err := json.Unmarshal(data, &compiled); err != nil {
		panic(err)
	}
	var modes map[string]map[string]json.RawMessage
	if err := json.Unmarshal(compiled["modes"], &modes); err != nil {
		panic(err)
	}
	var tokens map[string]json.RawMessage
	if err := json.Unmarshal(modes["light"]["tokens"], &tokens); err != nil {
		panic(err)
	}
	for _, field := range []string{"fontFamilies", "monospaceFontFamilies"} {
		original := tokens[field]
		for _, invalid := range []string{`null`, `[]`, `["Noto Sans", "Noto Sans"]`, `["Noto Sans, monospace"]`} {
			tokens[field] = json.RawMessage(invalid)
			modes["light"]["tokens"], _ = json.Marshal(tokens)
			compiled["modes"], _ = json.Marshal(modes)
			encoded, _ := json.Marshal(compiled)
			if _, err := controls.ReadCompiledTheme(bytes.NewReader(encoded)); err == nil || !strings.Contains(err.Error(), field) {
				panic("invalid " + field + " stack was accepted: " + invalid)
			}
		}
		tokens[field] = original
	}
	kit, err := recipe.Kit("light")
	if err != nil {
		panic(err)
	}
	override := kit.WithInterfaceFont(" Georgia ")
	const authoredMono = "Cascadia Mono, monospace"
	if kit.MonospaceFont() != authoredMono || override.MonospaceFont() != authoredMono {
		panic("the interface font changed fixed-width text")
	}
	mono := override.WithMonospaceFont(" Courier Prime ")
	if mono.MonospaceFont() != "Courier Prime" || mono.WithMonospaceFont("").MonospaceFont() != authoredMono ||
		(controls.Kit{}).MonospaceFont() != "monospace" {
		panic("the Native monospace override did not preserve the recipe and fallback")
	}
	ui.NewTester(func() {
		c := ui.Current()
		outer := c.Theme().Font
		mono.Scope(c).Children(func() {
			if c.Theme().Font != "Georgia" {
				panic("the host font did not override the Native theme")
			}
		})
		if c.Theme().Font != outer || kit.Theme(c).Font != "Segoe UI, Noto Sans, sans-serif" ||
			override.WithInterfaceFont("").Theme(c).Font != kit.Theme(c).Font {
			panic("the host font changed the underlying palette or surrounding scope")
		}
	}, 260, 140)
	trackNumber := ui.NewSignal("12")
	appearance := ui.NewSignal(kit)
	view := recipeView(appearance, 260, 140, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Apply signal", Primary: true})
			kit.Field(c, trackNumber, controls.FieldOptions{Label: "Track number", Invalid: true, Monospace: true})
		})
	})
	rect, visible := view.Find("Apply signal")
	if !visible {
		panic("the compiled Native button was not visible")
	}
	x, y := int(rect.X+8), int(rect.Y+rect.H/2)
	check := func(expected color.RGBA) {
		if actual := view.Image().RGBAAt(x, y); actual != expected {
			panic(fmt.Sprintf("Native button painted %v, expected %v", actual, expected))
		}
	}
	check(color.RGBA{36, 83, 67, 255})
	view.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
	check(color.RGBA{52, 109, 85, 255})
	view.Press(ui.Point{X: float32(x), Y: float32(y)}, 0)
	check(color.RGBA{17, 56, 42, 255})
	view.Release(ui.Point{X: float32(x), Y: float32(y)})
	view.MoveTo(ui.Point{X: 220, Y: 110})
	kit, err = recipe.Kit("dark")
	if err != nil {
		panic(err)
	}
	if kit.MonospaceFont() != "Courier New, monospace" {
		panic("the dark mode did not apply the authored monospace stack")
	}
	appearance.Set(kit)
	view.Frame()
	check(color.RGBA{237, 189, 120, 255})
	field, visible := view.Find("Track number")
	if !visible {
		panic("the compiled Native field was not visible")
	}
	actual := view.Image().RGBAAt(int(field.X+12), int(field.Y+1))
	if expected := (color.RGBA{255, 160, 174, 255}); actual != expected {
		panic(fmt.Sprintf("Native field border painted %v, expected %v", actual, expected))
	}
	fmt.Println("Verified generated light, dark, hover, pressed and invalid paint in the Native consumer")
	verifyRecipeSurfaces(kit)
	verifyDesktopRecipes()
	verifyPlainRecipe()
	verifyMigratedRecipe()
	verifyBuiltinRecipe("macos", "FlatWhite", color.RGBA{10, 132, 255, 255},
		color.RGBA{51, 149, 255, 255}, color.RGBA{48, 48, 54, 255}, color.RGBA{2, 11, 20, 255})
	verifyBuiltinRecipe("liquid-glass", "Liquid Glass", color.RGBA{0, 113, 227, 255},
		color.RGBA{0, 100, 196, 255}, color.RGBA{39, 51, 75, 255}, color.RGBA{255, 255, 255, 255})
	verifySciFiGradient()
	verifyRetroShadow()
	verifyModernBackdrop("mica", 1.5)
	verifyModernBackdrop("acrylic", 1.6)
	verifyTabRecipes()
}

func verifyTabRecipes() {
	for _, id := range []string{"switchyard", "retro", "mica", "acrylic", "liquid-glass", "macos", "scifi", "cove", "folio"} {
		data, err := os.ReadFile(id + ".json")
		if err != nil {
			panic(err)
		}
		type rule struct{ Fill, Border string }
		var descriptor struct {
			Modes map[string]struct {
				Colors map[string]string
				Tokens struct {
					TabHeight, TabBorderWidth           float32
					FontFamilies, MonospaceFontFamilies []string
				}
				Recipes struct{ Tab map[string]rule }
			}
		}
		if err := json.Unmarshal(data, &descriptor); err != nil {
			panic(err)
		}
		for _, mode := range []string{"light", "dark"} {
			recipe := descriptor.Modes[mode]
			kit := builtinKit(data, mode)
			wantMono := strings.Join(recipe.Tokens.MonospaceFontFamilies, ", ")
			if wantMono == "" || kit.MonospaceFont() != wantMono {
				panic(fmt.Sprintf("%s %s monospace font %q, expected %q", id, mode, kit.MonospaceFont(), wantMono))
			}
			canvas := s.Hex(recipe.Colors["background"])
			// Check tab compositing over a known solid surface, independently
			// of the system material behind a translucent window.
			canvas.A = 255
			pixel := func(role string) color.RGBA {
				foreground := s.Hex(recipe.Colors[role])
				blend := func(value, background uint8) uint8 {
					alpha := float64(foreground.A) / 255
					return uint8(math.Round(float64(value)*alpha + float64(background)*(1-alpha)))
				}
				return color.RGBA{blend(foreground.R, canvas.R), blend(foreground.G, canvas.G), blend(foreground.B, canvas.B), 255}
			}
			selection := ui.NewSignal("overview")
			surfaceOpacity := ui.NewSignal(65)
			view := ui.NewTester(func() {
				c := ui.Current()
				outerFont := c.Theme().Font
				kit.Scope(c).Style(s.Background(canvas), s.Padding(10)).Children(func() {
					font := c.Theme().Font
					wantFont := strings.Join(recipe.Tokens.FontFamilies, ", ")
					if wantFont == "" || font != wantFont {
						panic(fmt.Sprintf("%s %s scope font %q, expected %q", id, mode, font, wantFont))
					}
					options := controls.TabsOptions{Label: "Signal views", Value: selection, OnChange: selection.Set, Tabs: []controls.TabOption{
						{ID: "overview", Label: "Overview"}, {ID: "details", Label: "Details"},
						{ID: "offline", Label: "Offline", Disabled: true},
					}}
					if id == "liquid-glass" {
						ui.DynamicOn(surfaceOpacity.Get, func(opacity int) {
							kit.WithSurfaceOpacity(opacity).TabStrip(c, options, true)
						})
					} else {
						kit.Tabs(c, options)
					}
				})
				if c.Theme().Font != outerFont {
					panic("recipe font escaped its Native scope")
				}
			}, 320, 100)
			read := func(label string) ui.Rect {
				bounds, visible := view.Find(label)
				if !visible || bounds.H != recipe.Tokens.TabHeight {
					panic(fmt.Sprintf("%s %s %s height %v, expected %v", id, mode, label, bounds.H, recipe.Tokens.TabHeight))
				}
				return bounds
			}
			sample := func(bounds ui.Rect) color.RGBA {
				return view.Image().RGBAAt(int(bounds.X+7), int(bounds.Y+bounds.H/2))
			}
			check := func(label string, bounds ui.Rect, state string) {
				got, want := sample(bounds), pixel(recipe.Recipes.Tab[state].Fill)
				if math.Abs(float64(got.R)-float64(want.R)) > 1 ||
					math.Abs(float64(got.G)-float64(want.G)) > 1 ||
					math.Abs(float64(got.B)-float64(want.B)) > 1 || got.A != want.A {
					panic(fmt.Sprintf("%s %s %s %s painted %v, expected %v", id, mode, label, state, got, want))
				}
			}
			overview, details, offline := read("Overview"), read("Details"), read("Offline")
			check("Overview", overview, "selected")
			check("Details", details, "default")
			if id == "liquid-glass" {
				if math.Abs(float64(overview.W-details.W)) > 1 || math.Abs(float64(details.W-offline.W)) > 1 ||
					offline.X+offline.W < 309 {
					panic(fmt.Sprintf("%s tab strip did not fill the row equally", mode))
				}
				surfaceOpacity.Set(0)
				view.Frame()
				if got := sample(details); got != (color.RGBA{canvas.R, canvas.G, canvas.B, 255}) {
					panic(fmt.Sprintf("%s transparent tab painted %v over %v", mode, got, canvas))
				}
				check("Overview", overview, "selected")
				surfaceOpacity.Set(65)
				view.Frame()
				check("Details", details, "default")
			}
			disabled := sample(offline)
			view.MoveTo(ui.Point{X: offline.X + 7, Y: offline.Y + offline.H/2})
			if after := sample(offline); after != disabled {
				panic(fmt.Sprintf("%s %s disabled tab changed paint on hover", id, mode))
			}
			x, y := details.X+7, details.Y+details.H/2
			view.MoveTo(ui.Point{X: x, Y: y})
			if id == "switchyard" {
				check("Details", details, "hover")
			}
			view.Press(ui.Point{X: x, Y: y}, 0)
			if id == "switchyard" {
				check("Details", details, "pressed")
			}
			view.Release(ui.Point{X: x, Y: y})
			view.MoveTo(ui.Point{X: 300, Y: 80})
			active, ok := view.AccessByRole(ui.RoleTab, "Details")
			if !ok || !active.Selected || selection.Peek() != "details" {
				panic(fmt.Sprintf("%s %s tab lost its selection", id, mode))
			}
			check("Details", details, "selected")
		}
	}
	fmt.Println("Verified tab geometry, paint and selection in eight Native themes and an independent recipe")
}

func recipeView(appearance *ui.Signal[controls.Kit], width, height float32, build func(*ui.Context, controls.Kit)) *ui.Tester {
	return ui.NewTester(func() {
		c := ui.Current()
		ui.DynamicOn(appearance.Get, func(kit controls.Kit) { build(c, kit) })
	}, width, height)
}

func builtinKit(data []byte, mode string) controls.Kit {
	theme, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	kit, err := theme.Kit(mode)
	if err != nil {
		panic(err)
	}
	return kit
}

func verifyRetroShadow() {
	data, err := os.ReadFile("retro.json")
	if err != nil {
		panic(err)
	}
	appearance := ui.NewSignal(builtinKit(data, "light"))
	view := recipeView(appearance, 280, 140, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Style(s.Background(s.Hex("#ffffff")), s.Padding(16)).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Save document", Primary: true})
		})
	})
	button, visible := view.Find("Save document")
	if !visible {
		panic("Retro button was not visible")
	}
	shadow := color.RGBA{55, 55, 55, 255}
	white := color.RGBA{255, 255, 255, 255}
	x, bottom := int(button.X+button.W/2), int(button.Y+button.H)
	check := func(offset int, expected color.RGBA) {
		if actual := view.Image().RGBAAt(x, bottom+offset); actual != expected {
			panic(fmt.Sprintf("Retro shadow at offset %d is %v, expected %v", offset, actual, expected))
		}
	}
	check(2, shadow)
	check(3, white)
	y := button.Y + button.H/2
	view.MoveTo(ui.Point{X: float32(x), Y: y})
	check(3, shadow)
	view.Press(ui.Point{X: float32(x), Y: y}, 0)
	check(2, white)
	view.Release(ui.Point{X: float32(x), Y: y})
	view.MoveTo(ui.Point{X: 0, Y: 0})
	appearance.Set(builtinKit(data, "dark"))
	view.Frame()
	check(2, color.RGBA{0, 0, 0, 255})
	fmt.Println("Verified Retro's hard shadow and its hover and pressed offsets in the Native consumer")
}

func verifyModernBackdrop(id string, saturation float64) {
	data, err := os.ReadFile(id + ".json")
	if err != nil {
		panic(err)
	}
	kit := builtinKit(data, "dark")
	open := ui.NewSignal(false)
	appearance := ui.NewSignal(kit)
	view := recipeView(appearance, 360, 220, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(360), s.Height(220)).Children(func() {
				ui.Box().Style(s.Width(180), s.Height(s.Fill), s.Background(s.Hex("#da4343")))
				ui.Box().Style(s.Width(180), s.Height(s.Fill), s.Background(s.Hex("#4155db")))
			})
			kit.Dialog(c, open, "Inspect backdrop", func() { ui.Text("Color sample") })
		})
	})
	base := view.Image()
	if red, blue := base.RGBAAt(108, 140), base.RGBAAt(250, 140); red.R <= red.B || blue.B <= blue.R {
		panic(fmt.Sprintf("backdrop fixture failed to lay out red/blue surfaces: %v and %v", red, blue))
	}
	open.Set(true)
	view.Frame()
	panel, found := view.Find("Inspect backdrop")
	if !found {
		panic("modern Native dialog was not visible")
	}
	y := int(panel.Y + panel.H - 7)
	sample := func(x int) color.RGBA { return view.Image().RGBAAt(x, y) }
	saturated := sample(108)
	target := []byte(fmt.Sprintf(`"backdropSaturation": %g`, saturation))
	neutral := bytes.Replace(data, target, []byte(`"backdropSaturation": 1`), 1)
	if bytes.Equal(data, neutral) {
		panic("the builtin fixture did not declare its dark backdrop saturation")
	}
	kit = builtinKit(neutral, "dark")
	appearance.Set(kit)
	view.Frame()
	untinted, boundary := sample(108), sample(179)
	if int(saturated.R)-int(saturated.G) <= int(untinted.R)-int(untinted.G) || boundary.B <= untinted.B {
		panic(fmt.Sprintf("%s backdrop did not saturate and blur the red/blue backdrop: saturated %v, neutral %v, edge %v, outside %v, panel %v", id, saturated, untinted, boundary, sample(3), panel))
	}
	appearance.Set(kit.WithOpaqueOverlays())
	view.Frame()
	if fallback := sample(108); fallback != (color.RGBA{25, 25, 25, 255}) || fallback == saturated {
		panic(fmt.Sprintf("%s opaque fallback painted %v", id, fallback))
	}
	fmt.Printf("Verified %s's sampled blur, color saturation and opaque fallback in the Native consumer\n", id)
}

func verifySciFiGradient() {
	data, err := os.ReadFile("scifi.json")
	if err != nil {
		panic(err)
	}
	theme, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	kit, err := theme.Kit("light")
	if err != nil {
		panic(err)
	}
	menuOpen := ui.NewSignal(false)
	appearance := ui.NewSignal(kit)
	view := recipeView(appearance, 280, 240, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Transmit signal", Primary: true})
			kit.Button(c, controls.ButtonOptions{Label: "Offline signal", Primary: true, Disabled: true})
			kit.Button(c, controls.ButtonOptions{Label: "Check antenna"})
			kit.Menu(c, menuOpen, "Change band", []controls.MenuChoice{
				{ID: "unselected", Label: "Monitor band"},
				{ID: "selected", Label: "Selected band", Selected: true},
			}, nil)
		})
	})
	read := func(label string) ui.Rect {
		bounds, visible := view.Find(label)
		if !visible {
			panic("could not find Sci-Fi control " + label)
		}
		return bounds
	}
	sample := func(bounds ui.Rect) (color.RGBA, color.RGBA) {
		image := view.Image()
		return image.RGBAAt(int(bounds.X+8), int(bounds.Y+5)), image.RGBAAt(int(bounds.X+bounds.W-8), int(bounds.Y+bounds.H-5))
	}
	checkGradient := func(label string, bounds ui.Rect, dark bool) {
		start, end := sample(bounds)
		if start.G <= end.G+10 || start.A != 255 || end.A != 255 ||
			(dark && (start.B != 255 || end.B != 255)) ||
			(!dark && (start.B >= end.B || end.B > 220)) {
			panic(fmt.Sprintf("Native %s gradient painted %v to %v (dark=%t)", label, start, end, dark))
		}
	}
	primary, disabled, regular := read("Transmit signal"), read("Offline signal"), read("Check antenna")
	checkGradient("primary", primary, false)
	view.MoveTo(ui.Point{X: primary.X + primary.W/2, Y: primary.Y + primary.H/2})
	checkGradient("hovered primary", primary, false)
	view.MoveTo(ui.Point{X: disabled.X + disabled.W/2, Y: disabled.Y + disabled.H/2})
	// Disabled paint already defines its own fill and text. A second layer
	// of automatic dimming would turn the authored #deefff into #eef7ff.
	if start, end := sample(disabled); start != end || start != rgb("#deefff") {
		panic(fmt.Sprintf("disabled Sci-Fi button drew %v to %v", start, end))
	}
	x, y := regular.X+regular.W/2, regular.Y+regular.H/2
	view.MoveTo(ui.Point{X: x, Y: y})
	idle, _ := sample(regular)
	view.Press(ui.Point{X: x, Y: y}, 0)
	checkGradient("pressed regular", regular, false)
	view.Release(ui.Point{X: x, Y: y})
	if start, _ := sample(regular); start != idle {
		panic("released Sci-Fi button kept its pressed gradient")
	}
	if err := view.Click("Change band"); err != nil {
		panic(err)
	}
	selected := read("Selected band")
	other := read("Monitor band")
	view.MoveTo(ui.Point{X: other.X + other.W/2, Y: other.Y + other.H/2})
	if start, end := sample(selected); start.R >= end.R || end.R >= 150 {
		panic(fmt.Sprintf("the selected Sci-Fi menu item lost its gradient: %v to %v", start, end))
	}
	view.Key(0, ui.KeyEscape)
	kit, err = theme.Kit("dark")
	if err != nil {
		panic(err)
	}
	appearance.Set(kit)
	view.Frame()
	checkGradient("dark primary", primary, true)
	fmt.Println("Verified Sci-Fi gradient direction, mode, hover, pressed and disabled paint in the Native consumer")
}

func verifyBuiltinRecipe(id, name string, lightPrimary, hovered, darkFallback, ink color.RGBA) {
	data, err := os.ReadFile(id + ".json")
	if err != nil {
		panic(err)
	}
	theme, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	for _, mode := range []string{"light", "dark"} {
		kit, err := theme.Kit(mode)
		if err != nil {
			panic(err)
		}
		black := s.Hex("#000000")
		open := ui.NewSignal(false)
		appearance := ui.NewSignal(kit)
		view := recipeView(appearance, 260, 140, func(c *ui.Context, kit controls.Kit) {
			kit.Scope(c).Style(s.Background(black)).Children(func() {
				kit.Card(c).Label(name+" card").Style(s.Width(180), s.Height(76)).Children(func() {
					kit.Button(c, controls.ButtonOptions{Label: name + " action", Primary: true}).OnClick(func() { open.Set(true) })
				})
				kit.Dialog(c, open, name+" dialog", func() { ui.Text("Theme material") })
			})
		})
		card, found := view.Find(name + " card")
		if !found {
			panic(name + " card was not visible")
		}
		button, found := view.Find(name + " action")
		if !found || button.H != 28 {
			panic(name + " button lost its shared control height")
		}
		image := view.Image()
		corner := image.RGBAAt(int(card.X+2), int(card.Y+3))
		body := image.RGBAAt(int(card.X+card.W-20), int(card.Y+card.H-12))
		if corner.R != 0 || corner.G != 0 || corner.B != 0 || body == corner {
			panic(fmt.Sprintf("Native %s %s card lost its round corner or fill: %v / %v", name, mode, corner, body))
		}
		x, y := int(button.X+8), int(button.Y+button.H/2)
		buttonColor := image.RGBAAt(x, y)
		if mode == "light" && buttonColor != lightPrimary {
			panic(fmt.Sprintf("the Native %s light button painted %v", name, buttonColor))
		}
		inkSeen := false
		for row := int(button.Y + 4); row < int(button.Y+button.H-4) && !inkSeen; row++ {
			for col := int(button.X + 12); col < int(button.X+button.W-12); col++ {
				if image.RGBAAt(col, row) == ink {
					inkSeen = true
					break
				}
			}
		}
		if !inkSeen {
			panic(fmt.Sprintf("Native %s %s did not paint its authored primary text %v", name, mode, ink))
		}
		for _, fill := range []color.RGBA{buttonColor, hovered} {
			if ratio := pixelContrast(ink, fill); ratio < 4.5 {
				panic(fmt.Sprintf("Native %s %s primary text contrast is %.4f", name, mode, ratio))
			}
		}
		view.MoveTo(ui.Point{X: float32(x), Y: float32(y)})
		if hoverColor := view.Image().RGBAAt(x, y); hoverColor != hovered {
			panic(fmt.Sprintf("the Native %s %s button hover painted %v", name, mode, hoverColor))
		}
		if mode == "dark" {
			if err := view.Click(name + " action"); err != nil {
				panic(err)
			}
			panel, found := view.Find(name + " dialog")
			if !found {
				panic(name + " dialog was not visible")
			}
			x, y := int(panel.X+12), int(panel.Y+panel.H-6)
			glass := view.Image().RGBAAt(x, y)
			appearance.Set(kit.WithOpaqueOverlays())
			view.Frame()
			fallback := view.Image().RGBAAt(x, y)
			if fallback != darkFallback || fallback == glass {
				panic(fmt.Sprintf("Native %s dialog did not switch to its opaque paint: %v -> %v", name, glass, fallback))
			}
		}
	}
	fmt.Printf("Verified the %s recipe in both modes in the Native consumer\n", name)
}

func pixelContrast(foreground, background color.RGBA) float64 {
	linear := func(channel uint8) float64 {
		component := float64(channel) / 255
		if component <= 0.04045 {
			return component / 12.92
		}
		return math.Pow((component+0.055)/1.055, 2.4)
	}
	luminance := func(pixel color.RGBA) float64 {
		return 0.2126*linear(pixel.R) + 0.7152*linear(pixel.G) + 0.0722*linear(pixel.B) + 0.05
	}
	ink, fill := luminance(foreground), luminance(background)
	return max(ink, fill) / min(ink, fill)
}

func verifyMigratedRecipe() {
	data, err := os.ReadFile("legacy-rail-sample.json")
	if err != nil {
		panic(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	kit, err := recipe.Kit("dark")
	if err != nil {
		panic(err)
	}
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Scope(c).Children(func() {
			kit.Card(c).Label("Migrated card").Style(s.Width(180), s.Height(64)).Children(func() {
				kit.Button(c, controls.ButtonOptions{Label: "Migrated action", Primary: true})
			})
		})
	}, 330, 200)
	card, found := view.Find("Migrated card")
	if !found || view.Image().RGBAAt(int(card.X+card.W-16), int(card.Y+card.H-8)) != (color.RGBA{59, 60, 112, 255}) {
		panic("the migrated card did not receive its custom dark palette")
	}
	button, found := view.Find("Migrated action")
	if !found || button.H != 30 ||
		view.Image().RGBAAt(int(button.X+8), int(button.Y+button.H/2)) != (color.RGBA{51, 100, 136, 255}) {
		panic("the migrated button lost its inherited height or computed legacy color")
	}
	fmt.Println("Verified the migrated legacy palette and base inheritance in the Native consumer")
}

func verifyPlainRecipe() {
	data, err := os.ReadFile("plain.json")
	if err != nil {
		panic(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	kit, err := recipe.Kit("dark")
	if err != nil {
		panic(err)
	}
	open := ui.NewSignal(false)
	appearance := ui.NewSignal(kit)
	view := recipeView(appearance, 330, 200, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Children(func() {
			if c.Theme().FontSize != 14 || c.Theme().Radius != 0 {
				panic("the authored plain type size or radius did not reach the Native scope")
			}
			kit.Card(c).Label("Plain card").Style(s.Width(180), s.Height(55)).Children(func() {
				kit.Button(c, controls.ButtonOptions{Label: "Show plain modal", Primary: true}).OnClick(func() { open.Set(true) })
			})
			kit.Dialog(c, open, "Plain modal", func() { ui.Text("An opaque surface") })
		})
	})
	card, found := view.Find("Plain card")
	if !found || view.Image().RGBAAt(int(card.X+card.W-4), int(card.Y+2)) != (color.RGBA{28, 41, 51, 255}) {
		panic("the plain card's full rectangular edge did not receive its flat fill")
	}
	bounds, found := view.Find("Show plain modal")
	if !found || bounds.H != 30 {
		panic(fmt.Sprintf("the plain button did not use its authored height: %v", bounds))
	}
	appearance.Set(kit.WithCompactControls())
	view.Frame()
	bounds, found = view.Find("Show plain modal")
	if !found || bounds.H != 25 {
		panic(fmt.Sprintf("the plain button did not use its compact height: %v", bounds))
	}
	if err := view.Click("Show plain modal"); err != nil {
		panic(err)
	}
	dialog, found := view.Find("Plain modal")
	if !found || view.Image().RGBAAt(int(dialog.X+12), int(dialog.Y+dialog.H-6)) != (color.RGBA{36, 53, 66, 255}) {
		panic("the plain dialog did not draw its opaque color")
	}
	fmt.Println("Verified flat authored dimensions, density and opaque popup in the Native consumer")
}

func verifyRecipeSurfaces(kit controls.Kit) {
	dialogOpen, menuOpen, contextOpen := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	var chosen []string
	choices := []controls.MenuChoice{
		{ID: "reserved", Label: "Reserved track", Disabled: true},
		{ID: "north", Label: "North track"},
		{ID: "west", Label: "West track", Selected: true},
		{ID: "reports", Label: "Track reports", Children: []controls.MenuChoice{
			{ID: "restricted", Label: "Restricted report", Disabled: true},
			{ID: "summary", Label: "Track summary"},
			{ID: "period", Label: "Choose period", Children: []controls.MenuChoice{
				{ID: "daily", Label: "Daily period"},
				{ID: "weekly", Label: "Weekly period"},
			}},
		}},
	}
	pick := func(id string) { chosen = append(chosen, id) }
	appearance := ui.NewSignal(kit)
	view := recipeView(appearance, 420, 260, func(c *ui.Context, kit controls.Kit) {
		kit.Scope(c).Children(func() {
			kit.Card(c).Label("Signal card").Style(s.Width(180), s.Height(42)).Children(func() {
				ui.Text("Signal report")
			})
			editor := kit.Button(c, controls.ButtonOptions{Label: "Open signal editor"})
			editor.OnClick(func() { dialogOpen.Set(true) })
			kit.ContextMenu(c, editor, contextOpen, choices, pick)
			kit.Dialog(c, dialogOpen, "Signal editor", func() {
				kit.Menu(c, menuOpen, "Track actions", choices, pick)
			})
		})
	})
	read := func(label string) ui.Rect {
		bounds, visible := view.Find(label)
		if !visible {
			panic("could not find Native recipe component " + label)
		}
		return bounds
	}
	click := func(label string) {
		if err := view.Click(label); err != nil {
			panic(err)
		}
	}
	card := read("Signal card")
	if actual := view.Image().RGBAAt(int(card.X+card.W-14), int(card.Y+20)); actual != (color.RGBA{55, 66, 49, 255}) {
		panic(fmt.Sprintf("Native card ignored its generated paint: %v", actual))
	}
	click("Open signal editor")
	dialog := read("Signal editor")
	x, y := int(dialog.X+12), int(dialog.Y+dialog.H-6)
	glass := view.Image().RGBAAt(x, y)
	dialogOpen.Set(false)
	view.Frame()
	appearance.Set(kit.WithOpaqueOverlays())
	view.Frame()
	click("Open signal editor")
	fallback := view.Image().RGBAAt(x, y)
	if fallback != (color.RGBA{52, 43, 34, 255}) || fallback == glass {
		panic(fmt.Sprintf("Native dialog did not switch from glass to opaque paint: %v -> %v", glass, fallback))
	}
	click("Track actions")
	read("North track")
	view.Key(0, ui.KeyEscape)
	if menuOpen.Peek() || !dialogOpen.Peek() || !view.Focused("Track actions") {
		panic("dismissing the Native recipe menu did not return focus inside the dialog")
	}
	click("Track actions")
	click("North track")
	if len(chosen) != 1 || chosen[0] != "north" || menuOpen.Peek() {
		panic("the Native recipe menu did not complete the selected action")
	}
	click("Track actions")
	view.Key(0, ui.KeyEnd)
	view.Key(0, ui.KeyRight)
	if !view.Focused("Track summary") {
		panic("the Native submenu did not skip its disabled first action")
	}
	view.Key(0, ui.KeyEnd)
	view.Key(0, ui.KeyRight)
	if !view.Focused("Daily period") {
		panic("the Native menu did not open the third level")
	}
	view.Key(0, ui.KeyEscape)
	if !view.Focused("Choose period") || view.HasText("Daily period") {
		panic("Escape did not return to the Native parent menu item")
	}
	view.Key(0, ui.KeyLeft)
	if !view.Focused("Track reports") || view.HasText("Choose period") || len(chosen) != 1 {
		panic("Left did not return to the root Native menu")
	}
	view.Key(0, ui.KeyRight)
	view.Key(0, ui.KeyEnd)
	view.Key(0, ui.KeyEnter)
	view.Key(0, ui.KeyEnd)
	view.Key(0, ui.KeyEnter)
	if len(chosen) != 2 || chosen[1] != "weekly" || menuOpen.Peek() || !view.Focused("Track actions") {
		panic("the third-level action did not fire once and restore Native trigger focus")
	}
	view.Key(0, ui.KeyEscape)
	if dialogOpen.Peek() || !view.Focused("Open signal editor") {
		panic("dismissing the Native recipe dialog did not return focus")
	}
	if err := view.RightClick("Open signal editor"); err != nil || !contextOpen.Peek() {
		panic(fmt.Sprintf("the scoped Native context menu did not open on right-click: %v", err))
	}
	reports := read("Track reports")
	view.MoveTo(ui.Point{X: reports.X + reports.W/2, Y: reports.Y + reports.H/2})
	click("Track summary")
	if contextOpen.Peek() || len(chosen) != 3 || chosen[2] != "summary" {
		panic("the scoped context menu did not select its submenu action")
	}
	view.Key(ui.Shift, ui.KeyF10)
	if !contextOpen.Peek() {
		panic("Shift+F10 did not open the scoped Native context menu")
	}
	view.Key(0, ui.KeyEscape)
	if contextOpen.Peek() || !view.Focused("Open signal editor") {
		panic("the Native context menu did not restore focus after Escape")
	}
	fmt.Println("Verified card, dialog fallback, nested menu actions and focus in the Native consumer")
}
