// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

// The raw MyGo scope matches the Windows input and Narrator fixture.
// Recipes are captured while building. Retained paint still has to
// follow the local palette and System must keep following the window.
func TestScopedLookupsAndLiveBindings(t *testing.T) {
	for _, mode := range []string{"plain", "fixed", "system"} {
		t.Run(mode, func(t *testing.T) {
			name := ui.NewSignal("")
			dark := ui.NewSignal(false)
			options := dui.Options{Theme: "folio"}
			if mode == "fixed" {
				options.Mode = dui.Light
			}
			kit, err := dui.New(options)
			if err != nil {
				t.Fatal(err)
			}
			var builds int
			child := func() {
				c := ui.Current()
				builds++
				var zero controls.Kit
				zero.Field(c, name, controls.FieldOptions{Label: "Name"})
				zero.Button(c, controls.ButtonOptions{Label: "Open"})
				controls.Current(c).Card(c).Label("Panel")
				if mode == "plain" {
					zero.Slider(ui.NewSignal(65.), controls.SliderOptions{Label: "Gain", Min: 0, Max: 100, Step: 1}).Style(s.Width(s.Fill))
				}
				if mode != "plain" {
					dui.Current().PrimaryButton("Save")
					kit.Button("Cancel")
				}
			}
			view := ui.NewTester(func() {
				if mode == "plain" {
					ui.Themed(func() *ui.Theme {
						if dark.Get() {
							p := ui.DarkTheme()
							p.Accent = s.RGB(248, 100, 110)
							return p
						}
						return ui.LightTheme()
					}).Children(child)
				} else {
					kit.Scope(child)
				}
			}, 340, 260)
			defer view.Close()
			if err := view.Focus("Name"); err != nil {
				t.Fatal(err)
			}
			view.Type("pine")
			// Sample inside the button. The window backdrop outside the scope
			// follows the OS even when the scope itself has a fixed mode.
			sample := func() color.RGBA {
				box, ok := view.Find("Open")
				if !ok || box.W < 20 || box.H < 20 {
					t.Fatalf("Open button: %v", box)
				}
				return view.Image().RGBAAt(int(box.X+8), int(box.Y+box.H/2))
			}
			before := sample()
			if mode == "plain" {
				slider, ok := view.Find("Gain")
				if !ok || slider.W < 40 {
					t.Fatal("missing slider")
				}
				rail := func() color.RGBA { return view.Image().RGBAAt(int(slider.X+slider.W/3), int(slider.Y+slider.H/2)) }
				light := rail()
				dark.Set(true)
				view.Frame()
				if light == rail() {
					t.Error("slider still shows light colors")
				}
			} else {
				view.SetDark(true)
				view.Frame()
			}
			if after := sample(); (after != before) != (mode != "fixed") {
				t.Errorf("button color %v -> %v", before, after)
			}
			if name.Peek() != "pine" || mode != "system" && !view.Focused("Name") {
				t.Errorf("editor state lost")
			}
			if mode == "system" && builds != 2 || mode != "system" && builds != 1 {
				t.Errorf("unexpected builds: %d", builds)
			}
			if got := view.Untracked(); len(got) > 0 {
				t.Errorf("unexpected reads %v", got)
			}
		})
	}
}

func TestLiveSizingAndContrast(t *testing.T) {
	k := testKit(t, "macos", dui.Light)
	selected := ui.NewSignal(2)
	level := ui.NewSignal(65.)
	v := ui.NewTester(func() {
		k.Scope(func() {
			k.Slider(level, controls.SliderOptions{Label: "Gain", Min: 0, Max: 100, Step: 1}).Style(s.Width(s.Fill))
			title := func(i int) string { return fmt.Sprintf("Record %d", i) }
			k.DataTable(dui.Table[int, int]{
				Rows:    dui.Rows[int, int]{Label: "Items", Items: func() []int { return []int{1, 2, 3} }, Key: func(i int) int { return i }, Name: title, Selected: selected},
				Columns: []dui.Column[int]{{Header: ui.TableColumn{Title: "Name"}, Text: title}},
			}).Style(s.Grow(1), s.Width(s.Fill))
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 390, 320)
	defer v.Close()
	if err := v.Focus("Gain"); err != nil {
		t.Fatal(err)
	}
	sample := func() (float32, color.RGBA) {
		t.Helper()
		rect, ok := v.Find("Gain")
		if !ok || rect.W <= 0 {
			t.Fatal("missing slider")
		}
		row, ok := v.Find("Record 2")
		if !ok || row.H <= 0 {
			t.Fatal("missing row")
		}
		return row.H, v.Image().RGBAAt(int(rect.X+rect.W/3), int(rect.Y+rect.H/2))
	}
	height, accent := sample()
	v.SetPreferences(ui.Preferences{TextScale: 2, HighContrast: true})
	v.Frame()
	large, contrast := sample()
	if large <= height || accent == contrast {
		t.Errorf("row height %v -> %v, rail color %v -> %v", height, large, accent, contrast)
	}
	if !v.Focused("Gain") || selected.Peek() != 2 || level.Peek() != 65 {
		t.Error("lost focus, selection or value")
	}
	v.Key(0, ui.KeyRight)
	if level.Peek() != 66 {
		t.Fatal("resized slider ignored input")
	}
	v.SetPreferences(ui.Preferences{})
	v.Frame()
	if x, y := sample(); x != height || y != accent {
		t.Errorf("did not restore %v %v", x, y)
	}
	if reads := v.Untracked(); len(reads) > 0 {
		t.Errorf("unbound window state %v", reads)
	}
}
