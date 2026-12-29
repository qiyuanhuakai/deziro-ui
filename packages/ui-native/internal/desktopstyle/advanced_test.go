// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestPublishedCardAndSectionConsumeAdvancedPaint(t *testing.T) {
	r := originalRecipe(t, "cove", nil)
	for _, mode := range []string{"light", "dark"} {
		makeCard := func(q float32, disabled bool) []byte {
			spec := `{"material":"acrylic","typography":{"card":{"size":16,"lineHeight":1.5,"letterSpacing":0.5,"weight":500},"heading":{"size":13}},"layers":[
             {"target":"card","paint":{"type":"radial","center":[0.25,0.25],"stops":[{"at":0,"color":"accent"},{"at":1,"color":"surface"}],"opacity":0.6,"expression":["mix",0.1,0.9,"t"],"animation":{"durationMs":300,"loop":true}}},
             {"target":"section","paint":{"type":"noise","opacity":0.05}},
             {"target":"section","state":"selected","paint":{"type":"stroke","color":"accent","widths":[2,2,2,2]}}
            ]}`
			s, err := CompileSkinWithOptions(r, []byte(spec), nil, paint.Options{Sample: func() (float32, bool) { return q, true }})
			if err != nil {
				t.Fatal(err)
			}
			k, err := FromSkin(s, mode, theme.Select(mode), Options{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			a := k.cardsAppearance()
			if a.Content.Weight != 500 || a.CompactContent.Size != 16 || a.Content.LetterSpacing != .5 || a.Heading.Size != 13 || a.Content.LineHeight != 1.5 || a.Frame.Program == nil || k.formAppearance().Frame.Program == nil {
				t.Fatal("typed paint not used")
			}
			test := ui.NewTester(func() {
				c := ui.Current()
				ui.Column().Style(style.Width(280), style.Gap(8)).Children(func() {
					k.Cards().ItemCard(c, patterns.ContentCardOptions{Heading: "Status", Summary: "Sample", Width: 250}).Style(style.Width(250), style.Height(76))
					k.Form().Section(c, "Preferences", ui.NewSignal(false), nil, func() { ui.Text("Sample") })
				})
			}, 288, 184)
			test.SetDark(mode == "dark")
			test.SetReduceMotion(disabled)
			test.Advance(time.Second)
			return bytes.Clone(test.Image().Pix)
		}
		if bytes.Equal(makeCard(0, false), makeCard(1, false)) || !bytes.Equal(makeCard(0, true), makeCard(1, true)) {
			t.Fatal(mode, "animated paint or system preference not reflected in actual card")
		}
	}
}

func TestRequireAndCapabilityFallback(t *testing.T) {
	r := originalRecipe(t, "folio", nil)
	if err := CheckCapabilities([]string{"contour", "expressions"}); err != nil {
		t.Fatal(err)
	}
	if err := CheckCapabilities([]string{"browser"}); err == nil {
		t.Fatal("unknown required capability")
	}
	for _, bad := range []string{
		`{"material":"blur","typography":{"card":{"letterSpacing":15}}}`,
		`{"material":"blur","requires":["shell"]}`,
		`{"material":"blur","material":"mica"}`,
		`{"material":"blur","typography":{"card":{"families":["../../foo"]}}}`,
	} {
		if _, err := CompileSkin(r, []byte(bad), nil); err == nil {
			t.Error(bad)
		}
	}
	for _, material := range []string{"mica", "acrylic", "liquid-glass", "blur", "opaque"} {
		s, err := CompileSkin(r, []byte(strings.ReplaceAll(`{"material":"_","requires":["gradients"]}`, "_", material)), nil)
		if err != nil {
			t.Fatal(err)
		}
		m, err := s.ResolveMaterial("light", Environment{Acrylic: true, Mica: true, LiquidGlass: true, Blur: true})
		if err != nil || m.Effective != material || m.Status != "supported" {
			t.Fatal(m, err)
		}
		m, err = s.ResolveMaterial("light", Environment{Image: true, ImageBlur: true, ReduceTransparency: true})
		if err != nil || m.Effective != "opaque" || m.Fallback[3] != 255 {
			t.Fatal(m, err)
		}
		if material == "opaque" {
			continue
		}
		imageEffect := "image-blur"
		if material == "liquid-glass" {
			imageEffect = "mygo-glass"
		}
		for want, env := range map[string]Environment{"opaque": {}, imageEffect: {Image: true, ImageBlur: true}, "tint": {Tint: true}} {
			m, err = s.ResolveMaterial("dark", env)
			if err != nil || m.Effective != want {
				t.Fatal(m, err)
			}
		}
	}
}
