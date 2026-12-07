package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type PickerChoice struct {
	ID string
	PickerItem
}

type AnchoredPickerOptions struct {
	Label    string
	Selected func() string
	Choices  []PickerChoice
	Matches  func(choice PickerChoice, query string) bool
	OnChoose func(id string)
}

type AnchoredPickerAppearance struct {
	RowHeight float32
	MaxHeight float32
	Panel     func(ui.Element)
	Trigger   func(ui.Element, func() bool)
	Query     func(query *ui.Signal[string], dismiss func()) *ui.TextInputElement
	Option    func(choice PickerChoice, selected, highlighted func() bool) ui.Element
	Empty     func()
}

// AnchoredPicker binds a text query and virtualized choices to a caller-owned
// trigger. The application supplies filtering, selection and option geometry.
func AnchoredPicker(trigger ui.Element, options AnchoredPickerOptions, appearance AnchoredPickerAppearance) *ui.Signal[bool] {
	open := ui.NewSignal(false)
	query := ui.NewSignal("")
	active := ui.NewSignal[any](nil)
	choices := make(map[string]PickerChoice, len(options.Choices))
	for _, choice := range options.Choices {
		choices[choice.ID] = choice
	}
	selected := func() string {
		if options.Selected != nil {
			return options.Selected()
		}
		return ""
	}
	show := func() {
		if open.Peek() {
			return
		}
		query.Set("")
		if _, exists := choices[selected()]; exists {
			active.Set(selected())
		} else if len(options.Choices) != 0 {
			active.Set(options.Choices[0].ID)
		}
		open.Set(true)
	}
	dismiss := func() { open.Set(false) }
	trigger.HasPopup(ui.PopupDialog).Expanded(open).
		OnClick(func() {
			if open.Peek() {
				dismiss()
			} else {
				show()
			}
		}).OnShortcut(0, ui.KeyDown, show).OnShortcut(0, ui.KeyUp, show)
	if appearance.Trigger != nil {
		appearance.Trigger(trigger, open.Get)
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		if appearance.Panel != nil {
			appearance.Panel(panel)
		}
		var input *ui.TextInputElement
		if appearance.Query != nil {
			input = appearance.Query(query, dismiss)
		} else {
			input = PickerQuery(query, options.Label, PickerStyle{Radius: ui.Current().Theme().Radius})
		}
		input.AutoFocus()
		matches := ui.NewMemoFunc(func() []PickerResult {
			text := query.Get()
			items := make([]PickerResult, 0, len(options.Choices))
			for _, choice := range options.Choices {
				if text == "" || options.Matches == nil || options.Matches(choice, text) {
					items = append(items, PickerResult{Key: choice.ID, PickerItem: choice.PickerItem})
				}
			}
			return items
		}, nil)
		rowHeight := appearance.RowHeight
		if rowHeight <= 0 {
			rowHeight = 48
		}
		maxHeight := appearance.MaxHeight
		if maxHeight <= 0 {
			maxHeight = 6 * rowHeight
		}
		choose := func(item PickerResult) {
			dismiss()
			if options.OnChoose != nil {
				options.OnChoose(item.Key.(string))
			}
		}
		result := PickerResultsOptions{
			Items: matches.Get, Label: options.Label, RowHeight: rowHeight, Selected: active, OnActivate: choose,
			Style: PickerStyle{Radius: ui.Current().Theme().Radius, Selection: style.Palette.Selection},
		}
		if appearance.Option != nil {
			result.RenderRow = func(item PickerResult, highlighted func() bool) ui.Element {
				choice := choices[item.Key.(string)]
				return appearance.Option(choice, func() bool { return choice.ID == selected() }, highlighted)
			}
		}
		hasMatches := func() bool { return len(matches.Get()) != 0 }
		list := PickerResults(result).Style(style.Height(func() float32 {
			return min(rowHeight*float32(len(matches.Get())), maxHeight)
		}), style.Width(style.Percent(100)))
		list.Hidden(func() bool { return !hasMatches() })
		if appearance.Empty != nil {
			ui.Show(func() bool { return !hasMatches() }, appearance.Empty)
		}
		ui.Watch(query.Get, func(text, previous string) {
			if text == previous {
				return
			}
			if items := matches.Get(); len(items) != 0 {
				active.Set(items[0].Key)
				list.ScrollTo(0, style.Start)
			} else {
				active.Set(nil)
			}
		})
		move := func(delta int) {
			items := matches.Get()
			if input.Composing() || len(items) == 0 {
				return
			}
			for index, item := range items {
				if item.Key == active.Peek() {
					next := (index + delta + len(items)) % len(items)
					active.Set(items[next].Key)
					list.ScrollTo(next, 0)
					return
				}
			}
		}
		input.OnShortcut(0, ui.KeyDown, func() { move(1) }).OnShortcut(0, ui.KeyUp, func() { move(-1) })
		input.OnSubmit(func() {
			if !input.Composing() {
				for _, item := range matches.Get() {
					if item.Key == active.Peek() {
						choose(item)
						return
					}
				}
			}
		})
		for index, item := range matches.Get() {
			if item.Key == active.Peek() {
				list.ScrollTo(index, 0)
				break
			}
		}
	})
	return open
}
