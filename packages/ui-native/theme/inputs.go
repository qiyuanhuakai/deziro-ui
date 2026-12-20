// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// InputsAppearance describes text fields, selectors and range controls.
type InputsAppearance struct {
	Action                                                   WidgetStyle
	TextField, TextFieldFocus, NumberField, NumberFieldFocus WidgetStyle
	Select                                                   WidgetStyle
	Indicator                                                WidgetStyle
	Hover                                                    WidgetStyle
	Focus                                                    WidgetStyle
	Disabled                                                 WidgetStyle
	Menu                                                     WidgetStyle
	MenuList                                                 WidgetStyle
	Option                                                   WidgetStyle
	Selected                                                 WidgetStyle
	OptionDisabled                                           WidgetStyle
	Query                                                    WidgetStyle
	OptionFocused                                            WidgetStyle
	SliderFocus                                              WidgetStyle
	SliderTrack                                              WidgetStyle
	SliderThumb                                              WidgetStyle
	SliderFill                                               WidgetStyle
	TransitionMs                                             int
}
