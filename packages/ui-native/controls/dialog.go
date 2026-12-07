package controls

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modal"
)

// DialogView applies the native modal lifecycle to caller-supplied presentation.
func DialogView(c *ui.Context, open *bool, options DialogOptions, present func(backdrop, panel ui.Element)) ui.Element {
	return modal.Open(c, open, options.Title, options.Busy, present)
}

// RequestDialogFocus moves focus after MyGo has recorded the overlay's opener.
func RequestDialogFocus(c *ui.Context, control ui.Element) {
	handle := ui.Local(control, "dialog-focus-handle", func() ui.Handle { return ui.Handle{} })
	control.Bind(handle)
	handle.Focus(c)
}

type DialogActionsOptions struct {
	CancelLabel, ConfirmLabel          string
	Busy, ConfirmDisabled, FocusCancel bool
	OnCancel, OnConfirm                func()
}

type DialogActionsAppearance struct {
	Row    func(ui.Element)
	Button func(button ui.Element, label string, confirm, disabled bool)
}

// DialogActions draws the two actions and dispatches their callbacks only
// when allowed. The caller retains ownership of the dialog and any writes.
func DialogActions(c *ui.Context, options DialogActionsOptions, appearance DialogActionsAppearance) {
	row := ui.Row(c).Gap(8).Justify(ui.End)
	if appearance.Row != nil {
		appearance.Row(row)
	}
	row.Children(func() {
		button := func(key, label string, confirm, disabled bool) ui.Element {
			control := ui.ButtonBase(c.Key(key)).Label(label).Disabled(disabled).FocusRing(true)
			if disabled {
				control.Cursor(ui.CursorDefault)
			} else {
				control.Cursor(ui.CursorPointer)
			}
			if appearance.Button != nil {
				appearance.Button(control, label, confirm, disabled)
			} else {
				control.Padding(6, 10).Children(func() { ui.Text(c, label).PassThrough() })
			}
			return control
		}
		cancel := button("dialog-cancel", options.CancelLabel, false, options.Busy)
		if options.FocusCancel {
			initial := ui.Local(cancel, "dialog-cancel-initial", func() bool { return true })
			if *initial && !options.Busy {
				RequestDialogFocus(c, cancel)
			}
			*initial = false
		}
		confirmDisabled := options.Busy || options.ConfirmDisabled
		confirm := button("dialog-confirm", options.ConfirmLabel, true, confirmDisabled)
		switch {
		case !options.Busy && cancel.Clicked() && options.OnCancel != nil:
			options.OnCancel()
		case !confirmDisabled && confirm.Clicked() && options.OnConfirm != nil:
			options.OnConfirm()
		}
	})
}
