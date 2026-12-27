// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func testKit(t *testing.T, id string, mode dui.Mode) dui.Kit {
	t.Helper()
	kit, err := dui.New(dui.Options{Theme: id, Mode: mode, Host: desktop.Options{MonospaceFont: "Demo Code"}})
	if err != nil {
		t.Fatal(err)
	}
	return kit
}

func TestScopesSwitchAndRestore(t *testing.T) {
	outer, inner := testKit(t, "cove", dui.System), testKit(t, "folio", dui.Light)
	name := ui.NewSignal("")
	open := ui.NewSignal(false)
	mode := dui.System
	builds := 0
	v := ui.NewTester(func() {
		outer.Scope(func() {
			builds++
			k := dui.Current()
			ui.Watch(k.Mode, func(v, _ dui.Mode) { mode = v })
			if k.Name() != "cove" || k.Controls().MonospaceFont() != "Demo Code" {
				t.Fatal("wrong parent")
			}
			if m := k.Material(desktop.Environment{Blur: true}); m.Requested != "blur" {
				t.Errorf("missing material %+v", m)
			}
			k.TextField(name, "Name")
			inner.Scope(func() {
				a := dui.Current()
				if a.Name() != "folio" || a.Mode() != dui.Light || a.Controls().OpaqueOverlays() == false {
					t.Fatal("lost inner scope")
				}
				a.Button("Open").OnClick(func() { open.Set(true) })
				a.Dialog(open, "Dialog", func() {
					if dui.Current().Name() != "folio" {
						t.Error("wrong popup owner")
					}
					dui.Current().PrimaryButton("Close").OnClick(func() { open.Set(false) })
				})
			})
			if dui.Current().Name() != "cove" {
				t.Fatal("scope did not restore")
			}
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
		if dui.Current().Name() != "" {
			t.Fatal("leaked local theme")
		}
	}, 420, 320)
	defer v.Close()
	if err := v.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	v.Type("Oak")
	v.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1.1})
	if builds != 1 || !v.Focused("Name") {
		t.Fatalf("preferences remounted editors: %d", builds)
	}
	v.SetDark(true)
	if mode != dui.Dark || builds != 1 || !v.Focused("Name") || name.Peek() != "Oak" {
		t.Fatalf("system theme failed %q %d %q", mode, builds, name.Peek())
	}
	if err := v.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if err := v.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() {
		t.Fatal("dialog stayed open")
	}
}

func TestNewAndPlainContext(t *testing.T) {
	if _, err := dui.New(dui.Options{Theme: "missing"}); err == nil {
		t.Fatal("unknown theme")
	}
	if _, err := dui.New(dui.Options{Mode: "night"}); err == nil {
		t.Fatal("unknown mode")
	}
	if _, err := dui.FromSkin(desktop.Skin{}, dui.Options{}); err == nil {
		t.Fatal("empty skin")
	}
	for _, id := range themes.SkinIDs() {
		k := testKit(t, id, dui.Dark)
		if _, ok := k.Skin(); !ok || k.Name() != id {
			t.Fatal(id)
		}
		v := ui.NewTester(func() {
			k.Controls().Scope(ui.Current()).Children(func() {
				fallback := dui.Current()
				if _, ok := fallback.Skin(); ok || fallback.Mode() != dui.Dark {
					t.Fatal("recipe scope")
				}
				fallback.Button("Save")
				fallback.Select(ui.NewSignal("x"), "Type", []dui.Choice{{Value: "x", Label: "First"}})
			})
		}, 360, 180)
		if _, ok := v.Find("Save"); !ok {
			t.Fatal("missing")
		}
		v.Close()
	}
}
