// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// Choice separates the stored value from its human-readable label.
type Choice = patterns.SelectOption
type Action = controls.MenuChoice

// Button and PrimaryButton return MyGo elements for OnClick, Disabled,
// focus and layout. Use Controls().Button for compound validation states.
func (k Kit) Button(label string) ui.Element {
	return k.Controls().Button(ui.Current(), controls.ButtonOptions{Label: label})
}
func (k Kit) PrimaryButton(label string) ui.Element {
	return k.Controls().Button(ui.Current(), controls.ButtonOptions{Label: label, Primary: true})
}
func (k Kit) TextField(value *ui.Signal[string], label string) ui.Element {
	return k.Controls().Field(ui.Current(), value, controls.FieldOptions{Label: label})
}
func (k Kit) SearchField(value *ui.Signal[string], label string) *ui.TextInputElement {
	return k.Controls().SearchField(ui.Current(), value, controls.SearchFieldOptions{Label: label, Placeholder: label})
}
func (k Kit) Checkbox(value *ui.Signal[bool], label string) ui.Element {
	return k.Desktop().Inputs().Checkbox(ui.Current(), value, label)
}
func (k Kit) Switch(value *ui.Signal[bool], label string) ui.Element {
	return k.Desktop().Form().Toggle(ui.Current(), value, label)
}
func (k Kit) Select(value *ui.Signal[string], label string, choices []Choice) ui.Element {
	return k.Desktop().Inputs().Select(ui.Current(), value, label, choices, false)
}

// MultiSelect keeps the popup open while editing the caller's ordered
// values. Create the signal with ui.NewSignalFunc and slices.Equal.
func (k Kit) MultiSelect(value *ui.Signal[[]string], label string, choices []Choice) ui.Element {
	return k.Desktop().Inputs().MultiSelect(ui.Current(), value, label, choices, false)
}
func (k Kit) SearchSelect(options patterns.SearchSelectOptions) ui.Element {
	return k.Desktop().Inputs().SearchSelect(ui.Current(), options)
}
func (k Kit) Slider(value *ui.Signal[float64], options controls.SliderOptions) ui.Element {
	return k.Controls().Slider(value, options)
}
func (k Kit) Card() ui.Element { return k.Controls().Card(ui.Current()) }
func (k Kit) Menu(open *ui.Signal[bool], label string, actions []Action, pick func(string)) ui.Element {
	return k.Controls().Menu(ui.Current(), open, label, actions, pick)
}
func (k Kit) Dialog(open *ui.Signal[bool], title string, body func()) {
	k.Controls().Dialog(ui.Current(), open, title, body)
}
