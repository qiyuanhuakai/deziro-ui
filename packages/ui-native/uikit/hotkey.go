package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

func (k Kit) HotkeyRow(c *ui.Context, label string, controls func()) {
	k.HotkeyRowWithOptions(c, label, HotkeyRowOptions{}, controls)
}

type HotkeyRowOptions = patterns.ShortcutRowOptions
type HotkeyBindingOptions = patterns.ShortcutBindingOptions

func (k Kit) shortcuts() patterns.Shortcuts { return k.Form().Shortcuts(k.hotkeyPlatform) }

func (k Kit) HotkeyRowWithOptions(c *ui.Context, label string, options HotkeyRowOptions, controls func()) {
	k.shortcuts().Row(c, label, options, controls)
}

func (k Kit) HotkeyError(c *ui.Context, message string) {
	k.shortcuts().Error(c, message)
}

func (k Kit) HotkeyBinding(c *ui.Context, label, value, placeholder string, recording, disabled bool) ui.Element {
	return k.HotkeyBindingWithOptions(c, HotkeyBindingOptions{
		Label: label, Placeholder: placeholder, Value: func() string { return value },
		Recording: func() bool { return recording }, Disabled: func() bool { return disabled },
	})
}

func (k Kit) HotkeyBindingWithOptions(c *ui.Context, options HotkeyBindingOptions) ui.Element {
	return k.shortcuts().Binding(c, options)
}

func (k Kit) HotkeyListEditor(c *ui.Context, label string, controls, bindings func()) {
	k.shortcuts().ListEditor(c, label, controls, bindings)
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

	list := patterns.ShortcutListOptions(options)
	list.CanRemove = func(value string) bool {
		return len(values()) > 1 && (options.CanRemove == nil || options.CanRemove(value))
	}
	k.shortcuts().List(c, list)
}

func (k Kit) HotkeyRemoveButton(c *ui.Context, label string, disabled bool) ui.Element {
	return k.shortcuts().RemoveButton(c, label, disabled)
}

func (k Kit) hotkeyLabel(value string) string { return k.shortcuts().Label(value) }
