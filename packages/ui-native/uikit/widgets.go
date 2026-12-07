package uikit

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SelectOption struct {
	Value, Label string
	// FontFamily previews a font in a searchable select without styling the query.
	FontFamily string
	Disabled   bool
}

func (k Kit) Select(c *ui.Context, selected *ui.Signal[string], label string, options []SelectOption, disabled bool) ui.Element {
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
	rest, hover, focus := k.style("select"), k.style("selectHover"), k.style("selectFocus")
	disabledStyle := k.style("selectDisabled")
	paint(trigger, rest).Style(s.Width(rest.Width), s.MaxWidth(s.Percent(100)), s.Height(rest.Height),
		s.Cursor(s.CursorPointer), widgetStatePaint(s.Hover, hover), widgetStatePaint(s.Focused, focus),
		widgetStatePaint(s.Disabled, disabledStyle, s.Cursor(s.CursorDefault)))
	k.animatePaint(trigger, rest)
	trigger.Children(func() {
		appearance := rest
		if disabled {
			appearance = disabledStyle
		}
		k.selectFace(name, appearance)
	})
	parts.Popup(func(panel ui.Element) {
		menu, list := k.style("selectMenu"), k.style("selectMenuList")
		paint(panel, menu).Style(s.Width(menu.Width), s.Y(menu.MarginTop))
		ui.Column().Style(s.Padding(list.Padding[0], list.Padding[1:]...)).Children(func() {
			for _, option := range options {
				rest, chosen := k.style("selectOption"), k.style("selectSelected")
				hot := rest
				hot.Fill = chosen.Fill
				item := parts.Item(option.Value).Key(option.Value).Label(option.Label).Disabled(option.Disabled).
					DimDisabled(false).Style(s.Cursor(s.CursorPointer))
				paint(item, rest).Style(s.Height(rest.Height), widgetStatePaint(s.Hover, hot), widgetStatePaint(s.Focused, hot),
					widgetStatePaint(s.Checked, chosen), widgetStatePaint(s.Disabled, k.style("selectOptionDisabled"), s.Cursor(s.CursorDefault)))
				k.animatePaint(item, rest)
				item.Children(func() {
					styledText(ui.Text(option.Label), rest).Style(s.TextColor(func() s.Color {
						if option.Disabled {
							return styleColor(k.style("selectOptionDisabled").Text)
						}
						if selected.Get() == option.Value {
							return styleColor(chosen.Text)
						}
						return styleColor(rest.Text)
					})).PassThrough(true)
				})
			}
		})
	})
	return trigger
}

func (k Kit) selectFace(name func() string, appearance theme.WidgetStyle) {
	ui.Row().Style(s.Grow(1), s.PaddingX(10), s.Align(s.Center)).Children(func() {
		styledText(ui.Text(name), appearance).Style(s.Grow(1)).PassThrough(true)
	})
	indicator := k.style("selectIndicator")
	paint(ui.Row().Style(s.Width(indicator.Width), s.Height(indicator.Height), s.Align(s.Center), s.Justify(s.Center)), indicator).
		Children(func() {
			ui.Icon(chevronDown).Style(s.Width(20), s.Height(20), s.TextColor(styleColor(indicator.Text))).PassThrough(true)
		})
}

func SearchField(c *ui.Context, value *ui.Signal[string], label, placeholder string) ui.Element {
	palette := c.Theme()
	return ui.TextInputBase(value).Placeholder(placeholder).Label(label).FocusRing(true).
		Style(s.Height(36), s.Grow(1), s.Radius(palette.Radius), s.PaddingX(10), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}

type FilterOption struct {
	ID    string
	Label string
	Count int
}

func (k Kit) Filters(c *ui.Context, options []FilterOption, active *ui.Set[string], allLabel, clearLabel string) {
	ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
		k.button(c, allLabel, "filterAction").OnClick(func() {
			for _, option := range options {
				active.Add(option.ID)
			}
		})
		for _, option := range options {
			label := option.Label
			if option.Count >= 0 {
				label = fmt.Sprintf("%s %d", label, option.Count)
			}
			selected := k.style("filterSelected")
			k.button(c, label, "filter").Checked(func() bool { return active.Has(option.ID) }).
				Style(widgetStatePaint(s.Checked, selected, s.Height(selected.Height))).
				OnClick(func() { active.Toggle(option.ID) })
		}
		k.button(c, clearLabel, "filterAction").OnClick(func() { active.Clear() })
	})
}

