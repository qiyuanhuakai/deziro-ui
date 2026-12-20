// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/searchtext"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"golang.org/x/text/unicode/norm"
)

type SelectOption struct {
	Value, Label string
	// FontFamily previews a font in a searchable select without styling the query.
	FontFamily string
	Disabled   bool
}

func (k *Inputs) Select(c *ui.Context, selected *ui.Signal[string], label string, options []SelectOption, disabled bool) ui.Element {
	name := func() string {
		value := selected.Get()
		for _, option := range options {
			if option.Value == value {
				return option.Label
			}
		}
		return label
	}
	parts := ui.SelectBase(selected)
	trigger := parts.Trigger.Label(label).Disabled(disabled).DimDisabled(false).FocusRing(false)
	rest, hover, focus := k.look.Select, k.look.Hover, k.look.Focus
	disabledStyle := k.look.Disabled
	widgetpaint.Paint(trigger, rest).Style(s.Width(rest.Width), s.MaxWidth(s.Percent(100)), s.Height(rest.Height),
		s.Cursor(s.CursorPointer), widgetpaint.State(s.Hover, hover), widgetpaint.State(s.Focused, focus),
		widgetpaint.State(s.Disabled, disabledStyle, s.Cursor(s.CursorDefault)))
	widgetpaint.Animate(trigger, rest, k.look.TransitionMs)
	trigger.Children(func() {
		appearance := rest
		if disabled {
			appearance = disabledStyle
		}
		k.selectFace(name, appearance)
	})
	parts.Popup(func(panel ui.Element) {
		menu, list := k.selectMenu(c), k.look.MenuList
		widgetpaint.Paint(panel, menu).Style(s.Width(menu.Width), s.Y(menu.MarginTop))
		ui.Column().Style(s.Padding(list.Padding[0], list.Padding[1:]...)).Children(func() {
			for _, option := range options {
				rest, chosen := k.look.Option, k.look.Selected
				hot := rest
				hot.Fill = chosen.Fill
				item := parts.Item(option.Value).Key(option.Value).Label(option.Label).Disabled(option.Disabled).
					DimDisabled(false).Style(s.Cursor(s.CursorPointer))
				widgetpaint.Paint(item, rest).Style(s.Height(rest.Height), widgetpaint.State(s.Hover, hot), widgetpaint.State(s.Focused, hot),
					widgetpaint.State(s.Checked, chosen), widgetpaint.State(s.Disabled, k.look.OptionDisabled, s.Cursor(s.CursorDefault)))
				widgetpaint.Animate(item, rest, k.look.TransitionMs)
				item.Children(func() {
					styledInputText(ui.Text(option.Label), rest).Style(s.TextColor(func() s.Color {
						if option.Disabled {
							return widgetpaint.Color(k.look.OptionDisabled.Text)
						}
						if selected.Get() == option.Value {
							return widgetpaint.Color(chosen.Text)
						}
						return widgetpaint.Color(rest.Text)
					})).PassThrough(true)
				})
			}
		})
	})
	return trigger
}

func (k *Inputs) selectMenu(c *ui.Context) theme.WidgetStyle {
	if k.recipe == nil {
		return k.look.Menu
	}
	return k.recipe.DesktopOverlay("menu", k.look.Menu, c.Preferences().ReduceTransparency)
}

func (k *Inputs) selectFace(name func() string, appearance theme.WidgetStyle) {
	ui.Row().Style(s.Grow(1), s.PaddingX(10), s.Align(s.Center)).Children(func() {
		styledInputText(ui.Text(name), appearance).Style(s.Grow(1)).PassThrough(true)
	})
	indicator := k.look.Indicator
	widgetpaint.Paint(ui.Row().Style(s.Width(indicator.Width), s.Height(indicator.Height), s.Align(s.Center), s.Justify(s.Center)), indicator).
		Children(func() {
			ui.Icon(controls.Glyph("ChevronDown")).Style(s.Width(20), s.Height(20), s.TextColor(widgetpaint.Color(indicator.Text))).PassThrough(true)
		})
}

type SearchSelectOptions struct {
	Label, Placeholder, NoMatches string
	Value                         *ui.Signal[string]
	Choices                       []SelectOption
	Disabled                      bool
	DisabledWhen                  func() bool
	OnChange                      func(string)
}

// SearchSelect displays a committed choice separately from the search query.
// It reports only a choice from the list, using the option's value as its identity.
func (k *Inputs) SearchSelect(c *ui.Context, options SearchSelectOptions) ui.Element {
	return k.searchSelect(c, options, k.look.Select.Height, 300, filterSearchChoices)
}

