// SPDX-License-Identifier: MIT

package theme

// PickerAppearance describes the outer edge, query and row corners and action style.
type PickerAppearance struct {
	Frame  FloatingPanelAppearance
	Radius float32
	Action WidgetStyle
}
