// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// ContentCardOptions binds content and host-owned commands to a card.
type ContentCardOptions struct {
	Order                                   CardOrder
	Dragging                                func() bool
	Heading, Detail                         string
	Summary, Placeholder, Match             string
	Selected, Compact, Muted, First, Marked bool
	Actions                                 *CardCommands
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

// ItemCard draws inline actions or a floating toolbar for compact cards.
func (k *Cards) ItemCard(c *ui.Context, options ContentCardOptions) ui.Element {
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
	view := ItemCardOptions{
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
		view.Leading = func() { k.cardReorderGrip(c, options.Reorder, k.look.Heading, 22) }
		view.LeadingWidth = 20
	}
	if options.Compact {
		view.Header = func() {
			if spacer := k.look.CompactMeta.Height; spacer > 0 {
				ui.Box().Style(style.Height(spacer))
			}
		}
		if options.Marked || len(options.Badges) != 0 || options.Actions != nil {
			view.Overlay = func(card ui.Element, width float32) {
				if options.Marked {
					mark := k.look.Marker
					widgetpaint.Paint(ui.Box().Style(style.Position(style.Absolute),
						style.Left(mark.Margin[3]), style.Top(mark.Margin[0]), style.Bottom(mark.Margin[2]),
						style.Width(mark.Width)).PassThrough(true), mark)
				}
				if len(options.Badges) != 0 {
					k.ItemCardBadges(c, options.Badges, options.BadgeSize, true,
						width-appearance.Margin[1]-appearance.Margin[3]-horizontalBorders(appearance))
				}
				if options.Actions != nil && options.Actions.Overlay != nil {
					options.Actions.Overlay(card, options.First, options.Selected)
				}
			}
		}
	} else {
		if options.Heading != "" || options.Detail != "" || options.Marked || options.Actions != nil || options.MetaTrailing != nil {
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
	k.ordered(c, options, &view)
	return ItemCard(view)
}

func (k *Cards) paintItemCard(c *ui.Context, card ui.Element, options ContentCardOptions) theme.WidgetStyle {
	appearance := k.look.Frame
	hoverStyle := k.look.Hover
	pressedStyle := k.look.Pressed
	if options.Compact {
		appearance = k.look.Compact
		hoverStyle = k.look.CompactHover
		pressedStyle = k.look.CompactPressed
		if options.Selected {
			if k.look.CompactSelected != nil {
				appearance = *k.look.CompactSelected
			} else {
				selected := k.look.Selected
				// Inherit the whole selected paint, preserving only compact geometry.
				// Otherwise a live opacity change repaints the unselected range
				// over the highlight on translucent cards.
				appearance.Fill, appearance.Border, appearance.Outline, appearance.Shadows = selected.Fill, selected.Border, selected.Outline, selected.Shadows
				appearance.FillRange, appearance.BorderRange, appearance.Gradient = selected.FillRange, selected.BorderRange, selected.Gradient
				appearance = appearance.WithMaterialOpacity(selected.MaterialOpacity())
			}
		}
	} else if options.Selected {
		appearance = k.look.Selected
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
	recipe := k.recipe
	if k.skinRecipe != nil && c.Preferences().HighContrast {
		recipe = k.skinRecipe
	}
	if recipe != nil {
		appearance.BorderWidth, appearance.BorderWidths = recipe.SurfaceBorderWidth(c), nil
		card.Style(layout(appearance), style.Padding(appearance.Padding[0], appearance.Padding[1:]...))
		recipe.PaintCard(c, card, func() bool { return options.Selected }, !options.ReadOnly)
	} else {
		attributes := func(widget theme.WidgetStyle) style.Attr {
			return style.Of(widgetpaint.StateAttrs(widget), layout(widget))
		}
		widgetpaint.PaintSurface(card, appearance, !options.ReadOnly).Style(layout(appearance))
		if options.Selected || options.ReadOnly {
			hoverStyle, pressedStyle = nil, nil
		}
		if appearance.Program != nil {
			paint.Bind(c, card, func(surface *paint.Surface) paint.Frame {
				state := paint.State{Selected: options.Selected, Focus: card.FocusVisible(), Dragging: options.Dragging != nil && options.Dragging()}
				return widgetpaint.Advanced(surface, appearance, hoverStyle, pressedStyle, state, options.ReadOnly)
			})
		} else if appearance.Chamfer != nil || hoverStyle != nil && hoverStyle.Chamfer != nil || pressedStyle != nil && pressedStyle.Chamfer != nil {
			card.MaterialFunc(func() ui.Material {
				return widgetpaint.FrameMaterial(appearance, hoverStyle, pressedStyle, card.FocusVisible())
			})
		}
		if !options.ReadOnly && appearance.Program == nil {
			tinted := func(strength float32) style.Attr {
				palette := c.Theme()
				fill := widgetpaint.Color(appearance.Fill)
				if fill.A == 0 {
					fill = palette.Surface
				}
				return style.Of(style.Background(fill.Mix(palette.Selection, strength)),
					style.BorderColor(widgetpaint.Color(appearance.Border).Mix(palette.Accent, strength)))
			}
			if pressedStyle != nil && !options.Selected {
				card.Style(style.Pressed(attributes(*pressedStyle)))
			} else {
				card.Style(style.Dynamic(func() style.Attr { return style.Pressed(tinted(.8)) }))
			}
			if !options.Selected {
				if hoverStyle != nil {
					card.Style(style.Hover(attributes(*hoverStyle)), style.FocusVisible(attributes(*hoverStyle)))
				} else {
					card.Style(style.Dynamic(func() style.Attr {
						hover := tinted(.45)
						return style.Of(style.Hover(hover), style.FocusVisible(hover))
					}))
				}
			}
		}
	}
	if duration := time.Duration(k.look.TransitionMs) * time.Millisecond; duration > 0 {
		card.Style(ui.Animate(&ui.Transition{
			Size: true, Colors: true, Pose: true, Shadow: true, Animation: ui.Animation{Duration: duration},
		}))
	}
	return appearance
}
