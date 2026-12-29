// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Dialogs() *patterns.Dialogs {
	look, scroll := k.dialogsAppearance()
	if k.design != nil {
		return patterns.NewDialogs(look, scroll, k.interfaceFont, k.desktopOpacity()).WithRecipe(k.recipe)
	}
	return patterns.NewDialogs(look, scroll, "", nil).WithRecipe(k.recipe)
}

func (k Styles) dialogsAppearance() (theme.DialogAppearance, theme.ScrollDialogAppearance) {
	look := theme.DialogAppearance{TransitionMs: k.tokens.TransitionMs,
		Confirmation:         k.widget("confirm"),
		ConfirmationBackdrop: k.widget("confirmBackdrop"),
		ConfirmationTitle:    k.widget("confirmTitle"),
		ConfirmationMessage:  k.widget("confirmMessage"),
		Cancel:               k.widget("confirmCancel"),
		Primary:              k.widget("confirmPrimary"),
		Editor:               k.widget("tag"),
		EditorBackdrop:       k.widget("tagBackdrop"),
		EditorTitle:          k.widget("tagTitle"),
		Heading:              k.widget("tagHeading"),
		Close:                k.widget("tagClose"),
		CloseIcon:            k.widget("tagCloseIcon"),
		Field:                k.widget("tagField"),
		FieldLabel:           k.widget("tagFieldLabel"),
		Input:                k.widget("tagInput"),
		Prompt:               k.widget("tagConfirmMessage"),
		PromptActions:        k.widget("tagConfirmActions"),
		PromptCancel:         k.widget("tagConfirmCancel"),
		PromptPrimary:        k.widget("tagConfirmPrimary"),
	}
	scroll := theme.ScrollDialogAppearance{TransitionMs: k.tokens.TransitionMs,
		Backdrop:            k.widget("backupBackdrop"),
		Panel:               k.widget("backupDialog"),
		Title:               k.widget("backupTitle"),
		Field:               k.widget("backupField"),
		Label:               k.widget("backupLabel"),
		Choices:             k.widget("backupChoices"),
		Choice:              k.widget("backupChoice"),
		ChoiceSelected:      k.widget("backupChoiceSelected"),
		ChoiceHover:         k.widget("backupChoiceHover"),
		ChoiceSelectedHover: k.widget("backupChoiceSelectedHover"),
		Radio:               k.widget("backupRadio"),
		RadioChecked:        k.widget("backupRadioChecked"),
		Input:               k.widget("backupInput"),
		InputFocus:          k.widget("backupInputFocus"),
		PathRow:             k.widget("backupPathRow"),
		Browse:              k.widget("backupBrowse"),
		BrowseHover:         k.widget("backupBrowseHover"),
		Actions:             k.widget("backupActions"),
		Cancel:              k.widget("backupCancel"),
		CancelHover:         k.widget("backupCancelHover"),
		Submit:              k.widget("backupSubmit"),
		SubmitHover:         k.widget("backupSubmitHover"),
		SubmitDisabled:      k.widget("backupSubmitDisabled"),
		Preview:             k.widget("backupPreview"),
		PreviewRow:          k.widget("backupPreviewRow"),
		Check:               k.widget("backupReplaceConfirmation"),
		CheckSelected:       k.widget("backupReplaceConfirmationChecked"),
		Mark:                k.widget("backupReplaceMark"),
		MarkChecked:         k.widget("backupReplaceMarkChecked"),
		MarkHover:           k.widget("backupReplaceMarkHover"),
		Error:               k.widget("backupError"),
	}
	if _, ok := k.widgets["backupSubmitDisabled"]; !ok {
		scroll.SubmitDisabled = scroll.Submit
	}
	if k.design != nil {
		k.design.Dialogs(&look, &scroll)
		for _, w := range []*theme.WidgetStyle{&look.Confirmation, &look.Editor, &scroll.Panel} {
			k.glaze(w)
			*w = k.recipe.DesktopOverlay("dialog", *w, false)
		}
		for _, w := range []*theme.WidgetStyle{&look.Primary, &look.PromptPrimary, &scroll.Submit} {
			*w = k.recipe.DesktopPaint("primaryButton", *w, controls.DesktopState{})
		}
		scroll.SubmitHover = k.recipe.DesktopPaint("primaryButton", scroll.SubmitHover, controls.DesktopState{Hovered: true})
		scroll.SubmitDisabled = k.recipe.DesktopPaint("primaryButton", scroll.SubmitDisabled, controls.DesktopState{Disabled: true})
	}
	return look, scroll
}
