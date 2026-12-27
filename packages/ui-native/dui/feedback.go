// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone sets an accent. The text always uses the surface's foreground.
type Tone uint8

const (
	Info Tone = iota
	Success
	Warning
	Danger
)

// Alert is an in-page message. Danger is an assertive alert. All other
// messages use a polite status region. Actions belong to the caller.
func (k Kit) Alert(message string, tone Tone, action ...func()) ui.Element {
	c := ui.Current()
	kit := k.Controls()
	ink := func() s.Color {
		t := kit.Theme(c)
		if c.Preferences().HighContrast {
			return t.Text
		}
		switch tone {
		case Success:
			return t.Success
		case Warning:
			return t.Warning
		case Danger:
			return t.Danger
		}
		return t.Accent
	}
	role := ui.RoleStatus
	if tone == Danger {
		role = ui.RoleAlert
	}
	el := k.Card().Role(role).Label(message).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Padding(10, 12), s.Gap(10), s.Align(s.Center))
	el.Children(func() {
		ui.Box().Style(s.Width(4), s.Height(18), s.Radius(2), s.Background(ink), s.NoShrink(true))
		ui.Text(message).Style(s.MinWidth(0), s.Grow(1), s.Wrap(true)).AccessHidden(true)
		for _, fn := range action {
			if fn != nil {
				fn()
			}
		}
	})
	return el
}

// Spinner announces the operation and switches to a static mark when the
// host asks for reduced motion. Mount it only while the task is active.
func (k Kit) Spinner(label string) ui.Element {
	c := ui.Current()
	el := ui.Row().Role(ui.RoleStatus).Label(label).Busy(true).Style(s.Gap(8), s.Align(s.Center))
	el.Children(func() {
		ui.Show(func() bool { return c.Preferences().ReduceMotion }, func() {
			ui.Box().Style(s.Width(13), s.Height(13), s.BorderWidth(2), s.BorderColor(s.Palette.Accent), s.Radius(7)).AccessHidden(true)
		}, func() { ui.Spinner().Style(s.TextColor(s.Palette.Accent)).AccessHidden(true) })
		if label != "" {
			ui.Text(label).Style(s.Wrap(true), s.MinWidth(0)).AccessHidden(true)
		}
	})
	return el
}

// EmptyState reserves no action space when there is nothing to offer.
func (k Kit) EmptyState(title, detail string, action ...func()) ui.Element {
	_, pad := k.Controls().Dimensions()
	el := ui.Column().Role(ui.RoleGroup).Label(title).Style(s.Width(s.Fill), s.Padding(pad), s.Align(s.Center), s.Justify(s.Center), s.Gap(8))
	el.Children(func() {
		ui.Text(title).Role(ui.RoleHeading).Style(s.FontWeight(s.Bold), s.Wrap(true))
		if detail != "" {
			ui.Text(detail).Style(s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		}
		for _, fn := range action {
			if fn != nil {
				fn()
			}
		}
	})
	return el
}
