// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// StyledCardAction pairs a toolbar action with its optional glyph.
type StyledCardAction struct {
	CardAction
	Icon *ui.SVG
}

// StyledCardActions draws the supplied actions in the authored inline or
// compact layout.
func StyledCardActions(c *ui.Context, actions []StyledCardAction, appearance theme.CardActionsAppearance, compact bool, interfaceFont string) ui.Element {
	layout := appearance.Ordinary
	if compact {
		layout = appearance.Compact
	}
	return CardActions(cardActionTriggers(actions), styledCardActionPaint(c, actions, layout, appearance.TransitionMs, interfaceFont))
}

// StyledCompactCardActions attaches the compact authored toolbar and keeps
// it visible while the card or one of its actions has keyboard focus.
func StyledCompactCardActions(c *ui.Context, card ui.Element, actions []StyledCardAction, appearance theme.CardActionsAppearance, first bool, keyboardFocus func() bool, interfaceFont string) {
	top := appearance.CompactAnchor.Top
	if first {
		top = max(top, -4)
	}
	CompactCardActions(card, cardActionTriggers(actions), CardActionOverlay{
		Top: top, Right: appearance.CompactAnchor.Right, HiddenOffset: appearance.Compact.Toolbar.TranslateY,
		Transition: time.Duration(appearance.TransitionMs) * time.Millisecond,
		KeepFocus:  true, KeyboardFocus: keyboardFocus,
	}, styledCardActionPaint(c, actions, appearance.Compact, appearance.TransitionMs, interfaceFont))
}

func cardActionTriggers(actions []StyledCardAction) []CardAction {
	triggers := make([]CardAction, len(actions))
	for i, action := range actions {
		triggers[i] = action.CardAction
	}
	return triggers
}

func styledCardActionPaint(c *ui.Context, actions []StyledCardAction, layout theme.CardActionToolbarAppearance, transitionMs int, interfaceFont string) CardActionsAppearance {
	toolbar, glyph := layout.Toolbar, layout.Icon
	toolbar.Opacity = 1
	duration := time.Duration(transitionMs) * time.Millisecond
	font := strings.TrimSpace(interfaceFont)
	return CardActionsAppearance{
		HandleEnter: true,
		Row: func(row ui.Element) {
			widgetpaint.Paint(row.Style(style.Gap(toolbar.ColumnGap), style.Align(style.Center)), toolbar)
		},
		Button: func(button ui.Element, index int) {
			action := actions[index]
			geometry, states := layout.Action.Normal, layout.Action
			if action.Selected {
				states = layout.Selected
			}
			normal := widgetpaint.WithHost(states.Normal, font, nil)
			attributes := func(widget theme.WidgetStyle) style.Attr {
				return style.Of(widgetpaint.Attrs(widget), style.X(widget.TranslateX), style.Y(widget.TranslateY),
					style.TextColor(widgetpaint.Color(widget.Text)))
			}
			button.Style(style.Width(geometry.Width), style.Height(geometry.Height))
			widgetpaint.Paint(button, normal).Style(attributes(normal))
			if !action.Disabled {
				widgetpaint.Interactive(c, button, normal, action.Selected, transitionMs)
				button.Style(style.Hover(attributes(states.Hover)), style.Pressed(attributes(states.Pressed)))
			}
			button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
			button.Children(func() {
				if action.Icon != nil {
					ui.Icon(action.Icon).Style(style.Width(glyph.Width), style.Height(glyph.Height)).PassThrough(true)
					return
				}
				label := action.Label
				if normal.Uppercase {
					label = strings.ToUpper(label)
				}
				ui.Text(label).Style(widgetpaint.Text(normal))
			})
		},
	}
}
