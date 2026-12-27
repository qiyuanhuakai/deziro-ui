// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

// Destination.ID is stable across translations and reordering.
type Destination struct {
	ID, Label string
	Icon      *ui.SVG
}

// Sidebar keeps roving focus and keyboard navigation on MyGo's tree.
// The host observes selected and chooses the destination content.
func (k Kit) Sidebar(selected *ui.Signal[string], label string, destinations []Destination) ui.Element {
	h, pad := k.Controls().Dimensions()
	return ui.Sidebar(selected, func() {
		for _, d := range destinations {
			ui.SidebarItem(d.ID, d.Icon, d.Label).Label(d.Label).Style(s.MinHeight(h), s.PaddingX(pad), s.Cursor(s.CursorPointer))
		}
	}).Label(label).Style(s.Padding(pad/2), s.MinWidth(0))
}

// Breadcrumb shows the last item as the current location. Only ancestors
// are buttons. No destination is resolved or opened by the library.
func (k Kit) Breadcrumb(label string, path []Destination, visit func(string)) ui.Element {
	_, pad := k.Controls().Dimensions()
	nav := ui.Row().Role(ui.RoleNavigation).Label(label).Style(s.Align(s.Center), s.Wrap(true), s.Gap(max(4, pad/2)))
	nav.Children(func() {
		for i, d := range path {
			if i > 0 {
				ui.Text("›").Style(s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
			}
			if i == len(path)-1 {
				ui.Text(d.Label).Current(ui.CurrentPage).Style(s.FontWeight(s.Semibold), s.Wrap(true))
			} else {
				link := k.Button(d.Label).Disabled(visit == nil)
				if visit != nil {
					link.OnClick(func() { visit(d.ID) })
				}
			}
		}
	})
	return nav
}

// Drawer is a modal side sheet with a scrollable body. It uses the same
// outside-press, Escape, focus trap and restoration policy as Dialog.
func (k Kit) Drawer(open *ui.Signal[bool], title, closeLabel string, width float32, body func()) {
	c := ui.Current()
	kit := k.Controls()
	if width <= 0 {
		width = 360
	}
	controls.DialogView(open, controls.DialogOptions{Title: title}, func(backdrop, panel ui.Element) {
		size := c.Size()
		backdrop.Style(s.Align(s.End), s.Background(s.RGBA(0, 0, 0, 0.24)))
		kit.PaintDialog(c, panel).Style(s.Height(s.Fill), s.Width(func() float32 { return min(size.Get().Width, width) }),
			s.Padding(14), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			kit.DialogTitle(c, title).Style(s.Grow(1), s.MinWidth(0), s.Wrap(true))
			close := k.Button(closeLabel).OnClick(func() { open.Set(false) })
			controls.RequestDialogFocus(close)
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
	})
}

// ColorPicker retains MyGo's keyboard-accessible saturation/value plane,
// opacity slider, swatches and hex editor inside a themed group.
func (k Kit) ColorPicker(color *ui.Signal[s.Color], label string) ui.Element {
	_, pad := k.Controls().Dimensions()
	panel := k.Card().Role(ui.RoleGroup).Label(label).Style(s.Padding(pad), s.MinWidth(0))
	panel.Children(func() { ui.ColorPicker(color).Label(label) })
	return panel
}

// Skeleton is an inert placeholder. A single busy status describes all
// rows and there are no timers or synthetic tab stops.
func (k Kit) Skeleton(label string, lines int) ui.Element {
	c := ui.Current()
	kit := k.Controls()
	h, _ := kit.Dimensions()
	lines = max(1, min(lines, 64))
	el := ui.Column().Role(ui.RoleStatus).Busy(true).Label(label).Style(s.Width(s.Fill), s.Gap(h/4))
	el.Children(func() {
		for i := range lines {
			width := float32(100)
			if i == lines-1 && lines > 1 {
				width = 62
			}
			ui.Box().AccessHidden(true).Style(s.Width(s.Percent(width)), s.Height(max(8, h/3)), s.Radius(h/6),
				s.Background(func() s.Color {
					p := kit.Theme(c)
					if c.Preferences().HighContrast {
						return p.Border
					}
					return p.Surface.Mix(p.TextMuted, 0.28)
				}))
		}
	})
	return el
}
