// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

const dial = "community.audio.knob"

func partSource(t *testing.T, id string, patch func(map[string]any)) []byte {
	t.Helper()
	data, err := themes.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	var src map[string]any
	if err := json.Unmarshal(data, &src); err != nil {
		t.Fatal(err)
	}
	for _, mode := range src["modes"].(map[string]any) {
		recipes := mode.(map[string]any)["recipes"].(map[string]any)
		patch(recipes)
	}
	data, err = json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestScopedPartsDoNotReplaceDesktopDesign(t *testing.T) {
	for _, id := range themes.IDs() {
		data := partSource(t, id, func(recipes map[string]any) {
			recipes[dial] = map[string]any{
				"default":  map[string]any{"size": 48, "radius": 6, "text": "text"},
				"selected": map[string]any{"fill": "selected"},
				"hover":    map[string]any{"fill": "surface"},
				"pressed":  map[string]any{"fill": "accent"},
				"focus":    map[string]any{"border": "focus"},
				"invalid":  map[string]any{"border": "danger"},
				"disabled": map[string]any{"text": "muted"},
			}
		})
		compiled, err := controls.ReadCompiledTheme(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"light", "dark"} {
			k, err := compiled.Kit(mode)
			if err != nil {
				t.Fatal(err)
			}
			if got, m := k.DesktopPreset(); got != id || m != mode {
				t.Fatalf("lost %s/%s desktop style %s/%s", id, mode, got, m)
			}
			c := func(role string) s.Color {
				v, ok := k.PaletteColor(role)
				if !ok {
					t.Fatal(role)
				}
				return s.RGBA(v[0], v[1], v[2], float32(v[3])/255)
			}
			base := controls.PartStyle{Fill: s.RGB(1, 2, 3), Size: 42, Border: s.RGB(4, 5, 6)}
			state := controls.PartState{Selected: true, Hovered: true, Pressed: true, Focused: true}
			p := k.Part(dial, base, state)
			if p.Size != 48 || p.Radius != 6 || p.Fill != c("accent") || p.Text != c("text") || p.Border != c("focus") {
				t.Fatal(id, mode, p)
			}
			state.Disabled = true
			p = k.Part(dial, base, state)
			if p.Text != c("muted") || p.Fill != c("selected") || p.Border != base.Border {
				t.Fatalf("disabled did not suppress pointer/focus %v", p)
			}
			state.Invalid = true
			if k.Part(dial, base, state).Border != c("danger") {
				t.Fatal("invalid")
			}
			for _, key := range []string{"card", "button", dial + ".missing"} {
				if k.Part(key, base, state) != base {
					t.Fatal("accidentally used", key)
				}
			}
		}
	}
}

func TestPartRejectsMalformedCompiledInput(t *testing.T) {
	paint := map[string]any{"text": "accent"}
	valid := map[string]any{"default": paint}
	for i, patch := range []func(map[string]any){
		func(r map[string]any) { r["custom.knob"] = valid },
		func(r map[string]any) { r["A.b.c"] = valid },
		func(r map[string]any) { r[dial] = map[string]any{"hover": paint} },
		func(r map[string]any) {
			r[dial] = map[string]any{"default": paint, "focus": map[string]any{"size": 12}}
		},
		func(r map[string]any) { r[dial] = map[string]any{"default": map[string]any{"size": 65}} },
		func(r map[string]any) {
			r[dial] = map[string]any{"default": map[string]any{"shadow": map[string]any{"color": "accent", "x": 1, "y": 2, "blur": 1}}}
		},
		func(r map[string]any) { r["button"] = map[string]any{"default": paint, "focus": paint} },
		func(r map[string]any) { r["card"] = map[string]any{"default": map[string]any{"size": 50}} },
		func(r map[string]any) {
			for n := range 65 {
				r[fmt.Sprint(dial, n)] = valid
			}
		},
	} {
		if _, err := controls.ReadCompiledTheme(bytes.NewReader(partSource(t, "folio", patch))); err == nil {
			t.Errorf("accepted malformed part %d", i)
		}
	}
}
