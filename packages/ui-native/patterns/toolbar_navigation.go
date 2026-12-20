// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k *Toolbar) Navigation(c *ui.Context, leading func(), actions []ToolbarAction, trailing func()) {
	row := k.look.Navigation
	widgetpaint.Paint(ui.Row().Style(s.Width(s.Percent(100)), s.MinHeight(row.Height), s.Gap(row.ColumnGap), s.Align(s.Center)), row).Children(func() {
		if leading != nil {
			leading()
		}
		for _, action := range actions {
			k.NavigationButton(c, action)
		}
		if trailing != nil {
			trailing()
		}
	})
}

// NavigationTitle shows the current choice in the wide layout, where the rail owns selection.
func (k *Toolbar) NavigationTitle(c *ui.Context, symbol *ui.SVG, label string) {
	style, iconStyle := k.look.NavigationTitle, k.look.NavigationIcon
	ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(5), s.Align(s.Center)).Tooltip(label).Children(func() {
		if symbol != nil {
			ui.Icon(symbol).Style(s.Width(iconStyle.Width), s.Height(iconStyle.Height),
				s.TextColor(widgetpaint.Color(iconStyle.Text)), s.Shrink(0)).PassThrough(true)
		}
		formText(c, label, style).Style(s.MinWidth(0), s.Shrink(1), s.SingleLine(true)).PassThrough(true)
	})
}

func (k *Toolbar) SelectionToolbar(c *ui.Context, options controls.BatchToolbarOptions) {
	style := k.look.Batch
	controls.BatchToolbar(c, options, controls.BatchToolbarAppearance{
		Container: func(row ui.Element) {
			widgetpaint.Paint(row.Style(s.GapX(style.ColumnGap), s.GapY(style.RowGap)), style)
		},
		Select: func(button ui.Element, options controls.BatchToolbarOptions) {
			k.paintBatchButton(c, button, k.look.BatchSelect, options.SelectLabel, options.SelectDisabled)
		},
		Count: func(count ui.Element) { count.Style(widgetpaint.Text(k.look.BatchCount)) },
		Action: func(button ui.Element, options controls.BatchToolbarOptions) {
			k.paintBatchButton(c, button, k.look.BatchAction, options.ActionLabel, options.ActionDisabled)
		},
	})
}

func (k *Toolbar) paintBatchButton(c *ui.Context, button ui.Element, style theme.WidgetStyle, label string, disabled func() bool) {

	button.Style(s.Height(style.Height), s.Shrink(0), s.Cursor(func() s.CursorShape {
		return formCursor(disabled != nil && disabled())
	})).FocusRing(true)
	widgetpaint.Paint(button, widgetpaint.Interactive(c, button, style, false, k.look.TransitionMs)).Children(func() {
		formText(c, label, style).Style(s.SingleLine(true)).PassThrough(true)
	})
}

func (k *Toolbar) NavigationButton(c *ui.Context, action ToolbarAction) ui.Element {
	button := k.paintNavigationButton(c, ui.ButtonBase(), action)
	if action.Run != nil {
		button.OnClick(action.Run)
	}
	return button
}

