// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

import "slices"

// Clone gives the caller independent nested paint data. Live opacity
// readers remain bound to their owning window.
func (style WidgetStyle) Clone() WidgetStyle {
	style.BorderWidths = cloneValue(style.BorderWidths)
	style.CornerRadii = cloneValue(style.CornerRadii)
	style.Chamfer = cloneValue(style.Chamfer)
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

func cloneColorRange(value *ColorRange) *ColorRange {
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
