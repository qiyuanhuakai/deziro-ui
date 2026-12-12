package uikit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHistoryRichTextCardClipsBodyAndKeepsCardActivation(t *testing.T) {
	preview := ParseHistoryRichText("<p><strong>Release checklist</strong></p>" + strings.Repeat("<p>A second paragraph</p>", 20))
	for _, compact := range []bool{false, true} {
		activated := 0
		view := ui.NewTester(func() {
			Kit{}.HistoryCard(ui.Current(), HistoryCardOptions{Summary: "Rich clipboard entry", Rich: preview, Compact: compact,
				Activate: func() { activated++ }})
		}, 340, 200)
		card, ok := view.Find("Rich clipboard entry")
		limit := float32(100)
		if compact {
			limit = 75
		}
		if !ok || card.H > limit {
			t.Fatalf("rich card expanded past its height cap in compact=%t: %+v", compact, card)
		}
		if err := view.Click("Release checklist"); err != nil || activated != 1 {
			t.Fatalf("rich contents intercepted the card action: %d, %v", activated, err)
		}
	}
}
