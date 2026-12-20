// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

// Shortcuts draws bindings without registering keys or changing host values.
type Shortcuts struct {
	form     *Form
	platform string
}

// Shortcuts uses the current OS for an empty platform. A preview may override it.
func (k *Form) Shortcuts(platform string) Shortcuts {
	if platform == "" {
		platform = runtime.GOOS
	}
	return Shortcuts{form: k, platform: platform}
}

type ShortcutRowOptions struct {
	HelpLabel, Description string
	ClearLabel, Error      string
	Disabled               bool
	DisabledWhen, CanClear func() bool
	ErrorText              func() string
	OnClear                func()
}

// Row places the clear action for an optional binding inside its help.
func (k Shortcuts) Row(c *ui.Context, label string, options ShortcutRowOptions, controls func()) {
	style := k.form.look.ShortcutRow
	ui.Column().Style(s.MinWidth(0), s.Margin(style.Margin[0], style.Margin[1:]...)).Children(func() {
		row := ui.Row().Style(s.Wrap(true), s.GapX(max(6, style.ColumnGap)), s.GapY(max(6, style.RowGap)), s.Align(s.Center))
		widgetpaint.Paint(row, style).Children(func() {
			var clear func()
			if options.OnClear != nil {
				clear = func() {
					allowed := func() bool { return options.CanClear == nil || options.CanClear() }
					ui.Show(allowed, func() {
						locked := func() bool { return options.Disabled || (options.DisabledWhen != nil && options.DisabledWhen()) }
						k.form.Action(c, options.ClearLabel, nil, false).Style(s.AlignSelf(s.Start), s.Disabled(s.Cursor(s.CursorDefault))).
							Disabled(locked).OnClick(options.OnClear)
					})
				}
			}
			k.form.FieldLabelWithAction(c, label, options.HelpLabel, options.Description, clear).Style(s.Grow(1), s.MinWidth(100))
			if controls != nil {
				controls()
			}
		})
		message := options.ErrorText
		if message == nil {
			message = func() string { return options.Error }
		}
		k.showError(message)
	})
}

// Error displays the reason a shortcut could not be registered.
func (k Shortcuts) Error(_ *ui.Context, message string) {
	k.showError(func() string { return message })
}

func (k Shortcuts) showError(message func() string) {
	appearance := k.form.look.ShortcutError
	ui.Show(func() bool { return message() != "" }, func() {
		ui.Text(message).Style(widgetpaint.Text(appearance)).Style(s.Width(s.Fill), s.Wrap(true),
			s.Margin(appearance.Margin[0], appearance.Margin[1:]...)).Role(ui.RoleStatus)
	})
}

type ShortcutBindingOptions struct {
	Label, Placeholder  string
	Value               func() string
	Recording, Disabled func() bool
}

// Binding keeps focus on the recorder as its keycaps change.
func (k Shortcuts) Binding(c *ui.Context, options ShortcutBindingOptions) ui.Element {
	recording := func() bool { return options.Recording != nil && options.Recording() }
	locked := func() bool { return options.Disabled != nil && options.Disabled() }
	value := func() string {
		if options.Value == nil {
			return ""
		}
		return k.Label(options.Value())
	}
	field := ui.ButtonBase().Label(options.Label).FocusRing(true).Disabled(locked).
		Style(s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault))).
		Description(func() string {
			if recording() {
				return options.Placeholder
			}
			return value()
		})
	return k.keycaps(c, field, value, options.Placeholder, recording)
}

// ListEditor groups the add-shortcut control with the registered bindings.
func (k Shortcuts) ListEditor(c *ui.Context, label string, controls, bindings func()) {
	editor, header := k.form.look.ShortcutEditor, k.form.look.ShortcutHeader
	add := k.form.look.ShortcutGroup
	if add.Height > 0 {
		inset := max(0, header.Height-add.Height-add.Margin[0]-add.Margin[2]-header.Padding[0]-header.Padding[2]) / 2
		header.Padding[0] += inset
		header.Padding[2] += inset
	}
	widgetpaint.Paint(ui.Column().Style(s.Width(s.Fill), s.Gap(editor.RowGap), s.Margin(editor.Margin[0], editor.Margin[1:]...)), editor).Children(func() {
		widgetpaint.Paint(ui.Row().Style(s.Width(s.Fill), s.MinHeight(header.Height), s.Wrap(true), s.GapX(header.ColumnGap),
			s.GapY(header.RowGap), s.Align(s.Center)), header).Children(func() {
			formText(c, label, header).Style(s.Grow(1), s.MinWidth(160), s.Wrap(true))
			controls()
		})
		bindings()
	})
}

