package controls

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/searchsuggestions"
)

// SearchSuggestionsOptions supplies visible names and the caller's highlighted
// row. Visible names must be unique, stable row keys. The caller owns filtering
// and handles keyboard input in its search field. A nil Names leaves the popup
// unmounted.
type SearchSuggestionsOptions searchsuggestions.Options

// SearchSuggestions anchors a retained, virtualized list below an existing
// search field. The popup and choices use the menu and menuItem recipe roles.
func (k Kit) SearchSuggestions(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options SearchSuggestionsOptions) {
	k = k.inherit(c)
	if options.Names == nil {
		return
	}
	muted := style.TextColor(func() style.Color { return k.styleTheme(c).TextMuted })
	searchsuggestions.Draw(c, anchor, open, searchsuggestions.Options(options), searchsuggestions.Skin{
		RowHeight: 36,
		Panel: func(panel ui.Element) {
			k.surface(c, panel.Style(style.MarginTop(5), style.Padding(6)), "menu", true)
		},
		Heading: func() {
			ui.Row().Style(style.Width(style.Percent(100)), style.Align(style.Center), style.Padding(3, 7, 7), style.Gap(6)).Children(func() {
				ui.Text(options.Label).Style(style.Grow(1), style.SingleLine(true), muted, k.textStyle("menu"))
				ui.Text(func() string { return strconv.Itoa(len(options.Names())) }).Style(style.SingleLine(true), muted)
			})
		},
		Retry: func() {
			button := ui.ButtonBase().Label(options.Retry).FocusRing(true).
				Style(style.Width(style.Percent(100)), style.Padding(5, 7), style.Cursor(style.CursorPointer))
			k.paintMenuItem(c, button, func() bool { return false })
			button.Children(func() { ui.Text(options.Retry).Style(style.Wrap(true), k.textStyle("menuItem")).PassThrough(true) })
			if options.OnRetry != nil {
				button.OnClick(options.OnRetry)
			}
		},
		Status: func() {
			ui.Row().Style(style.Width(style.Percent(100)), style.Justify(style.Center), style.Padding(15, 8)).Children(func() {
				ui.Text(options.Status).Style(style.Wrap(true), muted, k.textStyle("menu"))
			})
		},
		Option: func(name string, selected func() bool) {
			button := ui.ButtonBase().Label(name).AccessSelected(selected).FocusRing(true).
				Style(style.Width(style.Percent(100)), style.MinWidth(0), style.Height(34), style.Padding(0, 9),
					style.Gap(9), style.Align(style.Center), style.Cursor(style.CursorPointer))
			k.paintMenuItem(c, button, selected)
			button.Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.Shrink(0), style.Radius(4),
					style.Background(func() style.Color {
						if options.Color != nil {
							return options.Color(name)
						}
						return k.styleTheme(c).Accent
					})).PassThrough(true)
				ui.Text(name).Style(style.Grow(1), style.MinWidth(0), style.SingleLine(true), k.textStyle("menuItem")).PassThrough(true)
			})
			if options.OnSelect != nil {
				button.OnClick(func() { options.OnSelect(name) })
			}
		},
	})
}
