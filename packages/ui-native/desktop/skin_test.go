// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktop_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func sample(t *testing.T) controls.CompiledTheme {
	t.Helper()
	data, err := themes.Read("macos")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Modes map[string]struct{ Colors map[string]string }
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	for name, mode := range doc.Modes {
		mode.Colors["edgeInk"] = "#B31368"
		if name == "light" {
			mode.Colors["onlyInLight"] = "#123456"
		}
		mode.Colors["surfaceTint"] = "#8CD8F878"
		mode.Colors["paper"] = "#D6EAF0"
		view := object["modes"].(map[string]any)[name].(map[string]any)
		view["colors"] = mode.Colors
		view["recipes"] = map[string]any{
			"window": map[string]any{"default": map[string]any{"fill": "surfaceTint", "opaqueFill": "paper", "backdropBlur": 12}},
			"card":   map[string]any{"default": map[string]any{"gradient": map[string]any{"from": "paper", "to": "surface", "angle": 150}}, "hover": map[string]any{"fill": "edgeInk"}},
		}
	}
	data, err = json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return compiled
}

func TestSkinValidatesBothPalettesAndBoundedLayers(t *testing.T) {
	recipe := sample(t)
	invalid := []string{
		`{"material":"opaque","layers":[{"target":"toolbar","paint":{"type":"chamfer","size":7,"color":"accent"}}]}`,
		`{}`, `{"material":"unknown"}`, `{"material":"blur","extends":"unavailable"}`,
		`{"material":"blur","controls":{"toggle":"javascript"}}`,
		`{"material":"blur","controls":{"run":"test"}}`, `{"material":"blur","transitionMs":501}`,
		`{"material":"blur"}{}`, `{"material":"blur","density":"tiny"}`,
		`{"material":"opaque","layers":[{"target":"search","state":"pressed","paint":{"type":"corners","radii":[0,0,0,0]}}]}`,
	}
	for _, paint := range []string{
		`{"type":"stroke","color":"onlyInLight","widths":[0,1,0,0]}`,
		`{"type":"chamfer","color":"accent","size":17}`,
		`{"type":"chamfer","color":"accent","size":0}`,
		`{"type":"chamfer","color":"onlyInLight","size":8}`,
		`{"type":"corners","radii":[0,0,0,65]}`, `{"type":"corners","radii":[0,0,0]}`,
		`{"type":"stroke","widths":[5,0,0,0],"color":"accent"}`,
		`{"type":"shadow","x":0,"y":0,"blur":33,"color":"text"}`,
		`{"type":"shadow","y":0,"blur":12,"color":"text"}`,
		`{"type":"image","url":"local"}`,
	} {
		invalid = append(invalid, fmt.Sprintf(`{"material":"blur","layers":[{"target":"card","paint":%s}]}`, paint))
	}
	shadow := `{"target":"tab","paint":{"type":"shadow","x":0,"y":0,"blur":2,"color":"text"}}`
	invalid = append(invalid, `{"material":"blur","layers":[`+strings.Repeat(shadow+",", 4)+shadow+`]}`)
	for _, data := range invalid {
		if _, err := desktop.CompileSkin(recipe, []byte(data), nil); err == nil {
			t.Errorf("invalid skin accepted: %s", data)
		}
	}
	skin, err := desktop.CompileSkin(recipe, []byte(`{"material":"blur","extends":"tiny"}`), func(id, mode string) (desktop.Geometry, bool) {
		return desktop.Geometry{SearchHeight: 32}, id == "tiny"
	})
	if err != nil || skin.Material() != "blur" {
		t.Fatal(err)
	}
	if _, err := desktop.FromSkin(skin, "other", theme.Select("light"), desktop.Options{}, nil); err == nil {
		t.Fatal("invalid mode accepted")
	}
}

