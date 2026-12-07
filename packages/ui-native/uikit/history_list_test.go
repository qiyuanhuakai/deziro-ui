package uikit

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHistoryListBuildsOnlyVisibleRowsAndRequestsEachPageOnce(t *testing.T) {
	kit := Kit{}
	state := &HistoryListState{}
	count, requests := ui.NewSignal(300), 0
	built := map[int]bool{}
	view := ui.NewTester(func() {
		kit.Apply(ui.Current())
		ui.Column().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100))).Children(func() {
			kit.HistoryList(state, HistoryListOptions{
				Items: func() []any {
					keys := make([]any, count.Get())
					for i := range keys {
						keys[i] = i
					}
					return keys
				},
				HasMore: func() bool { return true }, MoreLabel: "Load more",
				OnLoadMore: func() { requests++ },
				Row: func(row ui.ListRow) {
					index := row.Index()
					built[index] = true
					ui.Text(fmt.Sprintf("Clipboard entry %d", index)).Style(style.Height(48))
				},
			})
		})
	}, 420, 300)
	if len(built) == 0 || len(built) > 20 || requests != 0 {
		t.Fatalf("opening list built %d rows and requested %d pages", len(built), requests)
	}
	state.List.ScrollToEnd()
	view.Frame()
	view.Frame()
	view.Frame()
	if requests != 1 || !built[count.Peek()-1] {
		t.Fatalf("reaching end requested %d pages, last row built %v", requests, built[count.Peek()-1])
	}
	count.Set(count.Peek() + 40)
	view.Frame()
	state.List.ScrollToEnd()
	view.Frame()
	view.Frame()
	if requests != 2 || !built[count.Peek()-1] {
		t.Fatalf("reaching next page requested %d pages, last row built %v", requests, built[count.Peek()-1])
	}
	state.Reset()
	view.Frame()
	first, _ := state.List.Visible()
	if first != 0 {
		t.Fatalf("reset left first visible row at %d", first)
	}
}
