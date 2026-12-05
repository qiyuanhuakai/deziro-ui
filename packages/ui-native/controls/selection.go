package controls

import "github.com/egoist/mygo/ui"

type RowSelection struct {
	Label, TargetLabel       string
	Checked, Disabled, Focus bool
	OnToggle                 func()
	OnNavigate               func(ui.Key)
}

type SelectableRowAppearance struct {
	CheckboxWidth, Gap float32
	Padding            [4]float32
	PaintCheckbox      func(ui.Element, bool)
}

func SelectableRow(c *ui.Context, selection RowSelection, appearance SelectableRowAppearance, content func()) {
	if appearance.CheckboxWidth <= 0 {
		appearance.CheckboxWidth = 16
	}
	row := ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(appearance.Gap).
		Padding(appearance.Padding[:]...)
	navigate := func(control ui.Element) {
		if selection.OnNavigate == nil || selection.Disabled {
			return
		}
		for _, key := range [...]ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
			if control.Shortcut(0, key) {
				selection.OnNavigate(key)
			}
		}
	}
	toggle := func(activated bool) {
		if activated && !selection.Disabled && selection.OnToggle != nil {
			selection.OnToggle()
		}
	}
	row.Children(func() {
		checked := selection.Checked
		cursor := ui.CursorPointer
		if selection.Disabled {
			cursor = ui.CursorDefault
		}
		var box ui.Element
		if appearance.PaintCheckbox != nil {
			// Retain the base checkbox semantics while a kit paints its face.
			box = ui.CheckboxBase(c, &checked)
			appearance.PaintCheckbox(box, checked)
		} else {
			box = ui.Checkbox(c, &checked, "")
		}
		box.Size(appearance.CheckboxWidth, appearance.CheckboxWidth).Center().
			Label(selection.Label).Cursor(cursor).FocusRing(true).Disabled(selection.Disabled)

		ui.Column(c).Grow(1).MinWidth(0).Children(content)
		targetLabel := selection.TargetLabel
		if targetLabel == "" {
			targetLabel = selection.Label
		}
		target := ui.ButtonBase(c).Absolute().Left(appearance.Padding[3] + appearance.CheckboxWidth).
			Right(0).Top(0).Bottom(0).Label(targetLabel).Cursor(cursor).FocusRing(true).Disabled(selection.Disabled)
		if selection.Focus && !selection.Disabled {
			target.Focus()
		}

		toggle(box.Changed() || box.Shortcut(0, ui.KeyEnter) || target.Clicked() || target.Shortcut(0, ui.KeyEnter))
		navigate(box)
		navigate(target)
	})
}

type BatchToolbarOptions struct {
	SelectLabel, CountLabel, ActionLabel        string
	AllSelected, SelectDisabled, ActionDisabled bool
	OnSelect, OnAction                          func()
}

type BatchToolbarAppearance struct {
	Container func(ui.Element)
	Select    func(ui.Element, BatchToolbarOptions)
	Count     func(ui.Element)
	Action    func(ui.Element, BatchToolbarOptions)
}

// BatchToolbar renders the current selection, its count and one batch action.
// The caller owns the selected entries and the meaning of the batch action.
func BatchToolbar(c *ui.Context, options BatchToolbarOptions, appearance BatchToolbarAppearance) {
	row := ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center)
	if appearance.Container != nil {
		appearance.Container(row)
	}
	row.Children(func() {
		var selectAll ui.Element
		if appearance.Select != nil {
			selectAll = ui.ButtonBase(c).Label(options.SelectLabel)
			appearance.Select(selectAll, options)
		} else {
			selectAll = ui.Button(c, options.SelectLabel)
		}
		selectAll.Role(ui.RoleToggleButton).Checked(options.AllSelected).Disabled(options.SelectDisabled)
		if selectAll.Clicked() && !options.SelectDisabled && options.OnSelect != nil {
			options.OnSelect()
		}
		count := ui.Text(c, options.CountLabel).Grow(1).MinWidth(56).SingleLine().Role(ui.RoleStatus)
		if appearance.Count != nil {
			appearance.Count(count)
		}
		var action ui.Element
		if appearance.Action != nil {
			action = ui.ButtonBase(c).Label(options.ActionLabel)
			appearance.Action(action, options)
		} else {
			action = ui.Button(c, options.ActionLabel)
		}
		action.Disabled(options.ActionDisabled)
		if action.Clicked() && !options.ActionDisabled && options.OnAction != nil {
			options.OnAction()
		}
	})
}