func TestSkinMaterialFallbackAndAccessibility(t *testing.T) {
	recipe := sample(t)
	for _, mat := range []string{"opaque", "blur", "liquid-glass", "mica"} {
		skin, err := desktop.CompileSkin(recipe, []byte(fmt.Sprintf(`{"material":%q}`, mat)), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, system := range []bool{true, false} {
			surface, err := skin.Window("light", system)
			if err != nil {
				t.Fatal(err)
			}
			active := system && mat != "opaque"
			if (surface.Fill[3] < 255) != active || (surface.BackdropBlur > 0) != active {
				t.Fatalf("material mismatch: %s/%v", mat, system)
			}
			m, err := skin.Backdrop("light", system)
			if err != nil {
				t.Fatal(err)
			}
			m.Opacity = 0
			view := ui.NewTester(func() {
				ui.Box().Style(style.Width(96), style.Height(96), style.Background(style.Hex("#112233"))).Children(func() {
					ui.Box().Style(style.Width(64), style.Height(64)).Material(m)
				})
			}, 96, 96)
			paper := color.RGBA{214, 234, 240, 255}
			if got := view.Image().RGBAAt(20, 20); (got == paper) == active {
				t.Fatalf("opacity affected wrong surface: %s/%v %v", mat, system, got)
			}
			view.SetPreferences(ui.Preferences{ReduceTransparency: true})
			view.Frame()
			if got := view.Image().RGBAAt(20, 20); got != paper {
				t.Fatalf("material did not respect reduced transparency: %v", got)
			}
		}
	}
}

func TestBlurDiffusesArtworkOnlyInsideTheRoundedSurface(t *testing.T) {
	skin, err := desktop.CompileSkin(sample(t), []byte(`{"material":"blur"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	paint, err := skin.Backdrop("light", false)
	if err != nil {
		t.Fatal(err)
	}
	// An opacity of zero removes the wash, leaving only the filtered image.
	paint.Opacity, paint.OverImage = 0, true
	view := ui.NewTester(func() {
		ui.Row().Style(style.Width(160), style.Height(96), style.Gap(0)).Children(func() {
			for _, fill := range []style.Color{style.RGB(0, 0, 0), style.RGB(255, 255, 255)} {
				ui.Box().Style(style.Width(80), style.Height(96), style.Background(fill))
			}
			ui.Box().Style(style.Position(style.Absolute), style.Left(8), style.Top(8),
				style.Width(144), style.Height(80), style.Radius(16)).Material(paint)
		})
	}, 160, 96)
	frame := view.Image()
	left, right := frame.RGBAAt(75, 48), frame.RGBAAt(84, 48)
	if left.R < 10 || right.R > 245 || left.R >= right.R || left.A != 255 || right.A != 255 {
		t.Fatalf("expected a smooth transition over the artwork, got %v / %v", left, right)
	}
	if frame.RGBAAt(79, 3).R != 0 || frame.RGBAAt(80, 3).R != 255 {
		t.Fatal("the material changed pixels outside its bounds")
	}
	view.SetPreferences(ui.Preferences{ReduceTransparency: true})
	view.Frame()
	frame = view.Image()
	if frame.RGBAAt(80, 48) != (color.RGBA{214, 234, 240, 255}) {
		t.Fatal("reduced transparency did not select the opaque recipe")
	}
	if frame.RGBAAt(9, 9).R != 0 || frame.RGBAAt(150, 9).R != 255 ||
		frame.RGBAAt(9, 86).R != 0 || frame.RGBAAt(150, 86).R != 255 {
		t.Fatal("the opaque fallback extended beyond one of the four corners")
	}
	view.SetPreferences(ui.Preferences{HighContrast: true})
	view.Frame()
	if view.Image().RGBAAt(80, 48) != (color.RGBA{255, 255, 255, 255}) {
		t.Fatal("high contrast did not disable diffusion")
	}
}

func TestBackdropMaterialFuncComparesLiveCopies(t *testing.T) {
	skin, err := desktop.CompileSkin(sample(t), []byte(`{"material":"blur"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	base, err := skin.Backdrop("light", false)
	if err != nil {
		t.Fatal(err)
	}
	original := base
	opacity := ui.NewSignal(65)
	artwork := ui.NewSignal(false)
	view := ui.NewTester(func() {
		ui.Box().Style(style.Width(64), style.Height(64), style.Background(style.Hex("#112233"))).Children(func() {
			ui.Box().Style(style.Width(64), style.Height(64)).MaterialFunc(func() ui.Material {
				current := base
				current.Opacity, current.OverImage = opacity.Get(), artwork.Get()
				return current
			})
		})
	}, 64, 64)
	pixel := func() color.RGBA {
		view.Frame()
		return view.Image().RGBAAt(32, 32)
	}
	fallback := pixel()
	artwork.Set(true)
	tinted := pixel()
	opacity.Set(39)
	if got := pixel(); tinted == fallback || got == tinted {
		t.Fatalf("surface did not repaint: fallback %v, 65%% %v, 39%% %v", fallback, tinted, got)
	}
	artwork.Set(false)
	if got := pixel(); got != fallback || base != original {
		t.Fatalf("restoring the fallback changed the base material: %v", got)
	}
}

func TestSkinRendersIndependentControlsAndCardStates(t *testing.T) {
	recipe := sample(t)
	for _, toggle := range []string{"check", "split", "switch"} {
		raw := fmt.Sprintf(`{"material":"opaque","transitionMs":0,"controls":{"toggle":%q,"cards":"ruled","search":"underline","toolbar":"bare","tabs":"line"},"layers":[
          {"target":"card","state":"selected","paint":{"type":"stroke","color":"edgeInk","widths":[0,0,0,4]}},
          {"target":"card","paint":{"type":"stroke","color":"border","widths":[0,0,1,0]}}
        ]}`, toggle)
		skin, err := desktop.CompileSkin(recipe, []byte(raw), nil)
		if err != nil {
			t.Fatal(err)
		}
		styles, err := desktop.FromSkin(skin, "light", theme.Select("light"), desktop.Options{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		on := ui.NewSignal(false)
		view := ui.NewTester(func() {
			c := ui.Current()
			ui.Column().Style(style.Width(320), style.Gap(12)).Children(func() {
				styles.Form().Toggle(c, on, "Remember")
				for _, compact := range []bool{false, true} {
					label := "Detailed"
					if compact {
						label = "Compact"
					}
					styles.Cards().ItemCard(c, patterns.ContentCardOptions{Width: 300, Summary: label, Compact: compact, Selected: true}).Style(style.Width(300), style.Height(50))
				}
				styles.Cards().ItemCard(c, patterns.ContentCardOptions{Width: 300, Summary: "Hover me"}).Style(style.Width(300), style.Height(50))
			})
		}, 320, 280)
		normal := append([]byte(nil), view.Image().Pix...)
		if err := view.Click("Remember"); err != nil || !on.Peek() {
			t.Fatalf("toggle %s is not operable: %v", toggle, err)
		}
		view.Advance(time.Second)
		if bytes.Equal(normal, view.Image().Pix) {
			t.Fatalf("toggle %s has no visible feedback", toggle)
		}
		ink := color.RGBA{179, 19, 104, 255}
		for _, label := range []string{"Detailed", "Compact"} {
			r, ok := view.Find(label)
			if !ok {
				t.Fatal(label)
			}
			img := view.Image()
			found := false
			for x := 0; x < 24; x++ {
				if img.RGBAAt(x, int(r.Center().Y)) == ink {
					found = true
				}
			}
			if !found {
				t.Fatalf("selected stroke missing on %s: %v", label, r)
			}
		}
		if err := view.Hover("Hover me"); err != nil {
			t.Fatal(err)
		}
		view.Advance(time.Second)
		r, _ := view.Find("Hover me")
		if got := view.Image().RGBAAt(220, int(r.Center().Y)); got != ink {
			t.Fatalf("hover fill = %v", got)
		}
	}
}
func TestGlassArtworkUsesMyGoAndRespectsPreferences(t *testing.T) {
	skin, err := desktop.CompileSkin(sample(t), []byte(`{"material":"liquid-glass"}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := skin.Backdrop("light", false)
	if err != nil {
		t.Fatal(err)
	}
	m.OverImage = true
	opacity := ui.NewSignal(0)
	v := ui.NewTester(func() {
		ui.Row().Style(style.Width(160), style.Height(96), style.Background(style.Hex("#204870"))).Children(func() {
			ui.Box().Style(style.Width(144), style.Height(80), style.Radius(14)).MaterialFunc(func() ui.Material {
				copy := m
				copy.Opacity = opacity.Get()
				return copy
			})
		})
	}, 160, 96)
	clear := v.Image().RGBAAt(48, 40)
	opacity.Set(65)
	v.Frame()
	frame := v.Image()
	if frame.RGBAAt(48, 40) == clear || frame.RGBAAt(0, 0) != clear || frame.RGBAAt(72, 0) == frame.RGBAAt(72, 40) {
		t.Fatal("expected a lit, rounded MyGo lens within the pane")
	}
	v.SetPreferences(ui.Preferences{ReduceTransparency: true})
	v.Frame()
	if v.Image().RGBAAt(48, 40) != (color.RGBA{214, 234, 240, 255}) {
		t.Fatal("opaque fallback missing")
	}
}
