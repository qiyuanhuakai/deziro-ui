// SPDX-License-Identifier: MIT

// Package native exposes built-in appearance for native controls.
package native

import (
	"slices"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/fieldappearance"
)

// NumberField returns the authored numeric field appearance for a built-in
// theme and mode. The default theme and mode are Mica and light. The caller
// owns the returned paint data.
func NumberField(id, mode string) theme.NumberFieldAppearance {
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

func cloneWidgetStyle(style theme.WidgetStyle) theme.WidgetStyle {
	style.BorderWidths = cloneValue(style.BorderWidths)
	style.CornerRadii = cloneValue(style.CornerRadii)
	style.Outline = cloneValue(style.Outline)
	style.Gradient = cloneValue(style.Gradient)
	style.Shadows = slices.Clone(style.Shadows)
	style.FillRange = cloneColorRange(style.FillRange)
	style.BorderRange = cloneColorRange(style.BorderRange)
	style.BackdropBlurOpacity = cloneValue(style.BackdropBlurOpacity)
	if style.Enter != nil {
		style.Enter = cloneValue(style.Enter)
		style.Enter.Ease = cloneValue(style.Enter.Ease)
	}
	return style
}

func cloneColorRange(value *theme.ColorRange) *theme.ColorRange {
	if value == nil {
		return nil
	}
	result := *value
	result.Stops = slices.Clone(result.Stops)
	return &result
}

func cloneValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}
