package patterns

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type PickerStyle struct {
	Radius     float32
	Selection  style.Color
	Transition time.Duration
}

// WithReducedMotion returns a style whose picker rows change color immediately.
func (appearance PickerStyle) WithReducedMotion() PickerStyle {
	appearance.Transition = 0
	return appearance
}

type PickerItem struct {
	Label, Detail string
}

type PickerResult struct {
	Key any
	PickerItem
}

type PickerResultsOptions struct {
	Items       func() []PickerResult
	RenderRow   func(item PickerResult, active func() bool) ui.Element
	Style       PickerStyle
	Label       string
	RowHeight   float32
	Selected    *ui.Signal[any]
	Disabled    func() bool
	OnHighlight func(item PickerResult)
	OnActivate  func(item PickerResult)
}

// PickerQuery keeps text and composition owned by the caller.
func PickerQuery(value *ui.Signal[string], label string, appearance PickerStyle) *ui.TextInputElement {
	field := ui.TextInputBase(value).Placeholder(label)
	field.Label(label).Style(
		style.Width(style.Percent(100)), style.Height(36), style.Padding(0, 12), style.Radius(appearance.Radius),
		style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Focused(style.BorderColor(style.Palette.Accent)), style.TextColor(style.Palette.Text),
		style.PlaceholderColor(style.Palette.TextMuted), style.FontSize(14),
	)
	return field
}

func PickerRow(item PickerItem, selected func() bool, appearance PickerStyle) ui.Element {
	row := ui.Column().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100)), style.Gap(2),
		style.Radius(min(8, appearance.Radius)), style.Padding(6, 12), style.Cursor(style.CursorPointer),
		style.Background(func() style.Color {
			if selected() {
				return appearance.Selection
			}
			return style.Transparent
		}),
		style.Hover(style.Background(appearance.Selection)),
	)
	if appearance.Transition > 0 {
		context := ui.Current()
		transition := ui.Transition{Colors: true, Animation: ui.Animation{Duration: appearance.Transition}}
		row.Style(style.Dynamic(func() style.Attr {
			if context.Preferences().ReduceMotion {
				return ui.Animate(nil)
			}
			return ui.Animate(&transition)
		}))
	}
	return row.Children(func() {
		ui.Text(item.Label).Style(style.FontSize(13), style.TextColor(style.Palette.Text), style.SingleLine(true))
		ui.Text(item.Detail).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
	})
}

// PickerResults shows caller-supplied results and retains the visible rows by
// key. The caller owns the current selection and refreshes Items as data changes.
func PickerResults(options PickerResultsOptions) *ui.ListElement[PickerResult, any] {
	context := ui.Current()
	disabled := func() bool { return options.Disabled != nil && options.Disabled() }
	list := ui.List(options.Items, func(item PickerResult) any { return item.Key }, func(item PickerResult, slot ui.ListRow) {
		if options.RenderRow != nil {
			options.RenderRow(item, slot.Selected)
		} else {
			PickerRow(item.PickerItem, slot.Selected, options.Style)
		}
		row := slot.Element().Role(ui.RoleButton).Label(item.Label).Description(item.Detail)
		if options.OnHighlight != nil {
			row.OnPointerMove(func(_, _ float32) {
				if !disabled() {
					options.OnHighlight(item)
				}
			})
		}
		if options.OnActivate != nil {
			row.OnClick(func() {
				if !disabled() && context.Modifiers() == 0 {
					options.OnActivate(item)
				}
			})
		}
	})
	if options.RowHeight > 0 {
		list.RowHeight(options.RowHeight)
	}
	if options.Selected != nil {
		list.Select(options.Selected)
	}
	list.SelectionColor(style.Transparent).SelectionTextColor(style.Palette.Text).
		RowLabel(func(item PickerResult) string { return item.Label }).
		RowStyle(style.Hover(style.Background(style.Transparent))).
		Label(options.Label).Style(style.Grow(1)).Disabled(disabled)
	if options.OnActivate != nil && options.Selected != nil {
		list.OnShortcut(0, ui.KeyEnter, func() {
			if !disabled() {
				for _, item := range options.Items() {
					if item.Key == options.Selected.Get() {
						options.OnActivate(item)
						return
					}
				}
			}
		})
	}
	return list
}
