package uikit

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/rangecontrol"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// SettingsToggle preserves checkbox accessibility while drawing a switch.
func (k Kit) SettingsToggle(c *ui.Context, on *ui.Signal[bool], label string) ui.Element {
	rowStyle := k.style("settingsToggleRow")
	switchStyle := k.style("settingsSwitch")
	row := paint(ui.CheckboxBase(on).Label(label).FocusRing(true).
		Style(s.Width(s.Fill), s.MinHeight(rowStyle.Height), s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer)), rowStyle)
	row.Children(func() {
		k.SettingsLabel(c, label).Style(s.Grow(1), s.Wrap(true)).PassThrough(true)
		track := ui.Box().Style(s.Width(switchStyle.Width), s.Height(switchStyle.Height), s.NoShrink(true)).PassThrough(true)
		k.paintSettingsSwitch(track, on.Get)
	})
	return row
}

// SettingsToggleField places an accessible switch beside an optional expandable description.
func (k Kit) SettingsToggleField(c *ui.Context, on *ui.Signal[bool], label, helpLabel, description string, disabled func() bool) ui.Element {
	return k.settingsToggleField(c, on, label, helpLabel, description, disabled, SettingsFieldOptions{})
}

// SettingsDetailToggle aligns a switch under its parent setting.
func (k Kit) SettingsDetailToggle(c *ui.Context, on *ui.Signal[bool], label, helpLabel, description string, disabled func() bool) ui.Element {
	return k.settingsToggleField(c, on, label, helpLabel, description, disabled, SettingsFieldOptions{Detail: true})
}

func (k Kit) settingsToggleField(c *ui.Context, on *ui.Signal[bool], label, helpLabel, description string, disabled func() bool, field SettingsFieldOptions) ui.Element {
	switchStyle := k.style("settingsSwitch")
	var control ui.Element
	locked := func() bool { return disabled != nil && disabled() }
	k.SettingsField(c, field).Children(func() {
		k.SettingsInlineLabel(c, label, helpLabel, description)
		ui.Box().Style(s.Width(switchStyle.Width), s.Height(switchStyle.Height), s.MarginStart(12), s.NoShrink(true)).Children(func() {
			control = ui.CheckboxBase(on).Label(label).Disabled(locked).FocusRing(true).DimDisabled(false).
				Style(s.Width(s.Fill), s.Height(s.Fill), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)))
			control.Children(func() {
				opacity := float32(0.56)
				if style, themed := k.widgets["settingsSwitchDisabled"]; themed {
					opacity = style.Opacity
				}
				face := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0)).PassThrough(true)
				k.paintSettingsSwitch(face, on.Get)
				face.Style(s.When(locked, s.Opacity(opacity)))
			})
		})
	})
	return control
}

func (k Kit) paintSettingsSwitch(track ui.Element, on func() bool) {
	skin := func(name string) theme.WidgetStyle {
		if on() {
			name += "On"
		}
		return k.style(name)
	}
	track.Style(s.Dynamic(func() s.Attr { return widgetPaint(skin("settingsSwitchTrack")) }))
	k.animatePaint(track, theme.WidgetStyle{})
	track.Children(func() {
		thumb := ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Left(0), s.Dynamic(func() s.Attr {
			style := skin("settingsSwitchThumb")
			return s.Of(s.Top(style.Top), s.X(style.Left), s.Width(style.Width), s.Height(style.Height), widgetPaint(style))
		}))
		if duration := time.Duration(k.palette().TransitionMs) * time.Millisecond; duration > 0 {
			thumb.Style(ui.Animate(&ui.Transition{Pose: true, Colors: true, Animation: ui.Animation{Duration: duration}}))
		}
		for _, name := range []string{"settingsSwitchLeft", "settingsSwitchRight"} {
			element := ui.Box().PassThrough(true).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					face := skin(name)
					return s.Of(s.Left(face.Left), s.Top(face.Top), s.Width(face.Width), s.Height(face.Height), widgetPaint(face))
				})).Hidden(func() bool { face := skin(name); return face.Width <= 0 || face.Height <= 0 })
			k.animatePaint(element, theme.WidgetStyle{})
			element.Children(func() {
				ui.Text(func() string { return skin(name).Caption }).PassThrough(true).
					Style(s.Dynamic(func() s.Attr { return widgetText(skin(name)) }))
			})
		}
	})
}

