package theme

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Appearance struct {
	Mode    string
	Locale  string
	Opacity float64
	Tokens  Tokens
}

var appearanceColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (a Appearance) Valid() bool {
	for _, value := range []string{a.Tokens.Background, a.Tokens.Panel, a.Tokens.Text, a.Tokens.Muted, a.Tokens.Accent, a.Tokens.Selected, a.Tokens.Border} {
		if !appearanceColor.MatchString(value) {
			return false
		}
	}
	for _, font := range a.Tokens.FontFamilies {
		if len(font) == 0 || len(font) > 256 {
			return false
		}
	}
	return (a.Mode == "light" || a.Mode == "dark") && a.Opacity >= 0 && a.Opacity <= 1 && len(a.Locale) <= 32 &&
		a.Tokens.FontSize >= 8 && a.Tokens.FontSize <= 32 && a.Tokens.Radius >= 0 && a.Tokens.Radius <= 32 &&
		a.Tokens.Padding >= 0 && a.Tokens.Padding <= 32 && a.Tokens.Gap >= 0 && a.Tokens.Gap <= 32 &&
		a.Tokens.RowHeight >= 24 && a.Tokens.RowHeight <= 128 && a.Tokens.SearchHeight >= 24 && a.Tokens.SearchHeight <= 64 &&
		a.Tokens.TransitionMs >= 0 && a.Tokens.TransitionMs <= 1000 &&
		a.Tokens.RegularWeight >= 100 && a.Tokens.RegularWeight <= 900 && a.Tokens.EmphasisWeight >= 100 && a.Tokens.EmphasisWeight <= 900 &&
		len(a.Tokens.FontFamilies) >= 1 && len(a.Tokens.FontFamilies) <= 8
}

func Apply(t *ui.Theme, tokens Tokens) {
	t.Background, t.Surface = style.Hex(tokens.Background), style.Hex(tokens.Panel)
	t.Text, t.TextMuted = style.Hex(tokens.Text), style.Hex(tokens.Muted)
	// Tooltips use this pair even when their host window paints a transparent root.
	t.Inverse, t.InverseText = t.Text, t.Background
	t.Inverse.A, t.InverseText.A = 255, 255
	t.Accent, t.Selection, t.Border = style.Hex(tokens.Accent), style.Hex(tokens.Selected), style.Hex(tokens.Border)
	t.Radius, t.FontSize = float32(tokens.Radius), float32(tokens.FontSize)
	if len(tokens.FontFamilies) > 0 {
		t.Font = strings.Join(tokens.FontFamilies, ", ")
	}
}

// Window returns a fresh root palette for a native window. Descendants can
// override its appearance without changing the host or sibling windows.
func Window(palette Tokens, dark bool) *ui.Theme {
	appearance := ui.LightTheme()
	if dark {
		appearance = ui.DarkTheme()
	}
	Apply(appearance, palette)
	appearance.Focus = appearance.Accent
	appearance.SurfaceHover = appearance.Selection
	appearance.SurfacePressed = appearance.Selection
	return appearance
}
