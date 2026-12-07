package uikit

import "github.com/egoist/mygo/ui"

// HistoryOCRBadgeOptions describes the recognition status next to the card timestamp.
type HistoryOCRBadgeOptions struct {
	Status, Label string
}

// HistoryOCRResultOptions describes the inline disclosure below an image.
// Applications own recognition and may supply a message while loading the text.
type HistoryOCRResultOptions struct {
	Label, ToggleLabel, Text, Message string
	Expanded                          func() bool
	Failed                            bool
	OnToggle                          func()
}

func (k Kit) HistoryOCRBadge(c *ui.Context, options HistoryOCRBadgeOptions) {
	tone := ItemStatusNeutral
	switch options.Status {
	case "done":
		tone = ItemStatusPositive
	case "processing":
		tone = ItemStatusPending
	case "failed":
		tone = ItemStatusNegative
	}
	k.ItemCardStatus(c, options.Label, tone)
}

func (k Kit) HistoryOCRResult(c *ui.Context, options HistoryOCRResultOptions) {
	k.ItemCardTextDetails(c, ItemCardTextDetailsOptions{
		Label: options.Label, TriggerLabel: options.ToggleLabel, Text: options.Text, Message: options.Message,
		Expanded: options.Expanded, Failed: options.Failed, Selectable: true, OnToggle: options.OnToggle,
	})
}