func (k *Inputs) searchSelect(c *ui.Context, options SearchSelectOptions, height, maxPopupHeight float32,
	filter func([]SelectOption, string) []SelectOption,
) ui.Element {
	base := k.look.Select
	box := ui.Box().Style(s.Width(s.Percent(100)), s.MinWidth(0), s.Height(height))
	query := ui.NewSignal("")
	disabled := func() bool { return options.Disabled || options.DisabledWhen != nil && options.DisabledWhen() }
	commit := func(value string) {
		if options.Value == nil || disabled() || options.Value.Peek() == value {
			return
		}
		options.Value.Set(value)
		if options.OnChange != nil {
			options.OnChange(value)
		}
	}
	selectedChoice := func() SelectOption {
		if options.Value != nil {
			value := options.Value.Get()
			for _, choice := range options.Choices {
				if choice.Value == value {
					return choice
				}
			}
		}
		return SelectOption{Label: options.Placeholder}
	}
	box.Children(func() {
		parts := ui.ComboboxBase(query)
		input := parts.Input
		indicator := k.look.Indicator
		end := max(20, indicator.Width) + 4
		focused := k.look.Focus
		hover := k.look.Hover
		if options.Disabled {
			base = k.look.Disabled
		}
		field := input.Element.Label(options.Label).Disabled(disabled).FocusRing(false)
		widgetpaint.Paint(field, widgetpaint.Animate(field, base, k.look.TransitionMs)).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)),
			s.PaddingStart(9), s.PaddingEnd(end), widgetpaint.State(s.Focused, focused), widgetpaint.State(s.Hover, hover),
			widgetpaint.State(s.Disabled, k.look.Disabled),
			s.Cursor(func() s.CursorShape {
				if parts.Open() && !disabled() {
					return s.CursorText
				}
				if disabled() {
					return s.CursorDefault
				}
				return s.CursorPointer
			}))
		queryAppearance := k.look.Query
		filtering := func() bool { return parts.Open() && parts.Filtering() }
		styledInputText(field, queryAppearance).Style(s.TextColor(func() s.Color {
			if filtering() {
				return widgetpaint.Color(queryAppearance.Text)
			}
			return s.Transparent
		}))
		ui.Row().Style(s.Position(s.Absolute), s.Left(9), s.Right(end), s.Top(0), s.Bottom(0), s.Align(s.Center)).
			PassThrough(true).Hidden(filtering).Children(func() {
			styledInputText(ui.Text(func() string { return selectedChoice().Label }), base).Style(
				s.Grow(1), s.MinWidth(0), s.SingleLine(true),
				s.Font(func() string {
					if family := selectedChoice().FontFamily; family != "" {
						return family
					}
					return base.Font
				}),
			).PassThrough(true)
		})
		widgetpaint.Paint(ui.Row().Style(s.Position(s.Absolute), s.Right(3), s.Top(0), s.Bottom(0), s.Width(indicator.Width),
			s.Align(s.Center), s.Justify(s.Center)).PassThrough(true), indicator).
			Children(func() {
				ui.Icon(controls.Glyph("ChevronDown")).Style(s.Width(20), s.Height(20), s.TextColor(widgetpaint.Color(indicator.Text))).PassThrough(true)
			})
		if options.Disabled {
			return
		}
		if options.DisabledWhen != nil {
			ui.Watch(options.DisabledWhen, func(on, _ bool) {
				if on {
					parts.Close()
				}
			})
		}
		input.OnSubmit(func() {
			if disabled() {
				return
			}
			if !parts.Open() {
				parts.SetOpen(true)
			} else if !parts.Filtering() {
				parts.Close()
			} else {
				for _, choice := range filter(options.Choices, parts.Filter()) {
					if !choice.Disabled {
						commit(choice.Value)
						parts.Close()
						return
					}
				}
			}
		})
		ui.Watch(parts.Open, func(open, _ bool) {
			if open {
				input.SetTextSelection(0, utf8.RuneCountInString(query.Peek()))
			}
		})
		items := func() []SelectOption {
			if parts.Filtering() {
				return filter(options.Choices, parts.Filter())
			}
			return options.Choices
		}
		windowSize, fieldSize := c.Size(), field.Size()
		parts.Popup(func(panel ui.Element) {
			menu, list := k.selectMenu(c), k.look.MenuList
			widgetpaint.Paint(panel.Style(s.Width(func() float32 { return fieldSize.Get().Width }), s.MarginTop(menu.MarginTop)), menu)
			available := func() float32 {
				viewportHeight := windowSize.Get().Height
				height := fieldSize.Get().Height
				anchor := field.Bounds()
				room := max(anchor.Y, viewportHeight-anchor.Y-height)
				border := 2 * menu.BorderWidth
				if menu.BorderWidths != nil {
					border = menu.BorderWidths[0] + menu.BorderWidths[2]
				}
				return min(maxPopupHeight, max(0, room-menu.MarginTop-4-border-menu.Padding[0]-menu.Padding[2]))
			}
			ui.ScrollView().Style(s.Width(s.Percent(100)), s.MaxHeight(available)).Children(func() {
				ui.Column().Style(s.Width(s.Percent(100)), s.Padding(list.Padding[0], list.Padding[1:]...)).Children(func() {
					ui.For(items, func(choice SelectOption) string { return choice.Value }, func(choice SelectOption) {
						var row ui.Element
						appearance := k.look.Option
						if choice.Disabled {
							row = ui.Row().Role(ui.RoleOption).Label(choice.Label).Disabled(true)
							appearance = k.look.OptionDisabled
						} else {
							selected := func() bool { return options.Value != nil && options.Value.Get() == choice.Value }
							highlight := k.look.OptionFocused
							row = parts.Item(choice.Label).Label(choice.Label).
								AccessSelected(selected).Style(s.Cursor(s.CursorPointer),
								widgetpaint.State(s.Checked, highlight), widgetpaint.State(s.Hover, highlight)).
								OnClick(func() { commit(choice.Value) })
							row.Style(s.Dynamic(func() s.Attr {
								if selected() {
									return widgetpaint.Attrs(k.look.Selected)
								}
								return widgetpaint.Attrs(appearance)
							}))
							size := row.Size()
							ui.Watch(func() bool { return selected() && !parts.Filtering() && size.Get().Height > 0 }, func(show, _ bool) {
								if show {
									row.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.End})
								}
							})
						}
						row.Style(s.Width(s.Percent(100)), s.MinWidth(0), s.MinHeight(appearance.Height), s.Align(s.Center))
						if choice.Disabled {
							widgetpaint.Paint(row, appearance)
						}
						row.Children(func() {
							option := appearance
							if choice.FontFamily != "" {
								option.Font = choice.FontFamily
							}
							formText(c, choice.Label, option).Style(s.MinWidth(0), s.Grow(1)).PassThrough(true)
						})
					})
					parts.Empty(func() {
						ui.Show(func() bool { return len(items()) == 0 && options.NoMatches != "" }, func() {
							empty := k.look.OptionDisabled
							widgetpaint.Paint(ui.Row().Style(s.Height(empty.Height), s.Align(s.Center), s.Justify(s.Center)), empty).
								Children(func() { formText(c, options.NoMatches, empty).Style(s.SingleLine(true)).PassThrough(true) })
						})
					})
				})
			})
		})
	})
	return box
}

