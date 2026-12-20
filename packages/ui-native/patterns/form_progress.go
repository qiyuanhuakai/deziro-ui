// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

func (k *Form) Commands(_ *ui.Context, draw func()) {
	style := k.look.Commands
	ui.Row().Style(s.Width(s.Percent(100)), s.Wrap(true), s.Align(s.Center), s.GapX(style.ColumnGap), s.GapY(style.RowGap),
		s.Margin(style.MarginTop, 0, style.MarginBottom)).Children(draw)
}

func (k *Form) Command(c *ui.Context, symbol *ui.SVG, label string, disabled bool) ui.Element {
	cursor := s.CursorPointer
	if disabled {
		cursor = s.CursorDefault
	}
	button := ui.ButtonBase().Label(label).Disabled(disabled).DimDisabled(false).FocusRing(true).Style(s.Align(s.Center), s.Cursor(cursor))
	style := k.look.Command
	if disabled {
		style = k.look.CommandDisabled
	} else {
		hover := k.look.CommandHover
		button.Style(widgetpaint.State(s.Hover, hover, s.TextColor(widgetpaint.Color(hover.Text))))
	}
	widgetpaint.Paint(button.Style(s.Height(style.Height), s.Gap(style.ColumnGap)), widgetpaint.Animate(button, style, k.look.TransitionMs)).Children(func() {
		if symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(style.Text)), s.Shrink(0)).PassThrough(true)
		}
		formText(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
	})
	return button
}

// ProgressOptions describes a task. A negative fraction denotes unknown size.
type ProgressOptions struct {
	Status, Amount, Label, Note string
	Symbol                      *ui.SVG
	Fraction                    float64
}

func (k *Form) ValuePair(c *ui.Context, label, value string) {
	style := k.look.PairLabel
	ui.Row().Style(s.Width(s.Percent(100)), s.Gap(style.ColumnGap), s.Margin(style.MarginTop, 0, style.MarginBottom),
		s.Wrap(true), s.Justify(s.SpaceBetween)).Children(func() {
		formText(c, label, style)
		formText(c, value, k.look.PairValue).Selectable()
	})
}

func (k *Form) Progress(c *ui.Context, options ProgressOptions) {
	style, track := k.look.ProgressText, k.look.ProgressTrack
	ui.Column().Style(s.Width(s.Percent(100))).Role(ui.RoleStatus).Children(func() {
		ui.Row().Style(s.Width(s.Percent(100)), s.Gap(8), s.Wrap(true), s.Justify(s.SpaceBetween)).Children(func() {
			formText(c, options.Status, style)
			formText(c, options.Amount, style).Style(s.SingleLine(true))
		})
		ui.ProgressBar(options.Fraction).Style(s.Width(s.Percent(100)), s.Height(track.Height), s.MarginTop(track.MarginTop),
			s.Background(widgetpaint.Color(track.Fill)), s.Radius(track.Height/2), s.TextColor(widgetpaint.Color(k.look.ProgressFill.Fill))).
			Label(options.Label).Value(options.Amount)
		if options.Note != "" {
			label := k.look.ProgressNote
			ui.Row().Style(s.Width(s.Percent(100)), s.Gap(5), s.Margin(label.MarginTop, 0, label.MarginBottom), s.Align(s.Center)).Children(func() {
				if options.Symbol != nil {
					ui.Icon(options.Symbol).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(label.Text)), s.Shrink(0))
				}
				formText(c, options.Note, label)
			})
		}
	})
}
