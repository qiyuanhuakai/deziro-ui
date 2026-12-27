// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func TestSelectNavigationInShortWindow(t *testing.T) {
	for _, id := range recipes.SkinIDs() {
		for _, mode := range []string{"light", "dark"} {
			t.Run(id+"/"+mode, func(t *testing.T) {
				group := native.Desktop(id, mode, desktop.Options{}, nil)
				current := ui.NewSignal("0")
				choices := make([]patterns.SelectOption, 8)
				for i := range choices {
					choices[i] = patterns.SelectOption{Label: fmt.Sprintf("Choice %d", i), Value: fmt.Sprint(i)}
				}
				v := ui.NewTester(func() { group.Inputs().Select(ui.Current(), current, "Which", choices, false) }, 320, 200)
				if err := v.Click("Which"); err != nil {
					t.Fatal(err)
				}
				v.Advance(time.Second)
				v.Key(0, ui.KeyEnd)
				v.Advance(time.Second)
				last, ok := v.AccessNamed("Choice 7")
				box, _ := v.Find("Choice 7")
				if !ok || !v.Focused("Choice 7") || last.Offscreen || last.Bounds.H < box.H-1 {
					t.Errorf("End should show focused last option, found=%t, focused=%t, bounds=%+v, unclipped=%+v", ok, v.Focused("Choice 7"), last.Bounds, box)
				}
				v.Key(0, ui.KeyEnter)
				if got := current.Peek(); got != "7" {
					t.Fatalf("selected %q", got)
				}
			})
		}
	}
}