func filterSearchChoices(choices []SelectOption, query string) []SelectOption {
	terms := strings.Fields(searchSelectText(query))
	if len(terms) == 0 {
		return choices
	}
	var matches []SelectOption
	for _, choice := range choices {
		if matchesSelectOption(choice, terms, false) {
			matches = append(matches, choice)
		}
	}
	if len(matches) == 0 {
		for _, choice := range choices {
			if matchesSelectOption(choice, terms, true) {
				matches = append(matches, choice)
			}
		}
	}
	return matches
}

func searchSelectText(text string) string {
	return strings.Map(func(char rune) rune {
		if char >= '\u0300' && char <= '\u036f' {
			return -1
		}
		return char
	}, norm.NFD.String(strings.ToLower(text)))
}

func matchesSelectOption(option SelectOption, terms []string, allowTypo bool) bool {
	haystack := searchSelectText(option.Label + " " + option.Value)
	missing := ""
	for _, term := range terms {
		if strings.Contains(haystack, term) {
			continue
		}
		if !allowTypo || missing != "" || utf8.RuneCountInString(term) < 4 {
			return false
		}
		missing = term
	}
	if missing == "" {
		return true
	}
	for _, word := range strings.FieldsFunc(haystack, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsNumber(char)
	}) {
		if searchtext.WithinOneEdit(missing, word) {
			return true
		}
	}
	return false
}

func styledInputText(element ui.Element, look theme.WidgetStyle) ui.Element {
	return element.Style(widgetpaint.Text(look))
}
