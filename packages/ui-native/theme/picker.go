// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// PickerAppearance describes the outer edge, query and row corners and action style.
type PickerAppearance struct {
	Frame  FloatingPanelAppearance
	Radius float32
	Action WidgetStyle
}
