// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberInput updates a float only for valid input within [lo,hi]. Up
// and Down use step. Invalid drafts revert when the input loses focus.
func (k Kit) NumberInput(value *ui.Signal[float64], label string, lo, hi, step float64) *ui.NumberInputElement {
	return k.Controls().PaintNumber(ui.Current(), ui.NumberInput(value, lo, hi, step).Label(label))
}

// DecimalInput preserves exact decimals and exposes validation errors.
// Bounds are strings in the same scale as step. Empty bounds are open.
func (k Kit) DecimalInput(value *ui.Signal[string], label, lo, hi, step string) *ui.NumberInputElement {
	return k.Controls().PaintNumber(ui.Current(), ui.DecimalInput(value, lo, hi, step).Label(label))
}

type ChipOptions struct {
	Label string
	// Nil displays a tag with no selection action.
	Selected *ui.Signal[bool]
	Disabled bool
	// Supply a localized name for the separate removal button.
	RemoveLabel string
	OnRemove    func()
}

// Chip keeps the optional toggle and remove action in separate tab stops.
// Only the owner may remove the actual item.
func (k Kit) Chip(o ChipOptions) ui.Element {
	kit := k.Controls()
	height, pad := kit.Dimensions()
	h := max(24, height-4)
	el := ui.Row().Style(s.MinHeight(h), s.Align(s.Center), s.Radius(h/2), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	if o.Selected != nil {
		el.Style(s.When(o.Selected.Get, s.Background(s.Palette.Selection), s.BorderColor(s.Palette.Focus)))
	}
	el.Children(func() {
		label := func() {
			ui.Text(o.Label).Style(s.PaddingX(max(6, pad)), s.SingleLine(true), s.MinWidth(0)).PassThrough(true)
		}
		if o.Selected == nil {
			label()
		} else {
			ui.CheckboxBase(o.Selected).Label(o.Label).Disabled(o.Disabled).FocusRing(true).
				Style(s.Height(h), s.Align(s.Center), s.Radius(h/2), s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed))).Children(func() {
				ui.Show(o.Selected.Get, func() { ui.Text("✓").Style(s.PaddingStart(8)).PassThrough(true) })
				label()
			})
		}
		if o.OnRemove != nil {
			name := o.RemoveLabel
			if name == "" {
				name = "× " + o.Label
			}
			ui.ButtonBase().Label(name).Disabled(o.Disabled).FocusRing(true).OnClick(o.OnRemove).
				Style(s.Width(h), s.Height(h), s.Align(s.Center), s.Justify(s.Center), s.Radius(h/2),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
					s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault))).Children(func() { ui.Text("×").PassThrough(true) })
		}
	})
	return el
}
