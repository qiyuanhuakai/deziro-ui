// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/egoist/mygo/plugins/glass"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func originalRecipe(t *testing.T, id string, edit func(map[string]any)) controls.CompiledTheme {
	t.Helper()
	data, err := themes.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err = json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	// Simulate a previously embedded recipe whose metadata and key order
	// differ from this checkout. These fields do not change any paint.
	doc["license"] = "MIT"
	doc["name"] = "Local name"
	doc["revision"] = "previous"
	if edit != nil {
		edit(doc)
	}
	data, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return recipe
}

func TestOriginalRecipeIsLocalAndOverridesRemainAuthoritative(t *testing.T) {
	for _, id := range []string{"macos", "liquid-glass"} {
		original := originalRecipe(t, id, nil)
		mine := originalRecipe(t, id, func(doc map[string]any) {
			light := doc["modes"].(map[string]any)["light"].(map[string]any)
			light["colors"].(map[string]any)["accent"] = "#dc4781"
			light["tokens"].(map[string]any)["accent"] = "#dc4781"
		})
		for _, mode := range []string{"light", "dark"} {
			kit, err := original.Kit(mode)
			if err != nil {
				t.Fatal(err)
			}
			custom, err := mine.Kit(mode)
			if err != nil {
				t.Fatal(err)
			}
			if family, m := kit.DesktopPreset(); family != id || m != mode {
				t.Fatal("original design not resolved", id, mode)
			}
			if family, _ := custom.DesktopPreset(); family != "" {
				t.Fatal("custom paint replaced by built-in defaults")
			}
			if value, _ := custom.PaletteColor("accent"); mode == "light" && value != [4]uint8{220, 71, 129, 255} {
				t.Fatal(value)
			}
			d := FromRecipe(kit, theme.Select(mode), Options{InterfaceFont: "Test Family"})
			f := d.formAppearance()
			if f.Segment.BorderWidth != 0 || f.SelectedSegment.Weight == 0 || f.Body.Padding[1] != 14 || f.Heading.Font != "Test Family" || f.Frame.Radius != 14 {
				t.Fatalf("%s %s lost desktop geometry, font or segment paint", id, mode)
			}
			if id == "liquid-glass" && (f.SelectedSegment.Text != [4]uint8{255, 255, 255, 255} || f.Segments.Fill[3] >= 80) {
				t.Fatalf("glass segment lost its text and translucent rail")
			}
			if d.inputsAppearance().SliderThumb.Width != 18 || d.toolbarAppearance().Button.Width != 32 || d.cardsAppearance().Frame.Radius != 12 {
				t.Fatal("desktop controls lost their local sizing")
			}
			f.ThumbOn.Shadows[0].Color[0] ^= 255
			if d.formAppearance().ThumbOn.Shadows[0].Color == f.ThumbOn.Shadows[0].Color {
				t.Fatal("appearance mutated a sibling scope")
			}
			derived := FromRecipe(custom, theme.Select(mode), Options{})
			surface, _ := custom.PaletteColor("surface")
			border, _ := custom.PaletteColor("border")
			if panel := derived.formAppearance().Frame; panel.Fill != surface || panel.Border != border {
				t.Fatal("desktop fallback flattened the original RGBA roles")
			}
			if derived.design != nil {
				t.Fatal("same-ID customization treated as original")
			}
		}
	}
}

