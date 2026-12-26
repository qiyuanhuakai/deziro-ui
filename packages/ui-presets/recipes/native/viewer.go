// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/viewerappearance"
)

// FloatingPanel returns only the frame settings without cloning a toolbar.
func FloatingPanel(id, mode string) theme.FloatingPanelAppearance {
	a := skinAppearance(id, mode)
	return a.FloatingPanel()
}

func authoredFloatingPanel(id, mode string) theme.FloatingPanelAppearance {
	catalog := viewerappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	return catalog[id][mode].Frame
}

// Viewer returns independent styles for viewer controls and floating panels.
func Viewer(id, mode string) theme.ViewerAppearance {
	a := skinAppearance(id, mode)
	return a.Viewer()
}

func authoredViewer(id, mode string) theme.ViewerAppearance {
	catalog := viewerappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	optional := func(part *theme.WidgetStyle) *theme.WidgetStyle {
		if part == nil {
			return nil
		}
		style := cloneWidgetStyle(*part)
		return &style
	}
	return theme.ViewerAppearance{TransitionMs: a.TransitionMs, Frame: a.Frame,
		Panel:           cloneWidgetStyle(a.Panel),
		Title:           cloneWidgetStyle(a.Title),
		Button:          cloneWidgetStyle(a.Button),
		ButtonHover:     optional(a.ButtonHover),
		Selected:        cloneWidgetStyle(a.Selected),
		SelectedHover:   optional(a.SelectedHover),
		Actual:          cloneWidgetStyle(a.Actual),
		ActualHover:     optional(a.ActualHover),
		Track:           cloneWidgetStyle(a.Track),
		Thumb:           cloneWidgetStyle(a.Thumb),
		ButtonPressed:   optional(a.ButtonPressed),
		SelectedPressed: optional(a.SelectedPressed),
		ActualPressed:   optional(a.ActualPressed),
	}
}
