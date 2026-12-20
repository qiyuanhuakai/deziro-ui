// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

var formTrash = glyphs.Load("Trash2")

// Readout groups a label and optional actions above a single-line value.
func (k *Form) Readout(c *ui.Context, label string, value func() string, actions func()) {
	block, header := k.look.Readout, k.look.ReadoutHeading
	widgetpaint.Paint(ui.Column().Style(s.Width(s.Fill), s.Gap(block.RowGap+header.MarginBottom)), block).Children(func() {
		widgetpaint.Paint(ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(max(8, header.ColumnGap)), s.Wrap(true)), header).Children(func() {
			formText(c, label, k.look.ReadoutLabel).Style(s.Grow(1), s.Wrap(true))
			if actions != nil {
				actions()
			}
		})
		normal, hover := k.look.Value, k.look.ValueHover
		field := ui.Text(value).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), widgetpaint.State(s.Hover, hover, widgetpaint.Text(hover)))
		widgetpaint.Paint(field.Style(widgetpaint.Text(normal)), widgetpaint.Animate(field, normal, k.look.TransitionMs)).TooltipTruncated()
	})
}

func (k *Form) Actions(_ *ui.Context, content func()) {
	style := k.look.ActionRow
	widgetpaint.Paint(ui.Row().Style(s.Width(s.Fill), s.Gap(style.ColumnGap), s.Wrap(true), s.Align(s.Center)), style).
		Style(s.Margin(style.Margin[0], style.Margin[1:]...)).Children(content)
}

func (k *Form) Action(c *ui.Context, label string, symbol *ui.SVG, disabled bool) ui.Element {
	style := k.look.Action
	hover := k.look.ActionHover
	button := ui.ButtonBase().Label(label).Disabled(disabled).FocusRing(true).
		Style(s.Height(style.Height), s.Align(s.Center), s.Gap(style.ColumnGap), s.Cursor(formCursor(disabled)),
			widgetpaint.State(s.Hover, hover), widgetpaint.State(s.FocusVisible, hover), widgetpaint.State(s.Disabled, style))
	style = widgetpaint.Animate(button, style, k.look.TransitionMs)
	widgetpaint.Paint(button, style).Children(func() {
		if symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
		}
		formText(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
	})
	return button
}

func (k *Form) RemoveButton(c *ui.Context, label string, iconOnly, disabled bool) ui.Element {
	button := ui.ButtonBase().Label(label).Disabled(disabled).Style(s.Cursor(formCursor(disabled)))
	return k.PaintRemoveButton(c, button, label, iconOnly)
}

func (k *Form) PaintRemoveButton(c *ui.Context, button ui.Element, label string, iconOnly bool) ui.Element {
	style := k.look.Remove
	if iconOnly {
		style = k.look.RemoveIcon
	}
	button.Tooltip(label).Style(s.Height(style.Height), s.Align(s.Center), s.Gap(5))
	if iconOnly {
		button.Style(s.Width(style.Width), s.Justify(s.Center))
	}
	widgetpaint.Paint(button, widgetpaint.Interactive(c, button, style, false, k.look.TransitionMs)).Children(func() {
		ui.Icon(formTrash).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
		if !iconOnly {
			formText(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
		}
	})
	return button
}

func (k *Form) Disclosure(c *ui.Context, title string, open *ui.Signal[bool], content func()) {
	style := k.look.Disclosure
	controls.DisclosureWithStyle(c, title, open, content, func(row ui.Element) {
		arrow := func() *ui.SVG {
			if open.Get() {
				return expandedArrow
			}
			return collapsedArrow
		}
		widgetpaint.Paint(row.Style(s.Width(s.Percent(100)), s.Height(style.Height), s.Justify(s.Start), s.Gap(8)), style)
		row.Children(func() {
			chevron := k.look.DisclosureIcon
			widgetpaint.Paint(ui.Row().Style(s.Width(chevron.Width), s.Height(chevron.Height), s.Align(s.Center), s.Justify(s.Center)), chevron).Children(func() {
				ui.Icon(arrow).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(chevron.Text)))
			})
			formText(c, title, style)
		})
	})
}

func formCursor(disabled bool) s.CursorShape {
	if disabled {
		return s.CursorDefault
	}
	return s.CursorPointer
}
