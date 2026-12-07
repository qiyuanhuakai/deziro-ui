package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ItemCardOptions describes a card and its caller-owned display slots.
type ItemCardOptions struct {
	Label, Description string
	Compact            bool
	Selected           func() bool
	ReadOnly           bool
	Width              float32
	LeadingWidth       float32
	Leading            func()
	Header             func()
	Body               func(width float32)
	Details            func()
	Footer             func()
	Overlay            func(card ui.Element, width float32)
	OnActivate         func()
	// Paint can supply a catalog-specific frame and returns its total horizontal
	// margin, border and padding for measuring the body.
	Paint func(ui.Element) float32
}

// ItemCard renders display content and delegates data and actions to its caller.
func ItemCard(options ItemCardOptions) ui.Element {
	context := ui.Current()
	selected := func() bool { return options.Selected != nil && options.Selected() }
	var card ui.Element
	if options.ReadOnly {
		card = ui.Column()
	} else {
		card = ui.ButtonBase().Style(style.Cursor(style.CursorPointer))
	}
	card.Role(ui.RoleGroup).Label(options.Label)
	var inset float32
	if options.Paint != nil {
		inset = options.Paint(card)
	} else {
		fill := func() style.Color {
			if selected() {
				return style.Palette.Selection
			}
			return style.Palette.Surface
		}
		border := func() style.Color {
			if selected() {
				return style.Palette.Accent
			}
			return style.Palette.Border
		}
		padding := float32(12)
		if options.Compact {
			padding = 8
		}
		card.Style(style.Background(fill), style.BorderWidth(1), style.BorderColor(border), style.Padding(padding), style.Radius(8))
		if !options.ReadOnly {
			card.Style(style.Dynamic(func() style.Attr {
				palette := context.Theme()
				fill := palette.Selection
				if !selected() {
					fill = palette.Surface.Mix(palette.Selection, .5)
				}
				return style.Hover(style.Background(fill))
			}))
		}
		inset = 2*padding + 2
	}
	if options.Description != "" {
		card.Description(options.Description)
	}
	card.Children(func() {
		width := func() float32 {
			if options.Width > 0 {
				return options.Width
			}
			return context.Size().Get().Width
		}
		content := func() {
			if options.Header != nil {
				options.Header()
			}
			if options.Body != nil {
				ui.Dynamic(func() { options.Body(max(1, width()-inset-options.LeadingWidth)) })
			}
			if options.Details != nil {
				options.Details()
			}
			if options.Footer != nil {
				options.Footer()
			}
		}
		if options.Leading != nil {
			ui.Row().Style(style.Grow(1), style.Gap(4), style.Align(style.Center)).Children(func() {
				options.Leading()
				ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(content)
			})
		} else {
			ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(content)
		}
		if options.Overlay != nil {
			ui.Dynamic(func() { options.Overlay(card, width()) })
		}
	})
	if !options.ReadOnly && options.OnActivate != nil {
		card.OnClick(options.OnActivate)
	}
	return card
}
