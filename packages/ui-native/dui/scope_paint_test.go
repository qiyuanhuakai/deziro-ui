// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// Compare settled frames from the same renderer, not platform-specific
// golden screenshots. Keeping editors mounted must not freeze their paint.
func TestSystemPaintMatchesFixedMode(t *testing.T) {
	for _, id := range []string{"cove", "folio", "macos", "liquid-glass", "scifi"} {
		t.Run(id, func(t *testing.T) {
			render := func(mode dui.Mode) *ui.Tester {
				k := testKit(t, id, mode)
				return ui.NewTester(func() {
					k.Scope(func() {
						kit := dui.Current()
						choices := []dui.Choice{{Value: "oak", Label: "Oak"}}
						k.TextField(ui.NewSignal("abc"), "Field")
						kit.Button("Button")
						k.PrimaryButton("Submit")
						k.SearchField(ui.NewSignal("oak"), "Search")
						kit.Card().Label("Card").Style(s.Width(s.Fill), s.Height(30))
						inputs := k.Desktop().Inputs()
						inputs.TextField(ui.Current(), ui.NewSignal("ab"), "Desktop field")
						inputs.NumberField(ui.Current(), ui.NewSignal("30"), "Desktop number")
						inputs.TextArea(ui.Current(), ui.NewSignal("ab"), "Desktop area").Style(s.Height(54))
						inputs.Slider(ui.NewSignal(0.5), 0, 1, 0.1, "Desktop gain").Style(s.Width(s.Fill))
						inputs.Button(ui.Current(), controls.CommandOptions{Label: "Desktop button"})
						kit.Checkbox(ui.NewSignal(false), "Checkbox")
						kit.Switch(ui.NewSignal(true), "Switch")
						k.Select(ui.NewSignal("oak"), "Select", choices)
						kit.SearchSelect(patterns.SearchSelectOptions{Value: ui.NewSignal("oak"), Label: "Filter", Choices: choices})
						kit.Slider(ui.NewSignal(0.5), controls.SliderOptions{Label: "Gain", Min: 0, Max: 1, Step: 0.1}).Style(s.Width(s.Fill))
					}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(4))
				}, 320, 740)
			}
			live := render(dui.System)
			defer live.Close()
			for _, mode := range []dui.Mode{dui.Dark, dui.Light} {
				fixed := render(mode)
				live.SetDark(mode == dui.Dark)
				fixed.SetDark(mode == dui.Dark)
				live.Advance(time.Second)
				fixed.Advance(time.Second)
				got, want := live.Image(), fixed.Image()
				for _, label := range []string{"Field", "Button", "Submit", "Search", "Card", "Checkbox", "Switch", "Select", "Filter", "Gain", "Desktop field", "Desktop number", "Desktop area", "Desktop gain", "Desktop button"} {
					r, ok := fixed.Find(label)
					if !ok || r.H < 1 || r.W < 1 {
						t.Fatalf("missing %s: %v", label, r)
					}
					if actual, ok := live.Find(label); !ok || actual != r {
						t.Errorf("%s %s bounds changed: %v, want %v", mode, label, actual, r)
					}
					rect := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H)).Intersect(want.Bounds())
					if rect.Empty() {
						t.Fatalf("off-screen control %s: %v", label, r)
					}
					for y := rect.Min.Y; y < rect.Max.Y; y++ {
						a, b := want.PixOffset(rect.Min.X, y), want.PixOffset(rect.Max.X, y)
						if !bytes.Equal(got.Pix[a:b], want.Pix[a:b]) {
							t.Errorf("%s %s did not adopt its fixed palette (row %d)", mode, label, y)
							break
						}
					}
				}
				fixed.Close()
			}
			if u := live.Untracked(); len(u) > 0 {
				t.Errorf("untracked: %v", u)
			}
		})
	}
}