func (k Kit) MatchHighlight(_ *ui.Context, text, query string) {
	if spans := k.matchSpans(text, query); spans != nil {
		styledText(ui.Spans(spans), k.style("match"))
	} else {
		ui.Text(text)
	}
}

func (k Kit) matchSpans(text, query string) []ui.Span {
	needle := []rune(strings.ToLower(query))
	if len(needle) == 0 {
		return nil
	}
	source, lower := []rune(text), []rune(strings.ToLower(text))
	mark := k.style("mark")
	var spans []ui.Span
	last := 0
	for start := 0; start+len(needle) <= len(lower); start++ {
		if !slices.Equal(lower[start:start+len(needle)], needle) {
			continue
		}
		if start < last {
			previous := len(spans) - 1
			spans[previous].Text += string(source[last : start+len(needle)])
		} else {
			if start > last {
				spans = append(spans, ui.Span{Text: string(source[last:start])})
			}
			spans = append(spans, ui.Span{Text: string(source[start : start+len(needle)]),
				Style: s.Of(s.Background(styleColor(mark.Fill)), s.TextColor(styleColor(mark.Text)), s.Radius(mark.Radius))})
		}
		last = start + len(needle)
	}
	if last < len(source) {
		spans = append(spans, ui.Span{Text: string(source[last:])})
	}
	return spans
}

func (k Kit) SearchHistory(c *ui.Context, entries []string, emptyLabel string, onSelect func(string)) {
	panel := k.style("history")
	paint(ui.Column().Style(s.Width(panel.Width), s.MarginTop(panel.Top)), panel).Children(func() {
		if len(entries) == 0 {
			style := k.style("historyEmpty")
			paint(ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Height(style.Height)), style).
				Children(func() { text(c, emptyLabel, style) })
			return
		}
		style := k.style("historyItem")
		symbol := k.style("historyIcon")
		for _, entry := range entries {
			row := paint(ui.ButtonBase().Label(entry).Style(s.Justify(s.Start), s.Height(style.Height), s.Gap(style.ColumnGap),
				s.Cursor(s.CursorPointer)), style)
			row.Children(func() {
				ui.Icon(historyClock).Style(s.Width(symbol.Width), s.Height(symbol.Height), s.TextColor(styleColor(symbol.Text)), s.Opacity(symbol.Opacity))
				text(c, entry, style)
			})
			row.OnClick(func() { onSelect(entry) })
		}
	})
}

func (k Kit) SettingsDisclosure(c *ui.Context, title string, open *ui.Signal[bool], content func()) {
	style := k.style("disclosure")
	controls.DisclosureWithStyle(c, title, open, content, func(row ui.Element) {
		arrow := func() *ui.SVG {
			if open.Get() {
				return chevronDown
			}
			return chevronRight
		}
		paint(row.Style(s.Width(s.Percent(100)), s.Height(style.Height), s.Justify(s.Start), s.Gap(8)), style)
		row.Children(func() {
			chevron := k.style("disclosureChevron")
			paint(ui.Row().Style(s.Width(chevron.Width), s.Height(chevron.Height), s.Align(s.Center), s.Justify(s.Center)), chevron).Children(func() {
				ui.Icon(arrow).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(chevron.Text)))
			})
			text(c, title, style)
		})
	})
}

