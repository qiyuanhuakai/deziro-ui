// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// StatusActions shows a named status with optional actions owned by the caller.
func StatusActions(label string, positive bool, actions func()) {
	statusActions(theme.StatusAppearance{}, label, positive, actions)
}

// StatusActions uses the status roles bound to this form's theme.
func (k *Form) StatusActions(label string, positive bool, actions func()) {
	statusActions(k.look.Status, label, positive, actions)
}

func statusActions(look theme.StatusAppearance, label string, positive bool, actions func()) {
	ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Justify(style.End), style.Gap(8), style.MinWidth(0)).Children(func() {
		statusBadge(look, label, positive)
		if actions != nil {
			actions()
		}
	})
}

// StatusBadge follows the current theme, including transparent host windows.
func StatusBadge(label string, positive bool) {
	statusBadge(theme.StatusAppearance{}, label, positive)
}

// StatusBadge uses this form's status roles without an action row.
func (k *Form) StatusBadge(label string, positive bool) {
	statusBadge(k.look.Status, label, positive)
}

type badgeColors struct {
	text, background, indicator style.Color
}

func statusColors(look theme.StatusAppearance, positive, highContrast bool) badgeColors {
	// Keep palette references live. A binding can run after the surrounding
	// Themed block has finished building, when Context.Theme is window-wide.
	text, background := style.Palette.Text, style.Palette.Background
	indicator := text
	fg, bg := look.NeutralText, look.NeutralBackground
	if positive {
		fg, bg = look.PositiveText, look.PositiveBackground
		indicator = style.Palette.Success
		if look.PositiveIndicator != "" && !highContrast {
			indicator = style.Hex(look.PositiveIndicator)
		}
	}
	if fg != "" && bg != "" && !highContrast {
		text, background = style.Hex(fg), style.Hex(bg)
		if !positive {
			indicator = text
		}
	}
	return badgeColors{text, background, indicator}
}

func (b badgeColors) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	palette := p.Theme()
	background := palette.Resolve(b.background)
	if background.A < 255 {
		// A glass host can set Background to transparent black in either
		// mode. Composite its control surface instead of exposing hidden RGB.
		base := ui.LightTheme().Background
		if palette.Dark {
			base = ui.DarkTheme().Background
		}
		background = palette.Resolve(palette.Surface).Over(background.Over(base))
	}
	p.Fill(box, background, radii[0])
}

func statusBadge(look theme.StatusAppearance, label string, positive bool) {
	c := ui.Current()
	colors := ui.NewMemo(func() badgeColors {
		return statusColors(look, positive, c.Preferences().HighContrast)
	})
	ui.Row().MaterialFunc(func() ui.Material { return colors.Get() }).
		Style(style.Align(style.Center), style.Padding(4, 10), style.Gap(6), style.Radius(999),
			style.BorderWidth(1), style.BorderColor(func() style.Color { return colors.Get().indicator.Alpha(.28) })).
		Role(ui.RoleStatus).Label(label).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3),
			style.Background(func() style.Color { return colors.Get().indicator }), style.Shrink(0)).PassThrough(true)
		ui.Text(label).Style(style.FontSize(12), style.FontWeight(style.Semibold), style.FixedLineHeight(16.8),
			style.TextColor(func() style.Color { return colors.Get().text }), style.Wrap(true))
	})
}
