package uikit

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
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
	disabled := func() bool { return options.Disabled != nil && options.Disabled() }
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Label(options.Label).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
			labelWidth := settingsTextWidth(c, options.Label, k.style("settingsLabel"))
			k.SettingsLabel(c, options.Label).Style(s.Basis(labelWidth), s.Grow(1), s.NoShrink(true),
				s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Wrap(true))
			k.appearanceAction(c, options.ImportLabel, func() bool {
				return disabled() || options.ImportDisabled != nil && options.ImportDisabled()
			}, false).OnClick(options.OnImport)
		})
		if len(options.Builtins) > 0 {
			k.themeChoices(c, width, options.BuiltinLabel, options.Active, options.Builtins, disabled, options.OnChange)
		}
		if options.Imported != nil {
			ui.Dynamic(func() {
				if imported := options.Imported(); len(imported) > 0 {
					k.themeChoices(c, width, options.ImportedLabel, options.Active, imported, disabled, options.OnChange)
				}
			})
			selectedImport := func() SelectOption {
				if options.Active != nil {
					active := options.Active()
					imported := options.Imported()
					if index := slices.IndexFunc(imported, func(option SelectOption) bool { return option.Value == active }); index >= 0 {
						return imported[index]
					}
				}
				return SelectOption{}
			}
			ui.Show(func() bool { return selectedImport().Value != "" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Gap(8)).
					Label(func() string { return selectedImport().Label }).Children(func() {
					k.appearanceAction(c, options.ExportLabel, disabled, false).OnClick(options.OnExport)
					k.SettingsRemoveButton(c, options.RemoveLabel, false, false).Disabled(disabled).
						Style(s.Height(36), s.Disabled(s.Cursor(s.CursorDefault))).OnClick(options.OnRemove)
				})
			})
		}
		if options.LimitMessage != nil {
			ui.Show(func() bool { return options.LimitMessage() != "" }, func() {
				ui.Text(options.LimitMessage).Style(s.Wrap(true))
			})
		}
	})
}

func (k Kit) themeChoices(_ *ui.Context, width func() float32, label string, active func() string, options []SelectOption, disabled func() bool, onChange func(string)) {
	const gap, minWidth = 8, 110
	form := k.Form()
	ui.Box().Style(s.Width(s.Fill), s.Columns(func() s.TrackList {
		columns := min(len(options), max(1, int(width()+gap)/(minWidth+gap)))
		return s.Repeat(columns, s.Fr(1))
	}), s.Gap(gap)).Role(ui.RoleGroup).Label(label).Children(func() {
		for _, option := range options {
			form.ChoiceCard(active, controls.RadioOption{Value: option.Value, Label: option.Label, Disabled: option.Disabled}, disabled, onChange)
		}
	})
}

type SettingsBackgroundOptions struct {
	Label, ChooseLabel, ClearLabel string
	Filename                       func() string
	Disabled                       func() bool
	OnChoose, OnClear              func()
}

func (k Kit) SettingsBackground(c *ui.Context, options SettingsBackgroundOptions, opacity func()) {
	disabled := func() bool { return options.Disabled != nil && options.Disabled() }
	hasFile := func() bool { return options.Filename != nil && options.Filename() != "" }
	ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(6, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			k.SettingsLabel(c, options.Label).Style(s.Grow(1), s.MinWidth(0), s.Wrap(true))
			k.appearanceAction(c, options.ChooseLabel, disabled, true).OnClick(options.OnChoose)
			ui.Show(hasFile, func() {
				k.SettingsRemoveButton(c, options.ClearLabel, true, false).Disabled(disabled).
					Style(s.Disabled(s.Cursor(s.CursorDefault))).OnClick(options.OnClear)
			})
		})
		ui.Show(hasFile, func() {
			ui.Text(options.Filename).Style(s.Margin(4, 0, 0), s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
			if opacity != nil {
				ui.Column().Style(s.Width(s.Fill), s.Margin(12, 0, 0)).Children(opacity)
			}
		})
	})
}

func (k Kit) appearanceAction(c *ui.Context, label string, disabled func() bool, compact bool) ui.Element {
	if compact {
		return k.settingsAction(c, label, disabled, 28, &[4]float32{4, 8, 4, 8}, nil)
	}
	return k.settingsAction(c, label, disabled, 36, nil, nil)
}

// CompactSettingsAction draws a compact action with the current settings style.
func (k Kit) CompactSettingsAction(c *ui.Context, label string, disabled bool) ui.Element {
	return k.settingsAction(c, label, func() bool { return disabled }, 28, &[4]float32{5, 10, 5, 10}, nil)
}

var settingsFolderIcon = icon("FolderOpen")

func (k Kit) SettingsFolderAction(c *ui.Context, label, tooltip string, disabled bool) ui.Element {
	return k.settingsAction(c, "", func() bool { return disabled }, 28, &[4]float32{5, 10, 5, 10}, settingsFolderIcon).
		Label(label).Tooltip(tooltip)
}

func (k Kit) settingsAction(c *ui.Context, label string, disabled func() bool, height float32, padding *[4]float32, glyph *ui.SVG) ui.Element {
	button := ui.ButtonBase().Label(label).Disabled(disabled).FocusRing(true).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
	skin := func(name string) theme.WidgetStyle {
		style := k.style(name)
		if height > 0 {
			style.Height = height
		}
		if padding != nil {
			style.Padding = *padding
		}
		return style
	}
	normal, hover, muted := skin("updateAction"), skin("updateActionHover"), skin("updateActionDisabled")
	// ButtonBase already dims disabled controls.
	muted.Opacity = 1
	button.Style(s.Height(normal.Height), s.Gap(normal.ColumnGap), widgetStatePaint(s.Hover, hover),
		widgetStatePaint(s.Disabled, muted, s.Cursor(s.CursorDefault)))
	paint(button, k.animatePaint(button, normal)).Children(func() {
		if glyph != nil {
			ui.Icon(glyph).Style(s.Width(14), s.Height(14), s.TextColor(styleColor(normal.Text)), s.NoShrink(true)).PassThrough(true)
		}
		if label != "" {
			text(c, label, normal).Style(s.SingleLine(true)).PassThrough(true)
		}
	})
	return button
}
