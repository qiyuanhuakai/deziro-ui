// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package widgetpaint

import (
	"testing"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestHostGlassZeroAndRestore(t *testing.T) {
	percent, host := 65, true
	w := theme.WidgetStyle{
		LiquidGlass: true, TransparentCanvas: func() bool { return host },
		Fill:      [4]uint8{244, 246, 255, 156},
		FillRange: &theme.ColorRange{Clear: [4]uint8{244, 246, 255, 128}, Full: [4]uint8{244, 246, 255, 210}},
		Shadows:   []theme.Shadow{{}},
	}.WithMaterialOpacity(func() int { return percent })
	for _, tc := range []struct{ pct, alpha int }{{0, 0}, {10, 24}, {65, 156}, {100, 210}, {0, 0}} {
		percent = tc.pct
		face := Live(w)
		tint := Material(w).(hostGlass).tint
		if int(tint.A) != tc.alpha || face.Fill[3] != tint.A || (len(face.Shadows) == 0) != (percent == 0) {
			t.Fatalf("at %d%% got tint %v, face %v and %d shadows", percent, tint, face.Fill, len(face.Shadows))
		}
	}
	host = false
	if _, ok := Material(w).(glass.Glass); !ok || Live(w).Fill != w.FillRange.Clear {
		t.Fatal("host policy affected an opaque artwork canvas")
	}
}
