// SPDX-License-Identifier: MIT

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Dialogs() *patterns.Dialogs {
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
	return patterns.NewDialogs(look, scroll, "", nil).WithRecipe(k.recipe)
}
