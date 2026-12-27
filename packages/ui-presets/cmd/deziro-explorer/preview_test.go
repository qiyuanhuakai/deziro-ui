// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func TestExamplesUseBoundThemeReads(t *testing.T) {
	p := standard()
	k, err := p.kit()
	if err != nil {
		t.Fatal(err)
	}
	for i := range examples {
		p.demo = &examples[i]
		v := ui.NewTester(func() { p.draw(k) }, float32(p.width), float32(p.height))
		if got := v.Untracked(); len(got) > 0 {
			t.Errorf("%s: unbound reads %v", p.demo.id, got)
		}
		v.Close()
	}
}

func TestAllExamplesAndStates(t *testing.T) {
	for i, d := range examples {
		if find(d.id) != &examples[i] {
			t.Fatalf("duplicate id %s", d.id)
		}
		t.Run(d.id, func(t *testing.T) {
			p := standard()
			p.demo = &examples[i]
			var rest []byte
			for _, state := range strings.Fields("live " + d.variants) {
				p.state = state
				if _, err := parser.ParseFile(token.NewFileSet(), "example.go", "package demo\nfunc show(k dui.Kit){\n"+d.code(state)+"}", parser.AllErrors); err != nil {
					t.Fatal(err)
				}
				frame, err := p.frame()
				if err != nil {
					t.Error(state, err)
					continue
				}
				if frame.Bounds().Dx() != p.width || frame.Bounds().Dy() != p.height {
					t.Fatalf("unexpected %v", frame.Bounds())
				}
				if state == "live" {
					rest = frame.Pix
					continue
				}
				if bytes.Equal(rest, frame.Pix) {
					t.Error("no visual change for", state)
				}
			}
		})
	}
}

func TestPreviewEnvironments(t *testing.T) {
	p := standard()
	for _, theme := range designs {
		for _, mode := range []dui.Mode{dui.Light, dui.Dark} {
			p.preset, p.mode = theme.Value, mode
			if _, err := p.frame(); err != nil {
				t.Fatal(theme, mode, err)
			}
		}
	}
	p.width, p.height, p.scale, p.text = 320, 200, 150, 155
	p.contrast, p.opaque, p.reduced = true, true, true
	if frame, err := p.frame(); err != nil || frame.Bounds().Dx() != 480 || frame.Bounds().Dy() != 300 {
		t.Fatalf("scale or preferences: %v, %v", frame.Bounds(), err)
	}
}

func TestNarrowOutputControls(t *testing.T) {
	p := standard()
	p.preset = "macos"
	kit, err := p.kit()
	if err != nil {
		t.Fatal(err)
	}
	v := ui.NewTesterWith(func() { p.draw(kit) }, 280, 320, ui.TesterOptions{Preferences: ui.Preferences{TextScale: 1.6, HighContrast: true}})
	defer v.Close()
	for _, name := range []string{"Volume", "Mute", "Output gain"} {
		r, ok := v.Find(name)
		if !ok || r.X < 0 || r.X+r.W > 280 || r.Y < 0 || r.Y+r.H > 320 {
			t.Errorf("%q outside the viewport %v", name, r)
		}
	}
}
