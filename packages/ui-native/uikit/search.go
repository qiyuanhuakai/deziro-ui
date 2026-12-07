package uikit

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SearchMode struct {
	ID    string
	Label string
}

type SearchOptions struct {
	Query       *ui.Signal[string]
	Mode        *ui.Signal[string]
	Modes       []SearchMode
	Label       string
	Placeholder string
	ClearLabel  string
	Error       string
	Results     int
	Loading     bool
}

func (k Kit) SearchBar(c *ui.Context, options SearchOptions) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		field, modeBox := k.style("searchInput"), k.style("searchModes")
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(field.Height)).Children(func() {
				input := ui.TextInputBase(options.Query).Placeholder(options.Placeholder).Label(options.Label).FocusRing(false)
				styledText(paintTextField(input, field), field).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)),
					s.Focused(s.BorderColor(s.Palette.Accent)))
				icon := k.style("searchIcon")
				ui.Icon(headerIcons["search"]).Style(s.Position(s.Absolute), s.Left(10), s.Top((field.Height-icon.Height)/2),
					s.Width(icon.Width), s.Height(icon.Height), s.TextColor(styleColor(icon.Text))).PassThrough(true)
				ui.Show(func() bool { return options.Query.Get() != "" }, func() {
					clear := k.style("searchClear")
					k.button(c, "×", "searchClear").Label(options.ClearLabel).
						Style(s.Position(s.Absolute), s.Right(8), s.Top((field.Height-clear.Height)/2), s.Width(clear.Width)).
						OnClick(func() { options.Query.Set("") })
				})
			})
			paint(ui.Row().Style(s.Width(modeBox.Width), s.Height(modeBox.Height), s.Gap(2), s.Align(s.Center)), modeBox).
				Children(func() {
					for _, mode := range options.Modes {
						k.searchModeButton(c, mode, func() bool { return options.Mode.Get() == mode.ID }).
							OnClick(func() { options.Mode.Set(mode.ID) })
					}
				})
		})
		switch {
		case options.Error != "":
			style := k.style("searchError")
			text(c, options.Error, style).Style(s.Padding(style.Padding[0], style.Padding[1:]...))
		case options.Loading:
			style := k.style("searchSpinner")
			ui.Box().Style(s.Width(style.Width), s.Height(style.Height), s.AlignSelf(s.Center),
				s.BorderWidth(style.BorderWidth), s.BorderColor(styleColor(style.Border)), s.Radius(style.Radius)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Line(r.X+3, r.Y+2, r.X+r.W-3, r.Y+2, 2, s.Palette.Accent)
				})
		case options.Results > 0:
			style := k.style("searchCount")
			text(c, fmt.Sprintf("找到 %d 条结果", options.Results), style).Style(s.Padding(style.Padding[0], style.Padding[1:]...)).
				Hidden(func() bool { return options.Query.Get() == "" })
		}
	})
}

func (k Kit) searchModeButton(c *ui.Context, mode SearchMode, selected func() bool) ui.Element {
	style := k.style("searchMode")
	active := k.style("searchModeSelected")
	button := paint(ui.ButtonBase().Label(mode.Label).Checked(selected).Style(s.Height(style.Height), s.Cursor(s.CursorPointer)), style).
		Style(widgetStatePaint(s.Checked, active))
	glyph := mode.Label
	switch mode.ID {
	case "fuzzy":
		glyph = "≈"
	case "regex":
		glyph = ".*"
	}
	caption := strings.TrimSpace(strings.TrimPrefix(mode.Label, glyph))
	button.Children(func() {
		symbol, label := k.style("searchModeIcon"), k.style("searchModeLabel")
		color := s.TextColor(func() s.Color {
			if selected() {
				return styleColor(active.Text)
			}
			return styleColor(style.Text)
		})
		ui.Row().Style(s.Gap(style.ColumnGap), s.Align(s.Center)).Children(func() {
			text(c, glyph, symbol).Style(color)
			if caption != "" {
				text(c, caption, label).Style(color, s.Opacity(label.Opacity))
			}
		})
	})
	return button
}
