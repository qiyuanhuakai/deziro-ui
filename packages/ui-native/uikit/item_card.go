package uikit

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// ItemCardOptions adapts display content to the desktop card catalog.
type ItemCardOptions struct {
	Heading, Detail                         string
	Summary, Placeholder, Match             string
	Selected, Compact, Muted, First, Marked bool
	Actions                                 []HeaderAction
	Badges                                  []ItemCardBadge
	TextFont                                string
	TextSize                                float32
	TextRows                                int
	BadgeSize                               float32
	Rich                                    *ItemCardRichText
	MetaTrailing                            func()
	Details                                 func()
	Media                                   func(width float32)
	Width                                   float32
	Leading                                 func()
	Activate                                func()
	Reorder                                 *ItemCardReorder
	FlushHorizontal, ReadOnly               bool
}

// ItemCardReorder enables a local drag grip and Alt+arrow movement.
type ItemCardReorder struct {
	Label           string
	Value           any
	Disabled, Focus bool
	OnMove          func(earlier bool)
	OnDrag          func()
}

type ItemCardBadge struct {
	Name  string
	Color ui.Color
}

// ItemCard uses the desktop catalog, including the compact hover toolbar.
func (k Kit) ItemCard(c *ui.Context, options ItemCardOptions) ui.Element {
	label := options.Summary
	if label == "" && !options.Muted {
		label = options.Placeholder
	}
	var description string
	if len(options.Badges) > 0 {
		names := make([]string, 0, len(options.Badges))
		for _, badge := range options.Badges {
			names = append(names, badge.Name)
		}
		description = strings.Join(names, ", ")
	}
	view := patterns.ItemCardOptions{
		Label: label, Description: description, Width: options.Width, ReadOnly: options.ReadOnly,
		Compact: options.Compact, Selected: options.Selected,
		OnActivate: options.Activate, Leading: options.Leading, Details: options.Details,
	}
	var style theme.WidgetStyle
	view.Paint = func(card ui.Element) float32 {
		style = k.paintItemCard(c, card, options)
		return style.Margin[1] + style.Margin[3] + style.Padding[1] + style.Padding[3] + horizontalBorders(style)
	}
	if view.Leading != nil {
		view.LeadingWidth = 28
	} else if options.Compact && options.Reorder != nil {
		view.Leading = func() { k.historyReorderGrip(c, options.Reorder, k.style("historySource"), 22) }
		view.LeadingWidth = 20
	}
	if options.Compact {
		view.Header = func() {
			if spacer := k.style("historyMetaCompact").Height; spacer > 0 {
				ui.Box(c).Height(spacer)
			}
		}
		if options.Marked || len(options.Badges) != 0 || len(options.Actions) != 0 {
			view.Overlay = func(card ui.Element, width float32) {
				if options.Marked {
					mark := k.style("historyCompactPin")
					paint(ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(mark.Width).PassThrough(), mark)
				}
				if len(options.Badges) != 0 {
					k.ItemCardBadges(c, options.Badges, options.BadgeSize, true,
						width-style.Margin[1]-style.Margin[3]-horizontalBorders(style))
				}
				if len(options.Actions) != 0 {
					k.compactItemCardActions(c, card, options.Actions, options.First)
				}
			}
		}
	} else {
		if options.Heading != "" || options.Detail != "" || options.Marked || len(options.Actions) != 0 || options.MetaTrailing != nil {
			view.Header = func() {
				k.ItemCardMeta(c, ItemCardMetaOptions{
					Heading: options.Heading, Detail: options.Detail, Marked: options.Marked,
					Actions: options.Actions, Reorder: options.Reorder, Trailing: options.MetaTrailing,
				})
			}
		}
		if len(options.Badges) != 0 {
			view.Footer = func() { k.ItemCardBadges(c, options.Badges, options.BadgeSize, false, 0) }
		}
	}
	switch {
	case options.Media != nil:
		view.Body = options.Media
	case options.Rich != nil:
		view.Body = func(width float32) { k.itemCardRichText(c, options, width) }
	default:
		view.Body = func(float32) { k.itemCardText(c, options) }
	}
	return patterns.ItemCard(c, view)
}

func (k Kit) paintItemCard(c *ui.Context, card ui.Element, options ItemCardOptions) theme.WidgetStyle {
	style := k.style("historyCard")
	hoverStyle := "historyCardHover"
	pressedStyle := "historyCardPressed"
	if options.Compact {
		style = k.style("historyCardCompact")
		hoverStyle = "historyCardCompactHover"
		pressedStyle = "historyCardCompactPressed"
		if options.Selected {
			if _, ok := k.widgets["historyCardCompactSelected"]; ok {
				style = k.style("historyCardCompactSelected")
			} else {
				selected := k.style("historyCardSelected")
				style.Fill, style.Border, style.Outline, style.Shadows = selected.Fill, selected.Border, selected.Outline, selected.Shadows
			}
		}
	} else if options.Selected {
		style = k.style("historyCardSelected")
	}
	_, themedHover := k.widgets[hoverStyle]
	_, themedPress := k.widgets[pressedStyle]
	if !options.ReadOnly && !options.Selected {
		if card.Pressed() && themedPress {
			style = k.style(pressedStyle)
		} else if card.Hovered() && themedHover {
			style = k.style(hoverStyle)
		}
	}
	if !options.ReadOnly && (card.Pressed() && (!themedPress || options.Selected) ||
		!options.Selected && card.Hovered() && !themedHover) {
		style = k.interactive(c, card, style, false)
	} else {
		style = k.animatePaint(card, style)
	}
	if options.FlushHorizontal {
		style.Margin[1], style.Margin[3] = 0, 0
	}
	k.paintTranslated(card, style).Margin(style.Margin[:]...)
	if duration := time.Duration(k.palette().TransitionMs) * time.Millisecond; duration > 0 {
		card.Transition(ui.ElementTransition{Size: true, Duration: duration})
	}
	return style
}
