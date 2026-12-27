// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"image"
	"io"
	"os"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

var designs = []dui.Choice{
	{Value: "cove", Label: "Cove"}, {Value: "folio", Label: "Folio"},
	{Value: "macos", Label: "FlatWhite"}, {Value: "liquid-glass", Label: "Liquid Glass"},
	{Value: "scifi", Label: "Sci-Fi"}, {Value: "mica", Label: "Mica"},
	{Value: "acrylic", Label: "Acrylic"}, {Value: "retro", Label: "Retro"},
}

// Keep imports separate from preset IDs, even for renamed packages.
type importedSkin struct {
	name string
	skin desktop.Skin
}

func readTheme(r io.Reader) (*importedSkin, error) {
	pkg, err := native.PackageCompiler().Read(r, paint.Options{})
	if err != nil {
		return nil, err
	}
	return &importedSkin{pkg.Theme.Name, pkg.Skin}, nil
}

func openTheme(file string) (*importedSkin, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readTheme(f)
}

type preview struct {
	demo                      *example
	preset                    string
	custom                    *importedSkin
	mode                      dui.Mode
	state                     string
	width, height             int
	text, scale               int
	contrast, opaque, reduced bool
}

func standard() preview {
	return preview{demo: &examples[0], preset: "cove", mode: dui.Light, state: "live", width: 460, height: 262, text: 100, scale: 100}
}
func (p preview) name() string {
	if p.preset == "imported" && p.custom != nil {
		return p.custom.name
	}
	for _, d := range designs {
		if d.Value == p.preset {
			return d.Label
		}
	}
	return p.preset
}
func (p preview) kit() (dui.Kit, error) {
	if p.demo == nil || !p.demo.supports(p.state) {
		return dui.Kit{}, fmt.Errorf("choose a component and one of its listed states")
	}
	if p.mode != dui.Light && p.mode != dui.Dark {
		return dui.Kit{}, fmt.Errorf("choose light or dark mode")
	}
	if p.width < 220 || p.width > 1440 || p.height < 160 || p.height > 1024 || p.scale < 75 || p.scale > 250 || p.text < 75 || p.text > 200 {
		return dui.Kit{}, fmt.Errorf("preview requires 220–1440 × 160–1024 dip, 75–250%% DPI and 75–200%% text")
	}
	o := dui.Options{Theme: p.preset, Mode: p.mode, Resolve: native.Skin}
	if p.preset == "imported" && p.custom != nil {
		o.Theme = p.custom.name
		return dui.FromSkin(p.custom.skin, o)
	}
	return dui.New(o)
}

func (p preview) needsFrame() bool {
	return p.state != "live" || p.height > 360 || p.width > 460 || p.contrast || p.opaque || p.reduced || p.scale != 100 || p.text != 100
}

// A live preview uses the same view function as the isolated frame below.
func (p preview) draw(kit dui.Kit) {
	c := ui.Current()
	kit.Scope(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Padding(16),
			s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Scroll),
			s.Background(func() s.Color { return kit.Controls().Theme(c).Background })).
			Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(420), s.MinWidth(0), s.Align(s.Center), s.Gap(12), s.NoShrink(true)).
					Children(func() { p.demo.show(dui.Current(), p.state) })
			})
	}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0))
}

// Reproduce real pointer and keyboard dispatch in an isolated MyGo tree.
// This never changes the window's focus, scale or accessibility settings.
func (p preview) frame() (*image.RGBA, error) {
	kit, err := p.kit()
	if err != nil {
		return nil, err
	}
	prefs := ui.Preferences{HighContrast: p.contrast, ReduceMotion: p.reduced, ReduceTransparency: p.opaque, TextScale: float32(p.text) / 100}
	v := ui.NewTesterWith(func() { p.draw(kit) }, float32(p.width), float32(p.height), ui.TesterOptions{
		Preferences: prefs, Dark: p.mode == dui.Dark, ReduceMotion: p.reduced,
	})
	defer v.Close()
	if p.scale != 100 {
		v.SetScale(float32(p.scale) / 100)
	}
	v.Advance(time.Second)
	target := p.demo.target
	switch p.state {
	case "hover":
		err = v.Hover(target)
	case "pressed":
		var rect ui.Rect
		var ok bool
		if rect, ok = v.Find(target); !ok || rect.W <= 0 || rect.H <= 0 {
			return nil, fmt.Errorf("missing %s in %s", target, p.demo.title)
		}
		v.PressButton(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}, 0, 1)
	case "focus":
		// Tab moves to the editable field even when its visible label
		// and its accessibility name are the same.
		for range 8 {
			v.Key(0, ui.KeyTab)
			if v.Focused(target) {
				break
			}
		}
		if !v.Focused(target) {
			err = v.Focus(target)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.demo.title, err)
	}
	if p.state == "focus" {
		v.Advance(100 * time.Millisecond)
	} else {
		v.Advance(time.Second)
	}
	return v.Image(), nil
}