func (k *Toolbar) paintNavigationButton(c *ui.Context, button ui.Element, action ToolbarAction) ui.Element {
	style := k.look.NavigationButton
	if action.Active {
		style = k.look.NavigationSelected
	}
	button.Label(action.Label).Tooltip(action.Label).AccessSelected(action.Active).Disabled(action.Disabled).FocusRing(true).
		Style(s.Width(style.Width), s.Height(style.Height), s.Shrink(0), s.X(style.TranslateX), s.Y(style.TranslateY), s.Cursor(formCursor(action.Disabled)))
	widgetpaint.Paint(button, widgetpaint.Interactive(c, button, style, action.Active, k.look.TransitionMs)).Children(func() {
		if symbol := action.Icon; symbol != nil {
			ui.Icon(symbol).Style(s.Width(14), s.Height(14), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
		}
	})
	return button
}

type NavigationPickerOptions struct {
	Icon                                        *ui.SVG
	Label, SearchLabel, CreateLabel, EmptyLabel string
	Selected                                    func() string
	Choices                                     []PickerChoice
	Match                                       func(PickerChoice, string) bool
	OnChoose                                    func(string)
	OnCreate                                    func()
}

func (k *Toolbar) NavigationPicker(c *ui.Context, options NavigationPickerOptions) (ui.Element, *ui.Signal[bool]) {
	current := func() string {
		if options.Selected != nil {
			selected := options.Selected()
			for _, choice := range options.Choices {
				if choice.ID == selected {
					return choice.Label
				}
			}
		}
		return options.Label
	}
	trigger := ui.ButtonBase().Style(s.Height(27), s.Grow(1), s.MinWidth(72), s.Align(s.Center), s.Gap(5), s.Cursor(s.CursorPointer)).
		Label(func() string { return options.Label + ": " + current() }).Tooltip(current)
	size := c.Size()
	open := AnchoredPicker(trigger, AnchoredPickerOptions{
		Label: options.Label, Selected: options.Selected, Choices: options.Choices, Matches: options.Match, OnChoose: options.OnChoose,
	}, AnchoredPickerAppearance{
		RowHeight: 34, MaxHeight: max(38, min(size.Get().Height-165, 228)),
		Trigger: func(control ui.Element, open func() bool) {
			style := k.look.PickerTrigger
			widgetpaint.Paint(control.AccessSelected(open), widgetpaint.Interactive(c, control, style, false, k.look.TransitionMs)).Children(func() {
				if options.Icon != nil {
					ui.Icon(options.Icon).Style(s.Width(14), s.Height(14), s.Shrink(0), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
				}
				ui.Text(current).Style(widgetpaint.Text(style)).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
				ui.Icon(controls.Glyph("ChevronDown")).Style(s.Width(13), s.Height(13), s.Shrink(0), s.TextColor(widgetpaint.Color(style.Text))).PassThrough(true)
			})
		},
		Panel: func(panel ui.Element) {
			widgetpaint.Paint(panel.Style(s.Width(func() float32 { return min(420, max(0, size.Get().Width-12)) }), s.Y(3), s.Gap(6)),
				k.look.Menu.Root.Panel)
		},
		Query: func(query *ui.Signal[string], dismiss func()) *ui.TextInputElement {
			var input *ui.TextInputElement
			ui.Row().Style(s.Width(s.Percent(100)), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0)).Children(func() {
					input = k.NavigationSearch(c, NavigationSearchOptions{Placement: PopupSearch, Query: query, Label: options.SearchLabel})
				})
				if options.OnCreate != nil {
					k.NavigationButton(c, ToolbarAction{Icon: controls.Glyph("Plus"), Label: options.CreateLabel}).OnClick(func() {
						dismiss()
						options.OnCreate()
					})
				}
			})
			return input
		},
		Option: func(choice PickerChoice, selected, active func() bool) ui.Element {
			return k.libraryChoice(c, choice.PickerItem, selected, active, false, true)
		},
		Empty: func() { formText(c, options.EmptyLabel, k.look.Empty) },
	})
	return trigger, open
}

func (k *Toolbar) RailChoice(c *ui.Context, choice PickerItem, selected, collapsed bool) ui.Element {
	return k.libraryChoice(c, choice,
		func() bool { return selected }, func() bool { return false }, collapsed, false)
}

func (k *Toolbar) libraryChoice(c *ui.Context, choice PickerItem, selected, active func() bool, collapsed, popup bool) ui.Element {
	widget := func() theme.WidgetStyle {
		if popup {
			if selected() || active() {
				return k.look.Menu.Root.ActiveItem
			}
			return k.look.Menu.Root.Item
		}
		if selected() {
			return k.look.RailSelected
		}
		return k.look.RailItem
	}
	style := ui.Untrack(widget)
	// PickerResults owns the list row's click, focus and accessible label.
	// A nested button would capture the press before the row can activate.
	var button ui.Element
	if popup {
		button = ui.Row()
	} else {
		button = ui.ButtonBase().Label(choice.Label).AccessSelected(selected)
	}
	button.Style(s.Width(s.Percent(100)), s.Height(34), s.Align(s.Center), s.Gap(4), s.Cursor(s.CursorPointer)).Tooltip(choice.Label)
	widgetpaint.Animate(button, style, k.look.TransitionMs)
	button.Style(s.Dynamic(func() s.Attr {
		face := widget()
		if popup {
			face.Radius = k.look.OptionRadius
		}
		palette := c.Theme()
		fill := widgetpaint.Color(face.Fill)
		if fill.A == 0 {
			fill = palette.Surface
		}
		strength := float32(.45)
		if selected() {
			strength = .25
		}
		return s.Of(widgetpaint.Attrs(face), s.Hover(s.Background(fill.Mix(palette.Selection, strength))),
			s.Pressed(s.Background(fill.Mix(palette.Selection, .8))))
	})).Children(func() {
		color := s.TextColor(func() s.Color { return widgetpaint.Color(widget().Text) })
		if collapsed {
			for _, initial := range choice.Label {
				button.Style(s.Justify(s.Center))
				formText(c, string(initial), style).Style(color, s.SingleLine(true)).PassThrough(true)
				break
			}
			return
		}
		formText(c, choice.Label, style).Style(color, s.Grow(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
		formText(c, choice.Detail, style).Style(color, s.FontSize(10), s.SingleLine(true), s.Opacity(.65)).PassThrough(true)
	})
	return button
}

// NavigationMenu binds the trigger to a lazily populated, two-level menu.
func (k *Toolbar) NavigationMenu(c *ui.Context, state *controls.MenuState, action ToolbarAction, actions func() []controls.ContextAction) {
	state.ButtonMenu(c, func(button ui.Element) { k.paintNavigationButton(c, button, action) }, func() theme.ContextMenuAppearance { return k.look.Menu }, actions)
}
