package patterns

import "github.com/egoist/mygo/ui"

type PickerChoice struct {
	ID string
	PickerItem
}

type AnchoredPickerOptions struct {
	Label, Selected string
	Choices         []PickerChoice
	Matches         func(choice PickerChoice, query string) bool
	OnChoose        func(id string)
}

type AnchoredPickerAppearance struct {
	RowHeight float32
	MaxHeight float32
	Panel     func(ui.Element)
	Trigger   func(ui.Element, bool)
	Query     func(query *string, dismiss func()) ui.Element
	Option    func(choice PickerChoice, selected, highlighted bool) ui.Element
	Empty     func()
}

// AnchoredPicker binds a text query and virtualized choices to a caller-owned
// trigger. The application supplies filtering, selection and option geometry.
func AnchoredPicker(c *ui.Context, trigger ui.Element, options AnchoredPickerOptions, appearance AnchoredPickerAppearance) bool {
	type state struct {
		open, focus          bool
		query, previousQuery string
		active               int
		list                 ui.ListState
	}
	rowHeight := appearance.RowHeight
	if rowHeight <= 0 {
		rowHeight = 48
	}
	picker := ui.Local(trigger, "anchored-picker", func() state { return state{} })
	if trigger.Clicked() || !picker.open && (trigger.Shortcut(0, ui.KeyDown) || trigger.Shortcut(0, ui.KeyUp)) {
		if picker.open {
			picker.open = false
		} else {
			*picker = state{open: true, focus: true, list: ui.ListState{RowHeight: rowHeight}}
			for index, choice := range options.Choices {
				if choice.ID == options.Selected {
					picker.active = index
					break
				}
			}
		}
	}
	trigger.HasPopup(ui.PopupDialog).Expanded(picker.open)
	if appearance.Trigger != nil {
		appearance.Trigger(trigger, picker.open)
	}
	ui.PopoverBase(c, trigger, &picker.open, func(panel ui.Element) {
		if panel.OverlayShortcut(0, ui.KeyEscape) {
			picker.open = false
			trigger.Focus()
			return
		}
		if appearance.Panel != nil {
			appearance.Panel(panel)
		}
		dismiss := func() { picker.open = false }
		var input ui.Element
		if appearance.Query != nil {
			input = appearance.Query(&picker.query, dismiss)
		} else {
			input = PickerQuery(c, &picker.query, options.Label, PickerStyle{Radius: c.Theme().Radius})
		}
		focus := picker.focus
		if focus {
			input.Focus()
			picker.focus = false
		}

		matches := options.Choices
		if options.Matches != nil && picker.query != "" {
			matches = make([]PickerChoice, 0, len(options.Choices))
			for _, choice := range options.Choices {
				if options.Matches(choice, picker.query) {
					matches = append(matches, choice)
				}
			}
		}
		if len(matches) == 0 {
			if appearance.Empty != nil {
				appearance.Empty()
			}
			return
		}

		initial := picker.query != picker.previousQuery
		if initial {
			picker.previousQuery, picker.active = picker.query, 0
		}
		invalid := picker.active < 0 || picker.active >= len(matches)
		picker.active = max(0, min(picker.active, len(matches)-1))
		before := picker.active
		if !input.Composing() {
			if input.Shortcut(0, ui.KeyDown) {
				picker.active = (picker.active + 1) % len(matches)
			}
			if input.Shortcut(0, ui.KeyUp) {
				picker.active = (picker.active + len(matches) - 1) % len(matches)
			}
		}
		choose := func(index int) {
			if index < 0 || index >= len(matches) {
				return
			}
			dismiss()
			trigger.Focus()
			if options.OnChoose != nil {
				options.OnChoose(matches[index].ID)
			}
		}
		if input.Submitted() && !input.Composing() {
			choose(picker.active)
			return
		}
		if focus || initial || invalid || before != picker.active {
			picker.list.Choose(picker.active)
			picker.list.ScrollIntoView(picker.active)
		}
		maxHeight := appearance.MaxHeight
		if maxHeight <= 0 {
			maxHeight = 6 * rowHeight
		}
		height := min(rowHeight*float32(len(matches)), maxHeight)
		result := PickerResultsOptions{
			Label: options.Label, Count: len(matches), Selected: &picker.active,
			Key: func(index int) any { return matches[index].ID },
			Item: func(index int) (PickerItem, bool) {
				if index < 0 || index >= len(matches) {
					return PickerItem{}, false
				}
				return matches[index].PickerItem, true
			},
			OnActivate: choose,
		}
		if appearance.Option != nil {
			result.RenderRow = func(index int, _ PickerItem, highlighted bool) ui.Element {
				choice := matches[index]
				return appearance.Option(choice, choice.ID == options.Selected, highlighted)
			}
		}
		PickerResults(c, &picker.list, result).Height(height).FillWidth()
	})
	return picker.open
}
