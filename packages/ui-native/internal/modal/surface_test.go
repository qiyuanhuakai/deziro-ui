package modal

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBusyModalKeepsFocusAndPresentation(t *testing.T) {
	open, busy := ui.NewSignal(false), ui.NewSignal(true)
	presentations := 0
	view := ui.NewTester(func() {
		ui.Button("Open").OnClick(func() { open.Set(true) })
		Open(open, "Export", busy.Peek, func(_, panel ui.Element) {
			presentations++
			panel.Style(style.Width(150), style.Height(80))
			ui.Button("Continue")
		})
	}, 320, 240)
	if err := view.Focus("Open"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	if !open.Peek() || !view.Focused("Continue") {
		t.Fatalf("initial modal open = %t, focus = %t", open.Peek(), view.Focused("Continue"))
	}
	view.Key(0, ui.KeyEscape)
	view.ClickAt(ui.Point{X: 8, Y: 200})
	if !open.Peek() || !view.Focused("Continue") || presentations != 1 {
		t.Fatalf("after busy dismissal, open = %t, focus = %t, presentations = %d", open.Peek(), view.Focused("Continue"), presentations)
	}

	busy.Set(false)
	view.Frame()
	if err := view.Click("Continue"); err != nil || !open.Peek() {
		t.Fatalf("a click inside the panel dismissed it: %v", err)
	}
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if open.Peek() || !view.Focused("Open") {
		t.Fatal("Escape did not dismiss the available modal and restore focus")
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	view.ClickAt(ui.Point{X: 8, Y: 200})
	if open.Peek() || presentations != 2 {
		t.Fatal("a click on the available backdrop did not dismiss the modal")
	}
}