func TestScopedZeroKitMatchesExplicit(t *testing.T) {
	for _, id := range recipes.SkinIDs() {
		for _, mode := range []string{"light", "dark"} {
			t.Run(id+"/"+mode, func(t *testing.T) {
				skin, ok := native.Skin(id)
				if !ok {
					t.Fatal(id)
				}
				kit, err := skin.Kit(mode)
				if err != nil {
					t.Fatal(err)
				}
				v := ui.NewTester(func() {
					c := ui.Current()
					kit.Scope(c).Children(func() {
						kit.Button(c, controls.ButtonOptions{Label: "Explicit", Primary: true})
						controls.Kit{}.Button(c, controls.ButtonOptions{Label: "Inherited", Primary: true})
					})
				}, 310, 160)
				a, ok := v.Find("Explicit")
				b, found := v.Find("Inherited")
				if !ok || !found || a.H != b.H {
					t.Fatalf("explicit and inherited heights %v %v", a.H, b.H)
				}
			})
		}
	}
}
func TestLongChoiceLists(t *testing.T) {
	choices := make([]patterns.SelectOption, 10000)
	for i := range choices {
		choices[i] = patterns.SelectOption{Label: fmt.Sprintf("Choice %04d", i), Value: fmt.Sprintf("v%d", i)}
	}
	choices[9999].Disabled = true
	choices[2].Label, choices[4].Label = "Café", "Café"
	for _, id := range recipes.SkinIDs() {
		inputs := native.Desktop(id, "light", desktop.Options{}, nil).Inputs()
		for _, kind := range []string{"single", "multiple", "search"} {
			t.Run(id+"/"+kind, func(t *testing.T) {
				current := ui.NewSignal("v8000")
				multiple := ui.NewSignalFunc([]string{"v5"}, slices.Equal[[]string])
				calls := 0
				v := ui.NewTester(func() {
					c := ui.Current()
					switch kind {
					case "single":
						inputs.Select(c, current, "Which", choices, false)
					case "multiple":
						inputs.MultiSelect(c, multiple, "Which", choices, false)
					case "search":
						inputs.SearchSelect(c, patterns.SearchSelectOptions{Value: current, Label: "Which", Choices: choices, NoMatches: "No matches", OnChange: func(v string) { calls++ }})
					}
				}, 320, 200)
				if err := v.Click("Which"); err != nil {
					t.Fatal(err)
				}
				v.Advance(time.Second)
				if n := len(v.AccessAll()); n > 60 {
					t.Fatalf("mounted %d nodes for small popup", n)
				}
				if kind != "multiple" {
					a, ok := v.AccessNamed("Choice 8000")
					if !ok || a.Offscreen {
						t.Errorf("selected value invisible on open: %+v", a.Bounds)
					}
				}
				if kind == "search" {
					v.Type("cafe")
					v.Advance(time.Second)
					v.Key(0, ui.KeyDown)
					v.Key(0, ui.KeyDown)
					v.Key(0, ui.KeyEnter)
					v.Advance(time.Second)
					if current.Peek() != "v4" || calls != 1 {
						t.Fatalf("duplicate labels committed %q, calls=%d", current.Peek(), calls)
					}
					if err := v.Click("Which"); err != nil {
						t.Fatal(err)
					}
					v.Type("notfound")
					v.Advance(time.Second)
					if !v.HasText("No matches") {
						t.Errorf("no empty state displayed: %v", v.Texts())
					}
					v.Key(0, ui.KeyEscape)
					if current.Peek() != "v4" || calls != 1 {
						t.Fatal("escape committed a search")
					}
					return
				}
				v.Key(0, ui.KeyEnd)
				v.Advance(time.Second)
				a, ok := v.AccessNamed("Choice 9998")
				if !ok || a.Offscreen || !v.Focused("Choice 9998") {
					t.Fatalf("End skipped enabled last row: %+v", a.Bounds)
				}
				v.Key(0, ui.KeyEnter)
				if kind == "single" {
					if current.Peek() != "v9998" {
						t.Fatalf("committed %q", current.Peek())
					}
					return
				}
				if !slices.Equal(multiple.Peek(), []string{"v5", "v9998"}) {
					t.Errorf("selection %v", multiple.Peek())
				}
				v.Key(0, ui.KeyHome)
				v.Key(0, ui.KeySpace)
				v.Key(0, ui.KeyEscape)
				if !slices.Equal(multiple.Peek(), []string{"v0", "v5", "v9998"}) || !v.Focused("Which") {
					t.Errorf("after Home and Escape %v", multiple.Peek())
				}
			})
		}
	}
}
func TestRenderedRecipeInheritance(t *testing.T) {
	for _, id := range recipes.SkinIDs() {
		for _, mode := range []string{"light", "dark"} {
			t.Run(id+"/"+mode, func(t *testing.T) {
				skin, _ := native.Skin(id)
				root, err := skin.Kit(mode)
				if err != nil {
					t.Fatal(err)
				}
				root = root.WithInterfaceFont("Test Family").WithMonospaceFont("Test Code").WithSurfaceOpacity(29).WithCompactControls()
				render := func(k controls.Kit) []byte {
					v := ui.NewTester(func() {
						c := ui.Current()
						root.Scope(c).Style(style.Width(310), style.Gap(6)).Children(func() {
							k.Button(c, controls.ButtonOptions{Label: "Save", Primary: true})
							k.Field(c, ui.NewSignal("terminal"), controls.FieldOptions{Label: "Title", Monospace: true})
							k.SearchField(c, ui.NewSignal("Leaf"), controls.SearchFieldOptions{Label: "Search"})
							k.Slider(ui.NewSignal(30.), controls.SliderOptions{Min: 0, Max: 100, Label: "Scale"})
							k.Card(c).Children(func() { ui.Text("Details") })
						})
					}, 320, 245)
					defer v.Close()
					v.Advance(time.Second)
					return bytes.Clone(v.Image().Pix)
				}
				if !bytes.Equal(render(root), render(controls.Kit{})) {
					t.Fatal("zero kit dropped part of the recipe")
				}
			})
		}
	}
}

