// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// DialogAppearance describes editors and confirmation dialogs.
type DialogAppearance struct {
	Confirmation         WidgetStyle
	ConfirmationBackdrop WidgetStyle
	ConfirmationTitle    WidgetStyle
	ConfirmationMessage  WidgetStyle
	Cancel               WidgetStyle
	Primary              WidgetStyle
	Editor               WidgetStyle
	EditorBackdrop       WidgetStyle
	EditorTitle          WidgetStyle
	Heading              WidgetStyle
	Close                WidgetStyle
	CloseIcon            WidgetStyle
	Field                WidgetStyle
	FieldLabel           WidgetStyle
	Input                WidgetStyle
	Prompt               WidgetStyle
	PromptActions        WidgetStyle
	PromptCancel         WidgetStyle
	PromptPrimary        WidgetStyle
	TransitionMs         int
}
