// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitOptions uses logical pixels unless Percent is true. With Vertical,
// the first pane is on top. Size, including subsequent drags, is host state.
type SplitOptions struct {
	Label             string
	Vertical, Percent bool
	Limits            ui.SplitLimits
}

// SplitPane uses MyGo's accessible, keyboard-resizable separator. The
// returned handle also supports Reset, Collapsed and responsive LimitsFunc.
func (k Kit) SplitPane(size *ui.Signal[float32], o SplitOptions, first, second func()) *ui.SplitElement {
	split := ui.Split
	switch {
	case o.Vertical && o.Percent:
		split = ui.SplitVerticalPercent
	case o.Vertical:
		split = ui.SplitVertical
	case o.Percent:
		split = ui.SplitPercent
	}
	_, padding := k.Controls().Dimensions()
	return split(size, first, second).Label(o.Label).Limits(o.Limits).Handle(max(6, padding))
}

// Separator draws a horizontal or vertical divider. An optional horizontal
// title remains visible and is also the divider's accessible name.
func (k Kit) Separator(vertical bool, title string) ui.Element {
	if vertical {
		return ui.Box().Role(ui.RoleSeparator).Label(title).Style(s.Width(1), s.Height(s.Fill), s.NoShrink(true), s.Background(s.Palette.Border))
	}
	el := ui.Row().Role(ui.RoleSeparator).Label(title).Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Align(s.Center))
	el.Children(func() {
		if title != "" {
			ui.Text(title).Style(s.TextColor(s.Palette.TextMuted)).AccessHidden(true)
		}
		ui.Box().Style(s.Height(1), s.Grow(1), s.Background(s.Palette.Border))
	})
	return el
}

// Popover anchors a scrollable non-modal panel to an existing trigger.
// MyGo manages flip, Escape, outside presses and keyboard focus. The
// caller owns open and the trigger's action.
func (k Kit) Popover(anchor ui.Element, open *ui.Signal[bool], content func(), place ...ui.Placement) {
	c := ui.Current()
	kit := k.Controls()
	size := c.Size()
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		kit.PaintPopover(c, panel).Style(s.MaxWidth(func() float32 { return max(0, size.Get().Width-12) }),
			s.MaxHeight(func() float32 { return max(0, size.Get().Height-12) }), s.Padding(10), s.Gap(8), s.Overflow(s.Scroll))
		content()
	}, place...)
}

// Tooltip uses the scope delay, accessible description and MyGo keyboard
// behavior. The tip is inert and has the same surface as the owning menu.
func (k Kit) Tooltip(anchor ui.Element, text string) ui.Element {
	c := ui.Current()
	kit := k.Controls()
	size := c.Size()
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		kit.PaintPopover(c, tip).Style(s.Padding(5, 9), s.MaxWidth(func() float32 { return max(0, min(340, size.Get().Width-12)) }))
		ui.Text(text).Style(s.Wrap(true))
	})
	return anchor
}
