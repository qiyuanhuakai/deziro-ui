// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// A host may assign an arbitrary opaque badge fill. Keep the themed ink
// whenever it is legible and preserve the user's chosen background.
func badgeInk(fill, ink [4]uint8) [4]uint8 {
	luminance := func(c [4]uint8) float64 {
		linear := func(v uint8) float64 {
			x := float64(v) / 255
			if x <= .04045 {
				return x / 12.92
			}
			return math.Pow((x+.055)/1.055, 2.4)
		}
		return .2126*linear(c[0]) + .7152*linear(c[1]) + .0722*linear(c[2])
	}
	bg, fg := luminance(fill), luminance(ink)
	if ink[3] == 255 && (max(bg, fg)+.05)/(min(bg, fg)+.05) >= 4.5 {
		return ink
	}
	if bg >= .175 {
		return [4]uint8{0, 0, 0, 255}
	}
	return [4]uint8{255, 255, 255, 255}
}

var cardGrip = controls.Glyph("GripHorizontal")
var cardFileText = controls.Glyph("FileText")

func (k *Cards) contentText(appearance theme.WidgetStyle, muted bool) style.Attr {
	if k.recipe != nil && !muted {
		return widgetpaint.Typography(appearance)
	}
	return widgetpaint.Text(appearance)
}

func (k *Cards) itemCardText(c *ui.Context, options ContentCardOptions) {
	content := k.look.Content
	if options.Compact {
		content = k.look.CompactContent
	}
	if options.TextSize > 0 {
		content.Size = options.TextSize
	}
	if options.TextFont != "" {
		content.Font = options.TextFont
	}
	minHeight := content.Size * content.MinHeightEm
	if options.Muted {
		concealed := k.look.Muted
		content.Size, content.Text, content.Padding, content.Font = concealed.Size, concealed.Text, concealed.Padding, concealed.Font
	}
	summary := strings.Join(strings.FieldsFunc(options.Summary, func(r rune) bool {
		switch r {
		case ' ', '\t', '\n', '\r', '\f':
			return true
		}
		return false
	}), " ")
	if summary == "" && options.Placeholder != "" && !options.Muted {
		placeholder := k.look.Placeholder
		placeholder.Size, placeholder.LineHeight = content.Size, content.LineHeight
		ui.Row().Style(style.Width(style.Percent(100)), style.MinWidth(0), style.Align(style.Center), style.Gap(placeholder.ColumnGap),
			style.Padding(content.Padding[0], content.Padding[1:]...), style.MinHeight(minHeight)).Children(func() {
			ui.Icon(cardFileText).Style(style.Width(14), style.Height(14), style.TextColor(widgetpaint.Color(placeholder.Text)), style.Shrink(0)).PassThrough(true)
			formText(c, options.Placeholder, placeholder).Style(style.MinWidth(0), style.Wrap(true)).Role(ui.RoleStatus).PassThrough(true)
		})
		return
	}
	wrap := cardTextCanWrap(summary)
	drawText := func() {
		var label ui.Element
		if spans := HighlightSpans(summary, options.Match, k.look.Highlight); spans != nil {
			label = ui.Spans(spans).Style(k.contentText(content, options.Muted))
		} else if k.recipe != nil && !options.Muted {
			label = ui.Text(summary).Style(widgetpaint.Typography(content))
		} else {
			label = formText(c, summary, content)
		}
		label.Style(style.Padding(content.Padding[0], content.Padding[1:]...), style.MinHeight(minHeight), style.NoWrap(!wrap))
		if !wrap {
			label.Style(style.Width(style.Percent(100)), style.MinWidth(0))
		}
		maxLines := content.MaxLines
		if options.TextRows > 0 {
			maxLines = options.TextRows
		}
		label.Style(style.MaxLines(maxLines))
		if content.MaxHeight > 0 {
			label.Style(style.MaxHeight(content.MaxHeight), style.Overflow(style.Clip))
		}
	}
	if wrap {
		drawText()
	} else {
		// Clip the painted glyphs of the child, including any overhang.
		ui.Box().Style(style.Width(style.Percent(100)), style.MinWidth(0), style.Overflow(style.ClipX)).Children(drawText)
	}
}

// A single run with no Unicode line break opportunity clips horizontally in WebView.
func cardTextCanWrap(summary string) bool {
	var boundaries segmenter.Segmenter
	if err := boundaries.InitWithString(summary); err != nil {
		return true
	}
	lines := boundaries.LineIterator()
	return lines.Next() && lines.Next()
}