type ShortcutListOptions struct {
	Values                   []string
	ReadValues               func() []string
	Placeholder, RemoveLabel string
	Disabled                 bool
	DisabledWhen             func() bool
	CanRemove                func(string) bool
	OnRemove                 func(string)
}

// List leaves removal policy, including required bindings, to CanRemove.
func (k Shortcuts) List(c *ui.Context, options ShortcutListOptions) {
	values := options.ReadValues
	if values == nil {
		values = func() []string { return options.Values }
	}
	locked := func() bool { return options.Disabled || (options.DisabledWhen != nil && options.DisabledWhen()) }
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.GapX(16), s.GapY(8)).Children(func() {
		ui.Show(func() bool { return len(values()) == 0 }, func() {
			k.keycaps(c, ui.Row(), func() string { return "" }, options.Placeholder, func() bool { return false })
		})
		ui.For(values, func(value string) string { return value }, func(value string) {
			ui.Row().Style(s.MaxWidth(s.Percent(100)), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				k.keycaps(c, ui.Row().Style(s.Wrap(true)), func() string { return k.Label(value) }, "", func() bool { return false })
				if options.OnRemove != nil {
					ui.Show(func() bool {
						return options.CanRemove == nil || options.CanRemove(value)
					}, func() {
						k.RemoveButton(c, options.RemoveLabel+" "+k.Label(value), false).Disabled(locked).
							OnClick(func() { options.OnRemove(value) })
					})
				}
			})
		})
	})
}

func (k Shortcuts) RemoveButton(c *ui.Context, label string, disabled bool) ui.Element {
	appearance := k.form.look.ShortcutRemove
	button := ui.ButtonBase().Label(label).Tooltip(label).Disabled(disabled).
		Style(s.Width(appearance.Width), s.Height(appearance.Height), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
	widgetpaint.Paint(button, widgetpaint.Interactive(c, button, appearance, false, k.form.look.TransitionMs)).Children(func() {
		ui.Icon(shortcutRemoveIcon).Style(s.Width(12), s.Height(12), s.TextColor(widgetpaint.Color(appearance.Text))).PassThrough(true)
	})
	return button
}

var shortcutRemoveIcon = glyphs.Load("HotkeyRemove")

// Label formats modifier names for display only.
func (k Shortcuts) Label(value string) string {
	platform := k.platform
	if platform != "windows" && platform != "linux" {
		return value
	}
	modifier := "Super"
	if platform == "windows" {
		modifier = "Win"
	}
	parts := strings.Split(value, "+")
	for i, key := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "super", "meta", "win", "windows", "cmd", "command":
			parts[i] = modifier
		}
	}
	return strings.Join(parts, "+")
}

func (k Shortcuts) keycaps(c *ui.Context, field ui.Element, value func() string, placeholder string, recording func() bool) ui.Element {
	group := k.form.look.ShortcutGroup
	field.Style(s.GapX(group.ColumnGap), s.GapY(group.RowGap), s.Align(s.Center), s.Margin(group.Margin[0], group.Margin[1:]...))
	type binding struct {
		value     string
		recording bool
	}
	widgetpaint.Paint(field, group).Children(func() {
		ui.DynamicOn(func() binding { return binding{value(), recording()} }, func(current binding) {
			cap := k.form.look.Keycap
			if current.recording {
				cap = k.form.look.RecordingKeycap
				current.value = ""
			}
			for _, chord := range strings.Split(current.value, "+") {
				minimum := cap.Size * 2.2
				if chord == "" {
					chord, minimum = placeholder, cap.Size*8
				}
				if cap.Uppercase {
					chord = strings.ToUpper(chord)
				}
				labelWidth := formTextWidth(chord, cap)
				// Let the layout engine round the whole row. Rounding each cap
				// separately can push the last modifier onto the next line.
				width := max(minimum, labelWidth+horizontalBorders(cap)+cap.Padding[1]+cap.Padding[3])
				keycap := ui.Box().Style(s.Width(width), s.Height(cap.Height), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center), s.Margin(cap.Margin[0], cap.Margin[1:]...)).PassThrough(true)
				widgetpaint.Paint(keycap, widgetpaint.Animate(keycap, cap, k.form.look.TransitionMs)).Children(func() {
					formText(c, chord, cap).Style(s.SingleLine(true)).PassThrough(true)
				})
			}
		})
	})
	return field
}
