// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func clickExample(t *testing.T, v *ui.Tester, name string) {
	t.Helper()
	if err := v.Click(name); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
}

func TestExplorerFlow(t *testing.T) {
	x := newExplorer(standard())
	v := ui.NewTester(x.build, 1216, 836)
	defer v.Close()
	clickExample(t, v, "Dark")
	if x.mode.Peek() != "dark" {
		t.Fatal("mode")
	}
	clickExample(t, v, "Button")
	if x.current.Peek().id != "button" {
		t.Fatal("did not select button")
	}
	clickExample(t, v, "Save changes")
	if !v.HasText("Saved 1 times") {
		t.Error("not live")
	}
	clickExample(t, v, "Copy code")
	if !strings.Contains(v.Clipboard(), "controls.ButtonOptions") {
		t.Fatalf("bad snippet %s", v.Clipboard())
	}
	clickExample(t, v, "High contrast")
	if !x.contrast.Peek() || !v.HasText("Snapshot") {
		t.Fatal("missing snapshot")
	}
	clickExample(t, v, "Reset preview")
	if x.contrast.Peek() || !v.HasText("Live") {
		t.Fatal("cannot return to live interaction")
	}
	if err := v.Focus("Find component"); err != nil {
		t.Fatal(err)
	}
	v.Type("property")
	v.Key(0, ui.KeyEnter)
	if x.current.Peek().id != "grid" || !v.HasText("Shoreline") {
		t.Fatalf("search selected %s", x.current.Peek().id)
	}
	clickExample(t, v, "Clear search")
	if x.query.Peek() != "" {
		t.Fatal("search clear")
	}
	clickExample(t, v, "Button")
	clickExample(t, v, "Theme")
	v.Key(0, ui.KeyEnd)
	v.Key(0, ui.KeyEnter)
	v.Advance(time.Second)
	if x.preset.Peek() != "retro" {
		t.Fatal("theme selector", x.preset.Peek())
	}
	clickExample(t, v, "State")
	v.Key(0, ui.KeyEnd)
	v.Key(0, ui.KeyEnter)
	v.Advance(time.Second)
	if x.state.Peek() != "invalid" || !v.HasText("Snapshot") {
		t.Fatal("state selector", x.state.Peek())
	}
}

func TestExplorerNarrowLayout(t *testing.T) {
	x := newExplorer(standard())
	v := ui.NewTester(x.build, 390, 610)
	defer v.Close()
	clickExample(t, v, "Components")
	if !x.list.Peek() {
		t.Fatal("catalog not open")
	}
	clickExample(t, v, "Button")
	if x.list.Peek() || x.current.Peek().id != "button" {
		t.Fatal("selection")
	}
	clickExample(t, v, "Inspector")
	if !x.drawer.Peek() {
		t.Fatal("inspector not open")
	}
	clickExample(t, v, "Dark")
	v.Key(0, ui.KeyEscape)
	v.Advance(time.Second)
	if x.drawer.Peek() || x.mode.Peek() != "dark" {
		t.Fatal("dark mode")
	}
	v.Resize(1160, 820)
	v.Advance(time.Second)
	if a, ok := v.Find("Save changes"); !ok || a.W <= 0 || a.X < 216 || a.X+a.W > 902 {
		t.Fatalf("width after resize %v", a)
	}
}

func TestExplorerOpenTheme(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "demo.dezirotheme")
	data, err := themes.Read("folio")
	if err != nil {
		t.Fatal(err)
	}
	skin, err := themes.ReadSkin("folio")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := native.PackageCompiler().Pack(themefile.Document{
		Format: "deziro-native-theme", Version: 3, ID: "cove", Name: "My folio", Author: "Example", Recipe: data, Native: skin,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	x := newExplorer(standard())
	x.pick = func() (string, error) { return file, nil }
	v := ui.NewTester(x.build, 1200, 800)
	defer v.Close()
	clickExample(t, v, "Open theme")
	if x.custom.Peek() == nil || x.preset.Peek() != "imported" || !v.HasText("My folio") {
		t.Fatal("invalid import", x.issue.Peek())
	}
	last := x.custom.Peek()
	if err = os.WriteFile(file, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	clickExample(t, v, "Open theme")
	if x.custom.Peek() != last || x.issue.Peek() == "" || !v.HasText("My folio") {
		t.Error("bad input replaced design or no error")
	}
	clickExample(t, v, "Dismiss")
	x.pick = func() (string, error) { return "", nil }
	clickExample(t, v, "Open theme")
	if x.issue.Peek() != "" || x.custom.Peek() != last {
		t.Error("cancel did not preserve view")
	}
}

func TestExplorerRejectsUnboundedFrame(t *testing.T) {
	for i, edit := range []func(*preview){
		func(p *preview) { p.scale = 3000 }, func(p *preview) { p.height = 0 }, func(p *preview) { p.width = 99999 },
		func(p *preview) { p.demo = nil }, func(p *preview) { p.state = "x" }, func(p *preview) { p.preset = "missing" },
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			p := standard()
			edit(&p)
			if _, err := p.frame(); err == nil {
				t.Fatal("accepted invalid frame")
			}
		})
	}
}
