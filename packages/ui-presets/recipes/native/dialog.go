// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/dialogappearance"
)

// Dialog returns independent styles for editors and confirmation dialogs.
func Dialog(id, mode string) theme.DialogAppearance {
	if a, ok := skinAppearance(id, mode); ok {
		return a.Dialog()
	}
	catalog := dialogappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	return theme.DialogAppearance{TransitionMs: a.TransitionMs,
		Confirmation:         cloneWidgetStyle(a.Confirmation),
		ConfirmationBackdrop: cloneWidgetStyle(a.ConfirmationBackdrop),
		ConfirmationTitle:    cloneWidgetStyle(a.ConfirmationTitle),
		ConfirmationMessage:  cloneWidgetStyle(a.ConfirmationMessage),
		Cancel:               cloneWidgetStyle(a.Cancel),
		Primary:              cloneWidgetStyle(a.Primary),
		Editor:               cloneWidgetStyle(a.Editor),
		EditorBackdrop:       cloneWidgetStyle(a.EditorBackdrop),
		EditorTitle:          cloneWidgetStyle(a.EditorTitle),
		Heading:              cloneWidgetStyle(a.Heading),
		Close:                cloneWidgetStyle(a.Close),
		CloseIcon:            cloneWidgetStyle(a.CloseIcon),
		Field:                cloneWidgetStyle(a.Field),
		FieldLabel:           cloneWidgetStyle(a.FieldLabel),
		Input:                cloneWidgetStyle(a.Input),
		Prompt:               cloneWidgetStyle(a.Prompt),
		PromptActions:        cloneWidgetStyle(a.PromptActions),
		PromptCancel:         cloneWidgetStyle(a.PromptCancel),
		PromptPrimary:        cloneWidgetStyle(a.PromptPrimary),
	}
}

// Picker reuses editor geometry and action paint without cloning an entire dialog.
func Picker(id, mode string) theme.PickerAppearance {
	if a, ok := skinAppearance(id, mode); ok {
		d := a.Dialog()
		return theme.PickerAppearance{Frame: a.FloatingPanel(), Radius: d.Editor.Radius, Action: d.Cancel}
	}
	catalog := dialogappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	return theme.PickerAppearance{Frame: FloatingPanel(id, mode), Radius: a.Editor.Radius, Action: cloneWidgetStyle(a.Cancel)}
}
