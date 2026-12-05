package patterns

import "github.com/egoist/mygo/ui"

// ItemCardOptions describes a card and its caller-owned display slots.
type ItemCardOptions struct {
	Label, Description string
	Compact, Selected  bool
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
func ItemCard(c *ui.Context, options ItemCardOptions) ui.Element {
	var card ui.Element
	if options.ReadOnly {
		card = ui.Column(c)
	} else {
		card = ui.ButtonBase(c).Cursor(ui.CursorPointer)
	}
	card.Role(ui.RoleGroup).Label(options.Label)
	var inset float32
	if options.Paint != nil {
		inset = options.Paint(card)
	} else {
		palette := c.Theme()
		fill, border := palette.Surface, palette.Border
		if options.Selected {
			fill, border = palette.Selection, palette.Accent
		} else if !options.ReadOnly && card.Hovered() {
			fill = fill.Mix(palette.Selection, .5)
		}
		padding := float32(12)
		if options.Compact {
			padding = 8
		}
		card.Background(fill).Border(1, border).Padding(padding).Radius(8)
		inset = 2*padding + 2
	}
	if options.Description != "" {
		card.Description(options.Description)
	}
	card.Children(func() {
		width := options.Width
		if width <= 0 {
			width, _ = c.Size()
		}
		content := func() {
			if options.Header != nil {
				options.Header()
			}
			if options.Body != nil {
				options.Body(max(1, width-inset-options.LeadingWidth))
			}
			if options.Details != nil {
				options.Details()
			}
			if options.Footer != nil {
				options.Footer()
			}
		}
		if options.Leading != nil {
			ui.Row(c).Grow(1).Gap(4).AlignItems(ui.Center).Children(func() {
				options.Leading()
				ui.Column(c).Grow(1).MinWidth(0).Children(content)
			})
		} else {
			ui.Column(c).Grow(1).MinWidth(0).Children(content)
		}
		if options.Overlay != nil {
			options.Overlay(card, width)
		}
	})
	if !options.ReadOnly && options.OnActivate != nil && card.Clicked() {
		options.OnActivate()
	}
	return card
}
