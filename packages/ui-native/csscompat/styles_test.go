// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package csscompat

import (
	"testing"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestSavedStyleIsIndependentOfWindowAndCaller(t *testing.T) {
	original := theme.WidgetStyle{Font: "system", CornerRadii: &[4]float32{4, 4, 4, 4}, Shadows: []theme.Shadow{{Inset: true}},
		FillRange: &theme.ColorRange{Stops: []theme.ColorStop{{Percent: 65}}}}
	widgets := map[string]theme.WidgetStyle{"header": original}
	first := New(theme.Select("light"), widgets, Options{InterfaceFont: "First"})
	other := New(theme.Select("dark"), widgets, Options{InterfaceFont: "Second"})
	value := first.Widget("header")
	if value.Font != "First" {
		t.Fatal("window font missing")
	}
	value.CornerRadii[0] = 0
	value.Shadows[0].Inset = false
	value.FillRange.Stops[0].Percent = 100
	check := other.Widget("header")
	if check.Font != "Second" || check.CornerRadii[0] != 4 || !check.Shadows[0].Inset || check.FillRange.Stops[0].Percent != 65 {
		t.Fatal("a caller changed a sibling window's paint")
	}
}
