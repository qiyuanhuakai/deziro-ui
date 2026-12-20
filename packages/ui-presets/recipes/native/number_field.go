// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package native exposes built-in appearance for native controls.
package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/fieldappearance"
)

// NumberField returns the authored numeric field appearance for a built-in
// theme and mode. The default theme and mode are Mica and light. The caller
// owns the returned paint data.
func NumberField(id, mode string) theme.NumberFieldAppearance {
	if a, ok := skinAppearance(id, mode); ok {
		i := a.Inputs()
		return theme.NumberFieldAppearance{Normal: i.NumberField, Focused: i.NumberFieldFocus, TransitionMs: i.TransitionMs}
	}
	catalog := fieldappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	fields := catalog[id][mode]
	return theme.NumberFieldAppearance{
		Normal: cloneWidgetStyle(fields.NumberField), Focused: cloneWidgetStyle(fields.NumberFieldFocus),
		TransitionMs: fields.TransitionMs,
	}
}

func builtinMode[T any](catalog map[string]map[string]T, id, mode string) (string, string) {
	if catalog[id] == nil {
		id = "mica"
	}
	if mode != "dark" {
		mode = "light"
	}
	return id, mode
}

func cloneWidgetStyle(style theme.WidgetStyle) theme.WidgetStyle { return style.Clone() }
