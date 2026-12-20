// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// WithCardActionTheme uses the scoped button recipes on history card actions.
// The card and toolbars keep their catalog geometry. An optional keyboardFocus
// exposes the selected compact card's actions while its viewport holds focus.
func (k Styles) WithCardActionTheme(recipe controls.Kit, keyboardFocus func() bool) Styles {
	k.cardActionTheme, k.cardActionFocus = &recipe, keyboardFocus
	return k
}

func (k Styles) InlineCardActions(c *ui.Context, actions []patterns.ToolbarAction, compact bool) ui.Element {
	return patterns.CardActions(cardActions(actions), k.cardActionAppearance(c, actions, compact))
}

func (k Styles) compactItemCardActions(c *ui.Context, card ui.Element, actions []patterns.ToolbarAction, first, selected bool) {
	var keyboardFocus func() bool
	if selected {
		keyboardFocus = k.cardActionFocus
	}
	anchor := k.widget("historyActionsCompactAnchor")
	top := anchor.Top
	if first {
		top = max(top, -4)
	}
	patterns.CompactCardActions(card, cardActions(actions), patterns.CardActionOverlay{
		Top: top, Right: anchor.Right, HiddenOffset: k.widget("historyActionsCompact").TranslateY,
		Transition: time.Duration(k.tokens.TransitionMs) * time.Millisecond,
		KeepFocus:  k.cardActionTheme != nil, KeyboardFocus: keyboardFocus,
	}, k.cardActionAppearance(c, actions, true))
}

func cardActions(actions []patterns.ToolbarAction) []patterns.CardAction {
	result := make([]patterns.CardAction, len(actions))
	for index, action := range actions {
		result[index] = patterns.CardAction{
			Label: action.Label, Selected: action.Active, Disabled: action.Disabled, OnActivate: action.Run,
		}
	}
	return result
}

func (k Styles) cardActionAppearance(c *ui.Context, actions []patterns.ToolbarAction, compact bool) patterns.CardActionsAppearance {
	group, widget, iconWidget := "historyActions", "historyAction", "historyActionIcon"
	if compact {
		group, widget, iconWidget = "historyActionsCompact", "historyActionCompact", "historyActionCompactIcon"
	}
	groupStyle, glyph := k.widget(group), k.widget(iconWidget)
	groupStyle.Opacity = 1
	duration := time.Duration(k.tokens.TransitionMs) * time.Millisecond
	return patterns.CardActionsAppearance{
		HandleEnter: true,
		Row: func(row ui.Element) {
			widgetpaint.Paint(row.Style(s.Gap(groupStyle.ColumnGap), s.Align(s.Center)), groupStyle)
		},
		Button: func(button ui.Element, index int) {
			action := actions[index]
			geometry := k.widget(widget)
			if k.skin != nil && !compact {
				geometry.Width, geometry.Height = 24, 24
			}
			button.Style(s.Width(geometry.Width), s.Height(geometry.Height))
			var caption func()
			if k.skin != nil && !c.Preferences().HighContrast {
				face := func(state string) s.Attr {
					w := k.tool(geometry, action.Active, state)
					return s.Of(widgetpaint.StateAttrs(w), s.TextColor(widgetpaint.Color(w.Text)))
				}
				button.Style(s.Align(s.Center), s.Justify(s.Center), face("default"),
					s.Hover(face("hover")), s.Pressed(face("pressed")))
				caption = func() { ui.Text(action.Label).PassThrough(true) }
			} else if k.cardActionTheme != nil {
				button.Style(s.Align(s.Center), s.Justify(s.Center),
					k.cardActionTheme.ActionButtonPaint(c, func() bool { return action.Active }))
				caption = func() { ui.Text(action.Label).PassThrough(true) }
			} else {
				captionStyle := k.paintCardAction(c, button, action, geometry, widget, compact)
				caption = func() {
					label := action.Label
					if captionStyle.Uppercase {
						label = strings.ToUpper(label)
					}
					ui.Text(label).Style(widgetpaint.Text(captionStyle))
				}
			}
			button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
			button.Children(func() {
				if image := action.Icon; image != nil {
					ui.Icon(image).Style(s.Width(glyph.Width), s.Height(glyph.Height)).PassThrough(true)
				} else {
					caption()
				}
			})
		},
	}
}

func (k Styles) paintCardAction(c *ui.Context, button ui.Element, action patterns.ToolbarAction, geometry theme.WidgetStyle, widget string, compact bool) theme.WidgetStyle {
	name := widget
	if action.Active {
		name += "Active"
	}
	style := geometry
	if _, exists := k.widgets[name]; exists || compact {
		style = k.widget(name)
	} else if action.Active {
		style.Fill, style.Border = rgba(c.Theme().Selection), rgba(c.Theme().Accent)
	}
	attributes := func(widget theme.WidgetStyle) s.Attr {
		return s.Of(widgetpaint.Attrs(widget), s.X(widget.TranslateX), s.Y(widget.TranslateY), s.TextColor(widgetpaint.Color(widget.Text)))
	}
	widgetpaint.Paint(button, style).Style(attributes(style))
	if !action.Disabled {
		widgetpaint.Interactive(c, button, style, action.Active, k.tokens.TransitionMs)
		if _, exists := k.widgets[name+"Hover"]; exists || compact {
			button.Style(s.Hover(attributes(k.widget(name + "Hover"))))
		}
		if _, exists := k.widgets[name+"Pressed"]; exists {
			button.Style(s.Pressed(attributes(k.widget(name + "Pressed"))))
		}
	}
	return style
}

func (k Styles) useOriginalCardActions() bool {
	if k.design == nil {
		return false
	}
	if k.skin == nil {
		return true
	}
	v := k.skin.spec.Controls.Toolbar
	return v == "" || v == "button"
}

// CardCommands renders toolbar actions with the imported theme.
func (k Styles) CardCommands(c *ui.Context, actions []patterns.ToolbarAction) *patterns.CardCommands {
	if len(actions) == 0 {
		return nil
	}
	if k.useOriginalCardActions() && !c.Preferences().HighContrast {
		a := k.design.CardActions(k.tokens.TransitionMs)
		return patterns.StyledCardCommands(c, actions, &a, k.interfaceFont, k.cardActionFocus)
	}
	return &patterns.CardCommands{
		Inline: func() { k.InlineCardActions(c, actions, false) },
		Overlay: func(card ui.Element, first, selected bool) {
			k.compactItemCardActions(c, card, actions, first, selected)
		},
	}
}
