// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls_test

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func TestPaintCardSwitchesFromGradientToSolidStates(t *testing.T) {
	raw, err := themes.Read("cove")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	kit, err := recipe.Kit("light")
	if err != nil {
		t.Fatal(err)
	}
	selected := ui.NewSignal(false)
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Scope(c).Children(func() {
			card := ui.ButtonBase().Label("Preview").Style(style.Width(130), style.Height(72))
			kit.PaintCard(c, card, selected.Get, true).OnClick(func() { selected.Set(true) })
			ui.ButtonBase().Label("Next").Style(style.Width(130), style.Height(28))
		})
	}, 190, 130)
	r, found := view.Find("Preview")
	if !found {
		t.Fatal("missing card")
	}
	mid := int(r.Y + r.H/2)
	left, right := int(r.X)+24, int(r.X+r.W)-24
	img := view.Image()
	if img.RGBAAt(left, mid) == img.RGBAAt(right, mid) {
		t.Fatal("resting card lost its gradient")
	}
	check := func(role string) {
		t.Helper()
		want, ok := kit.PaletteColor(role)
		img := view.Image()
		for _, x := range []int{left, right} {
			p := img.RGBAAt(x, mid)
			if !ok || [4]uint8{p.R, p.G, p.B, p.A} != want {
				t.Fatalf("%s card at %d = %v, want %v", role, x, p, want)
			}
		}
	}
	if err := view.Hover("Preview"); err != nil {
		t.Fatal(err)
	}
	check("hover")
	view.Press(r.Center(), 0)
	check("down")
	view.Release(r.Center())
	if err := view.Hover("Next"); err != nil {
		t.Fatal(err)
	}
	check("selected")
}
