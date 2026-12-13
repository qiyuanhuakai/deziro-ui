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

func StatusBadge(label string, positive bool) {
	statusBadge(theme.StatusAppearance{}, label, positive)
}

func statusBadge(look theme.StatusAppearance, label string, positive bool) {
	palette := ui.Current().Theme()
	text, background := palette.Text, palette.Background
	indicator := text
	fg, bg := look.NeutralText, look.NeutralBackground
	if positive {
		fg, bg = look.PositiveText, look.PositiveBackground
		indicator = palette.Success
		if look.PositiveIndicator != "" {
			indicator = style.Hex(look.PositiveIndicator)
		}
	}
	if fg != "" && bg != "" && !ui.Current().Preferences().HighContrast {
		text, background = style.Hex(fg), style.Hex(bg)
		if !positive {
			indicator = text
		}
	}
	background.A = 255
	ui.Row().Style(style.Align(style.Center), style.Padding(4, 10), style.Gap(6), style.Radius(999),
		style.BorderWidth(1), style.BorderColor(indicator.Alpha(.28)), style.Background(background)).Role(ui.RoleStatus).Label(label).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(indicator), style.Shrink(0)).PassThrough(true)
		ui.Text(label).Style(style.FontSize(12), style.FontWeight(style.Semibold), style.FixedLineHeight(16.8), style.TextColor(text), style.Wrap(true))
	})
}
