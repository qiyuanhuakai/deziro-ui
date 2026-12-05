package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

type ItemStatusTone uint8

const (
	ItemStatusNeutral ItemStatusTone = iota
	ItemStatusPositive
	ItemStatusPending
	ItemStatusNegative
)

// ItemCardStatus paints a short status label using the card's existing palette.
func (k Kit) ItemCardStatus(c *ui.Context, label string, tone ItemStatusTone) {
	// Existing presets store these measurements under the original OCR keys.
	widget := "historyOCRBadgeUnsupported"
	switch tone {
	case ItemStatusPositive:
		widget = "historyOCRBadgeDone"
	case ItemStatusPending:
		widget = "historyOCRBadgeProcessing"
	case ItemStatusNegative:
		widget = "historyOCRBadgeFailed"
	}
	style := k.style(widget)
	paint(text(c, label, style).SingleLine().Shrink(0).Role(ui.RoleStatus), style)
}

type ItemCardTextDetailsOptions struct {
	Label, TriggerLabel, Text, Message string
	Expanded, Failed, Selectable       bool
	OnToggle                           func()
}

// ItemCardTextDetails draws an inline, optionally selectable text preview.
// A caller-supplied message takes the place of the text while it is unavailable.
func (k Kit) ItemCardTextDetails(c *ui.Context, options ItemCardTextDetailsOptions) {
	section := k.style("historyOCRSection")
	button := k.style("historyOCRButton")
	controls.DisclosureView(c, controls.DisclosureOptions{
		Label: options.TriggerLabel, Expanded: options.Expanded, OnToggle: options.OnToggle,
		Content: func() {
			body := k.style("historyOCRContent")
			if options.Message != "" {
				if options.Failed {
					body.Text = rgba(c.Theme().Danger)
				}
				text(c, options.Message, body).Padding(body.Padding[:]...).Wrap()
				return
			}
			result := ui.Scroll(c.Key("item-card-text")).FillWidth().MaxHeight(body.MaxHeight).Margin(body.MarginTop, 0, 0)
			if duration := time.Duration(k.palette().TransitionMs) * time.Millisecond; duration > 0 {
				result.Transition(ui.ElementTransition{Size: true, Duration: duration, Enter: &ui.Motion{Y: -3}})
			}
			paint(result, body).Children(func() {
				label := text(c, options.Text, body).Wrap()
				if options.Selectable {
					label.Selectable()
				} else {
					// A click in the read-only paragraph must stay inside the
					// details, even when the surrounding card is actionable.
					label.Unselectable().Cursor(ui.CursorDefault).HandleInput(func(event ui.InputEvent) bool {
						return event.Kind == ui.InputPointerDown && event.Button == 0
					})
				}
			})
		},
	}, controls.DisclosureAppearance{
		Container: func(column ui.Element) { paint(column.FillWidth().Margin(section.MarginTop, 0, 0), section) },
		Trigger: func(trigger ui.Element, expanded bool) {
			marker := "▶"
			if expanded {
				marker = "▼"
			}
			trigger.AlignSelf(ui.Start).Height(button.Height).Tooltip(options.TriggerLabel)
			paint(trigger, button).Children(func() {
				ui.Row(c).Gap(button.ColumnGap).AlignItems(ui.Center).Children(func() {
					text(c, marker, button)
					text(c, options.Label, button)
				})
			})
		},
	})
}
