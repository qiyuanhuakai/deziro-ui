// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// FloatingPanelAppearance describes the window edge and the amount of
// tint applied when the host compositor supplies a live backdrop.
type FloatingPanelAppearance struct {
	Square            bool
	BackdropTintPower float64
}

// ViewerAppearance describes a toolbar for content and media viewers.
type ViewerAppearance struct {
	Frame                                         FloatingPanelAppearance
	Panel, Title, Track, Thumb                    WidgetStyle
	Button, Selected, Actual                      WidgetStyle
	ButtonHover, SelectedHover, ActualHover       *WidgetStyle
	ButtonPressed, SelectedPressed, ActualPressed *WidgetStyle
	TransitionMs                                  int
}
