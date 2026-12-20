// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package presets

import (
	"bytes"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/csscompat"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	nativerecipes "github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func TestBuiltinNumberFieldPreservesPaintAndCommitBehavior(t *testing.T) {
	const label = "Idle timeout"
	for _, name := range []string{"retro", "mica", "acrylic", "liquid-glass", "macos", "scifi"} {
		for _, mode := range []string{"light", "dark"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				preset := Select(name, mode)
				transition := time.Duration(preset.Tokens().TransitionMs) * time.Millisecond
				opacity, readOnly := ui.NewSignal(65), ui.NewSignal(false)
				var legacyCommits, scopedCommits []string
				render := func(scoped bool, commits *[]string) *ui.Tester {
					value := ui.NewSignal("30")
					return ui.NewTester(func() {
						c := ui.Current()
						palette := preset.Tokens()
						palette.FontFamilies = []string{"sans-serif"}
						c.SetTheme(theme.Window(palette, mode == "dark"))
						commit := func(text string) { *commits = append(*commits, text) }
						ui.Column().Style(style.Padding(12)).Children(func() {
							if scoped {
								controls.CommitNumberField(c, value, controls.NumberFieldOptions{
									Label: label, Appearance: nativerecipes.NumberField(name, mode),
									InterfaceFont: "sans-serif", SurfaceOpacity: opacity.Get,
								}, readOnly.Get, commit).Style(style.Width(112))
							} else {
								inputs := preset.CSSStyles(csscompat.Options{InterfaceFont: "sans-serif", SurfaceOpacity: opacity.Get}).Inputs()
								controls.BindFieldCommit(c, inputs.NumberField(c, value, label), value, readOnly.Get, commit).Style(style.Width(112))
							}
							ui.Button("Next")
						})
					}, 236, 96)
				}
				legacy, scoped := render(false, &legacyCommits), render(true, &scopedCommits)
				check := func(state, value string, focused, locked bool) {
					t.Helper()
					legacy.Advance(transition)
					scoped.Advance(transition)
					want, ok := legacy.AccessByRole(ui.RoleTextField, label)
					got, exists := scoped.AccessByRole(ui.RoleTextField, label)
					if !ok || !exists || !reflect.DeepEqual(want, got) || got.Offscreen ||
						got.Value != value || got.Focused != focused || got.ReadOnly != locked {
						t.Fatalf("%s accessibility differs: scoped %+v, compatibility %+v", state, got, want)
					}
					if !bytes.Equal(legacy.Image().Pix, scoped.Image().Pix) {
						t.Fatalf("%s pixels differ", state)
					}
				}
				click := func(label string) {
					t.Helper()
					for _, view := range []*ui.Tester{legacy, scoped} {
						if err := view.Click(label); err != nil {
							t.Fatal(err)
						}
					}
				}

				check("resting", "30", false, false)
				click(label)
				check("focused", "30", true, false)
				opacity.Set(25)
				check("live opacity", "30", true, false)
				for _, view := range []*ui.Tester{legacy, scoped} {
					view.Type("60")
					view.Key(0, ui.KeyEnter)
				}
				click("Next")
				check("submitted and blurred", "60", false, false)
				readOnly.Set(true)
				click(label)
				for _, view := range []*ui.Tester{legacy, scoped} {
					view.Type("99")
					view.Key(0, ui.KeyEnter)
				}
				check("read-only", "60", true, true)
				if !slices.Equal(legacyCommits, []string{"60"}) || !slices.Equal(scopedCommits, legacyCommits) {
					t.Fatalf("Enter followed by blur must commit once: scoped %v, compatibility %v", scopedCommits, legacyCommits)
				}
			})
		}
	}
}
