// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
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
		changed, e := desktop.CompileSkin(compiled, data, nil)
		if e != nil {
			t.Fatal(e)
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
				before, after := look(original), look(changed)
				for i, item := range before {
					if !reflect.DeepEqual(item, after[i]) {
						t.Errorf("changed paint for %T", item)
					}
				}
			})
		}
	}
}
