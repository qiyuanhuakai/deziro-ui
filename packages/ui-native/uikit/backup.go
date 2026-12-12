package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

func (k Kit) BackupDialog(c *ui.Context, open *ui.Signal[bool], title string, busy func() bool, body, footer func()) {
	k.DialogView(c, open, DialogViewOptions{Title: title, Busy: busy, Layout: ScrollableDialog}, body, footer)
}

func (k Kit) BackupChoices(c *ui.Context, label string, selected *ui.Signal[string], options []SelectOption, disabled bool, onChange func()) {
	choices := make([]controls.RadioOption, 0, len(options))
	for _, option := range options {
		choices = append(choices, controls.RadioOption{Value: option.Value, Label: option.Label, Disabled: option.Disabled})
	}
	k.Dialogs().Choices(c, label, selected, choices, disabled, onChange)
}

func (k Kit) BackupReplaceConfirmation(c *ui.Context, checked *ui.Signal[bool], label string, disabled bool) ui.Element {
	return k.Dialogs().Check(c, checked, label, disabled)
}

type BackupFieldOptions = patterns.DialogFieldOptions

func (k Kit) BackupField(c *ui.Context, options BackupFieldOptions) {
	k.Dialogs().Field(c, options)
}

func (k Kit) BackupError(c *ui.Context, message string) {
	k.Dialogs().Error(c, message)
}

func (k Kit) BackupPreview(c *ui.Context, label string, entries []string) {
	k.Dialogs().Preview(c, label, entries)
}

func (k Kit) BackupActions(c *ui.Context, cancel, submit string, busy, disabled bool, onCancel, onSubmit func()) {
	k.DialogActions(c, ScrollableDialog, controls.DialogActionsOptions{
		CancelLabel: cancel, ConfirmLabel: submit,
		Busy: func() bool { return busy }, ConfirmDisabled: func() bool { return disabled },
		OnCancel: onCancel, OnConfirm: onSubmit,
	})
}
