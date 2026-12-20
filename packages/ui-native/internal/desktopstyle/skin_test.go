// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"bytes"
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func TestIndependentSkinGeometryAndFeedback(t *testing.T) {
	data, err := themes.Read("scifi")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"light", "dark"} {
		bind := func(raw string) Styles {
			t.Helper()
			skin, err := CompileSkin(recipe, []byte(raw), func(id, mode string) (Geometry, bool) {
				return Geometry{ToolSize: 36, ToolRadius: 7, SearchHeight: 42, SearchRadius: 9, TabHeight: 30, CardRadius: 11}, id == "blueprint"
			})
			if err != nil {
				t.Fatal(err)
			}
			styles, err := FromSkin(skin, mode, theme.Select(mode), Options{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			return styles
		}
		card := func(k Styles) theme.CardAppearance {
			a := theme.CardAppearance{Frame: k.widget("historyCard"), Compact: k.widget("historyCardCompact")}
			k.styleCards(&a)
			return a
		}
		round := bind(`{"material":"blur","extends":"blueprint","density":"relaxed","transitionMs":154,
            "controls":{"toggle":"split","toolbar":"circle","tabs":"pill","search":"capsule","cards":"floating"},
            "layers":[{"target":"card","paint":{"type":"corners","radii":[12,12,12,4]}},
            {"target":"toolbar","state":"hover","paint":{"type":"shadow","x":0,"y":1,"blur":3,"color":"focus","inset":true}}]}`)
		flat := bind(`{"material":"opaque","density":"compact","transitionMs":0,
            "controls":{"toggle":"check","toolbar":"bare","tabs":"line","search":"underline","cards":"ruled"}}`)
		parent := bind(`{"material":"opaque","extends":"blueprint"}`)
		var a, b, c theme.ToolbarAppearance
		round.styleToolbar(&a)
		flat.styleToolbar(&b)
		parent.styleToolbar(&c)
		if c.Button.Width != 36 || c.Button.Radius != 7 || c.Query.Field.Height != 42 || c.Query.Field.Radius != 9 || card(parent).Frame.Radius != 11 {
			t.Fatal("explicit parent geometry ignored")
		}
		if a.Button.Width != 38 || a.Button.Radius*2 != a.Button.Height || b.Button.Radius != 0 || b.Button.Fill[3] != 0 ||
			a.Query.Field.Radius*2 != a.Query.Field.Height || b.Query.Field.BorderWidths == nil || (*b.Query.Field.BorderWidths)[2] != 1 ||
			a.Filter.Radius*2 != a.Filter.Height || b.SelectedFilter.BorderWidths == nil || (*b.SelectedFilter.BorderWidths)[2] != 2 {
			t.Fatalf("toolbar or search geometry ignored for %s", mode)
		}
		if a.Selected.Text != round.color("onAccent") || a.Selected.Fill != round.color("accent") {
			t.Fatal("circle button lost onAccent")
		}
		if len(a.Hover.Shadows) == 0 || !a.Hover.Shadows[len(a.Hover.Shadows)-1].Inset || a.Hover.Shadows[len(a.Hover.Shadows)-1].Color != round.color("focus") {
			t.Fatal("interaction shadow ignored")
		}
		var split, check theme.FormAppearance
		round.styleForm(&split)
		flat.styleForm(&check)
		if split.Switch.Width <= split.Switch.Height || check.Switch.Width != check.Switch.Height || check.LeftOn.Caption != "✓" || split.Thumb.Left >= split.ThumbOn.Left {
			t.Fatal("toggle shapes aliased")
		}
		if round.tokens.TransitionMs != 154 || flat.tokens.TransitionMs != 0 || split.Heading.Height <= check.Heading.Height {
			t.Fatal("density or motion ignored")
		}
		rounded, ruled := card(round), card(flat)
		for _, w := range []theme.WidgetStyle{rounded.Frame, rounded.Compact, *rounded.CompactPressed, *rounded.Hover, rounded.Selected} {
			if w.CornerRadii == nil || *w.CornerRadii != [4]float32{12, 12, 12, 4} {
				t.Fatal("asymmetric corners missing")
			}
		}
		if ruled.Frame.BorderWidths == nil || *ruled.Frame.BorderWidths != [4]float32{0, 0, 1, 0} || ruled.Marker.Fill != flat.color("accent") {
			t.Fatal("rule or pin ignored")
		}
		// An application's modification to a returned copy cannot alter another binding.
		(*rounded.Frame.CornerRadii)[0] = 0
		if (*card(round).Frame.CornerRadii)[0] != 12 {
			t.Fatal("mutable layer data leaked into compiled skin")
		}
	}
}