func TestRecipeSurvivesNestedScopesAndLateDialog(t *testing.T) {
	makeKit := func(id string) controls.Kit {
		skin, _ := native.Skin(id)
		k, err := skin.Kit("dark")
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	outer := makeKit("liquid-glass").WithMonospaceFont("Outer").WithSurfaceOpacity(42)
	inner := makeKit("folio").WithMonospaceFont("Inner").WithCompactControls().WithOpaqueOverlays()
	var captured, delayed controls.Kit
	open := ui.NewSignal(false)
	var zero controls.Kit
	v := ui.NewTester(func() {
		c := ui.Current()
		outer.Scope(c).Children(func() {
			inner.Scope(c).Children(func() {
				captured = zero.Capture(c)
				zero.Button(c, controls.ButtonOptions{Label: "Open"}).OnClick(func() { open.Set(true) })
				zero.Dialog(c, open, "Details", func() {
					delayed = controls.Current(c)
					zero.Field(c, ui.NewSignal(""), controls.FieldOptions{Label: "Saved"})
				})
			})
			if controls.Current(c).MonospaceFont() != "Outer" {
				t.Error("inner kit escaped")
			}
			zero.WithOpaqueOverlays().Scope(c).Children(func() {
				k := controls.Current(c)
				opacity, ok := k.SurfaceOpacity()
				if k.MonospaceFont() != "Outer" || !k.OpaqueOverlays() || !ok || opacity != 42 {
					t.Error("local override discarded parent preferences")
				}
			})
		})
		if controls.Current(c) != (controls.Kit{}) {
			t.Error("scope leaked to sibling")
		}
	}, 400, 250)
	defer v.Close()
	v.SetPreferences(ui.Preferences{TextScale: 1.25, ReduceMotion: true})
	if err := v.Click("Open"); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
	for name, k := range map[string]controls.Kit{"capture": captured, "dialog": delayed} {
		if k.MonospaceFont() != "Inner" || !k.OpaqueOverlays() {
			t.Errorf("%s lost scope: %q", name, k.MonospaceFont())
		}
	}
	if box, ok := v.Find("Saved"); !ok || box.H > 28 {
		t.Fatalf("child field outside compact scope: %+v", box)
	}
	if err := v.Focus("Saved"); err != nil {
		t.Fatal(err)
	}
	v.SetPreferences(ui.Preferences{TextScale: 1.8, ReduceMotion: true})
	if box, ok := v.Find("Saved"); !ok || box.H < 35 || box.H > 40 || !v.Focused("Saved") {
		t.Fatalf("enlarged compact field lost its density or focus: %+v", box)
	}
	v.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("dialog did not dismiss")
	}
}

func TestCommittedChoiceVisibleOnFirstFrame(t *testing.T) {
	for _, n := range []int{30, 10000} {
		choices := make([]patterns.SelectOption, n)
		for i := range choices {
			choices[i] = patterns.SelectOption{Value: fmt.Sprint(i), Label: fmt.Sprintf("Family %d", i)}
		}
		for _, id := range recipes.SkinIDs() {
			for _, mode := range []string{"light", "dark"} {
				t.Run(fmt.Sprintf("%s/%s/%d", id, mode, n), func(t *testing.T) {
					inputs := native.Desktop(id, mode, desktop.Options{}, nil).Inputs()
					selected := ui.NewSignal(fmt.Sprint(n - 3))
					v := ui.NewTester(func() {
						ui.Column().Style(style.Width(220)).Children(func() {
							inputs.SearchSelect(ui.Current(), patterns.SearchSelectOptions{Label: "Typeface", Value: selected, Choices: choices})
						})
					}, 320, 200)
					defer v.Close()
					v.Key(0, ui.KeyTab)
					v.Key(0, ui.KeyEnter)
					anchor, _ := v.Find("Typeface")
					prev, ok := v.Find(fmt.Sprintf("Family %d", n-4))
					if !ok || prev.H <= 0 || prev.Y < anchor.Y+anchor.H || prev.Y+prev.H > 200 {
						t.Errorf("previous row outside opened panel %v", prev)
					}
					// MyGo exposes native listbox choices as selectable list items.
					visible := false
					name := fmt.Sprintf("Family %d", n-3)
					for _, node := range v.AccessAll() {
						if node.Name == name && node.Selected && !node.Offscreen && node.Bounds.H > 0 && node.Bounds.Y >= anchor.Y+anchor.H {
							visible = true
						}
					}
					if !visible {
						t.Errorf("active choice is outside the accessibility viewport")
					}
					v.Key(0, ui.KeyEnter)
					if selected.Peek() != fmt.Sprint(n-3) {
						t.Fatal("Enter changed selection")
					}
				})
			}
		}
	}
}
