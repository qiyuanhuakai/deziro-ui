package controls

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCommitFieldSelectionSubmitBlurAndReadOnly(t *testing.T) {
	value := ui.NewSignal("30")
	readOnly := ui.NewSignal(false)
	var commits []string
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			Kit{}.CommitField(c, value, FieldOptions{Label: "Idle timeout"}, readOnly.Get, func(text string) {
				commits = append(commits, text)
			})
			ui.Button("Next")
		})
	}, 280, 160)
	click := func(label string) {
		t.Helper()
		if err := view.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	click("Idle timeout")
	view.Type("60")
	if value.Peek() != "60" || len(commits) != 0 {
		t.Fatalf("typing should replace the selected value without committing: %q, %v", value.Peek(), commits)
	}
	view.Key(0, ui.KeyEnter)
	click("Next")
	if !slices.Equal(commits, []string{"60"}) {
		t.Fatalf("submit followed by blur committed %v, want [60]", commits)
	}

	click("Idle timeout")
	view.Type("75")
	click("Next")
	if !slices.Equal(commits, []string{"60", "75"}) {
		t.Fatalf("edit followed by blur committed %v, want [60 75]", commits)
	}

	readOnly.Set(true)
	click("Idle timeout")
	view.Type("99")
	view.Key(0, ui.KeyEnter)
	click("Next")
	if value.Peek() != "75" || !slices.Equal(commits, []string{"60", "75"}) {
		t.Fatalf("a read-only field changed value or committed: %q, %v", value.Peek(), commits)
	}
}
