package patterns

import "github.com/egoist/mygo/ui"

// VirtualListState retains one viewport and its last automatic page demand.
// The host owns items, page identity, selection and network activity.
type VirtualListState struct {
	List      ui.ListState
	requested bool
	page      PageKey
	layoutKey uint64
	hasLayout bool
}

// Reset returns to the beginning of the list and retires its page demand.
func (s *VirtualListState) Reset() {
	s.List.ScrollTo(0, ui.Start)
	s.requested = false
	s.hasLayout = false
}

// PageKey combines a collection revision and a position supplied by the caller.
type PageKey struct {
	Revision uint64
	Position uint64
}

type PagePhase uint8

const (
	PageIdle PagePhase = iota
	PageReady
	PageLoading
	PageFailed
)

type VirtualListPage struct {
	Key        PageKey
	Phase      PagePhase
	OnRequest  func()
	DrawStatus func(phase PagePhase, retry func())
}

type VirtualListOptions struct {
	Count int
	Label string
	Gap   float32
	// ListTheme optionally paints the viewport. Rows keep the enclosing palette.
	ListTheme *ui.Theme
	// ItemKey must return a stable comparable identity. If omitted, the
	// existing key function on state.List is used.
	ItemKey func(index int) any
	// LayoutKey changes when the caller changes row geometry within this collection.
	// It keeps the first visible item and aligns its top with the viewport.
	LayoutKey uint64
	Row       func(ui.ListRow)
	Empty     func()
	Page      VirtualListPage
}

// VirtualList draws on the current UI thread. Page requests should schedule
// I/O asynchronously and publish their phase and results back on that thread.
func VirtualList(c *ui.Context, state *VirtualListState, options VirtualListOptions) ui.Element {
	if state.hasLayout && state.layoutKey != options.LayoutKey {
		if first, _ := state.List.Visible(); first >= 0 && options.Count > 0 {
			state.List.ScrollTo(min(first, options.Count-1), ui.Start)
		}
	}
	state.layoutKey = options.LayoutKey
	state.hasLayout = options.Count > 0
	outer := c.Theme()
	if options.ListTheme != nil {
		c.SetTheme(options.ListTheme)
	}
	list := ui.List(c, &state.List, options.Count).Grow(1).FillWidth().Gap(options.Gap).Label(options.Label)
	if options.ItemKey != nil {
		list.ItemKey(options.ItemKey)
	}
	list.Rows(func(row ui.ListRow) {
		if options.Row == nil {
			return
		}
		if options.ListTheme != nil {
			row.Context.SetTheme(outer)
			defer row.Context.SetTheme(options.ListTheme)
		}
		options.Row(row)
	})
	if options.ListTheme != nil {
		c.SetTheme(outer)
	}
	if options.Count == 0 {
		if options.Empty != nil {
			list.Children(options.Empty)
		}
		return list
	}
	_, last := state.List.Visible()
	atEnd := last >= options.Count-1 && state.List.AtEnd()
	page := options.Page
	request := func() {
		state.page, state.requested = page.Key, true
		page.OnRequest()
	}
	if atEnd && page.Phase == PageReady && page.OnRequest != nil && (!state.requested || state.page != page.Key) {
		request()
	}
	var retry func()
	if page.Phase == PageFailed && page.OnRequest != nil {
		retry = request
	}
	if (page.Phase == PageFailed || atEnd && page.Phase != PageIdle) && page.DrawStatus != nil {
		page.DrawStatus(page.Phase, retry)
	}
	return list
}
