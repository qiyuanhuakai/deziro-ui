package uikit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// HistoryCardActions draws inline or compact card actions using the matching theme styles.
func (k Kit) HistoryCardActions(c *ui.Context, actions []HeaderAction, compact bool) ui.Element {
	return k.ItemCardActions(c, actions, compact)
}

func (k Kit) ItemCardActions(c *ui.Context, actions []HeaderAction, compact bool) ui.Element {
	return k.itemCardActions(c, ui.Row(), actions, compact, func() bool { return false })
}

func (k Kit) compactItemCardActions(c *ui.Context, card ui.Element, actions []HeaderAction, first bool) {
	anchor := k.style("historyActionsCompactAnchor")
	top := anchor.Top
	if first {
		top = max(top, -4)
	}
	row := ui.Row().Style(s.Position(s.Absolute), s.Right(anchor.Right), s.Top(top)).PassThrough(true)
	cardHovered, toolbarHovered, focusVisible := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	card.OnHover(cardHovered.Set).OnFocus(func(focused bool) {
		focusVisible.Set(focused && card.FocusVisible())
	})
	row.OnHover(toolbarHovered.Set)
	visible := func() bool { return cardHovered.Get() || toolbarHovered.Get() || focusVisible.Get() }
	hidden := k.style("historyActionsCompact").TranslateY
	k.itemCardActions(c, row, actions, true, func() bool { return !visible() }).Style(
		s.Opacity(func() float32 {
			if visible() {
				return 1
			}
			return 0
		}),
		s.Y(func() float32 {
			if visible() {
				return 0
			}
			return hidden
		}),
		ui.Animate(&ui.Transition{
			Opacity: true, Pose: true,
			Animation: ui.Animation{Duration: time.Duration(k.palette().TransitionMs) * time.Millisecond},
		}),
	)
}

func (k Kit) itemCardActions(c *ui.Context, row ui.Element, actions []HeaderAction, compact bool, fading func() bool) ui.Element {
	group, widget := "historyActions", "historyAction"
	iconWidget := "historyActionIcon"
	if compact {
		group, widget, iconWidget = "historyActionsCompact", "historyActionCompact", "historyActionCompactIcon"
	}
	style, glyph := k.style(group), k.style(iconWidget)
	style.Opacity = 1
	duration := time.Duration(k.palette().TransitionMs) * time.Millisecond
	return paint(row.Style(s.Gap(style.ColumnGap), s.Align(s.Center)), style).Children(func() {
		for _, action := range actions {
			geometry := k.style(widget)
			disabled := func() bool { return action.Disabled || fading() }
			button := ui.ButtonBase().Label(action.Label).Tooltip(action.Label).Disabled(disabled).AccessSelected(action.Active).FocusRing(true).
				Style(s.Width(geometry.Width), s.Height(geometry.Height), s.Cursor(func() s.CursorShape { return actionCursor(disabled()) }))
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
			button.Style(ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: duration}}))
			button.Children(func() {
				if image := headerIcons[action.Icon]; image != nil {
					ui.Icon(image).Style(s.Width(glyph.Width), s.Height(glyph.Height)).PassThrough(true)
				} else {
					text(c, action.Label, style)
				}
			})
			if action.Run != nil {
				button.OnClick(action.Run)
			}
		}
	})
}
