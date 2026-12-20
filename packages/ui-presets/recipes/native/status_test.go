// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
package native

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
)

func TestStatusPairsAndPortableDesktop(t *testing.T) {
	luminance := func(color string) float64 {
		if len(color) != 7 || color[0] != '#' {
			t.Fatal("expected opaque color", color)
		}
		var l float64
		for i, w := range []float64{.2126, .7152, .0722} {
			b, e := strconv.ParseUint(color[1+2*i:3+2*i], 16, 8)
			if e != nil {
				t.Fatal(e)
			}
			c := float64(b) / 255
			if c <= .04045 {
				c /= 12.92
			} else {
				c = math.Pow((c+.055)/1.055, 2.4)
			}
			l += w * c
		}
		return l
	}
	for _, id := range recipes.IDs() {
		raw, err := recipes.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		recipe, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"light", "dark"} {
			k, err := recipe.Kit(mode)
			if err != nil {
				t.Fatal(err)
			}
			s := Form(id, mode).Status
			indicator := "#34c759"
			if _, native := Skin(id); native {
				role, ok := k.PaletteColor("success")
				if !ok {
					t.Fatal("missing success role")
				}
				indicator = fmt.Sprintf("#%02x%02x%02x", role[0], role[1], role[2])
			}
			if s != k.StatusAppearance() || s.PositiveIndicator != indicator {
				t.Fatalf("%s/%s status roles differ: %+v", id, mode, s)
			}
			for _, pair := range [][2]string{{s.PositiveText, s.PositiveBackground}, {s.NeutralText, s.NeutralBackground}} {
				a, b := luminance(pair[0]), luminance(pair[1])
				if ratio := (max(a, b) + .05) / (min(a, b) + .05); ratio < 4.5 {
					t.Fatalf("%s/%s %v contrast %.3f", id, mode, pair, ratio)
				}
			}
			d := desktop.FromRecipe(k, theme.Select(mode), desktop.Options{}, nil)
			if d.Form() == nil || d.Inputs() == nil || d.Toolbar() == nil || d.Characters() == nil || d.Dialogs() == nil || d.Cards() == nil {
				t.Fatal("missing desktop pattern", id, mode)
			}
		}
	}
}
