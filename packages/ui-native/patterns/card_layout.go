// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

// CardPart identifies a display slot. The title keeps the pin or reorder
// grip. Detail owns its status, and the body owns its disclosure area.
type CardPart string

const (
	CardSlotLeading CardPart = "leading"
	CardSlotHeading CardPart = "heading"
	CardSlotBody    CardPart = "body"
	CardSlotDetail  CardPart = "detail"
	CardSlotBadges  CardPart = "badges"
	CardSlotActions CardPart = "actions"
)

// CardOrder is a permutation, never a filter. A missing, repeated or
// unknown part selects the ordinary composition without dropping actions.
type CardOrder []CardPart

func (order CardOrder) Valid() bool {
	return len(order) == 6 && slices.Contains(order, CardSlotLeading) && slices.Contains(order, CardSlotHeading) &&
		slices.Contains(order, CardSlotBody) && slices.Contains(order, CardSlotDetail) && slices.Contains(order, CardSlotActions) && slices.Contains(order, CardSlotBadges)
}

func (k *Cards) ordered(c *ui.Context, options ContentCardOptions, view *ItemCardOptions) {
	// Compact cards keep their floating commands and overlay badges. Reordering
	// a full card must never make those controls overlap compact content.
	if options.Compact || !options.Order.Valid() {
		return
	}
	body := view.Body
	view.Header, view.Leading, view.Details, view.Footer = nil, nil, nil, nil
	view.LeadingWidth = 0
	order := slices.Clone(options.Order)
	view.Body = func(width float32) {
		var row []CardPart
		flush := func() {
			if len(row) > 0 {
				k.orderedMeta(c, options, row)
				row = nil
			}
		}
		for _, part := range order {
			switch part {
			case CardSlotBody:
				flush()
				body(width)
				if options.Details != nil {
					options.Details()
				}
			case CardSlotBadges:
				if len(options.Badges) > 0 {
					flush()
					k.ItemCardBadges(c, options.Badges, options.BadgeSize, false, width)
				}
			case CardSlotLeading:
				if options.Leading != nil {
					row = append(row, part)
				}
			case CardSlotHeading:
				if options.Heading != "" || options.Reorder != nil || options.Marked {
					row = append(row, part)
				}
			case CardSlotDetail:
				if options.Detail != "" || options.MetaTrailing != nil {
					row = append(row, part)
				}
			case CardSlotActions:
				if options.Actions != nil && options.Actions.Inline != nil {
					row = append(row, part)
				}
			}
		}
		flush()
	}
}

func (k *Cards) orderedMeta(c *ui.Context, o ContentCardOptions, parts []CardPart) {
	meta, heading := k.look.Meta, k.look.Heading
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(max(24, meta.Height)), s.Gap(6), s.MarginBottom(meta.MarginBottom), s.Align(s.Center))
	widgetpaint.Paint(row, meta).Children(func() {
		for _, part := range parts {
			switch part {
			case CardSlotLeading:
				ui.Box().Style(s.NoShrink(true)).Children(o.Leading)
			case CardSlotHeading:
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(heading.ColumnGap)).Children(func() {
					if o.Reorder != nil {
						k.cardReorderGrip(c, o.Reorder, heading, max(24, meta.Height))
					} else if o.Marked {
						ui.Icon(controls.Glyph("Pin")).Style(s.Width(10), s.Height(10), s.TextColor(widgetpaint.Color(heading.Text)))
					}
					formText(c, o.Heading, heading).Style(s.SingleLine(true), s.MinWidth(0))
				})
			case CardSlotActions:
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center)).Children(o.Actions.Inline)
			case CardSlotDetail:
				if o.MetaTrailing != nil {
					o.MetaTrailing()
				}
				if o.Detail != "" {
					formText(c, o.Detail, k.look.Detail).Style(s.SingleLine(true), s.NoShrink(true))
				}
			}
		}
	})
}
