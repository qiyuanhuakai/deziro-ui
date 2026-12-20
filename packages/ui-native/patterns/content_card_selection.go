// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

var cardSelectionCheck = controls.Glyph("Check")

func (k *Cards) InsetItemCard(c *ui.Context, options ContentCardOptions) ui.Element {
	style := k.look.Inset
	options = insetContentCardOptions(c, options, style.Padding[1]+style.Padding[3])
	var card ui.Element
	ui.Column().Style(s.Width(s.Percent(100)), s.Padding(style.Padding[0], style.Padding[1:]...)).Children(func() {
		card = k.ItemCard(c, options).Style(s.Width(s.Percent(100)))
	})
	return card
}

func (k *Cards) SelectableItemCard(c *ui.Context, options ContentCardOptions, selection controls.RowSelection) ui.Element {
	style := k.look.Inset
	check := k.look.Check
	options = insetContentCardOptions(c, options, style.Padding[1]+style.Padding[3]+check.Width+style.ColumnGap)
	options.ReadOnly, options.Activate, options.Actions = true, nil, nil
	var card ui.Element
	controls.SelectableRow(c, selection, controls.SelectableRowAppearance{
		CheckboxWidth: check.Width, Gap: style.ColumnGap, Padding: style.Padding,
		PaintCheckbox: func(box ui.Element, checked func() bool) {
			checkedStyle := k.look.Checked
			widgetpaint.Paint(box, widgetpaint.Animate(box, check, k.look.TransitionMs)).Style(s.Hover(s.BorderColor(widgetpaint.Color(checkedStyle.Border))),
				widgetpaint.State(s.Checked, checkedStyle)).Children(func() {
				ui.Show(checked, func() {
					ui.Icon(cardSelectionCheck).Style(s.Width(11), s.Height(11), s.TextColor(widgetpaint.Color(checkedStyle.Text))).PassThrough(true)
				})
			})
		},
	}, func() {
		card = ui.Column().Style(s.Width(s.Percent(100))).Children(func() {
			ui.Dynamic(func() {
				current := options
				current.Selected = selection.Checked != nil && selection.Checked()
				k.ItemCard(c, current).Style(s.Width(s.Percent(100)))
			})
		})
	})
	return card
}

func insetContentCardOptions(c *ui.Context, options ContentCardOptions, horizontal float32) ContentCardOptions {
	options.FlushHorizontal = true
	if options.Width <= 0 {
		options.Width = c.Size().Get().Width
	}
	options.Width -= horizontal
	return options
}
