package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusActions shows a named status with optional actions owned by the caller.
func StatusActions(label string, positive bool, actions func()) {
	ui.Row().Style(style.Align(style.Center), style.Wrap(true), style.Justify(style.End), style.Gap(8), style.MinWidth(0)).Children(func() {
		StatusBadge(label, positive)
		if actions != nil {
			actions()
		}
	})
}

func StatusBadge(label string, positive bool) {
	color := style.Palette.TextMuted
	if positive {
		color = style.Hex("#34c759")
	}
	ui.Row().Style(style.Align(style.Center), style.Padding(4, 10), style.Gap(6), style.Radius(999),
		style.BorderWidth(1), style.BorderColor(color.Alpha(.28)), style.Background(color.Alpha(.14))).Role(ui.RoleStatus).Label(label).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(color), style.Shrink(0)).PassThrough(true)
		ui.Text(label).Style(style.FontSize(12), style.FontWeight(style.Semibold), style.FixedLineHeight(16.8), style.TextColor(color), style.Wrap(true))
	})
}
