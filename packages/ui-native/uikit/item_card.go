package uikit

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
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
	Color style.Color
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
		Compact: options.Compact, Selected: func() bool { return options.Selected },
		OnActivate: options.Activate, Leading: options.Leading, Details: options.Details,
	}
	var appearance theme.WidgetStyle
	view.Paint = func(card ui.Element) float32 {
		appearance = k.paintItemCard(c, card, options)
		return appearance.Margin[1] + appearance.Margin[3] + appearance.Padding[1] + appearance.Padding[3] + horizontalBorders(appearance)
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
				ui.Box().Style(style.Height(spacer))
			}
		}
		if options.Marked || len(options.Badges) != 0 || len(options.Actions) != 0 {
			view.Overlay = func(card ui.Element, width float32) {
				if options.Marked {
					mark := k.style("historyCompactPin")
					paint(ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Bottom(0), style.Width(mark.Width)).PassThrough(true), mark)
				}
				if len(options.Badges) != 0 {
					k.ItemCardBadges(c, options.Badges, options.BadgeSize, true,
						width-appearance.Margin[1]-appearance.Margin[3]-horizontalBorders(appearance))
				}
				if len(options.Actions) != 0 {
					k.compactItemCardActions(c, card, options.Actions, options.First, options.Selected)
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
	return patterns.ItemCard(view)
}

func (k Kit) paintItemCard(c *ui.Context, card ui.Element, options ItemCardOptions) theme.WidgetStyle {
	appearance := k.style("historyCard")
	hoverStyle := "historyCardHover"
	pressedStyle := "historyCardPressed"
	if options.Compact {
		appearance = k.style("historyCardCompact")
		hoverStyle = "historyCardCompactHover"
		pressedStyle = "historyCardCompactPressed"
		if options.Selected {
			if _, ok := k.widgets["historyCardCompactSelected"]; ok {
				appearance = k.style("historyCardCompactSelected")
			} else {
				selected := k.style("historyCardSelected")
				appearance.Fill, appearance.Border, appearance.Outline, appearance.Shadows = selected.Fill, selected.Border, selected.Outline, selected.Shadows
			}
		}
	} else if options.Selected {
		appearance = k.style("historyCardSelected")
	}
	if options.FlushHorizontal {
		appearance.Margin[1], appearance.Margin[3] = 0, 0
	}
	layout := func(widget theme.WidgetStyle) style.Attr {
		if options.FlushHorizontal {
			widget.Margin[1], widget.Margin[3] = 0, 0
		}
		return style.Of(style.Margin(widget.Margin[0], widget.Margin[1:]...),
			style.X(widget.TranslateX), style.Y(widget.TranslateY))
	}
	attributes := func(widget theme.WidgetStyle) style.Attr { return style.Of(widgetPaint(widget), layout(widget)) }
	paint(card, appearance).Style(layout(appearance))
	if !options.ReadOnly {
		tinted := func(strength float32) style.Attr {
			palette := c.Theme()
			fill := styleColor(appearance.Fill)
			if fill.A == 0 {
				fill = palette.Surface
			}
			return style.Of(style.Background(fill.Mix(palette.Selection, strength)),
				style.BorderColor(styleColor(appearance.Border).Mix(palette.Accent, strength)))
		}
		if _, exists := k.widgets[pressedStyle]; exists && !options.Selected {
			card.Style(style.Pressed(attributes(k.style(pressedStyle))))
		} else {
			card.Style(style.Dynamic(func() style.Attr { return style.Pressed(tinted(.8)) }))
		}
		if !options.Selected {
			if _, exists := k.widgets[hoverStyle]; exists {
				card.Style(style.Hover(attributes(k.style(hoverStyle))))
			} else {
				card.Style(style.Dynamic(func() style.Attr {
					hover := tinted(.45)
					return style.Of(style.Hover(hover), style.FocusVisible(hover))
				}))
			}
		}
	}
	if duration := time.Duration(k.palette().TransitionMs) * time.Millisecond; duration > 0 {
		card.Style(ui.Animate(&ui.Transition{
			Size: true, Colors: true, Pose: true, Shadow: true, Animation: ui.Animation{Duration: duration},
		}))
	}
	return appearance
}
