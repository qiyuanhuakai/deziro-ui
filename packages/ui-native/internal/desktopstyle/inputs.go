// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Inputs() *patterns.Inputs {
	if k.design != nil {
		return patterns.NewInputs(k.inputsAppearance(), k.interfaceFont, k.desktopOpacity()).WithRecipe(k.recipe)
	}
	return patterns.NewInputs(k.inputsAppearance(), "", nil).WithRecipe(k.recipe)
}

func (k Styles) inputsAppearance() theme.InputsAppearance {
	a := theme.InputsAppearance{TransitionMs: k.tokens.TransitionMs,
		Action:           k.widget("confirmCancel"),
		TextField:        k.widget("textField"),
		TextFieldFocus:   k.widget("textFieldFocus"),
		NumberField:      k.widget("numberField"),
		NumberFieldFocus: k.widget("numberFieldFocus"),
		Select:           k.widget("select"),
		Indicator:        k.widget("selectIndicator"),
		Hover:            k.widget("selectHover"),
		Focus:            k.widget("selectFocus"),
		Disabled:         k.widget("selectDisabled"),
		Menu:             k.widget("selectMenu"),
		MenuList:         k.widget("selectMenuList"),
		Option:           k.widget("selectOption"),
		Selected:         k.widget("selectSelected"),
		OptionDisabled:   k.widget("selectOptionDisabled"),
		Query:            k.widget("selectSearchQuery"),
		OptionFocused:    k.widget("selectOptionFocused"),
		SliderFocus:      k.widget("settingsRangeFocus"),
		SliderTrack:      k.widget("settingsRangeTrack"),
		SliderThumb:      k.widget("settingsRangeThumb"),
		SliderFill:       k.widget("settingsRangeFill"),
	}
	if k.design != nil {
		k.design.Inputs(&a)
		k.glaze(&a.Menu)
		a.Menu = k.recipe.DesktopOverlay("menu", a.Menu, false)
	}
	return a
}
