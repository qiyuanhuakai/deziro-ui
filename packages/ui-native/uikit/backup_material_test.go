package uikit

import (
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func TestBackupPathUsesThemedPaintAndRejectsTyping(t *testing.T) {
	const name, selected = "Backup file", "selected.dzc"
	fill := [4]uint8{20, 120, 170, 255}
	kit := Kit{widgets: map[string]theme.WidgetStyle{
		"backupInput": {Height: 26, Radius: 8, Padding: [4]float32{6, 8, 6, 8}, Fill: fill, Opacity: 1},
	}}
	path := ui.NewSignal(selected)
	browsed := false
	view := ui.NewTester(func() {
		kit.BackupField(ui.Current(), BackupFieldOptions{Label: name, Value: path, BrowseLabel: "Browse", ReadOnly: true,
			OnBrowse: func() { browsed = true }})
	}, 320, 126)
	field, ok := view.AccessByRole(ui.RoleTextField, name)
	if !ok || field.Value != selected || !field.Focusable {
		t.Fatalf("selected path should be readable and focusable: %+v", field)
	}
	x, y := int(field.Bounds.X+field.Bounds.W-8), int(field.Bounds.Center().Y)
	if got := view.Image().RGBAAt(x, y); field.Bounds.H != 26 || got != (color.RGBA{R: fill[0], G: fill[1], B: fill[2], A: fill[3]}) {
		t.Fatalf("path field lost its preset appearance: bounds=%+v fill=%v", field.Bounds, got)
	}
	if err := view.Focus(name); err != nil {
		t.Fatal(err)
	}
	view.Type("unselected")
	if !field.ReadOnly || path.Get() != selected {
		t.Fatalf("selected path was editable: read-only=%t, value=%q", field.ReadOnly, path.Get())
	}
	if err := view.Click("Browse"); err != nil || !browsed {
		t.Fatalf("read-only path blocked the browse action: %v", err)
	}
}

func TestBackupFieldAssociatesPasswordError(t *testing.T) {
	kit := Kit{}
	const initialMessage = "Use a longer passphrase."
	value, message := ui.NewSignal("secret"), ui.NewSignal(initialMessage)
	view := ui.NewTester(func() {
		ui.Dynamic(func() {
			kit.BackupField(ui.Current(), BackupFieldOptions{Label: "Encryption passphrase", Value: value, Error: message.Get(), Password: true})
		})
	}, 320, 160)
	field, ok := view.AccessByRole(ui.RoleTextField, "Encryption passphrase")
	if !ok || !field.Password || !field.Invalid || !slices.Equal(field.ErrorMessage, []string{initialMessage}) {
		t.Fatalf("passphrase error is missing from the accessibility tree: %+v", field)
	}
	message.Set("")
	view.Frame()
	field, ok = view.AccessByRole(ui.RoleTextField, "Encryption passphrase")
	if !ok || field.Invalid || len(field.ErrorMessage) != 0 {
		t.Fatalf("passphrase kept a cleared error: %+v", field)
	}
}

func TestBackupGlassSoftensOnlyTheAreaCoveredByTheDialog(t *testing.T) {
	t.Run("light", func(t *testing.T) {
		verifyBackupGlassStrokes(t, [4]uint8{255, 255, 255, 69})
	})
	t.Run("dark", func(t *testing.T) {
		verifyBackupGlassStrokes(t, [4]uint8{16, 18, 24, 84})
	})
}

func verifyBackupGlassStrokes(t *testing.T, tint [4]uint8) {
	t.Helper()
	open := ui.NewSignal(false)
	blurOpacity := float32(0.14)
	kit := Kit{widgets: map[string]theme.WidgetStyle{
		"backupBackdrop": {Opacity: 1},
		"backupDialog": {
			Width: 220, Radius: 16, BackdropBlur: 0.8, BackdropBlurOpacity: &blurOpacity,
			Opacity: 1, Fill: tint,
		},
	}}
	view := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).Draw(func(p *ui.Painter, bounds ui.Rect) {
			for _, x := range []float32{25, 90, 140} {
				p.Fill(ui.Rect{X: x, Y: 0, W: 2, H: bounds.H}, s.RGB(0, 0, 0), 0)
			}
			p.Fill(ui.Rect{X: 180, Y: 0, W: 75, H: bounds.H}, s.RGB(0, 0, 0), 0)
			p.Fill(ui.Rect{X: 158, Y: 0, W: 1, H: bounds.H}, s.RGB(0, 0, 0), 0)
		})
		kit.BackupDialog(ui.Current(), open, "Export", nil, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(110))
		}, func() {})
	}, 340, 280)

	withoutDialog := view.Image()
	open.Set(true)
	view.Frame()
	withDialog := view.Image()
	outside := [][2]int{{25, 140}, {90, 32}, {190, 245}}
	for _, point := range outside {
		x, y := point[0], point[1]
		if before, after := withoutDialog.At(x, y), withDialog.At(x, y); before != after {
			t.Errorf("pixel outside the sheet changed at (%d,%d): %v -> %v", x, y, before, after)
		}
	}
	stroke := int(withDialog.RGBAAt(141, 140).R)
	edge := int(withDialog.RGBAAt(142, 140).R)
	dark, bright := int(withDialog.RGBAAt(210, 140).R), int(withDialog.RGBAAt(165, 140).R)
	single := int(withDialog.RGBAAt(158, 140).R)
	contrast := float64(bright - dark)
	if contrast < 158 || float64(bright-single) < 0.90*contrast || float64(bright-stroke) < 0.93*contrast ||
		float64(bright-edge) < 0.015*contrast || float64(bright-edge) > 0.075*contrast {
		t.Errorf("glass should retain narrow strokes with softened edges: single=%d, double=%d, edge=%d, dark=%d, light=%d", single, stroke, edge, dark, bright)
	}
}
