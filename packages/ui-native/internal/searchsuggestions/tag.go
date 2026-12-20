// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package searchsuggestions

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

var tagIcon = glyphs.Load("Tag")

// StyledTags applies each authored part to the retained suggestion popup.
func StyledTags(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options Options, paint func() theme.TagSuggestionsAppearance) {
	if options.Names == nil {
		return
	}
	draw(c, anchor, open, options, func() Skin { return tagSkin(c, options, paint()) })
}

func tagSkin(c *ui.Context, options Options, appearance theme.TagSuggestionsAppearance) Skin {
	rowStyle := appearance.Row
	return Skin{
		RowHeight: rowStyle.Height,
		Panel: func(panel ui.Element) {
			surface := appearance.Panel
			widgetpaint.Paint(panel.Style(s.MarginTop(surface.MarginTop)), surface)
		},
		Heading: func() {
			heading, count := appearance.Heading, appearance.Count
			widgetpaint.Paint(ui.Row().Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Gap(6)), heading).Children(func() {
				ui.Icon(tagIcon).Style(s.Width(13), s.Height(13), s.TextColor(widgetpaint.Color(heading.Text))).PassThrough(true)
				tagText(options.Label, heading).Style(s.Grow(1), s.SingleLine(true))
				ui.Text(func() string { return strconv.Itoa(len(options.Names())) }).Style(widgetpaint.Text(count)).Style(s.SingleLine(true))
			})
		},
		Retry: func() {
			style := appearance.Retry
			retry := ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Cursor(s.CursorPointer)).Label(options.Retry).FocusRing(true)
			widgetpaint.Paint(retry, widgetpaint.Interactive(c, retry, style, false, appearance.TransitionMs)).Children(func() {
				ui.Text(options.Retry).Style(widgetpaint.Text(style)).Style(s.Wrap(true)).PassThrough(true)
			})
			if options.OnRetry != nil {
				retry.OnClick(options.OnRetry)
			}
		},
		Status: func() {
			style := appearance.Status
			widgetpaint.Paint(ui.Row().Style(s.Width(s.Percent(100)), s.Justify(s.Center), s.Align(s.Center)), style).Children(func() {
				ui.Text(options.Status).Style(widgetpaint.Text(style)).Style(s.Wrap(true))
			})
		},
		Option: func(name string, selected func() bool) {
			widgetpaint.Paint(ui.Column().Style(s.Width(s.Percent(100)), s.Height(rowStyle.Height)), rowStyle).Children(func() {
				style, active := appearance.Option, appearance.ActiveOption
				button := ui.ButtonBase().Label(name).AccessSelected(selected).FocusRing(true).
					Style(s.Width(s.Percent(100)), s.MinWidth(0), s.Align(s.Center), s.Cursor(s.CursorPointer))
				widgetpaint.Animate(button, style, appearance.TransitionMs)
				widgetpaint.Paint(button.Style(s.Height(style.Height), s.Gap(style.ColumnGap)), style).
					Style(s.Dynamic(func() s.Attr {
						if selected() {
							return widgetpaint.Attrs(active)
						}
						return widgetpaint.Attrs(style)
					}), widgetpaint.State(s.Hover, active), widgetpaint.State(s.FocusVisible, active)).Children(func() {
					dot := appearance.Dot
					widgetpaint.Paint(ui.Box().Style(s.Width(dot.Width), s.Height(dot.Height), s.Shrink(0)), dot).
						Style(s.Background(func() s.Color {
							if options.Color != nil {
								return options.Color(name)
							}
							return s.Palette.Accent
						})).PassThrough(true)
					tagText(name, style).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
				})
				if options.OnSelect != nil {
					button.OnClick(func() { options.OnSelect(name) })
				}
			})
		},
	}

}

func tagText(label string, appearance theme.WidgetStyle) ui.Element {
	if appearance.Uppercase {
		label = strings.ToUpper(label)
	}
	return ui.Text(label).Style(widgetpaint.Text(appearance))
}
