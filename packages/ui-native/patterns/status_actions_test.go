// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func checkStatusFill(t *testing.T, view *ui.Tester, label string, want style.Color) {
	t.Helper()
	view.Frame()
	badge, ok := view.AccessByRole(ui.RoleStatus, label)
	if !ok {
		t.Fatalf("missing status %q", label)
	}
	r := badge.Bounds
	// Sample the padding between the rounded border and the indicator.
	got := view.Image().RGBAAt(int(r.X)+8, int(r.Center().Y))
	if got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
		t.Errorf("status %q painted %v, want opaque %v", label, got, want)
	}
}

func TestStatusBadgeTransparentWindow(t *testing.T) {
	light, dark := ui.LightTheme(), ui.DarkTheme()
	light.Background, dark.Background = style.Transparent, style.Transparent
	light.Surface = style.RGBA(255, 255, 255, .55)
	dark.Surface = style.RGBA(46, 48, 58, .88)
	builds := 0
	view := ui.NewTester(func() {
		ui.Current().SetThemes(light, dark)
		ui.Column().Style(style.Width(300), style.Align(style.Start)).Children(func() {
			StatusBadge("Index ready", true)
			StatusActions("Waiting", false, func() { builds++ })
		})
	}, 320, 100)
	for _, isDark := range []bool{false, true, false} {
		view.SetDark(isDark)
		want := light.Surface.Over(ui.LightTheme().Background)
		if isDark {
			want = dark.Surface.Over(ui.DarkTheme().Background)
		}
		checkStatusFill(t, view, "Index ready", want)
		checkStatusFill(t, view, "Waiting", want)
	}
	if builds != 1 {
		t.Fatal("changing appearance rebuilt the caller's actions")
	}
}

func TestStatusBadgeScopedAndExplicitColors(t *testing.T) {
	glass, solid := ui.LightTheme(), ui.DarkTheme()
	glass.Background, glass.Surface = style.Transparent, style.Transparent
	solid.Background = style.Hex("#213049")
	form := NewForm(theme.FormAppearance{Status: theme.StatusAppearance{
		PositiveText: "#112233", PositiveBackground: "#dbf8dc", PositiveIndicator: "#147c41",
		NeutralText: "#172635", NeutralBackground: "#e0e9ff",
	}}, "", nil)
	view := ui.NewTester(func() {
		ui.Themed(glass).Style(style.Width(300), style.Align(style.Start)).Children(func() {
			StatusBadge("Glass", false)
			ui.Themed(solid).Children(func() { StatusBadge("Solid", true) })
			form.StatusBadge("Ready", true)
			form.StatusActions("Pending", false, nil)
		})
	}, 320, 155)
	checkStatusFill(t, view, "Glass", ui.LightTheme().Background)
	checkStatusFill(t, view, "Solid", solid.Background)
	checkStatusFill(t, view, "Ready", style.Hex("#dbf8dc"))
	checkStatusFill(t, view, "Pending", style.Hex("#e0e9ff"))
	view.SetPreferences(ui.Preferences{HighContrast: true})
	checkStatusFill(t, view, "Ready", ui.LightTheme().Background)
	checkStatusFill(t, view, "Solid", solid.Background)
	view.SetPreferences(ui.Preferences{})
	checkStatusFill(t, view, "Ready", style.Hex("#dbf8dc"))
}

func TestStatusBadgeCompositesTintAndPreservesRoles(t *testing.T) {
	p := ui.DarkTheme()
	p.Background = style.RGBA(32, 64, 96, .5)
	p.Surface = style.RGBA(18, 20, 29, .75)
	p.Success = style.Hex("#46d991")
	want := p.Surface.Over(p.Background.Over(ui.DarkTheme().Background))
	look := theme.StatusAppearance{PositiveText: "#152233", PositiveBackground: "#f5fbff", PositiveIndicator: "#007033"}
	scope := ui.NewSignal(p)
	view := ui.NewTester(func() {
		ui.Themed(scope).Children(func() { StatusBadge("Scoped", true) })
	}, 160, 60)
	checkStatusFill(t, view, "Scoped", want)
	scope.Set(ui.LightTheme())
	checkStatusFill(t, view, "Scoped", ui.LightTheme().Background)
	scope.Set(p)
	checkStatusFill(t, view, "Scoped", want)
	if got := statusColors(look, true, true); p.Resolve(got.text) != p.Text || p.Resolve(got.indicator) != p.Success {
		t.Fatalf("high contrast must use the local palette: %+v", got)
	}
	if got := statusColors(look, false, false); p.Resolve(got.text) != p.Text || p.Resolve(got.indicator) != p.Text {
		t.Fatalf("neutral status lost its local palette: %+v", got)
	}
	if got := statusColors(look, true, false); got != (badgeColors{style.Hex(look.PositiveText), style.Hex(look.PositiveBackground), style.Hex(look.PositiveIndicator)}) {
		t.Fatalf("theme's status roles were overridden: %+v", got)
	}
}
