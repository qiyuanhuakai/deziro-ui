// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// SearchTools draws a mode selector, filters and recent queries in the caller’s window.
type SearchTools struct{ look theme.SearchToolsAppearance }

func NewSearchTools(look theme.SearchToolsAppearance, font string, opacity func() int) *SearchTools {
	if font != "" || opacity != nil {
		for _, part := range []*theme.WidgetStyle{
			&look.Filter,
			&look.FilterSelected,
			&look.FilterAction,
			&look.SearchInput,
			&look.SearchIcon,
			&look.SearchModes,
			&look.SearchMode,
			&look.SearchModeSelected,
			&look.SearchModeIcon,
			&look.SearchModeLabel,
			&look.SearchSpinner,
			&look.SearchError,
			&look.SearchCount,
			&look.SearchClear,
			&look.Match,
			&look.History,
			&look.HistoryItem,
			&look.HistoryIcon,
			&look.HistoryEmpty,
			&look.Highlight,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	return &SearchTools{look: look}
}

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

// SearchBar shows a query with optional modes. The host formats result counts.
func (k *SearchTools) SearchBar(c *ui.Context, options SearchOptions, resultLabel func(int) string) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		field, modeBox := k.look.SearchInput, k.look.SearchModes
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Height(field.Height)).Children(func() {
				input := ui.TextInputBase(options.Query).Placeholder(options.Placeholder).Label(options.Label).FocusRing(false)
				styledInputText(widgetpaint.Paint(input, field).Style(widgetpaint.FieldPadding(field)), field).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)),
					s.Focused(s.BorderColor(s.Palette.Accent)))
				icon := k.look.SearchIcon
				ui.Icon(controls.Glyph("Search")).Style(s.Position(s.Absolute), s.Left(10), s.Top((field.Height-icon.Height)/2),
					s.Width(icon.Width), s.Height(icon.Height), s.TextColor(widgetpaint.Color(icon.Text))).PassThrough(true)
				ui.Show(func() bool { return options.Query.Get() != "" }, func() {
					clear := k.look.SearchClear
					captionButton(c, "×", clear, k.look.TransitionMs).Label(options.ClearLabel).
						Style(s.Position(s.Absolute), s.Right(8), s.Top((field.Height-clear.Height)/2), s.Width(clear.Width)).
						OnClick(func() { options.Query.Set("") })
				})
			})
			widgetpaint.Paint(ui.Row().Style(s.Width(modeBox.Width), s.Height(modeBox.Height), s.Gap(2), s.Align(s.Center)), modeBox).
				Children(func() {
					for _, mode := range options.Modes {
						k.searchModeButton(c, mode, func() bool { return options.Mode.Get() == mode.ID }).
							OnClick(func() { options.Mode.Set(mode.ID) })
					}
				})
		})
		switch {
		case options.Error != "":
			style := k.look.SearchError
			formText(c, options.Error, style).Style(s.Padding(style.Padding[0], style.Padding[1:]...))
		case options.Loading:
			style := k.look.SearchSpinner
			ui.Box().Style(s.Width(style.Width), s.Height(style.Height), s.AlignSelf(s.Center),
				s.BorderWidth(style.BorderWidth), s.BorderColor(widgetpaint.Color(style.Border)), s.Radius(style.Radius)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					p.Line(r.X+3, r.Y+2, r.X+r.W-3, r.Y+2, 2, s.Palette.Accent)
				})
		case options.Results > 0 && resultLabel != nil:
			style := k.look.SearchCount
			formText(c, resultLabel(options.Results), style).Style(s.Padding(style.Padding[0], style.Padding[1:]...)).
				Hidden(func() bool { return options.Query.Get() == "" })
		}
	})
}

func (k *SearchTools) searchModeButton(c *ui.Context, mode SearchMode, selected func() bool) ui.Element {
	style := k.look.SearchMode
	active := k.look.SearchModeSelected
	button := widgetpaint.Paint(ui.ButtonBase().Label(mode.Label).Checked(selected).Style(s.Height(style.Height), s.Cursor(s.CursorPointer)), style).
		Style(widgetpaint.State(s.Checked, active))
	glyph := mode.Label
	switch mode.ID {
	case "fuzzy":
		glyph = "≈"
	case "regex":
		glyph = ".*"
	}
	caption := strings.TrimSpace(strings.TrimPrefix(mode.Label, glyph))
	button.Children(func() {
		symbol, label := k.look.SearchModeIcon, k.look.SearchModeLabel
		color := s.TextColor(func() s.Color {
			if selected() {
				return widgetpaint.Color(active.Text)
			}
			return widgetpaint.Color(style.Text)
		})
		ui.Row().Style(s.Gap(style.ColumnGap), s.Align(s.Center)).Children(func() {
			formText(c, glyph, symbol).Style(color)
			if caption != "" {
				formText(c, caption, label).Style(color, s.Opacity(label.Opacity))
			}
		})
	})
	return button
}

type FilterOption struct {
	ID    string
	Label string
	Count int
}

func (k *SearchTools) Filters(c *ui.Context, options []FilterOption, active *ui.Set[string], allLabel, clearLabel string) {
	ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
		captionButton(c, allLabel, k.look.FilterAction, k.look.TransitionMs).OnClick(func() {
			for _, option := range options {
				active.Add(option.ID)
			}
		})
		for _, option := range options {
			label := option.Label
			if option.Count >= 0 {
				label = fmt.Sprintf("%s %d", label, option.Count)
			}
			selected := k.look.FilterSelected
			captionButton(c, label, k.look.Filter, k.look.TransitionMs).Checked(func() bool { return active.Has(option.ID) }).
				Style(widgetpaint.State(s.Checked, selected, s.Height(selected.Height))).
				OnClick(func() { active.Toggle(option.ID) })
		}
		captionButton(c, clearLabel, k.look.FilterAction, k.look.TransitionMs).OnClick(func() { active.Clear() })
	})
}

func (k *SearchTools) MatchHighlight(_ *ui.Context, text, query string) {
	if spans := HighlightSpans(text, query, k.look.Highlight); spans != nil {
		styledInputText(ui.Spans(spans), k.look.Match)
	} else {
		ui.Text(text)
	}
}

func (k *SearchTools) SearchHistory(c *ui.Context, entries []string, emptyLabel string, onSelect func(string)) {
	panel := k.look.History
	widgetpaint.Paint(ui.Column().Style(s.Width(panel.Width), s.MarginTop(panel.Top)), panel).Children(func() {
		if len(entries) == 0 {
			style := k.look.HistoryEmpty
			widgetpaint.Paint(ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Height(style.Height)), style).
				Children(func() { formText(c, emptyLabel, style) })
			return
		}
		style := k.look.HistoryItem
		symbol := k.look.HistoryIcon
		for _, entry := range entries {
			row := widgetpaint.Paint(ui.ButtonBase().Label(entry).Style(s.Justify(s.Start), s.Height(style.Height), s.Gap(style.ColumnGap),
				s.Cursor(s.CursorPointer)), style)
			row.Children(func() {
				ui.Icon(controls.Glyph("Clock")).Style(s.Width(symbol.Width), s.Height(symbol.Height), s.TextColor(widgetpaint.Color(symbol.Text)), s.Opacity(symbol.Opacity))
				formText(c, entry, style)
			})
			row.OnClick(func() { onSelect(entry) })
		}
	})
}
