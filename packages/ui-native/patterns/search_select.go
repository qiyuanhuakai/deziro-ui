// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modescope"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/searchtext"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"golang.org/x/text/unicode/norm"
)

// SelectOption.Value is the stable identity. Labels may repeat.
type SelectOption struct {
	Value, Label string
	// FontFamily previews a font in a searchable select without styling the query.
	FontFamily string
	Disabled   bool
}

// For small lists keep every option accessible. Larger popups own a MyGo virtual viewport.
const virtualChoiceThreshold = 50

type choiceIndex struct {
	values  []string
	byValue map[string]SelectOption
}

func indexChoices(options []SelectOption) choiceIndex {
	choices := choiceIndex{make([]string, 0, len(options)), make(map[string]SelectOption, len(options))}
	for _, o := range options {
		if _, ok := choices.byValue[o.Value]; ok {
			continue
		}
		choices.values = append(choices.values, o.Value)
		choices.byValue[o.Value] = o
	}
	return choices
}
func (x choiceIndex) label(v string) string  { return x.byValue[v].Label }
func (x choiceIndex) disabled(v string) bool { return x.byValue[v].Disabled }

func (k *Inputs) Select(c *ui.Context, selected *ui.Signal[string], label string, options []SelectOption, disabled bool) ui.Element {
	choices := indexChoices(options)
	name := func() string {
		if option, ok := choices.byValue[selected.Get()]; ok {
			return option.Label
		}
		return label
	}
	return k.selectControl(c, ui.SelectBase(selected), label, choices, disabled, name, func(v string) bool { return selected.Get() == v })
}

// MultiSelect toggles options by stable value, keeping the popup open. The
// caller owns the selection. MyGo commits the values in displayed order.
func (k *Inputs) MultiSelect(c *ui.Context, selected *ui.Signal[[]string], label string, options []SelectOption, disabled bool) ui.Element {
	choices := indexChoices(options)
	name := func() string {
		var names []string
		for _, v := range selected.Get() {
			if o, ok := choices.byValue[v]; ok {
				names = append(names, o.Label)
			}
		}
		if len(names) == 0 {
			return label
		}
		return strings.Join(names, ", ")
	}
	return k.selectControl(c, ui.SelectBaseMultiple(selected), label, choices, disabled, name, func(v string) bool { return slices.Contains(selected.Get(), v) })
}