func TestOriginalOpaquePanelsKeepTheirDesign(t *testing.T) {
	for _, id := range []string{"macos", "liquid-glass"} {
		recipe := originalRecipe(t, id, nil)
		styles := func(material, mode string) Appearance {
			t.Helper()
			skin, err := CompileSkin(recipe, []byte(`{"material":"`+material+`"}`), nil)
			if err != nil {
				t.Fatal(err)
			}
			a, err := skin.Appearance(mode)
			if err != nil {
				t.Fatal(err)
			}
			return a
		}
		panels := func(a Appearance) []theme.WidgetStyle {
			return []theme.WidgetStyle{
				a.Dialog().Confirmation, a.Dialog().Editor, a.ScrollDialog().Panel,
				a.Inputs().Menu, a.ContextMenu().Root.Panel, a.ContextMenu().Submenu.Panel, a.TagSuggestions().Panel,
			}
		}
		for _, mode := range []string{"light", "dark"} {
			transparent, solid := styles("blur", mode), styles("opaque", mode)
			normal, opaque := panels(transparent), panels(solid)
			for i, panel := range opaque {
				component := "menu"
				if i < 3 {
					component = "dialog"
				}
				preference := transparent.styles.recipe.DesktopOverlay(component, normal[i], true)
				if !reflect.DeepEqual(preference, panel) || panel.Fill[3] != 255 || panel.Gradient != nil || panel.FillRange != nil || panel.BackdropBlur != 0 || panel.BackdropBlurOpacity != nil {
					t.Fatalf("%s %s overlay %d retained translucent material or changed desktop geometry", id, mode, i)
				}
				if normal[i].Radius != panel.Radius || normal[i].Padding != panel.Padding || !reflect.DeepEqual(normal[i].Shadows, panel.Shadows) {
					t.Fatalf("%s %s opaque overlay %d lost its design", id, mode, i)
				}
			}
			if !reflect.DeepEqual(transparent.Dialog().ConfirmationTitle, solid.Dialog().ConfirmationTitle) || !reflect.DeepEqual(transparent.ScrollDialog().Submit, solid.ScrollDialog().Submit) {
				t.Fatalf("%s %s material changed type or command paint", id, mode)
			}
		}
	}
}

func TestNativeDescriptorIsAutomatic(t *testing.T) {
	for _, id := range themes.SkinIDs() {
		recipe := originalRecipe(t, id, nil)
		raw, err := themes.ReadSkin(id)
		if err != nil {
			t.Fatal(err)
		}
		skin, err := CompileSkin(recipe, raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"light", "dark"} {
			kit, err := recipe.Kit(mode)
			if err != nil {
				t.Fatal(err)
			}
			base := theme.Select(mode)
			host := Options{InterfaceFont: "Local font"}
			auto := FromRecipe(kit, base, host)
			explicit, err := FromSkin(skin, mode, base, host, nil)
			if err != nil {
				t.Fatal(err)
			}
			if auto.skin == nil || !reflect.DeepEqual(auto.formAppearance(), explicit.formAppearance()) ||
				!reflect.DeepEqual(auto.toolbarAppearance(), explicit.toolbarAppearance()) ||
				!reflect.DeepEqual(auto.cardsAppearance(), explicit.cardsAppearance()) ||
				!reflect.DeepEqual(auto.charactersAppearance(), explicit.charactersAppearance()) {
				t.Fatalf("%s %s requires manual descriptor binding", id, mode)
			}
			replacement, err := CompileSkin(recipe, []byte(`{"material":"blur","controls":{"toggle":"switch"}}`), nil)
			if err != nil {
				t.Fatal(err)
			}
			changed, err := FromSkin(replacement, mode, base, host, nil)
			if err != nil || changed.skin.spec.Controls.Toggle != "switch" || changed.recipe.OpaqueOverlays() {
				t.Fatalf("explicit skin must take precedence: %v", err)
			}
		}
	}
}

