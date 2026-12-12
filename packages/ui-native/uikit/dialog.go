package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type DialogLayout = patterns.DialogLayout
type DialogViewOptions = patterns.DialogViewOptions
type ConfirmationOptions = patterns.ConfirmationOptions

const (
	EditorDialog       = patterns.EditorDialog
	ConfirmationDialog = patterns.ConfirmationDialog
	ScrollableDialog   = patterns.ScrollableDialog
)

// Dialogs adapts imported CSS and compatibility catalogs to the scoped renderer.
func (k Kit) Dialogs() *patterns.Dialogs {
	look := theme.DialogAppearance{TransitionMs: k.palette().TransitionMs,
		Confirmation:         k.style("confirm"),
		ConfirmationBackdrop: k.style("confirmBackdrop"),
		ConfirmationTitle:    k.style("confirmTitle"),
		ConfirmationMessage:  k.style("confirmMessage"),
		Cancel:               k.style("confirmCancel"),
		Primary:              k.style("confirmPrimary"),
		Editor:               k.style("tag"),
		EditorBackdrop:       k.style("tagBackdrop"),
		EditorTitle:          k.style("tagTitle"),
		Heading:              k.style("tagHeading"),
		Close:                k.style("tagClose"),
		CloseIcon:            k.style("tagCloseIcon"),
		Field:                k.style("tagField"),
		FieldLabel:           k.style("tagFieldLabel"),
		Input:                k.style("tagInput"),
		Prompt:               k.style("tagConfirmMessage"),
		PromptActions:        k.style("tagConfirmActions"),
		PromptCancel:         k.style("tagConfirmCancel"),
		PromptPrimary:        k.style("tagConfirmPrimary"),
	}
	scroll := theme.ScrollDialogAppearance{TransitionMs: k.palette().TransitionMs,
		Backdrop:            k.style("backupBackdrop"),
		Panel:               k.style("backupDialog"),
		Title:               k.style("backupTitle"),
		Field:               k.style("backupField"),
		Label:               k.style("backupLabel"),
		Choices:             k.style("backupChoices"),
		Choice:              k.style("backupChoice"),
		ChoiceSelected:      k.style("backupChoiceSelected"),
		ChoiceHover:         k.style("backupChoiceHover"),
		ChoiceSelectedHover: k.style("backupChoiceSelectedHover"),
		Radio:               k.style("backupRadio"),
		RadioChecked:        k.style("backupRadioChecked"),
		Input:               k.style("backupInput"),
		InputFocus:          k.style("backupInputFocus"),
		PathRow:             k.style("backupPathRow"),
		Browse:              k.style("backupBrowse"),
		BrowseHover:         k.style("backupBrowseHover"),
		Actions:             k.style("backupActions"),
		Cancel:              k.style("backupCancel"),
		CancelHover:         k.style("backupCancelHover"),
		Submit:              k.style("backupSubmit"),
		SubmitHover:         k.style("backupSubmitHover"),
		SubmitDisabled:      k.style("backupSubmitDisabled"),
		Preview:             k.style("backupPreview"),
		PreviewRow:          k.style("backupPreviewRow"),
		Check:               k.style("backupReplaceConfirmation"),
		CheckSelected:       k.style("backupReplaceConfirmationChecked"),
		Mark:                k.style("backupReplaceMark"),
		MarkChecked:         k.style("backupReplaceMarkChecked"),
		MarkHover:           k.style("backupReplaceMarkHover"),
		Error:               k.style("backupError"),
	}
	if _, ok := k.widgets["backupSubmitDisabled"]; !ok {
		scroll.SubmitDisabled = scroll.Submit
	}
	return patterns.NewDialogs(look, scroll, "", nil)
}

func (k Kit) DialogView(c *ui.Context, open *ui.Signal[bool], options DialogViewOptions, body, footer func()) {
	k.Dialogs().DialogView(c, open, options, body, footer)
}

func (k Kit) DialogActions(c *ui.Context, layout DialogLayout, options controls.DialogActionsOptions) {
	k.Dialogs().DialogActions(c, layout, options)
}

func (k Kit) Confirmation(c *ui.Context, open *ui.Signal[bool], options ConfirmationOptions) {
	k.Dialogs().Confirmation(c, open, options)
}
