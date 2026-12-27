// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaintNumber decorates MyGo's float and exact-decimal editors in place.
// Keep the engine's number, validation, localized stepper names, and key
// bindings. Styling a button here must not replace its +/- content.
func (k Kit) PaintNumber(c *ui.Context, n *ui.NumberInputElement) *ui.NumberInputElement {
	k = k.inherit(c)
	height, _ := k.controlDimensions()
	field := k.paintField(c, n.Input().Element, FieldOptions{})
	field.Style(s.MinWidth(0), s.PaddingY(0), s.Grow(1), s.Invalid(s.BorderColor(s.Palette.Danger)))
	extent := func() float32 { return k.controlHeight(c, height) }
	for _, step := range []ui.Element{n.Decrease(), n.Increase()} {
		step.FocusRing(true).Style(s.Height(extent), s.Width(extent), s.Padding(0), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)),
			s.Dynamic(func() s.Attr {
				t := k.styleTheme(c)
				return s.Of(s.Radius(k.componentRadius("button", t.Radius)), interactivePaint(controlState{}, func(state controlState) s.Attr {
					return k.buttonPaint(t, "button", false, false, c.Preferences().HighContrast, state)
				}))
			}))
	}
	return n
}

// PaintPopover applies the menu material, contrast and opacity fallbacks
// to an existing overlay. The caller keeps placement and dismissal.
func (k Kit) PaintPopover(c *ui.Context, panel ui.Element) ui.Element {
	return k.surface(c, panel, "menu", true)
}
