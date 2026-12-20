// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native_test

import (
	"bytes"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func TestSkinPresetsReachDesktopControls(t *testing.T) {
	for _, id := range []string{"cove", "folio"} {
		skin, ok := native.Skin(id)
		if !ok {
			t.Fatal("missing skin", id)
		}
		raw, err := recipes.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		recipe, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"light", "dark"} {
			t.Run(id+"/"+mode, func(t *testing.T) {
				kit, err := recipe.Kit(mode)
				if err != nil {
					t.Fatal(err)
				}
				normal, err := skin.Window(mode, true)
				if err != nil {
					t.Fatal(err)
				}
				fallback, err := skin.Window(mode, false)
				if err != nil || fallback.Fill[3] != 255 {
					t.Fatal("window needs an opaque fallback", err)
				}
				toolbar, form := native.Toolbar(id, mode), native.Form(id, mode)
				field, cards := toolbar.Query.Field, native.Cards(id, mode)
				geometry, ok := native.Geometry(id, mode)
				if !ok || geometry.SearchRadius != field.Radius || geometry.CardRadius != cards.Frame.Radius || geometry.ToolSize <= 0 {
					t.Fatal("geometry disagrees with desktop controls")
				}
				if cards.Hover == nil || cards.CompactSelected == nil || cards.Hover.Fill == cards.Selected.Fill {
					t.Fatal("card interaction states missing")
				}
				actions := native.CardActions(id, mode)
				if actions.Ordinary.Selected.Normal.Text != toolbar.Selected.Text || actions.Compact.Selected.Normal.Text != toolbar.Selected.Text {
					t.Fatal("compact or ordinary card actions did not inherit toolbar paint")
				}
				dialog := native.ScrollDialog(id, mode)
				accent, _ := kit.PaletteColor("accent")
				ink, _ := kit.PaletteColor("onAccent")
				if dialog.Submit.Fill != accent || dialog.Submit.Text != ink || dialog.SubmitDisabled.Fill == accent {
					t.Fatal("submit paint did not follow the primary button recipe")
				}
				if id == "cove" {
					if skin.Material() != "blur" || normal.Fill[3] >= 255 || field.Radius*2 != field.Height || field.Height <= 0 ||
						form.Switch.Width <= form.Switch.Height || dialog.Panel.Radius != 19 || dialog.Panel.BackdropBlur == 0 ||
						cards.Frame.CornerRadii == nil || cards.Frame.Gradient == nil {
						t.Fatal("Cove lost its translucent window, capsule, split toggle, dialog or floating card")
					}
					cards.Frame.CornerRadii[0] = 99
					if native.Cards(id, mode).Frame.CornerRadii[0] == 99 {
						t.Fatal("caller mutated a shared card")
					}
				} else {
					if skin.Material() != "opaque" || normal.Fill[3] != 255 || field.Radius != 0 || field.BorderWidths == nil || *field.BorderWidths != [4]float32{0, 0, 2, 0} ||
						form.Switch.Width != form.Switch.Height || form.LeftOn.Caption != "✓" || dialog.Panel.Radius != 5 || dialog.Panel.BackdropBlur != 0 ||
						cards.Selected.BorderWidths == nil || cards.Selected.BorderWidths[3] != 3 {
						t.Fatal("Folio lost its opaque window, underline, checkbox, dialog or ruled card")
					}
					field.BorderWidths[2] = 99
					if native.Toolbar(id, mode).Query.Field.BorderWidths[2] == 99 {
						t.Fatal("caller mutated a shared search field")
					}
				}
			})
		}
	}
}
