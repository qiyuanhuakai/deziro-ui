package uikit

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTagHistorySelectionHasOwnGutterAndTogglesOnce(t *testing.T) {
	checked, disabled := ui.NewSignal(false), ui.NewSignal(false)
	toggles, cardActions := 0, 0
	view := ui.NewTester(func() {
		c := ui.Current()
		kit := Kit{Mode: "light"}
		kit.Apply(c)
		kit.TagHistoryEntry(c, HistoryCardOptions{
			Source: "Editor", Summary: "Tagged entry", Width: 240, Compact: true,
			Body: func() {
				ui.ButtonBase().Label("Embedded action").Style(style.Width(30), style.Height(14)).OnClick(func() { cardActions++ })
			},
		}, &TagHistorySelection{
			Label: "Select tagged entry", Checked: checked.Get, Disabled: disabled.Get,
			OnToggle: func() { checked.Set(!checked.Peek()); toggles++ },
		})
	}, 240, 120)

	checkbox, checkboxOK := view.Find("Select tagged entry")
	body, bodyOK := view.Find("Embedded action")
	if !checkboxOK || !bodyOK || checkbox.W != 15 || checkbox.H != 15 || checkbox.X+checkbox.W >= body.X {
		t.Fatalf("selection stays outside the preview: checkbox = %v, preview = %v", checkbox, body)
	}

	checkPoint := ui.Point{X: checkbox.X + checkbox.W/2, Y: checkbox.Y + checkbox.H/2}
	bodyPoint := ui.Point{X: body.X + body.W/2, Y: body.Y + body.H/2}
	view.ClickAt(checkPoint)
	if !checked.Peek() || toggles != 1 {
		t.Fatalf("checkbox toggled %d times and left checked = %v", toggles, checked.Peek())
	}
	view.Key(0, ui.KeyEnter)
	if checked.Peek() || toggles != 2 {
		t.Fatalf("focused checkbox should toggle once on Enter, got %d, %v", toggles, checked.Peek())
	}
	view.ClickAt(bodyPoint)
	if !checked.Peek() || toggles != 3 || cardActions != 0 {
		t.Fatalf("preview click should only toggle the row, got %d toggles, checked = %v, %d embedded actions", toggles, checked.Peek(), cardActions)
	}
	view.Key(0, ui.KeySpace)
	if checked.Peek() || toggles != 4 {
		t.Fatalf("focused row should toggle once on Space, got %d, %v", toggles, checked.Peek())
	}
	disabled.Set(true)
	view.Frame()
	view.ClickAt(checkPoint)
	view.ClickAt(bodyPoint)
	if toggles != 4 {
		t.Fatalf("disabled checkbox or row accepted input: %d toggles", toggles)
	}
}
