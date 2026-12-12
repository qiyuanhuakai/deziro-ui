package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// SettingsToggle preserves checkbox accessibility while drawing a switch.
func (k Kit) SettingsToggle(c *ui.Context, on *ui.Signal[bool], label string) ui.Element {
	return k.Form().Toggle(c, on, label)
}

// SettingsToggleField places an accessible switch beside an optional expandable description.
func (k Kit) SettingsToggleField(c *ui.Context, on *ui.Signal[bool], label, helpLabel, description string, disabled func() bool) ui.Element {
	return k.Form().ToggleField(c, SettingsFieldOptions{}, on, label, helpLabel, description, disabled)
}

// SettingsDetailToggle aligns a switch under its parent setting.
func (k Kit) SettingsDetailToggle(c *ui.Context, on *ui.Signal[bool], label, helpLabel, description string, disabled func() bool) ui.Element {
	return k.Form().ToggleField(c, SettingsFieldOptions{Detail: true}, on, label, helpLabel, description, disabled)
}

// SettingsLabel paints the visible label of a settings row.
func (k Kit) SettingsLabel(c *ui.Context, label string) ui.Element {
	return k.Form().Label(c, label)
}

func (k Kit) Inputs() *patterns.Inputs { return k.cssStyles().Inputs() }

func (k Kit) Checkbox(c *ui.Context, checked *ui.Signal[bool], label string) ui.Element {
	return k.Inputs().Checkbox(c, checked, label)
}

func (k Kit) TextField(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	return k.Inputs().TextField(c, value, label)
}

func (k Kit) NumberField(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	return k.Inputs().NumberField(c, value, label)
}

func (k Kit) TextArea(c *ui.Context, value *ui.Signal[string], label string) *ui.TextAreaElement {
	return k.Inputs().TextArea(c, value, label)
}

func (k Kit) Combo(c *ui.Context, value *ui.Signal[string], label, placeholder string, choices []string, disabled bool) ui.Element {
	return k.Inputs().Combo(c, value, label, placeholder, choices, disabled)
}

func (k Kit) Slider(value *ui.Signal[float64], minimum, maximum, step float64, label string) ui.Element {
	return k.Inputs().Slider(value, minimum, maximum, step, label)
}
