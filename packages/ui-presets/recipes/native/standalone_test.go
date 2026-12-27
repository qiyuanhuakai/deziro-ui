// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
	presets "github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

// Compare real controls rendered by the two public standalone entry points to
// the independently maintained desktop reference. No shared screenshot or
// installed font is needed: every image is produced by the same test renderer.
func TestStandaloneDesktopSettings(t *testing.T) {
	for _, id := range []string{"macos", "liquid-glass", "scifi"} {
		data, err := themes.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		compiled, err := controls.ReadCompiledTheme(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		descriptor := `{"material":"opaque","density":"compact"}`
		if id == "liquid-glass" {
			descriptor = `{"material":"liquid-glass","density":"compact"}`
		}
		if id == "scifi" {
			skinJSON, err := themes.ReadSkin(id)
			if err != nil {
				t.Fatal(err)
			}
			descriptor = string(skinJSON)
		}
		skin, err := desktop.CompileSkin(compiled, []byte(descriptor), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"light", "dark"} {
			levels := []int{100}
			if id == "liquid-glass" {
				levels = []int{0, 25, 50, 65, 92, 100}
			}
			for _, opacity := range levels {
				t.Run(fmt.Sprintf("%s/%s/%d", id, mode, opacity), func(t *testing.T) {
					kit, err := compiled.Kit(mode)
					if err != nil {
						t.Fatal(err)
					}
					base := theme.Select(mode)
					options := desktop.Options{}
					if id == "liquid-glass" {
						options.Opacity = &opacity
						kit = kit.WithSurfaceOpacity(opacity)
					}
					original := native.Desktop(id, mode, options, nil)
					// FromRecipe also works when the percentage is supplied only on the kit.
					direct := desktop.FromRecipe(kit, base, desktop.Options{}, nil)
					layered, err := desktop.FromSkin(skin, mode, base, options, nil)
					if err != nil {
						t.Fatal(err)
					}
					expected := settingsProbe(t, original, kit, id, mode, opacity, true)
					for _, test := range []struct {
						name   string
						styles desktop.Styles
					}{{"recipe", direct}, {"skin", layered}} {
						name, styles := test.name, test.styles
						actual := settingsProbe(t, styles, kit, id, mode, opacity, false)
						for i, frame := range actual {
							if !bytes.Equal(expected[i].Pix, frame.Pix) {
								diff := image.Rectangle{}
								for y := range frame.Rect.Dy() {
									for x := range frame.Rect.Dx() {
										if frame.RGBAAt(x, y) != expected[i].RGBAAt(x, y) {
											diff = diff.Union(image.Rect(x, y, x+1, y+1))
										}
									}
								}
								prefix := fmt.Sprintf("%s-%s-%d-%d", id, mode, opacity, i)
								saveProbe(t, prefix+"-reference", expected[i])
								saveProbe(t, prefix+"-"+name, frame)
								t.Errorf("%s frame %d diverged from desktop at %v", name, i, diff)
							}
						}
					}
				})
			}
		}
	}
}

func saveProbe(t *testing.T, name string, frame *image.RGBA) {
	t.Helper()
	dir := os.Getenv("DEZIRO_PROBE_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Error(err)
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Error(err)
		return
	}
	defer f.Close()
	if err := png.Encode(f, frame); err != nil {
		t.Error(err)
	}
}

func settingsProbe(t *testing.T, group desktop.Styles, kit controls.Kit, id, mode string, opacity int, reference bool) []*image.RGBA {
	t.Helper()
	on := ui.NewSignal(true)
	percent := ui.NewSignal(float64(opacity))
	choice := ui.NewSignal("two")
	choices := []controls.RadioOption{{Value: "one", Label: "First"}, {Value: "two", Label: "Second"}}
	toolbar, form, inputs := group.Toolbar(), group.Form(), group.Inputs()
	view := ui.NewTester(func() {
		c := ui.Current()
		palette := kit.Theme(c)
		color := palette.Background
		if id == "liquid-glass" {
			color = color.Alpha(float32(opacity) / 100)
		}
		if reference {
			preset := presets.Select(id, mode)
			palette = theme.Window(preset.Tokens(), mode == "dark")
			color = preset.WindowBackground(opacity)
		}
		// Keep the host clear color separate from the translucent window
		// tint. Drawing an opaque root behind the glass would mask alpha.
		canvas := *palette
		canvas.Background = style.Transparent
		c.SetTheme(&canvas)
		ui.Themed(ui.NewSignal(palette)).Style(style.Width(342), style.Height(614), style.Gap(6), style.Padding(8), style.Background(color)).Children(func() {
			ui.Row().Style(style.Gap(6)).Children(func() {
				toolbar.IconButton(c, controls.Glyph("ChevronLeft"), "Back", false, false)
				toolbar.IconButton(c, controls.Glyph("Pin"), "Pin", true, false)
				ui.Text("Settings 65%")
			})
			form.Choices(c, "Sections", choice.Get, choices, true, nil, choice.Set)
			form.Section(c, "Appearance", nil, nil, func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
					form.Label(c, "Language")
					inputs.Select(c, ui.NewSignal("en"), "Language", []patterns.SelectOption{{Label: "English", Value: "en"}}, false)
					inputs.Slider(percent, 0, 100, 1, "Opacity")
					form.ToggleField(c, patterns.FormRowOptions{}, on, "Blur", "Help", "", nil)
					form.Choices(c, "Layout", choice.Get, choices, false, nil, choice.Set)
					inputs.NumberField(c, ui.NewSignal("30"), "Timeout")
					form.Shortcuts("windows").Binding(c, patterns.ShortcutBindingOptions{Label: "Open", Value: func() string { return "Ctrl+Alt+V" }})
					form.Command(c, controls.Glyph("RefreshCw"), "Check updates", false)
				})
			})
			cards := group.Cards()
			cards.ItemCard(c, patterns.ContentCardOptions{Width: 310, Heading: "Source", Detail: "12:03", Summary: "Example card"}).Style(style.Width(310), style.Height(68))
			cards.ItemCard(c, patterns.ContentCardOptions{Width: 310, Compact: true, Selected: true, Summary: "Small card"}).Style(style.Width(310), style.Height(36))
		})
	}, 342, 614)
	defer view.Close()
	view.SetDark(mode == "dark")
	var frames []*image.RGBA
	snapshot := func() {
		view.Advance(time.Second)
		im := view.Image()
		copied := *im
		copied.Pix = bytes.Clone(im.Pix)
		frames = append(frames, &copied)
	}
	snapshot()
	if id == "scifi" && os.Getenv("DEZIRO_PROBE_DIR") != "" {
		for _, label := range []string{"Open", "Check updates", "12:03", "Source", "Example card", "Small card"} {
			if b, ok := view.Find(label); ok {
				t.Logf("%s reference=%v %s bounds %v", mode, reference, label, b)
			}
		}
	}
	if _, ok := view.Find("Check updates"); !ok {
		t.Fatal("settings probe missing actions")
	}
	if err := view.Hover("Back"); err != nil {
		t.Fatal(err)
	}
	choice.Set("one")
	on.Set(false)
	snapshot()
	if err := view.Hover("Check updates"); err != nil {
		t.Fatal(err)
	}
	snapshot()
	if err := view.Hover("Example card"); err != nil {
		t.Fatal(err)
	}
	snapshot()
	return frames
}
