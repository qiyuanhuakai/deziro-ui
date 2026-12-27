package modal

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Open runs the native modal lifecycle with the supplied presentation.
// Busy surfaces keep the same presentation until the caller clears busy.
func Open(open *ui.Signal[bool], title string, busy func() bool, present func(backdrop, panel ui.Element)) {
	dismiss := func() {
		if busy == nil || !busy() {
			open.Set(false)
		}
	}
	ui.Show(open, func() {
		ui.Overlay(func() {
			cover := style.Of(
				style.Position(style.Absolute), style.Top(0), style.Right(0), style.Bottom(0), style.Left(0),
			)
			backdrop := ui.Column().Style(cover, style.Align(style.Center), style.Justify(style.Center)).
				Modal().OverlayShortcut(0, ui.KeyEscape, dismiss)
			backdrop.Children(func() {
				var panel ui.Element
				ui.Box().Style(cover).KeepFocus().OnPointer(func(event ui.PointerEvent) {
					if event.Kind == ui.PointerPress && event.Button == 0 && !panel.Bounds().Contains(event.Window) {
						dismiss()
					}
				})
				panel = ui.Column().Role(ui.RoleDialog).Label(title)
				if busy != nil {
					panel.Busy(busy)
				}
				panel.Children(func() { present(backdrop, panel) })
			})
		})
	})
}

// CloseHint shows the close affordance on pointer hover. A focused
// button is already named. A duplicate keyboard tooltip would intercept
// the first Escape immediately after a dialog opened or regained focus.
func CloseHint(button ui.Element, label string) {
	focused := ui.NewSignal(false)
	button.OnFocus(focused.Set).Tooltip(func() string {
		if focused.Get() {
			return ""
		}
		return label
	})
}
