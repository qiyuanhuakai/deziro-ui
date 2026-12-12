package uikit

import (
	"math"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (k Kit) HotkeyRow(c *ui.Context, label string, controls func()) {
	k.HotkeyRowWithOptions(c, label, HotkeyRowOptions{}, controls)
}

type HotkeyRowOptions struct {
	HelpLabel, Description string
	ClearLabel, Error      string
	Disabled               bool
	DisabledWhen, CanClear func() bool
	ErrorText              func() string
	OnClear                func()
}

// HotkeyRowWithOptions places the clear action for an optional binding inside its help.
func (k Kit) HotkeyRowWithOptions(c *ui.Context, label string, options HotkeyRowOptions, controls func()) {
	style := k.style("hotkeyRow")
	ui.Column().Style(s.MinWidth(0), s.Margin(style.Margin[0], style.Margin[1:]...)).Children(func() {
		row := ui.Row().Style(s.Wrap(true), s.GapX(max(6, style.ColumnGap)), s.GapY(max(6, style.RowGap)), s.Align(s.Center))
		paint(row, style).Children(func() {
			var clear func()
			if options.OnClear != nil {
				clear = func() {
					allowed := func() bool { return options.CanClear == nil || options.CanClear() }
					ui.Show(allowed, func() {
						locked := func() bool { return options.Disabled || (options.DisabledWhen != nil && options.DisabledWhen()) }
						k.SettingsDataAction(c, options.ClearLabel, "", false).Style(s.AlignSelf(s.Start), s.Disabled(s.Cursor(s.CursorDefault))).
							Disabled(locked).OnClick(options.OnClear)
					})
				}
			}
			k.Form().FieldLabelWithAction(c, label, options.HelpLabel, options.Description, clear).Style(s.Grow(1), s.MinWidth(100))
			if controls != nil {
				controls()
			}
		})
		message := options.ErrorText
		if message == nil {
			message = func() string { return options.Error }
		}
		k.hotkeyError(message)
	})
}

// HotkeyError displays the reason a shortcut could not be registered.
func (k Kit) HotkeyError(_ *ui.Context, message string) {
	k.hotkeyError(func() string { return message })
}

func (k Kit) hotkeyError(message func() string) {
	appearance := k.style("hotkeyError")
	ui.Show(func() bool { return message() != "" }, func() {
		styledText(ui.Text(message), appearance).Style(s.Width(s.Fill), s.Wrap(true),
			s.Margin(appearance.Margin[0], appearance.Margin[1:]...)).Role(ui.RoleStatus)
	})
}

type HotkeyBindingOptions struct {
	Label, Placeholder  string
	Value               func() string
	Recording, Disabled func() bool
}

func (k Kit) HotkeyBinding(c *ui.Context, label, value, placeholder string, recording, disabled bool) ui.Element {
	return k.HotkeyBindingWithOptions(c, HotkeyBindingOptions{
		Label: label, Placeholder: placeholder, Value: func() string { return value },
		Recording: func() bool { return recording }, Disabled: func() bool { return disabled },
	})
}

// HotkeyBindingWithOptions keeps focus on the recorder as its keycaps change.
func (k Kit) HotkeyBindingWithOptions(c *ui.Context, options HotkeyBindingOptions) ui.Element {
	recording := func() bool { return options.Recording != nil && options.Recording() }
	locked := func() bool { return options.Disabled != nil && options.Disabled() }
	value := func() string {
		if options.Value == nil {
			return ""
		}
		return k.hotkeyLabel(options.Value())
	}
	field := ui.ButtonBase().Label(options.Label).FocusRing(true).Disabled(locked).
		Style(s.MaxWidth(s.Percent(100)), s.Wrap(true), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault))).
		Description(func() string {
			if recording() {
				return options.Placeholder
			}
			return value()
		})
	return k.hotkeyCaps(c, field, value, options.Placeholder, recording)
}

// HotkeyListEditor groups the add-shortcut control with the registered bindings.
func (k Kit) HotkeyListEditor(c *ui.Context, label string, controls, bindings func()) {
	editor, header := k.style("hotkeyEditor"), k.style("hotkeyEditorHeader")
	add := k.style("hotkeyGroup")
	if add.Height > 0 {
		inset := max(0, header.Height-add.Height-add.Margin[0]-add.Margin[2]-header.Padding[0]-header.Padding[2]) / 2
		header.Padding[0] += inset
		header.Padding[2] += inset
	}
	paint(ui.Column().Style(s.Width(s.Fill), s.Gap(editor.RowGap), s.Margin(editor.Margin[0], editor.Margin[1:]...)), editor).Children(func() {
		paint(ui.Row().Style(s.Width(s.Fill), s.MinHeight(header.Height), s.Wrap(true), s.GapX(header.ColumnGap),
			s.GapY(header.RowGap), s.Align(s.Center)), header).Children(func() {
			text(c, label, header).Style(s.Grow(1), s.MinWidth(160), s.Wrap(true))
			controls()
		})
		bindings()
	})
}