// SettingsLabel paints the visible label of a settings row.
func (k Kit) SettingsLabel(c *ui.Context, label string) ui.Element {
	return text(c, label, k.style("settingsLabel"))
}

// Checkbox draws the themed control on MyGo's accessible toggle primitive.
func (k Kit) Checkbox(c *ui.Context, checked *ui.Signal[bool], label string) ui.Element {
	appearance := k.style("select")
	row := ui.CheckboxBase(checked).Label(label).FocusRing(true).
		Style(s.Width(s.Fill), s.MinHeight(32), s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)))
	row.Children(func() {
		box := appearance
		box.Padding, box.Outline, box.Shadows = [4]float32{}, nil, nil
		box.BorderWidths = nil
		box.BorderWidth, box.Radius = 1, min(5, appearance.Radius)
		mark := ui.Box().PassThrough(true).Style(s.Width(17), s.Height(17), s.Shrink(0),
			s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
				palette := c.Theme()
				fill, border := palette.Surface, palette.Border
				if checked.Get() {
					fill, border = palette.Accent, palette.Accent
				}
				box.Fill, box.Border = rgba(fill), rgba(border)
				return s.Of(widgetPaint(box), s.Hover(s.BorderColor(palette.Accent)))
			}))
		k.animatePaint(mark, box)
		mark.Children(func() {
			ui.Show(checked, func() {
				ui.Text("✓").Style(s.TextColor(c.Theme().AccentText), s.FontSize(12)).PassThrough(true)
			})
		})
		text(c, label, appearance).Style(s.Grow(1)).PassThrough(true)
	})
	return row
}

func (k Kit) TextField(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	field := ui.TextInputBase(value)
	k.styleField(c, field.Element.Label(label), "textField")
	return field
}

func (k Kit) NumberField(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	field := ui.TextInputBase(value)
	k.styleField(c, field.Element.Label(label), "numberField").Style(s.TextAlign(s.End))
	return field
}

func (k Kit) TextArea(c *ui.Context, value *ui.Signal[string], label string) *ui.TextAreaElement {
	area := ui.TextAreaBase(value)
	k.styleField(c, area.Element.Label(label), "textField")
	return area
}

func (k Kit) styleField(_ *ui.Context, field ui.Element, widget string) ui.Element {
	appearance, focused := k.style(widget), k.style(widget+"Focus")
	field.Style(s.Height(appearance.Height), widgetStatePaint(s.Focused, focused, s.TextColor(styleColor(focused.Text)),
		widgetpaint.FieldPadding(focused)))
	if widget == "select" {
		field.Style(widgetStatePaint(s.Hover, k.style(widget+"Hover")))
	}
	k.animatePaint(field, appearance)
	return styledText(paintTextField(field, appearance), appearance).FocusRing(true)
}

func (k Kit) Combo(c *ui.Context, value *ui.Signal[string], label, placeholder string, choices []string, disabled bool) ui.Element {
	return k.combo(c, value, label, placeholder, choices, disabled, k.style("select").Height)
}

func (k Kit) combo(c *ui.Context, value *ui.Signal[string], label, placeholder string, choices []string, disabled bool, height float32) ui.Element {
	items := make([]SelectOption, len(choices))
	for index, choice := range choices {
		items[index] = SelectOption{Value: choice, Label: choice}
	}
	return k.searchSelect(c, SearchSelectOptions{Label: label, Placeholder: placeholder, Value: value, Choices: items, Disabled: disabled},
		height, 215, func(options []SelectOption, query string) []SelectOption {
			query = strings.ToLower(strings.TrimSpace(query))
			var matches []SelectOption
			for _, option := range options {
				if strings.Contains(strings.ToLower(option.Label), query) {
					matches = append(matches, option)
				}
			}
			return matches
		})
}

func (k Kit) Slider(value *ui.Signal[float64], minimum, maximum, step float64, label string) ui.Element {
	return rangecontrol.Slider(value, minimum, maximum, step, label, rangecontrol.Style{
		Track: k.style("settingsRangeTrack"), Thumb: k.style("settingsRangeThumb"),
		Progress: k.style("settingsRangeFill").Fill, FocusRing: k.style("settingsRangeFocus").Outline,
		FocusColor: ui.Current().Theme().Accent,
	})
}
