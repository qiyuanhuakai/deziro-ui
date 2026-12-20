// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

var searchGlyph = glyphs.Load("Search")
var clearGlyph = glyphs.Load("X")

// Search renders an optional, controlled filter group below the input.
func (k *Toolbar) Search(c *ui.Context, query *ui.Signal[string], options controls.SearchFieldOptions, filter *ui.Signal[string], filters []controls.FilterOption) {
	if query == nil {
		return
	}
	appearance := k.SearchAppearance(c)
	frame := ui.Column()
	appearance.Frame(frame)
	frame.Children(func() {
		controls.SearchField(query, options, appearance.Field)
		if filter != nil && len(filters) > 0 {
			controls.FilterGroup(filter, filters, appearance.Filters)
		}
	})
}

type ToolbarSearchAppearance struct {
	Frame   func(ui.Element)
	Field   controls.SearchFieldAppearance
	Filters controls.FilterGroupAppearance
}

func (k *Toolbar) SearchAppearance(c *ui.Context) ToolbarSearchAppearance {
	frame, filters := k.look.Search, k.look.Filters
	return ToolbarSearchAppearance{
		Frame: func(element ui.Element) {
			widgetpaint.Paint(element, frame).Style(s.MarginTop(frame.MarginTop))
		},
		Field: queryPaint(k.look.Query),
		Filters: controls.FilterGroupAppearance{
			Group: func(row ui.Element) { widgetpaint.Paint(row.Style(s.Gap(filters.ColumnGap)), filters) },
			Choice: func(button ui.Element, filter controls.FilterOption, selected func() bool) {
				style, active := k.look.Filter, k.look.SelectedFilter
				appearance := func() theme.WidgetStyle {
					if selected() {
						return active
					}
					return style
				}
				widgetpaint.Animate(button, style, k.look.TransitionMs)
				button.Style(s.Dynamic(func() s.Attr {
					current, palette := appearance(), c.Theme()
					fill := widgetpaint.Color(current.Fill)
					if fill.A == 0 {
						fill = palette.Surface
					}
					strength := float32(.45)
					if selected() {
						strength = .25
					}
					return s.Of(widgetpaint.Attrs(current), s.Height(current.Height), s.Hover(s.Background(fill.Mix(palette.Selection, strength))),
						s.Pressed(s.Background(fill.Mix(palette.Selection, .8))))
				})).Children(func() {
					formText(c, filter.Label, style).Style(s.TextColor(func() s.Color { return widgetpaint.Color(appearance().Text) }))
				})
			},
		},
	}
}

// PanelSearch draws a standalone input without filters or an outer frame.
func (k *Toolbar) PanelSearch(query *ui.Signal[string], options controls.SearchFieldOptions) *ui.TextInputElement {
	if query == nil {
		return nil
	}
	return controls.SearchField(query, options, queryPaint(k.look.PanelQuery))
}

func queryPaint(part theme.QueryAppearance) controls.SearchFieldAppearance {
	field, placeholder, icon := part.Field, part.Placeholder, part.Icon
	return controls.SearchFieldAppearance{
		Frame: func(box ui.Element) { box.Style(s.Height(field.Height)) },
		Input: func(element ui.Element) {
			widgetpaint.Paint(element, field).Style(widgetpaint.FieldPadding(field)).Style(widgetpaint.Text(field)).Style(s.PlaceholderColor(widgetpaint.Color(placeholder.Text)))
		},
		Icon: func() {
			ui.Icon(searchGlyph).Style(s.Position(s.Absolute), s.Left(icon.Left), s.Top((field.Height-icon.Height)/2),
				s.Width(icon.Width), s.Height(icon.Height), s.TextColor(widgetpaint.Color(icon.Text))).PassThrough(true)
		},
	}
}

type SearchPlacement uint8

const (
	ContentSearch SearchPlacement = iota
	RailSearch
	PopupSearch
)

type NavigationSearchOptions struct {
	Placement         SearchPlacement
	Query             *ui.Signal[string]
	Label, ClearLabel string
	Disabled          bool
	DisabledWhen      func() bool
	OnKey             func(ui.TextKey) bool
}

// NavigationSearch draws a search input with an optional clear button.
// Clearing a query returns keyboard focus to the same input.
func (k *Toolbar) NavigationSearch(c *ui.Context, options NavigationSearchOptions) *ui.TextInputElement {
	if options.Query == nil {
		return nil
	}
	disabled := func() bool { return options.Disabled || (options.DisabledWhen != nil && options.DisabledWhen()) }
	var input *ui.TextInputElement
	container := ui.Column().Style(s.Width(s.Percent(100)), s.MinWidth(0))
	part := k.look.ContentQuery
	switch options.Placement {
	case RailSearch:
		part = k.look.RailQuery
	case PopupSearch:
		part = k.look.PopupQuery
	default:
		container.Style(s.Padding(2, 7, 6, 3))
		part.Icon.Left = max(0, part.Icon.Left-3)
	}
	container.Children(func() {
		input = controls.SearchField(options.Query, controls.SearchFieldOptions{
			Label: options.Label, Placeholder: options.Label, OnKey: options.OnKey,
			Popup: func(field ui.Element) {
				if options.Disabled || options.ClearLabel == "" {
					return
				}
				style := k.look.Clear
				button := ui.ButtonBase().Style(s.Position(s.Absolute), s.Right(4), s.Top(4), s.Width(style.Width),
					s.Height(style.Height), s.Cursor(s.CursorPointer)).Label(options.ClearLabel).
					Hidden(func() bool { return disabled() || options.Query.Get() == "" })
				widgetpaint.Paint(button, widgetpaint.Interactive(c, button, style, false, k.look.TransitionMs)).Children(func() {
					size := k.look.ClearIcon
					ui.Icon(clearGlyph).Style(s.Width(size.Width), s.Height(size.Height), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
				})
				button.OnClick(func() {
					options.Query.Set("")
					field.Focus()
				})
			},
		}, queryPaint(part))
		input.Disabled(disabled)
	})
	return input
}
