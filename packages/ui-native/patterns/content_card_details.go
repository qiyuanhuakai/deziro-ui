// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

type ItemStatusTone uint8

const (
	ItemStatusNeutral ItemStatusTone = iota
	ItemStatusPositive
	ItemStatusPending
	ItemStatusNegative
)

// ItemCardStatus paints a short status label using the card's existing palette.
func (k *Cards) ItemCardStatus(c *ui.Context, label string, tone ItemStatusTone) {
	style := k.look.Neutral
	switch tone {
	case ItemStatusPositive:
		style = k.look.Positive
	case ItemStatusPending:
		style = k.look.Pending
	case ItemStatusNegative:
		style = k.look.Negative
	}
	widgetpaint.Paint(formText(c, label, style).Style(s.SingleLine(true), s.Shrink(0)).Role(ui.RoleStatus), style)
}

type ItemCardTextDetailsOptions struct {
	Label, TriggerLabel, Text, Message string
	Expanded                           func() bool
	Failed, Selectable                 bool
	OnToggle                           func()
}

// ItemCardTextDetails draws an inline, optionally selectable text preview.
// A caller-supplied message takes the place of the text while it is unavailable.
func (k *Cards) ItemCardTextDetails(c *ui.Context, options ItemCardTextDetailsOptions) {
	section := k.look.Section
	button := k.look.Trigger
	controls.DisclosureView(c, controls.DisclosureOptions{
		Label: options.TriggerLabel, Expanded: options.Expanded, OnToggle: options.OnToggle,
		Content: func() {
			body := k.look.Body
			if options.Message != "" {
				if options.Failed {
					danger := c.Theme().Danger
					body.Text = [4]uint8{danger.R, danger.G, danger.B, danger.A}
				}
				formText(c, options.Message, body).Style(s.Padding(body.Padding[0], body.Padding[1:]...), s.Wrap(true))
				return
			}
			result := ui.ScrollView().Key("item-card-text").Style(s.Width(s.Percent(100)), s.MaxHeight(body.MaxHeight), s.MarginTop(body.MarginTop))
			if duration := time.Duration(k.look.TransitionMs) * time.Millisecond; duration > 0 {
				result.Style(s.Enter(s.Y(-3)), ui.Animate(&ui.Transition{
					Size: true, Pose: true, Animation: ui.Animation{Duration: duration},
				}))
			}
			widgetpaint.Paint(result, body).Children(func() {
				label := formText(c, options.Text, body).Style(s.Wrap(true))
				if options.Selectable {
					label.Selectable()
				} else {
					// A click in the read-only paragraph must stay inside the
					// details, even when the surrounding card is actionable.
					label.Unselectable().Style(s.Cursor(s.CursorDefault)).OnPointer(func(ui.PointerEvent) {})
				}
			})
		},
	}, controls.DisclosureAppearance{
		Container: func(column ui.Element) {
			widgetpaint.Paint(column.Style(s.Width(s.Percent(100)), s.MarginTop(section.MarginTop)), section)
		},
		Trigger: func(trigger ui.Element, expanded func() bool) {
			trigger.Style(s.AlignSelf(s.Start), s.Height(button.Height)).Tooltip(options.TriggerLabel)
			widgetpaint.Paint(trigger, button).Children(func() {
				ui.Row().Style(s.Gap(button.ColumnGap), s.Align(s.Center)).Children(func() {
					ui.Text(func() string {
						if expanded() {
							return "▼"
						}
						return "▶"
					}).Style(widgetpaint.Text(button))
					formText(c, options.Label, button)
				})
			})
		},
	})
}