func TestOriginalRecipeSkinOverridesAndOpacity(t *testing.T) {
	recipe := originalRecipe(t, "liquid-glass", nil)
	opacity := 17
	fixed := 95
	for _, mode := range []string{"light", "dark"} {
		kit, err := recipe.Kit(mode)
		if err != nil {
			t.Fatal(err)
		}
		kit = kit.WithSurfaceOpacity(46)
		opts := Options{Opacity: &fixed, SurfaceOpacity: func() int { return opacity }}
		d := FromRecipe(kit, theme.Select(mode), opts)
		value := d.desktopOpacity()
		if value() == fixed {
			t.Fatal("fixed opacity took precedence over a signal")
		}
		w := d.formAppearance().Frame
		var previous uint8
		for opacity = 0; opacity <= 100; opacity++ {
			fill := widgetpaint.MaterialColor(w.Fill, w.FillRange, value())
			if opacity == 0 && fill[3] != 0 || opacity == 100 && fill != w.FillRange.Full || fill[3] < previous || opacity == 65 && fill != w.Fill {
				t.Fatalf("%s glass tint at %d is %v", mode, opacity, fill)
			}
			previous = fill[3]
		}
		if FromRecipe(kit, theme.Select(mode), Options{}).desktopOpacity()() != 46 ||
			FromRecipe(kit, theme.Select(mode), Options{Opacity: &fixed}).desktopOpacity()() != 95 {
			t.Fatal("fixed host and kit opacity precedence")
		}
		skin, err := CompileSkin(recipe, []byte(`{"material":"blur","controls":{"toggle":"check","tabs":"line","cards":"ruled","search":"underline","toolbar":"bare"},"layers":[{"target":"card","state":"hover","paint":{"type":"corners","radii":[1,2,3,4]}}]}`), nil)
		if err != nil {
			t.Fatal(err)
		}
		styles, err := FromSkin(skin, mode, theme.Select(mode), Options{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		f, c, tb := styles.formAppearance(), styles.cardsAppearance(), styles.toolbarAppearance()
		if f.Switch.Width != 24 || f.Segments.BorderWidth != 0 || f.Frame.Radius != 0 || c.Frame.Radius != 0 || c.Hover.CornerRadii == nil || *c.Hover.CornerRadii != [4]float32{1, 2, 3, 4} || tb.Query.Field.FillRange != nil || tb.Button.FillRange != nil || tb.Button.Fill[3] != 0 {
			t.Fatal("explicit native skin settings or layers were replaced by original defaults")
		}
		if d.formAppearance().Switch.Width != 38 || d.cardsAppearance().Hover.CornerRadii != nil {
			t.Fatal("skin leaked into direct consumer")
		}
	}
}
func TestPrismUsesMyGoGlass(t *testing.T) {
	skin, err := CompileSkin(originalRecipe(t, "liquid-glass", nil), []byte(`{"material":"liquid-glass","controls":{"set":"prism"}}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"light", "dark"} {
		a, err := skin.Appearance(mode)
		if err != nil {
			t.Fatal(err)
		}
		for i, w := range []theme.WidgetStyle{a.Cards().Frame, a.Cards().Compact, a.Form().Frame, a.Toolbar().Frame, a.Dialog().Confirmation, a.ScrollDialog().Panel, a.Inputs().Menu, a.ContextMenu().Root.Panel} {
			if _, ok := widgetpaint.Material(w).(glass.Glass); !ok || w.BackdropBlur != 0 {
				t.Fatalf("%s surface %d not a MyGo lens", mode, i)
			}
		}
		panel := a.styles.recipe.DesktopOverlay("menu", a.Inputs().Menu, true)
		if widgetpaint.Material(panel) != nil || panel.Fill[3] != 255 {
			t.Fatal("opaque popup retained glass")
		}
		w := a.Toolbar().Frame
		opacity := 0
		w = w.WithMaterialOpacity(func() int { return opacity })
		clear := widgetpaint.Material(w).(glass.Glass)
		opacity = 100
		if clear.Tint.A >= widgetpaint.Material(w).(glass.Glass).Tint.A {
			t.Fatal("live opacity did not update the glass tint")
		}
		transparent := true
		bound, err := FromSkin(skin, mode, theme.Select(mode), Options{TransparentCanvas: func() bool { return transparent }}, nil)
		if err != nil {
			t.Fatal(err)
		}
		form, cards := bound.formAppearance(), bound.cardsAppearance()
		for _, face := range []theme.WidgetStyle{form.Frame, form.ExpandedFrame, bound.toolbarAppearance().Frame, cards.Frame, cards.Compact, cards.Selected} {
			for _, transparent = range []bool{true, false, true} {
				material := widgetpaint.Material(face)
				if _, lens := material.(glass.Glass); material == nil || lens == transparent {
					t.Fatalf("%s: transparent=%t got %T", mode, transparent, material)
				}
			}
		}
		if _, ok := widgetpaint.Material(a.Form().Frame).(glass.Glass); !ok {
			t.Fatal("sampling policy leaked to another window")
		}
	}
}
