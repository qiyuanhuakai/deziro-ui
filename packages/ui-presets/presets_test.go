package presets

import (
	"bytes"
	"encoding/json"
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func TestBuiltinThemeCatalogs(t *testing.T) {
	for _, name := range recipes.IDs() {
		for _, mode := range []string{"light", "dark"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				preset := Select(name, mode)
				if appearance := (theme.Appearance{Mode: mode, Opacity: 1, Tokens: preset.Tokens()}); !appearance.Valid() {
					t.Fatalf("invalid palette: %+v", appearance)
				}
				if skin, ok := native.Skin(name); ok {
					raw, err := recipes.Read(name)
					if err != nil {
						t.Fatal(err)
					}
					compiled, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
					if err != nil {
						t.Fatal(err)
					}
					kit, err := compiled.Kit(mode)
					if err != nil {
						t.Fatal(err)
					}
					if preset.name != name || (skin.Material() == "opaque") != (preset.SurfaceTint() == "") || preset.Tokens().Accent != kit.DesktopTokens(theme.Select(mode)).Accent {
						t.Fatalf("wrong palette or material for %s/%s", name, mode)
					}
				} else {
					t.Fatal("missing native skin")
				}
				if _, legacy := compatibilityCatalog()[name]; !legacy {
					return
				}
				for _, widget := range []string{"select", "filter", "searchInput", "help", "disclosure", "progress", "toast", "confirm", "tag"} {
					style := preset.widgetCatalog()[widget]
					// The disclosure row fills its parent.
					if (widget != "disclosure" && style.Width <= 0) || style.Height <= 0 || style.Opacity <= 0 {
						t.Fatalf("missing geometry for %s: %+v", widget, style)
					}
				}
			})
		}
	}
}

func TestSciFiSelectedSettingCardsKeepTheirGradient(t *testing.T) {
	for _, mode := range []string{"light", "dark"} {
		gradient := Select("scifi", mode).widgetCatalog()["settingsChoiceCardActive"].Gradient
		if gradient == nil || gradient.From[3] == 0 || gradient.To[3] == 0 || gradient.From == gradient.To {
			t.Errorf("Sci-Fi %s selected cards lost their fill gradient: %+v", mode, gradient)
		}
	}
}

func TestBuiltinWindowSurfacesRenderBothModes(t *testing.T) {
	for _, name := range recipes.IDs() {
		data, err := ReadRecipe(name)
		if err != nil {
			t.Fatal(err)
		}
		compiled, err := controls.ReadCompiledTheme(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		var descriptor struct {
			Modes map[string]struct {
				Colors  map[string]string
				Recipes struct {
					Window map[string]struct{ OpaqueFill string }
				}
			}
		}
		if err := json.Unmarshal(data, &descriptor); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"light", "dark"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				kit, err := compiled.Kit(mode)
				if err != nil {
					t.Fatal(err)
				}
				recipe := descriptor.Modes[mode]
				role := recipe.Recipes.Window["default"].OpaqueFill
				if role == "" {
					t.Fatal("a built-in window needs an explicit opaque fallback")
				}
				fallback := style.Hex(recipe.Colors[role])
				view := ui.NewTester(func() {
					c := ui.Current()
					ui.Box().Style(style.Width(128), style.Height(80), style.Background(style.Hex("#a6416e"))).Children(func() {
						kit.WindowSurface(c).Style(style.Width(128), style.Height(80))
					})
				}, 128, 80)
				normal := view.Image()
				if name == "scifi" && normal.RGBAAt(60, 13) == normal.RGBAAt(60, 68) {
					t.Fatal("Sci-Fi window gradient did not render")
				}
				view.SetPreferences(ui.Preferences{ReduceTransparency: true})
				want := color.RGBA{R: fallback.R, G: fallback.G, B: fallback.B, A: 255}
				if got := view.Image().RGBAAt(64, 40); got != want {
					t.Fatalf("opaque fallback rendered %v, want %v", got, want)
				}
			})
		}
	}
}

func TestProgressToastsFollowThemeShadowPolicy(t *testing.T) {
	for name := range palettes {
		wantShadow := name == "retro" || name == "liquid-glass"
		for _, mode := range []string{"light", "dark"} {
			skin := Select(name, mode)
			for _, state := range []string{"progress", "progressDone", "progressError"} {
				hasShadow := len(skin.widgetCatalog()[state].Shadows) > 0
				if hasShadow != wantShadow {
					t.Errorf("%s/%s %s: can draw shadow %v, want %v", name, mode, state, hasShadow, wantShadow)
				}
			}
		}
	}
}

func TestBuiltinPalettesSkipCompatibilityCatalog(t *testing.T) {
	before := compatibilityCatalog
	defer func() { compatibilityCatalog = before }()
	compatibilityCatalog = func() map[string]map[string]map[string]theme.WidgetStyle {
		t.Fatal("palette or native picker requested the CSS widget catalog")
		return nil
	}
	for _, id := range recipes.IDs() {
		for _, mode := range []string{"light", "dark"} {
			p := Select(id, mode)
			_ = p.Tokens()
			_ = p.Picker()
			_ = p.WindowBackground(65)
			_ = p.SystemBackdropBackground(65)
		}
	}
}
