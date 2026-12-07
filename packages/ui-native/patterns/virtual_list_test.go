package patterns

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestVirtualListAutoRequestsDistinctPages(t *testing.T) {
	count := ui.NewSignal(200)
	state := &VirtualListState{}
	var requested []int
	built := map[int]bool{}
	view := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Percent(100)), style.Height(style.Percent(100))).Children(func() {
			VirtualList(state, VirtualListOptions{
				Items: func() []any {
					keys := make([]any, count.Get())
					for i := range keys {
						keys[i] = i
					}
					return keys
				},
				Row: func(row ui.ListRow) {
					built[row.Index()] = true
					ui.Box().Style(style.Height(40))
				},
				Page: func() VirtualListPage {
					return VirtualListPage{
						Key: PageKey{Position: uint64(count.Get())}, Phase: PageReady,
						OnRequest: func() { requested = append(requested, count.Peek()) },
					}
				},
			})
		})
	}, 400, 240)
	if len(built) == 0 || len(built) > 20 || len(requested) != 0 {
		t.Fatalf("initial list built %d rows and requested pages %v", len(built), requested)
	}
	for _, length := range []int{200, 240} {
		count.Set(length)
		view.Frame()
		state.List.ScrollToEnd()
		view.Frame()
		view.Frame()
		if !built[length-1] {
			t.Fatalf("last row of length %d was not built", length)
		}
	}
	if len(requested) != 2 || requested[0] != 200 || requested[1] != 240 {
		t.Fatalf("expected requests for two distinct pages, got %v", requested)
	}
	state.Reset()
	view.Frame()
	if first, _ := state.List.Visible(); first != 0 {
		t.Fatalf("reset kept first visible row at %d", first)
	}
}
