// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/scrolldialogappearance"
)

// ScrollDialog returns independent styles for scrollable forms and grouped actions.
func ScrollDialog(id, mode string) theme.ScrollDialogAppearance {
	a := skinAppearance(id, mode)
	return a.ScrollDialog()
}

func authoredScrollDialog(id, mode string) theme.ScrollDialogAppearance {
	catalog := scrolldialogappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	return theme.ScrollDialogAppearance{TransitionMs: a.TransitionMs,
		Backdrop:            cloneWidgetStyle(a.Backdrop),
		Panel:               cloneWidgetStyle(a.Panel),
		Title:               cloneWidgetStyle(a.Title),
		Field:               cloneWidgetStyle(a.Field),
		Label:               cloneWidgetStyle(a.Label),
		Choices:             cloneWidgetStyle(a.Choices),
		Choice:              cloneWidgetStyle(a.Choice),
		ChoiceSelected:      cloneWidgetStyle(a.ChoiceSelected),
		ChoiceHover:         cloneWidgetStyle(a.ChoiceHover),
		ChoiceSelectedHover: cloneWidgetStyle(a.ChoiceSelectedHover),
		Radio:               cloneWidgetStyle(a.Radio),
		RadioChecked:        cloneWidgetStyle(a.RadioChecked),
		Input:               cloneWidgetStyle(a.Input),
		InputFocus:          cloneWidgetStyle(a.InputFocus),
		PathRow:             cloneWidgetStyle(a.PathRow),
		Browse:              cloneWidgetStyle(a.Browse),
		BrowseHover:         cloneWidgetStyle(a.BrowseHover),
		Actions:             cloneWidgetStyle(a.Actions),
		Cancel:              cloneWidgetStyle(a.Cancel),
		CancelHover:         cloneWidgetStyle(a.CancelHover),
		Submit:              cloneWidgetStyle(a.Submit),
		SubmitHover:         cloneWidgetStyle(a.SubmitHover),
		SubmitDisabled:      cloneWidgetStyle(a.SubmitDisabled),
		Preview:             cloneWidgetStyle(a.Preview),
		PreviewRow:          cloneWidgetStyle(a.PreviewRow),
		Check:               cloneWidgetStyle(a.Check),
		CheckSelected:       cloneWidgetStyle(a.CheckSelected),
		Mark:                cloneWidgetStyle(a.Mark),
		MarkChecked:         cloneWidgetStyle(a.MarkChecked),
		MarkHover:           cloneWidgetStyle(a.MarkHover),
		Error:               cloneWidgetStyle(a.Error),
	}
}