func (k *Cards) ItemCardBadges(c *ui.Context, tags []ItemCardBadge, size float32, compact bool, cardWidth float32) ui.Element {
	group, chip := k.look.Badges, k.look.Badge
	if compact {
		group, chip = k.look.CompactBadges, k.look.CompactBadge
	}
	if size > 0 {
		// The catalog size uses the default 10px preference. Keep the theme offset.
		chip.Size += size - 10
	}
	row := ui.Row().Style(style.Gap(group.ColumnGap), style.MarginTop(group.MarginTop), style.Opacity(group.Opacity)).PassThrough(true)
	if compact {
		row.Style(style.Position(style.Absolute), style.Right(group.Right), style.Bottom(group.Bottom),
			style.MaxWidth(max(0, cardWidth*group.MaxWidthPercent/100)), style.Overflow(style.Clip))
	} else {
		row.Style(style.Width(style.Percent(100)), style.Justify(style.End), style.Wrap(true))
	}
	row.Children(func() {
		for _, tag := range tags {
			appearance := chip
			appearance.Fill = [4]uint8{tag.Color.R, tag.Color.G, tag.Color.B, tag.Color.A}
			if k.skinRecipe != nil && appearance.Fill[3] == 255 {
				appearance.Text = badgeInk(appearance.Fill, appearance.Text)
			}
			widgetpaint.Paint(formText(c, tag.Name, appearance), appearance).
				Style(style.SingleLine(true), style.MinHeight(appearance.MinHeight), style.Shrink(0)).PassThrough(true)
		}
	})
	return row
}

type ItemCardMetaOptions struct {
	Heading, Detail string
	Marked          bool
	Actions         *CardCommands
	Reorder         *ItemCardReorder
	Trailing        func()
}

func (k *Cards) ItemCardMeta(c *ui.Context, options ItemCardMetaOptions) {
	opacity := float32(.6)
	if k.skinRecipe != nil && (!hasDesktopPaint(k.skinRecipe) || c.Preferences().HighContrast) {
		opacity = 1
	}
	meta := k.look.Meta
	trailing := options.Trailing
	if options.Actions == nil && trailing == nil {
		if k.look.PlainMeta != nil {
			meta = *k.look.PlainMeta
		}
	}
	widgetpaint.Paint(ui.Row().Style(style.Height(meta.Height), style.MarginBottom(meta.MarginBottom), style.Gap(8), style.Align(style.Center)), meta).Children(func() {
		source := k.look.Heading
		ui.Row().Style(style.Grow(1), style.Gap(source.ColumnGap), style.Align(style.Center)).Children(func() {
			if drag := options.Reorder; drag != nil {
				k.cardReorderGrip(c, drag, source, meta.Height)
			} else if options.Marked {
				ui.Icon(controls.Glyph("Pin")).Style(style.Width(10), style.Height(10), style.TextColor(widgetpaint.Color(source.Text)))
			}
			formText(c, options.Heading, source).Style(style.SingleLine(true))
		})
		if options.Actions != nil && options.Actions.Inline != nil {
			options.Actions.Inline()
		}
		if trailing != nil {
			ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Opacity(opacity)).Children(func() {
				trailing()
				formText(c, options.Detail, k.look.Detail)
			})
		} else {
			formText(c, options.Detail, k.look.Detail).Style(style.Opacity(opacity))
		}
	})
}

func (k *Cards) cardReorderGrip(c *ui.Context, drag *ItemCardReorder, source theme.WidgetStyle, height float32) {
	dragging := ui.NewSignal(false)
	grip := ui.ButtonBase().Label(drag.Label).Tooltip(drag.Label).
		Style(style.Width(16), style.Height(height), style.Cursor(func() style.CursorShape {
			if dragging.Get() {
				return style.CursorGrabbing
			}
			return style.CursorGrab
		})).Disabled(drag.Disabled).Drag(drag.Value).OnDragging(func(active bool) {
		dragging.Set(active)
		if active && drag.OnDrag != nil {
			drag.OnDrag()
		}
	})
	if drag.Focus && !drag.Disabled {
		grip.AutoFocus()
	}
	grip.Children(func() {
		ui.Icon(cardGrip).Style(style.Width(14), style.Height(14), style.Rotate(90), style.TextColor(widgetpaint.Color(source.Text))).PassThrough(true)
	})
	if drag.OnMove != nil {
		grip.OnShortcut(ui.Alt, ui.KeyUp, func() { drag.OnMove(true) }).
			OnShortcut(ui.Alt, ui.KeyDown, func() { drag.OnMove(false) })
	}
}
