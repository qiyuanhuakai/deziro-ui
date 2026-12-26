// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

// Nothing in the exported pair depends on a registry lookup by its old ID.
func TestRenamedPresetUsesIdenticalPaint(t *testing.T) {
	if _, ok := native.Geometry("unspecified", "light"); ok {
		t.Fatal("unknown parent must not substitute a default")
	}
	if len(recipes.IDs()) != 8 || !reflect.DeepEqual(recipes.IDs(), recipes.SkinIDs()) {
		t.Fatal("each shipped recipe must have an exportable skin")
	}
	for _, id := range recipes.IDs() {
		raw, e := recipes.Read(id)
		if e != nil {
			t.Fatal(e)
		}
		var doc map[string]any
		if e = json.Unmarshal(raw, &doc); e != nil {
			t.Fatal(e)
		}
		doc["id"], doc["name"] = "renamed", "Test"
		for _, m := range doc["modes"].(map[string]any) {
			m.(map[string]any)["id"] = "renamed"
		}
		raw, e = json.Marshal(doc)
		if e != nil {
			t.Fatal(e)
		}
		compiled, e := controls.ReadCompiledTheme(bytes.NewReader(raw))
		if e != nil {
			t.Fatal(e)
		}
		data, e := recipes.ReadSkin(id)
		if e != nil {
			t.Fatal(e)
		}
		changed, e := native.CompileSkin(compiled, data, paint.Options{})
		if e != nil {
			t.Fatal(e)
		}
		compiler := native.PackageCompiler()
		archive, e := compiler.Pack(themefile.Document{Format: "deziro-native-theme", Version: 3, ID: "renamed", Name: "Test", Author: doc["author"].(string), Recipe: raw, Native: data}, nil)
		if e != nil {
			t.Fatal(id, e)
		}
		pkg, e := compiler.Read(bytes.NewReader(archive), paint.Options{})
		if e != nil {
			t.Fatal(id, e)
		}
		original, ok := native.Skin(id)
		if !ok || changed.Material() != original.Material() {
			t.Fatal(id, "lost material")
		}
		for _, mode := range []string{"light", "dark"} {
			t.Run(id+"/"+mode, func(t *testing.T) {
				look := func(s desktop.Skin) []any {
					a, err := s.Appearance(mode)
					if err != nil {
						t.Fatal(err)
					}
					composited, err := s.Window(mode, true)
					if err != nil {
						t.Fatal(err)
					}
					fallback, err := s.Window(mode, false)
					if err != nil || fallback.Fill[3] != 255 {
						t.Fatal("opaque fallback required", err)
					}
					return []any{composited, fallback, a.Cards(), a.Form(), a.Inputs(), a.Characters(), a.CardActions(), a.ScrollDialog(), a.Dialog(), a.Toolbar(), a.Viewer(), a.TagSuggestions(), a.ContextMenu(), a.Feedback(), a.SearchTools(), a.FloatingPanel()}
				}
				before, after, reopened := look(original), look(changed), look(pkg.Skin)
				for i, item := range before {
					if !reflect.DeepEqual(item, after[i]) || !reflect.DeepEqual(item, reopened[i]) {
						t.Errorf("changed paint for %T", item)
					}
				}
			})
		}
	}
}

// An application can mix just the controls with an unrelated palette,
// change individual variants and use an independent window material.
func TestExplicitControlSetWithoutThemeIdentity(t *testing.T) {
	raw, err := recipes.Read("folio")
	if err != nil {
		t.Fatal(err)
	}
	palette, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range []struct{ value, base string }{{"mist", "mica"}, {"frost", "acrylic"}, {"relief", "retro"}, {"plain", "macos"}, {"prism", "liquid-glass"}} {
		spec := []byte(`{"material":"blur","density":"compact","controls":{"set":"` + set.value + `","search":"capsule"}}`)
		actual, err := native.CompileSkin(palette, spec, paint.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if actual.Material() != "blur" {
			t.Fatal("control set changed the window material")
		}
		for _, mode := range []string{"light", "dark"} {
			a, err := actual.Appearance(mode)
			if err != nil {
				t.Fatal(err)
			}
			reference := native.Form(set.base, mode)
			field := a.Toolbar().Query.Field
			if !reflect.DeepEqual(a.Form().Track, reference.Track) || field.Radius != field.Height/2 {
				t.Fatalf("%s/%s controls did not compose", set.value, mode)
			}
		}
	}
	if _, err = native.CompileSkin(palette, []byte(`{"material":"blur","extends":"folio"}`), paint.Options{}); err == nil {
		t.Fatal("accepted a non-geometry parent")
	}
}
