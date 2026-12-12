package uikit

import (
	"github.com/egoist/mygo/ui"
)

// WindowContent paints the material behind the main panel of a desktop window.
func (k Kit) WindowContent(c *ui.Context, body func()) ui.Element {
	return k.Toolbar().WindowContent(c, body)
}