func (k Kit) ProgressToast(c *ui.Context, message string, progress float64, status string, dismiss func()) {
	style := k.style("progress")
	switch status {
	case "error":
		style = k.style("progressError")
		progress = 0
	case "done":
		style = k.style("progressDone")
		progress = 1
	}
	progress = min(1, max(0, progress))
	ui.Overlay(func() {
		card := paint(ui.Column().Style(s.Position(s.Absolute), s.Top(60), s.Right(16), s.Width(style.Width), s.Height(style.Height), s.Gap(6)), style)
		card.Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				text(c, message, k.style("progressMessage")).Style(s.Grow(1))
				switch status {
				case "error":
					k.button(c, "×", "progressClose").Label("Dismiss").OnClick(dismiss)
				case "done":
					text(c, "✓", k.style("progressStatus"))
				default:
					text(c, fmt.Sprintf("%.0f%%", progress*100), k.style("progressLabel"))
				}
			})
			track := k.style("progressTrack")
			ui.Box().Style(s.Height(track.Height), s.Background(styleColor(track.Fill)), s.Radius(track.Radius)).Draw(func(p *ui.Painter, r ui.Rect) {
				if progress > 0 {
					r.W *= float32(progress)
					p.Fill(r, styleColor(k.style("progressFill").Fill), track.Radius)
				}
			})
		})
	})
}

func (k Kit) Toast(c *ui.Context, message string) {
	style := k.style("toast")
	size := c.Size()
	ui.Overlay(func() {
		paint(ui.Row().Style(s.Position(s.Absolute), s.Top(60), s.Left(func() float32 { return (size.Get().Width - style.Width) / 2 }),
			s.Width(style.Width), s.Height(style.Height), s.Align(s.Center), s.Justify(s.Center)), style).
			Children(func() { text(c, message, style) })
	})
}

func (k Kit) Dialog(c *ui.Context, open *ui.Signal[bool], title, closeLabel string, busy func() bool, body func()) {
	k.DialogView(c, open, DialogViewOptions{Title: title, CloseLabel: closeLabel, Busy: busy}, body, nil)
}

type TagConfirmationOptions struct {
	Title, Message, CloseLabel, CancelLabel, ConfirmLabel string
	Busy                                                  func() bool
	Confirm                                               func()
}

// TagConfirmation renders the tag dialog's message and confirmation controls.
func (k Kit) TagConfirmation(c *ui.Context, open *ui.Signal[bool], options TagConfirmationOptions) {
	k.Confirmation(c, open, ConfirmationOptions{
		DialogViewOptions: DialogViewOptions{Title: options.Title, CloseLabel: options.CloseLabel, Busy: options.Busy},
		Message:           options.Message, CancelLabel: options.CancelLabel, ConfirmLabel: options.ConfirmLabel, Confirm: options.Confirm,
	})
}

// TagNameField renders a labeled name editor in a tag dialog.
func (k Kit) TagNameField(c *ui.Context, value *ui.Signal[string], label string, readOnly func() bool) *ui.TextInputElement {
	field, labelStyle, style := k.style("tagField"), k.style("tagFieldLabel"), k.style("tagInput")
	var input *ui.TextInputElement
	ui.Column().Style(s.Width(s.Percent(100)), s.Gap(field.RowGap), s.MarginBottom(field.MarginBottom)).Children(func() {
		text(c, label, labelStyle)
		input = ui.TextInputBase(value)
		if readOnly != nil {
			input.ReadOnly(readOnly)
		}
		input.Label(label).Style(s.Width(s.Percent(100)), s.Height(style.Height))
		styledText(paintTextField(input.Element, style), style)
	})
	return input
}

func (k Kit) ConfirmDialog(c *ui.Context, open *ui.Signal[bool], title, message, cancelLabel, confirmLabel string, confirm func()) {
	k.Confirmation(c, open, ConfirmationOptions{
		DialogViewOptions: DialogViewOptions{Title: title, Layout: ConfirmationDialog},
		Message:           message, CancelLabel: cancelLabel, ConfirmLabel: confirmLabel,
		Confirm: func() { open.Set(false); confirm() },
	})
}
