package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type RowSelection struct {
	Label, TargetLabel       string
	Checked, Disabled, Focus func() bool
	OnToggle                 func()
	OnNavigate               func(ui.Key)
}

type SelectableRowAppearance struct {
	CheckboxWidth, Gap float32
	Padding            [4]float32
	PaintCheckbox      func(ui.Element, func() bool)
}

func SelectableRow(_ *ui.Context, selection RowSelection, appearance SelectableRowAppearance, content func()) {
	if appearance.CheckboxWidth <= 0 {
		appearance.CheckboxWidth = 16
	}
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(appearance.Gap),
		style.Padding(appearance.Padding[0], appearance.Padding[1:]...))
	checked := func() bool { return selection.Checked != nil && selection.Checked() }
	disabled := func() bool { return selection.Disabled != nil && selection.Disabled() }
	navigate := func(control ui.Element) {
		if selection.OnNavigate == nil {
			return
		}
		control.OnKey(func(event ui.KeyEvent) bool {
			if event.Mods != 0 {
				return false
			}
			switch event.Key {
			case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd:
				selection.OnNavigate(event.Key)
				return true
			}
			return false
		})
	}
	row.Children(func() {
		cursor := style.Of(style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
		box := ui.ButtonBase().Role(ui.RoleCheckBox).Label(selection.Label).Checked(checked).
			Disabled(disabled).FocusRing(true).OnClick(selection.OnToggle).
			Style(style.Width(appearance.CheckboxWidth), style.Height(appearance.CheckboxWidth),
				style.Align(style.Center), style.Justify(style.Center), cursor)
		if appearance.PaintCheckbox != nil {
			appearance.PaintCheckbox(box, checked)
		} else {
			box.Style(style.Radius(3), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
				style.Checked(style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))).
				Children(func() { ui.Show(checked, func() { ui.Text("✓").PassThrough(true) }) })
		}

		ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(content)
		targetLabel := selection.TargetLabel
		if targetLabel == "" {
			targetLabel = selection.Label
		}
		target := ui.ButtonBase().Style(style.Position(style.Absolute), style.Left(appearance.Padding[3]+appearance.CheckboxWidth),
			style.Right(0), style.Top(0), style.Bottom(0), cursor).
			Label(targetLabel).FocusRing(true).Disabled(disabled).OnClick(selection.OnToggle)
		if selection.Focus != nil {
			ui.Effect(func() {
				if selection.Focus() && !disabled() {
					target.Focus()
				}
			})
		}

		navigate(box)
		navigate(target)
	})
}

type BatchToolbarOptions struct {
	SelectLabel, ActionLabel                    string
	CountLabel                                  func() string
	AllSelected, SelectDisabled, ActionDisabled func() bool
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
func BatchToolbar(_ *ui.Context, options BatchToolbarOptions, appearance BatchToolbarAppearance) {
	row := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Align(style.Center))
	if appearance.Container != nil {
		appearance.Container(row)
	}
	row.Children(func() {
		var selectAll ui.Element
		if appearance.Select != nil {
			selectAll = ui.ButtonBase().Label(options.SelectLabel)
			appearance.Select(selectAll, options)
		} else {
			selectAll = ui.Button(options.SelectLabel)
		}
		selectAll.Role(ui.RoleToggleButton).Checked(func() bool { return options.AllSelected != nil && options.AllSelected() }).
			Disabled(func() bool { return options.SelectDisabled != nil && options.SelectDisabled() }).OnClick(options.OnSelect)
		count := ui.Text(func() string {
			if options.CountLabel == nil {
				return ""
			}
			return options.CountLabel()
		}).Style(style.Grow(1), style.MinWidth(56), style.Wrap(false)).Role(ui.RoleStatus)
		if appearance.Count != nil {
			appearance.Count(count)
		}
		var action ui.Element
		if appearance.Action != nil {
			action = ui.ButtonBase().Label(options.ActionLabel)
			appearance.Action(action, options)
		} else {
			action = ui.Button(options.ActionLabel)
		}
		action.Disabled(func() bool { return options.ActionDisabled != nil && options.ActionDisabled() }).OnClick(options.OnAction)
	})
}
