package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modal"
)

// DialogView applies the native modal lifecycle to caller-supplied presentation.
func DialogView(open *ui.Signal[bool], options DialogOptions, present func(backdrop, panel ui.Element)) {
	modal.Open(open, options.Title, options.Busy, present)
}

// RequestDialogFocus moves focus after MyGo has recorded the overlay's opener.
func RequestDialogFocus(control ui.Element) {
	control.AutoFocus()
}

type DialogActionsOptions struct {
	CancelLabel, ConfirmLabel string
	Busy, ConfirmDisabled     func() bool
	FocusCancel               bool
	OnCancel, OnConfirm       func()
}

type DialogActionsAppearance struct {
	Row    func(ui.Element)
	Button func(button ui.Element, label string, confirm bool)
}

// DialogActions draws the two actions and dispatches their callbacks only
// when allowed. The caller retains ownership of the dialog and any writes.
func DialogActions(options DialogActionsOptions, appearance DialogActionsAppearance) {
	row := ui.Row().Style(style.Gap(8), style.Justify(style.End))
	if appearance.Row != nil {
		appearance.Row(row)
	}
	row.Children(func() {
		button := func(key, label string, confirm bool, disabled func() bool, activate func()) ui.Element {
			control := ui.ButtonBase().Key(key).Label(label).Disabled(disabled).FocusRing(true).
				Style(style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
			if appearance.Button != nil {
				appearance.Button(control, label, confirm)
			} else {
				control.Style(style.Padding(6, 10)).Children(func() { ui.Text(label).PassThrough(true) })
			}
			if activate != nil {
				control.OnClick(activate)
			}
			return control
		}
		busy := func() bool { return options.Busy != nil && options.Busy() }
		confirmDisabled := func() bool {
			return busy() || options.ConfirmDisabled != nil && options.ConfirmDisabled()
		}
		cancel := button("dialog-cancel", options.CancelLabel, false, busy, options.OnCancel)
		if options.FocusCancel {
			RequestDialogFocus(cancel)
		}
		button("dialog-confirm", options.ConfirmLabel, true, confirmDisabled, options.OnConfirm)
	})
}
