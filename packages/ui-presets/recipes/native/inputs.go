// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/dialogappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/fieldappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/inputsappearance"
)

// Inputs returns independent styles for text fields, selectors and range controls.
func Inputs(id, mode string) theme.InputsAppearance {
	a := skinAppearance(id, mode)
	return a.Inputs()
}

func authoredInputs(id, mode string) theme.InputsAppearance {
	catalog := inputsappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	fields := fieldappearance.Catalog()[id][mode]
	return theme.InputsAppearance{TransitionMs: a.TransitionMs,
		Action:           cloneWidgetStyle(dialogappearance.Catalog()[id][mode].Cancel),
		TextField:        cloneWidgetStyle(fields.TextField),
		TextFieldFocus:   cloneWidgetStyle(fields.TextFieldFocus),
		NumberField:      cloneWidgetStyle(fields.NumberField),
		NumberFieldFocus: cloneWidgetStyle(fields.NumberFieldFocus),

		Select:         cloneWidgetStyle(a.Select),
		Indicator:      cloneWidgetStyle(a.Indicator),
		Hover:          cloneWidgetStyle(a.Hover),
		Focus:          cloneWidgetStyle(a.Focus),
		Disabled:       cloneWidgetStyle(a.Disabled),
		Menu:           cloneWidgetStyle(a.Menu),
		MenuList:       cloneWidgetStyle(a.MenuList),
		Option:         cloneWidgetStyle(a.Option),
		Selected:       cloneWidgetStyle(a.Selected),
		OptionDisabled: cloneWidgetStyle(a.OptionDisabled),
		Query:          cloneWidgetStyle(a.Query),
		OptionFocused:  cloneWidgetStyle(a.OptionFocused),
		SliderFocus:    cloneWidgetStyle(a.SliderFocus),
		SliderTrack:    cloneWidgetStyle(a.SliderTrack),
		SliderThumb:    cloneWidgetStyle(a.SliderThumb),
		SliderFill:     cloneWidgetStyle(a.SliderFill),
	}
}