// HotkeyList displays registered shortcuts as read-only keycaps, with removal
// available only while the list contains more than one binding.
func (k Kit) HotkeyList(c *ui.Context, values []string, placeholder, remove string, disabled bool, onRemove func(string)) {
	k.HotkeyListWithOptions(c, HotkeyListOptions{
		Values: values, Placeholder: placeholder, RemoveLabel: remove, Disabled: disabled, OnRemove: onRemove,
	})
}

type HotkeyListOptions struct {
	Values                   []string
	ReadValues               func() []string
	Placeholder, RemoveLabel string
	Disabled                 bool
	DisabledWhen             func() bool
	CanRemove                func(string) bool
	OnRemove                 func(string)
}

func (k Kit) HotkeyListWithOptions(c *ui.Context, options HotkeyListOptions) {
	values := options.ReadValues
	if values == nil {
		values = func() []string { return options.Values }
	}
	locked := func() bool { return options.Disabled || (options.DisabledWhen != nil && options.DisabledWhen()) }
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.GapX(16), s.GapY(8)).Children(func() {
		ui.Show(func() bool { return len(values()) == 0 }, func() {
			k.hotkeyCaps(c, ui.Row(), func() string { return "" }, options.Placeholder, func() bool { return false })
		})
		ui.For(values, func(value string) string { return value }, func(value string) {
			ui.Row().Style(s.MaxWidth(s.Percent(100)), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
				k.hotkeyCaps(c, ui.Row().Style(s.Wrap(true)), func() string { return k.hotkeyLabel(value) }, "", func() bool { return false })
				if options.OnRemove != nil {
					ui.Show(func() bool {
						return len(values()) > 1 && (options.CanRemove == nil || options.CanRemove(value))
					}, func() {
						k.HotkeyRemoveButton(c, options.RemoveLabel+" "+k.hotkeyLabel(value), false).Disabled(locked).
							OnClick(func() { options.OnRemove(value) })
					})
				}
			})
		})
	})
}

func (k Kit) HotkeyRemoveButton(c *ui.Context, label string, disabled bool) ui.Element {
	appearance := k.style("hotkeyRemove")
	button := ui.ButtonBase().Label(label).Tooltip(label).Disabled(disabled).
		Style(s.Width(appearance.Width), s.Height(appearance.Height), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
	paint(button, k.interactive(c, button, appearance, false)).Children(func() {
		ui.Icon(shortcutRemoveIcon).Style(s.Width(12), s.Height(12), s.TextColor(styleColor(appearance.Text))).PassThrough(true)
	})
	return button
}

var shortcutRemoveIcon = icon("HotkeyRemove")

func (k Kit) hotkeyLabel(value string) string {
	platform := k.hotkeyPlatform
	if platform == "" {
		platform = runtime.GOOS
	}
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

func (k Kit) hotkeyCaps(c *ui.Context, field ui.Element, value func() string, placeholder string, recording func() bool) ui.Element {
	group := k.style("hotkeyGroup")
	field.Style(s.GapX(group.ColumnGap), s.GapY(group.RowGap), s.Align(s.Center), s.Margin(group.Margin[0], group.Margin[1:]...))
	type binding struct {
		value     string
		recording bool
	}
	paint(field, group).Children(func() {
		ui.DynamicOn(func() binding { return binding{value(), recording()} }, func(current binding) {
			cap := k.style("hotkeyCap")
			if current.recording {
				cap = k.style("hotkeyCapRecording")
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
				labelWidth := settingsTextWidth(c, chord, cap)
				width := float32(math.Ceil(float64(max(minimum, labelWidth+horizontalBorders(cap)+cap.Padding[1]+cap.Padding[3]))))
				keycap := ui.Box().Style(s.Width(width), s.Height(cap.Height), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center), s.Margin(cap.Margin[0], cap.Margin[1:]...)).PassThrough(true)
				paint(keycap, k.animatePaint(keycap, cap)).Children(func() {
					text(c, chord, cap).Style(s.SingleLine(true)).PassThrough(true)
				})
			}
		})
	})
	return field
}
