// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// ScrollDialogAppearance describes scrollable forms and grouped actions.
type ScrollDialogAppearance struct {
	Backdrop            WidgetStyle
	Panel               WidgetStyle
	Title               WidgetStyle
	Field               WidgetStyle
	Label               WidgetStyle
	Choices             WidgetStyle
	Choice              WidgetStyle
	ChoiceSelected      WidgetStyle
	ChoiceHover         WidgetStyle
	ChoiceSelectedHover WidgetStyle
	Radio               WidgetStyle
	RadioChecked        WidgetStyle
	Input               WidgetStyle
	InputFocus          WidgetStyle
	PathRow             WidgetStyle
	Browse              WidgetStyle
	BrowseHover         WidgetStyle
	Actions             WidgetStyle
	Cancel              WidgetStyle
	CancelHover         WidgetStyle
	Submit              WidgetStyle
	SubmitHover         WidgetStyle
	SubmitDisabled      WidgetStyle
	Preview             WidgetStyle
	PreviewRow          WidgetStyle
	Check               WidgetStyle
	CheckSelected       WidgetStyle
	Mark                WidgetStyle
	MarkChecked         WidgetStyle
	MarkHover           WidgetStyle
	Error               WidgetStyle
	TransitionMs        int
}
