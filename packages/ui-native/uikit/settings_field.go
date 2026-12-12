package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type SettingsFieldOptions = patterns.FormRowOptions

// Form adapts an existing widget catalog, including imported CSS themes.
func (k Kit) Form() *patterns.Form { return k.cssStyles().Form() }

func (k Kit) SettingsField(c *ui.Context, options SettingsFieldOptions) ui.Element {
	return k.Form().Row(c, options)
}
func (k Kit) SettingsFieldLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	return k.Form().FieldLabel(c, label, helpLabel, description)
}
func (k Kit) SettingsInlineLabel(c *ui.Context, label, helpLabel, description string) ui.Element {
	return k.Form().InlineLabel(c, label, helpLabel, description)
}

// SettingsNumberField selects the value on focus and commits on Enter or blur.
func (k Kit) SettingsNumberField(c *ui.Context, value *ui.Signal[string], label string, readOnly func() bool, onCommit func(string)) *ui.TextInputElement {
	return controls.BindFieldCommit(c, k.NumberField(c, value, label), value, readOnly, onCommit)
}

func (k Kit) SettingHelp(c *ui.Context, label string, open *ui.Signal[bool], help string) {
	k.Form().Help(c, label, open, help)
}
