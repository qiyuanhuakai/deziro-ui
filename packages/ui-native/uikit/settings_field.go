package uikit

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SettingsFieldOptions struct {
	Stacked bool
	Last    bool
	Detail  bool
}

// SettingsField lays out a setting and its control with the theme's row padding and divider.
func (k Kit) SettingsField(_ *ui.Context, options SettingsFieldOptions) ui.Element {
	style := k.style("settingsToggleRow")
	if options.Last {
		style.Padding[2], style.BorderWidth, style.BorderWidths = 0, 0, nil
	}
	var field ui.Element
	if options.Stacked {
		field = ui.Column().Style(s.Gap(6))
	} else {
		field = ui.Row().Style(s.GapX(12), s.GapY(8), s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween))
	}
	field = paint(field.Style(s.AlignSelf(s.Stretch), s.MinWidth(0), s.MinHeight(style.Height)), style)
	if options.Detail {
		field.Style(s.MarginStart(18))
	}
	return field
}

// SettingsFieldLabel shows a setting name and an optional expandable description.
func (k Kit) SettingsFieldLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	return k.settingsFieldLabel(c, label, helpLabel, description, nil)
}

// SettingsInlineLabel keeps nine ems for the label before its row wraps the control.
func (k Kit) SettingsInlineLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	basis := 9 * k.style("settingsToggleRow").Size
	return k.SettingsFieldLabel(c, label, helpLabel, description).
		Style(s.Basis(basis), s.Grow(1), s.NoShrink(true), s.MaxWidth(s.Percent(100)))
}

func (k Kit) settingsFieldLabel(c *ui.Context, label, helpLabel, description string, action func()) ui.Element {
	if description == "" && action == nil {
		return k.SettingsLabel(c, label).Style(s.MinWidth(0), s.Wrap(true))
	}
	column := ui.Column().Style(s.MinWidth(0), s.Gap(4))
	open := ui.NewSignal(false)
	column.Children(func() {
		ui.Row().Style(s.Wrap(true), s.MinWidth(0), s.GapX(6), s.GapY(4), s.Align(s.Center)).Children(func() {
			k.SettingsLabel(c, label).Style(s.MinWidth(0), s.Wrap(true))
			k.settingsHelpButton(c, helpLabel, open)
		})
		ui.Show(open, func() {
			widget := "helpText"
			if _, themed := k.widgets["settingsFieldHelpText"]; themed {
				widget = "settingsFieldHelpText"
			}
			if description != "" {
				text(c, description, k.style(widget)).Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true))
			}
			if action != nil {
				action()
			}
		})
	})
	return column
}

// SettingsNumberField selects the value on focus and commits on Enter or blur.
func (k Kit) SettingsNumberField(c *ui.Context, value *ui.Signal[string], label string, readOnly func() bool, onCommit func(string)) *ui.TextInputElement {
	locked := func() bool { return readOnly != nil && readOnly() }
	input := k.NumberField(c, value, label).ReadOnly(locked)
	committed := false
	var last string
	commit := func() {
		current := value.Peek()
		if onCommit != nil && !locked() && (!committed || current != last) {
			last, committed = current, true
			onCommit(current)
		}
	}
	input.OnSubmit(commit)
	input.OnFocus(func(focused bool) {
		if !focused {
			commit()
			return
		}
		committed = false
		c.Post(func() {
			if input.Focused() && !locked() {
				input.SetTextSelection(0, math.MaxInt)
			}
		})
	})
	return input
}

func (k Kit) SettingHelp(c *ui.Context, label string, open *ui.Signal[bool], help string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		k.settingsHelpButton(c, label, open)
		ui.Show(open, func() { text(c, help, k.style("helpText")).Style(s.LineHeight(1.5)) })
	})
}

func (k Kit) settingsHelpButton(_ *ui.Context, label string, open *ui.Signal[bool]) {
	normal, hover := k.style("help"), k.style("helpActive")
	control := ui.ButtonBase().Label(label).Expanded(open).FocusRing(true).
		Style(s.NoShrink(true), s.Cursor(s.CursorPointer), s.Width(normal.Width), s.Height(normal.Height),
			s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), widgetStatePaint(s.Hover, hover)).
		OnClick(func() { open.Set(!open.Peek()) })
	paint(control, normal).Children(func() {
		ui.Icon(circleHelp).Style(s.Width(15), s.Height(15), s.TextColor(styleColor(normal.Text))).PassThrough(true)
	})
}
