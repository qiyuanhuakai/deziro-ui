package uikit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// WithCardActionTheme uses the scoped button recipes on history card actions.
// The card and toolbars keep their catalog geometry. An optional keyboardFocus
// exposes the selected compact card's actions while its viewport holds focus.
func (k Kit) WithCardActionTheme(recipe controls.Kit, keyboardFocus func() bool) Kit {
	k.cardActionTheme, k.cardActionRecipe, k.cardActionFocus = &recipe, nil, keyboardFocus
	return k
}

// WithCardActionAppearance uses the scoped authored toolbar inside the
// compatibility card shell.
func (k Kit) WithCardActionAppearance(recipe theme.CardActionsAppearance, keyboardFocus func() bool) Kit {
	k.cardActionTheme, k.cardActionRecipe, k.cardActionFocus = nil, &recipe, keyboardFocus
	return k
}

// HistoryCardActions draws inline or compact card actions using the matching theme styles.
func (k Kit) HistoryCardActions(c *ui.Context, actions []HeaderAction, compact bool) ui.Element {
	return k.ItemCardActions(c, actions, compact)
}

func (k Kit) ItemCardActions(c *ui.Context, actions []HeaderAction, compact bool) ui.Element {
	if k.cardActionRecipe != nil {
		return patterns.StyledCardActions(c, styledCardActions(actions), *k.cardActionRecipe, compact, k.interfaceFont)
	}
	return patterns.CardActions(cardActions(actions), k.cardActionAppearance(c, actions, compact))
}

func (k Kit) compactItemCardActions(c *ui.Context, card ui.Element, actions []HeaderAction, first, selected bool) {
	var keyboardFocus func() bool
	if selected {
		keyboardFocus = k.cardActionFocus
	}
	if k.cardActionRecipe != nil {
		patterns.StyledCompactCardActions(c, card, styledCardActions(actions), *k.cardActionRecipe, first, keyboardFocus, k.interfaceFont)
		return
	}
	anchor := k.style("historyActionsCompactAnchor")
	top := anchor.Top
	if first {
		top = max(top, -4)
	}
	patterns.CompactCardActions(card, cardActions(actions), patterns.CardActionOverlay{
		Top: top, Right: anchor.Right, HiddenOffset: k.style("historyActionsCompact").TranslateY,
		Transition: time.Duration(k.palette().TransitionMs) * time.Millisecond,
		KeepFocus:  k.cardActionTheme != nil, KeyboardFocus: keyboardFocus,
	}, k.cardActionAppearance(c, actions, true))
}

func styledCardActions(actions []HeaderAction) []patterns.StyledCardAction {
	result := make([]patterns.StyledCardAction, len(actions))
	for index, action := range actions {
		result[index] = patterns.StyledCardAction{
			CardAction: patterns.CardAction{Label: action.Label, Selected: action.Active, Disabled: action.Disabled, OnActivate: action.Run},
			Icon:       headerIcons[action.Icon],
		}
	}
	return result
}

func cardActions(actions []HeaderAction) []patterns.CardAction {
	result := make([]patterns.CardAction, len(actions))
	for index, action := range actions {
		result[index] = patterns.CardAction{
			Label: action.Label, Selected: action.Active, Disabled: action.Disabled, OnActivate: action.Run,
		}
	}
	return result
}

func (k Kit) cardActionAppearance(c *ui.Context, actions []HeaderAction, compact bool) patterns.CardActionsAppearance {
	group, widget, iconWidget := "historyActions", "historyAction", "historyActionIcon"
	if compact {
		group, widget, iconWidget = "historyActionsCompact", "historyActionCompact", "historyActionCompactIcon"
	}
	groupStyle, glyph := k.style(group), k.style(iconWidget)
	groupStyle.Opacity = 1
	duration := time.Duration(k.palette().TransitionMs) * time.Millisecond
	return patterns.CardActionsAppearance{
		HandleEnter: true,
		Row:         func(row ui.Element) { paint(row.Style(s.Gap(groupStyle.ColumnGap), s.Align(s.Center)), groupStyle) },
		Button: func(button ui.Element, index int) {
			action := actions[index]
			geometry := k.style(widget)
			button.Style(s.Width(geometry.Width), s.Height(geometry.Height))
			var caption func()
			if k.cardActionTheme != nil {
				button.Style(s.Align(s.Center), s.Justify(s.Center),
					k.cardActionTheme.ActionButtonPaint(c, func() bool { return action.Active }))
				caption = func() { ui.Text(action.Label).PassThrough(true) }
			} else {
				captionStyle := k.paintCardAction(c, button, action, geometry, widget, compact)
				caption = func() { text(c, action.Label, captionStyle) }
			}
			button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
			button.Children(func() {
				if image := headerIcons[action.Icon]; image != nil {
					ui.Icon(image).Style(s.Width(glyph.Width), s.Height(glyph.Height)).PassThrough(true)
				} else {
					caption()
				}
			})
		},
	}
}

func (k Kit) paintCardAction(c *ui.Context, button ui.Element, action HeaderAction, geometry theme.WidgetStyle, widget string, compact bool) theme.WidgetStyle {
	name := widget
	if action.Active {
		name += "Active"
	}
	style := geometry
	if _, exists := k.widgets[name]; exists || compact {
		style = k.style(name)
	} else if action.Active {
		style.Fill, style.Border = rgba(c.Theme().Selection), rgba(c.Theme().Accent)
	}
	attributes := func(widget theme.WidgetStyle) s.Attr {
		return s.Of(widgetPaint(widget), s.X(widget.TranslateX), s.Y(widget.TranslateY), s.TextColor(styleColor(widget.Text)))
	}
	paint(button, style).Style(attributes(style))
	if !action.Disabled {
		k.interactive(c, button, style, action.Active)
		if _, exists := k.widgets[name+"Hover"]; exists || compact {
			button.Style(s.Hover(attributes(k.style(name + "Hover"))))
		}
		if _, exists := k.widgets[name+"Pressed"]; exists {
			button.Style(s.Pressed(attributes(k.style(name + "Pressed"))))
		}
	}
	return style
}
