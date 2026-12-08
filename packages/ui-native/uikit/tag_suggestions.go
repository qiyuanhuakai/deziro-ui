package uikit

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/searchsuggestions"
)

type TagSuggestionsOptions struct {
	Label    string
	Status   func() string
	Retry    func() string
	Names    func() []string
	Active   *ui.Signal[string]
	Color    func(string) s.Color
	OnSelect func(string)
	OnRetry  func()
	OnList   func(*ui.ListElement[string, string])
	OnPanel  func(ui.Element)
}

// TagSuggestions draws the searchable tag list anchored to the clipboard search field.
func (k Kit) TagSuggestions(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options TagSuggestionsOptions) {
	rowStyle := k.style("tagSuggestionRow")
	searchsuggestions.Draw(c, anchor, open, searchsuggestions.Options(options), searchsuggestions.Skin{
		RowHeight: rowStyle.Height,
		Panel: func(panel ui.Element) {
			surface := k.style("tagSuggestions")
			paint(panel.Style(s.MarginTop(surface.MarginTop)), surface)
		},
		Heading: func() {
			heading, count := k.style("tagSuggestionHeading"), k.style("tagSuggestionCount")
			paint(ui.Row().Style(s.Width(s.Percent(100)), s.Align(s.Center), s.Gap(6)), heading).Children(func() {
				ui.Icon(headerIcons["tag"]).Style(s.Width(13), s.Height(13), s.TextColor(styleColor(heading.Text))).PassThrough(true)
				text(c, options.Label, heading).Style(s.Grow(1), s.SingleLine(true))
				styledText(ui.Text(func() string { return strconv.Itoa(len(options.Names())) }), count).Style(s.SingleLine(true))
			})
		},
		Retry: func() {
			style := k.style("tagSuggestionRetry")
			retry := ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Cursor(s.CursorPointer)).Label(options.Retry).FocusRing(true)
			paint(retry, k.interactive(c, retry, style, false)).Children(func() {
				styledText(ui.Text(options.Retry), style).Style(s.Wrap(true)).PassThrough(true)
			})
			if options.OnRetry != nil {
				retry.OnClick(options.OnRetry)
			}
		},
		Status: func() {
			style := k.style("tagSuggestionStatus")
			paint(ui.Row().Style(s.Width(s.Percent(100)), s.Justify(s.Center), s.Align(s.Center)), style).Children(func() {
				styledText(ui.Text(options.Status), style).Style(s.Wrap(true))
			})
		},
		Option: func(name string, selected func() bool) {
			paint(ui.Column().Style(s.Width(s.Percent(100)), s.Height(rowStyle.Height)), rowStyle).Children(func() {
				style, active := k.style("tagSuggestionOption"), k.style("tagSuggestionOptionActive")
				button := ui.ButtonBase().Label(name).AccessSelected(selected).FocusRing(true).
					Style(s.Width(s.Percent(100)), s.MinWidth(0), s.Align(s.Center), s.Cursor(s.CursorPointer))
				k.animatePaint(button, style)
				paint(button.Style(s.Height(style.Height), s.Gap(style.ColumnGap)), style).
					Style(s.Dynamic(func() s.Attr {
						if selected() {
							return widgetPaint(active)
						}
						return widgetPaint(style)
					}), widgetStatePaint(s.Hover, active), widgetStatePaint(s.FocusVisible, active)).Children(func() {
					dot := k.style("tagSuggestionDot")
					paint(ui.Box().Style(s.Width(dot.Width), s.Height(dot.Height), s.Shrink(0)), dot).
						Style(s.Background(func() s.Color {
							if options.Color != nil {
								return options.Color(name)
							}
							return s.Palette.Accent
						})).PassThrough(true)
					text(c, name, style).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
				})
				if options.OnSelect != nil {
					button.OnClick(func() { options.OnSelect(name) })
				}
			})
		},
	})
}