func (k *Inputs) selectControl(c *ui.Context, parts *ui.SelectParts[string], label string, choices choiceIndex, disabled bool, name func() string, chosen func(string) bool) ui.Element {
	trigger := parts.Trigger.Label(label).Value(name).Disabled(disabled).DimDisabled(false).FocusRing(false)
	current := modescope.Follow(c, k)
	rest := k.look.Select
	widgetpaint.PaintFunc(trigger, func() theme.WidgetStyle { return current().look.Select }).Style(s.Width(rest.Width), s.MaxWidth(s.Percent(100)), s.Height(rest.Height),
		s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			look := &current().look
			return s.Of(s.Hover(widgetpaint.Attrs(look.Hover)), s.Focused(widgetpaint.Attrs(look.Focus)), s.Disabled(widgetpaint.Attrs(look.Disabled), s.Cursor(s.CursorDefault)))
		}))
	widgetpaint.Animate(trigger, rest, k.look.TransitionMs)
	trigger.Children(func() {
		k.selectFace(name, current, disabled)
	})
	parts.Popup(func(panel ui.Element) {
		menu, list := ui.Untrack(func() theme.WidgetStyle { return current().selectMenu(c) }), k.look.MenuList
		widgetpaint.PaintFunc(panel, func() theme.WidgetStyle { return current().selectMenu(c) }).Style(s.Width(menu.Width), s.Y(menu.MarginTop))
		padding := s.Padding(list.Padding[0], list.Padding[1:]...)
		row := func(v string, item ui.Element) {
			option := choices.byValue[v]
			rest := k.look.Option
			item.Label(option.Label).DimDisabled(false).Style(s.Cursor(s.CursorPointer))
			widgetpaint.PaintFunc(item, func() theme.WidgetStyle { return current().look.Option }).Style(s.Height(rest.Height), s.Dynamic(func() s.Attr {
				look := &current().look
				hot := look.Option
				hot.Fill = look.Selected.Fill
				return s.Of(s.Hover(widgetpaint.Attrs(hot)), s.Focused(widgetpaint.Attrs(hot)),
					s.Checked(widgetpaint.Attrs(look.Selected)), s.Disabled(widgetpaint.Attrs(look.OptionDisabled), s.Cursor(s.CursorDefault)))
			}))
			widgetpaint.Animate(item, rest, k.look.TransitionMs)
			item.Children(func() {
				if option.FontFamily != "" {
					rest.Font = option.FontFamily
				}
				styledInputText(ui.Text(option.Label), rest).Style(s.SingleLine(true), s.MinWidth(0), s.TextColor(func() s.Color {
					if option.Disabled {
						return widgetpaint.Color(current().look.OptionDisabled.Text)
					}
					if chosen(v) {
						return widgetpaint.Color(current().look.Selected.Text)
					}
					return widgetpaint.Color(current().look.Option.Text)
				})).PassThrough(true)
			})
		}
		if len(choices.values) > virtualChoiceThreshold {
			// Items owns the scroll viewport, including keyboard jumps to
			// rows which have never been mounted. Never nest scroll owners.
			parts.Items(choices.values, row).ItemLabel(choices.label).ItemDisabled(choices.disabled).RowHeight(k.look.Option.Height).Style(padding)
			return
		}
		panel.Style(s.Overflow(s.Scroll))
		ui.Column().Style(padding).Children(func() {
			for _, v := range choices.values {
				row(v, parts.Item(v).Key(v).Disabled(choices.disabled(v)))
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

func (k *Inputs) selectFace(name func() string, current func() *Inputs, disabled bool) {
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.PaddingX(10), s.Align(s.Center)).Children(func() {
		ui.Text(name).Style(s.Dynamic(func() s.Attr {
			if disabled {
				return widgetpaint.Text(current().look.Disabled)
			}
			return widgetpaint.Text(current().look.Select)
		}), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
	})
	indicator := k.look.Indicator
	selectIndicator(ui.Row().Style(s.Width(indicator.Width), s.Height(indicator.Height), s.Align(s.Center), s.Justify(s.Center)), current)
}

func selectIndicator(row ui.Element, current func() *Inputs) {
	widgetpaint.PaintFunc(row, func() theme.WidgetStyle { return current().look.Indicator }).Children(func() {
		ui.Icon(controls.Glyph("ChevronDown")).Style(s.Width(20), s.Height(20), s.TextColor(func() s.Color { return widgetpaint.Color(current().look.Indicator.Text) })).PassThrough(true)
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
	current := modescope.Follow(c, k)
	base := func() theme.WidgetStyle {
		if options.Disabled {
			return current().look.Disabled
		}
		return current().look.Select
	}
	box := ui.Box().Style(s.Width(s.Percent(100)), s.MinWidth(0), s.Height(height))
	query := ui.NewSignal("")
	choices := indexChoices(options.Choices)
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
			if choice, ok := choices.byValue[options.Value.Get()]; ok {
				return choice
			}
		}
		return SelectOption{Label: options.Placeholder}
	}
	box.Children(func() {
		parts := ui.ComboboxBase(query)
		input := parts.Input
		indicator := k.look.Indicator
		end := max(20, indicator.Width) + 4
		field := input.Element.Label(options.Label).Disabled(disabled).FocusRing(false)
		widgetpaint.Animate(field, k.look.Select, k.look.TransitionMs)
		widgetpaint.PaintFunc(field, base).Style(s.Width(s.Percent(100)), s.Height(s.Percent(100)),
			s.PaddingStart(9), s.PaddingEnd(end), s.Dynamic(func() s.Attr {
				look := &current().look
				return s.Of(s.Focused(widgetpaint.Attrs(look.Focus)), s.Hover(widgetpaint.Attrs(look.Hover)), s.Disabled(widgetpaint.Attrs(look.Disabled)))
			}),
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
				return widgetpaint.Color(current().look.Query.Text)
			}
			return s.Transparent
		}))
		ui.Row().Style(s.Position(s.Absolute), s.Left(9), s.Right(end), s.Top(0), s.Bottom(0), s.Align(s.Center)).
			PassThrough(true).Hidden(filtering).Children(func() {
			ui.Text(func() string { return selectedChoice().Label }).Style(
				s.Dynamic(func() s.Attr { return widgetpaint.Text(base()) }),
				s.Grow(1), s.MinWidth(0), s.SingleLine(true),
				s.Font(func() string {
					if family := selectedChoice().FontFamily; family != "" {
						return family
					}
					return base().Font
				}),
			).PassThrough(true)
		})
		selectIndicator(ui.Row().Style(s.Position(s.Absolute), s.Right(3), s.Top(0), s.Bottom(0), s.Width(indicator.Width),
			s.Align(s.Center), s.Justify(s.Center)).PassThrough(true), current)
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
			menu, list := ui.Untrack(func() theme.WidgetStyle { return current().selectMenu(c) }), k.look.MenuList
			widgetpaint.PaintFunc(panel.Style(s.Width(func() float32 { return fieldSize.Get().Width }), s.MarginTop(menu.MarginTop)), func() theme.WidgetStyle { return current().selectMenu(c) })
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
			// The visual label may be shared by several values (e.g. a font
			// family). Keep the actual identity through filtering and reuse.
			virtual := len(options.Choices) > virtualChoiceThreshold
			draw := func(choice SelectOption, row ui.Element) {
				appearance := k.look.Option
				row.Label(choice.Label)
				if choice.Disabled {
					appearance = k.look.OptionDisabled
					widgetpaint.PaintFunc(row.Disabled(true), func() theme.WidgetStyle { return current().look.OptionDisabled })
				} else {
					selected := func() bool { return options.Value != nil && options.Value.Get() == choice.Value }
					row.AccessSelected(selected).Style(s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
						highlight := widgetpaint.Attrs(current().look.OptionFocused)
						return s.Of(s.Checked(highlight), s.Hover(highlight))
					})).
						OnClick(func() {
							if virtual {
								query.Set(choice.Label)
								parts.Close()
							}
							commit(choice.Value)
						})
					row.Style(s.Dynamic(func() s.Attr {
						if selected() {
							return widgetpaint.Attrs(current().look.Selected)
						}
						return widgetpaint.Attrs(current().look.Option)
					}))
					if !virtual && ui.Untrack(selected) && !ui.Untrack(parts.Filtering) {
						// Schedule the first reveal as the row is attached. A
						// watch of its size runs after the first popup layout.
						row.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, NearestContainer: true})
					}
				}
				row.Style(s.Width(s.Percent(100)), s.MinWidth(0), s.MinHeight(appearance.Height), s.Align(s.Center))
				row.Children(func() {
					option := appearance
					if choice.FontFamily != "" {
						option.Font = choice.FontFamily
					}
					formText(c, choice.Label, option).Style(s.TextColor(func() s.Color {
						if choice.Disabled {
							return widgetpaint.Color(current().look.OptionDisabled.Text)
						}
						return widgetpaint.Color(current().look.Option.Text)
					}), s.MinWidth(0), s.Grow(1), s.SingleLine(true)).PassThrough(true)
				})
			}
			padding := s.Padding(list.Padding[0], list.Padding[1:]...)
			if virtual {
				height := max(1, k.look.Option.Height)
				values := ui.NewMemoFunc(func() []string {
					if !parts.Filtering() {
						return choices.values
					}
					filtered := items()
					values := make([]string, len(filtered))
					for i, o := range filtered {
						values[i] = o.Value
					}
					return values
				}, nil)
				panel.Style(s.MaxHeight(available))
				rows := parts.Items(values, func(value string, row ui.Element) { draw(choices.byValue[value], row) }).
					ItemLabel(choices.label).ItemDisabled(choices.disabled).RowHeight(height)
				rows.Style(padding)
				if options.Value != nil && !parts.Filtering() {
					// Jump before the popup's first paint. Waiting for a size
					// watcher briefly exposes row zero and can fight a user's
					// next scroll. Center using whole rows and preserve the
					// typed query when a filter reopens the panel.
					at := slices.Index(choices.values, options.Value.Peek())
					if at > 0 {
						room := ui.Untrack(available) - list.Padding[0] - list.Padding[2]
						above := max(0, (int(room/height)-1)/2)
						rows.ScrollTo(0, float32(max(0, at-above))*height)
					}
				}
			} else {
				ui.ScrollView().Style(s.Width(s.Percent(100)), s.MaxHeight(available)).Children(func() {
					ui.Column().Style(s.Width(s.Percent(100)), padding).Children(func() {
						ui.For(items, func(choice SelectOption) string { return choice.Value }, func(choice SelectOption) {
							if choice.Disabled {
								draw(choice, ui.Row().Role(ui.RoleOption))
								return
							}
							draw(choice, parts.Item(choice.Label))
						})
					})
				})
			}
			parts.Empty(func() {
				ui.Show(func() bool { return len(items()) == 0 && options.NoMatches != "" }, func() {
					empty := k.look.OptionDisabled
					widgetpaint.PaintFunc(ui.Row().Style(s.Height(empty.Height), s.Align(s.Center), s.Justify(s.Center)), func() theme.WidgetStyle { return current().look.OptionDisabled }).
						Children(func() {
							formText(c, options.NoMatches, empty).Style(s.Dynamic(func() s.Attr { return widgetpaint.Text(current().look.OptionDisabled) }), s.SingleLine(true)).PassThrough(true)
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
