// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktop

import (
	"bytes"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestGlassRimTracksLocalPointer(t *testing.T) {
	opacity := ui.NewSignal(65)
	v := ui.NewTester(func() {
		panel := ui.Column().Style(style.Width(180), style.Height(100), style.Radius(16), style.BorderWidth(2), style.BorderColor(style.Transparent))
		panel.Style(GlassRim(ui.Current(), panel, false, opacity.Get))
	}, 180, 100)
	defer v.Close()
	at := func(x float32) []byte { v.MoveTo(ui.Point{X: x, Y: 55}); v.Frame(); return bytes.Clone(v.Image().Pix) }
	if bytes.Equal(at(15), at(165)) {
		t.Fatal("pointer did not move the highlight")
	}
	for _, pref := range []ui.Preferences{{ReduceMotion: true}, {HighContrast: true}, {ReduceTransparency: true}} {
		v.SetPreferences(pref)
		if !bytes.Equal(at(15), at(165)) {
			t.Fatalf("motion with preferences %+v", pref)
		}
	}
	v.SetPreferences(ui.Preferences{})
	opacity.Set(0)
	if !bytes.Equal(at(15), at(165)) {
		t.Fatal("rim at zero opacity")
	}
}
