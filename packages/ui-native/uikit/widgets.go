package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type SelectOption = patterns.SelectOption

func (k Kit) Select(c *ui.Context, selected *ui.Signal[string], label string, options []SelectOption, disabled bool) ui.Element {
	return k.Inputs().Select(c, selected, label, options, disabled)
}

func SearchField(c *ui.Context, value *ui.Signal[string], label, placeholder string) ui.Element {
	palette := c.Theme()
	return ui.TextInputBase(value).Placeholder(placeholder).Label(label).FocusRing(true).
		Style(s.Height(36), s.Grow(1), s.Radius(palette.Radius), s.PaddingX(10), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}

func (k Kit) SettingsDisclosure(c *ui.Context, title string, open *ui.Signal[bool], content func()) {
	k.Form().Disclosure(c, title, open, content)
}

func (k Kit) Feedback() *patterns.Feedback {
	return patterns.NewFeedback(theme.FeedbackAppearance{TransitionMs: k.palette().TransitionMs,
		Progress:        k.style("progress"),
		ProgressMessage: k.style("progressMessage"),
		ProgressLabel:   k.style("progressLabel"),
		ProgressTrack:   k.style("progressTrack"),
		ProgressFill:    k.style("progressFill"),
		ProgressError:   k.style("progressError"),
		ProgressClose:   k.style("progressClose"),
		ProgressDone:    k.style("progressDone"),
		ProgressStatus:  k.style("progressStatus"),
		Toast:           k.style("toast"),
	}, "", nil)
}

func (k Kit) ProgressToast(c *ui.Context, message string, progress float64, status string, dismiss func()) {
	k.Feedback().ProgressToast(c, message, progress, status, "Dismiss", dismiss)
}
func (k Kit) Toast(c *ui.Context, message string) { k.Feedback().Toast(c, message) }
func (k Kit) Dialog(c *ui.Context, open *ui.Signal[bool], title, closeLabel string, busy func() bool, body func()) {
	k.DialogView(c, open, DialogViewOptions{Title: title, CloseLabel: closeLabel, Busy: busy}, body, nil)
}

type TagConfirmationOptions struct {
	Title, Message, CloseLabel, CancelLabel, ConfirmLabel string
	Busy                                                  func() bool
	Confirm                                               func()
}

// TagConfirmation renders the tag dialog's message and confirmation controls.
func (k Kit) TagConfirmation(c *ui.Context, open *ui.Signal[bool], options TagConfirmationOptions) {
	k.Confirmation(c, open, ConfirmationOptions{
		DialogViewOptions: DialogViewOptions{Title: options.Title, CloseLabel: options.CloseLabel, Busy: options.Busy},
		Message:           options.Message, CancelLabel: options.CancelLabel, ConfirmLabel: options.ConfirmLabel, Confirm: options.Confirm,
	})
}

// TagNameField renders a labeled name editor in a tag dialog.
func (k Kit) TagNameField(c *ui.Context, value *ui.Signal[string], label string, readOnly func() bool) *ui.TextInputElement {
	return k.Dialogs().NameField(c, value, label, readOnly)
}

func (k Kit) ConfirmDialog(c *ui.Context, open *ui.Signal[bool], title, message, cancelLabel, confirmLabel string, confirm func()) {
	k.Confirmation(c, open, ConfirmationOptions{
		DialogViewOptions: DialogViewOptions{Title: title, Layout: ConfirmationDialog},
		Message:           message, CancelLabel: cancelLabel, ConfirmLabel: confirmLabel,
		Confirm: func() { open.Set(false); confirm() },
	})
}
