package uikit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRetainedDialogCloseRespectsBusyAndRestoresFocus(t *testing.T) {
	kit := Kit{}
	open, busy := ui.NewSignal(false), ui.NewSignal(true)
	view := ui.NewTester(func() {
		context := ui.Current()
		kit.Apply(context)
		ui.Button("Open backup").OnClick(func() { open.Set(true) })
		kit.DialogView(context, open, DialogViewOptions{
			Title: "Backup", CloseLabel: "Close", Busy: busy.Get,
		}, func() { ui.Text("Backup details") }, nil)
	}, 420, 360)
	if err := view.Focus("Open backup"); err != nil {
		t.Fatal(err)
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	if !open.Get() || !view.HasText("Backup details") {
		t.Fatal("dialog did not open")
	}
	view.Key(0, ui.KeyEscape)
	if err := view.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() {
		t.Fatal("busy dialog dismissed")
	}

	busy.Set(false)
	view.Frame()
	if err := view.Click("Close"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if open.Get() || !view.Focused("Open backup") {
		t.Fatal("close button did not dismiss the dialog and restore focus")
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	view.Key(0, ui.KeyEscape)
	view.Frame()
	if open.Get() {
		t.Fatal("Escape did not close the available dialog")
	}
}
