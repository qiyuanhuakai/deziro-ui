package modal

import "github.com/egoist/mygo/ui"

// Open runs the native modal lifecycle with the supplied presentation.
// Busy surfaces keep the same presentation until the caller clears busy.
func Open(c *ui.Context, open *bool, title string, busy bool, present func(backdrop, panel ui.Element)) ui.Element {
	return ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		if busy && panel.Dismissed() {
			*open = true
		}
		present(backdrop, panel.Label(title))
	})
}
