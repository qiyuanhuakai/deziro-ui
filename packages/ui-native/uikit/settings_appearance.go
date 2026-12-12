package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type ThemeManagerOptions struct {
	Label, BuiltinLabel, ImportedLabel    string
	Active                                func() string
	Builtins                              []SelectOption
	Imported                              func() []SelectOption
	ImportLabel, ExportLabel, RemoveLabel string
	LimitMessage                          func() string
	Disabled, ImportDisabled              func() bool
	OnChange                              func(string)
	OnImport, OnExport, OnRemove          func()
}

// SettingsThemeManager groups preset and imported themes under the same themed controls.
func (k Kit) SettingsThemeManager(c *ui.Context, width func() float32, options ThemeManagerOptions) {
	items := func(options []SelectOption) []controls.RadioOption {
		result := make([]controls.RadioOption, len(options))
		for i, item := range options {
			result[i] = controls.RadioOption{Value: item.Value, Label: item.Label, Disabled: item.Disabled}
		}
		return result
	}
	var custom func() []controls.RadioOption
	if options.Imported != nil {
		custom = func() []controls.RadioOption { return items(options.Imported()) }
	}
	k.Form().ChoiceLibrary(c, width, patterns.ChoiceLibraryOptions{
		Label: options.Label, DefaultLabel: options.BuiltinLabel, CustomLabel: options.ImportedLabel,
		Active: options.Active, Defaults: items(options.Builtins), Custom: custom,
		AddLabel: options.ImportLabel, ShareLabel: options.ExportLabel, RemoveLabel: options.RemoveLabel,
		LimitMessage: options.LimitMessage, Disabled: options.Disabled, AddDisabled: options.ImportDisabled,
		OnChange: options.OnChange, OnAdd: options.OnImport, OnShare: options.OnExport, OnRemove: options.OnRemove,
	})
}

type SettingsBackgroundOptions struct {
	Label, ChooseLabel, ClearLabel string
	Filename                       func() string
	Disabled                       func() bool
	OnChoose, OnClear              func()
}

func (k Kit) SettingsBackground(c *ui.Context, options SettingsBackgroundOptions, opacity func()) {
	k.Form().FileChoice(c, patterns.FileChoiceOptions(options), opacity)
}
func (k Kit) CompactSettingsAction(c *ui.Context, label string, disabled bool) ui.Element {
	return k.Form().CompactAction(c, label, disabled)
}
func (k Kit) SettingsFolderAction(c *ui.Context, label, tooltip string, disabled bool) ui.Element {
	return k.Form().FolderAction(c, label, tooltip, disabled)
}
