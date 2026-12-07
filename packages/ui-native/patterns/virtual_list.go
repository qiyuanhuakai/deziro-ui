package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VirtualListState retains one viewport and its last automatic page demand.
// The host owns items, page identity, selection and network activity.
type VirtualListState struct {
	List      *ui.ListElement[any, any]
	requested bool
	page      PageKey
	reset     func()
}

// Reset returns to the beginning of the list and retires its page demand.
func (s *VirtualListState) Reset() {
	if s.reset != nil {
		s.reset()
	}
	if s.List != nil {
		s.List.ScrollTo(0, style.Start)
	}
	s.requested = false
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
	// Items returns the stable comparable identities in display order.
	Items func() []any
	Label string
	Gap   float32
	// ListTheme optionally paints the viewport. Rows keep the enclosing palette.
	ListTheme *ui.Theme
	// LayoutKey changes when the caller changes row geometry within this collection.
	// It keeps the first visible item and aligns its top with the viewport.
	LayoutKey func() uint64
	Row       func(ui.ListRow)
	Empty     func()
	Page      func() VirtualListPage
}

// VirtualList draws on the current UI thread. Page requests should schedule
// I/O asynchronously and publish their phase and results back on that thread.
func VirtualList(state *VirtualListState, options VirtualListOptions) ui.Element {
	context := ui.Current()
	palette := context.Theme()
	empty := func() bool { return len(options.Items()) == 0 }
	mount := func() {
		list := ui.List(options.Items, func(key any) any { return key }, func(_ any, row ui.ListRow) {
			if options.Row == nil {
				return
			}
			if options.ListTheme == nil {
				options.Row(row)
				return
			}
			ui.Themed(palette).Style(style.Background(style.Transparent)).Children(func() { options.Row(row) })
		}).Style(style.Grow(1), style.Width(style.Percent(100)), style.Gap(options.Gap)).Label(options.Label)
		list.Hidden(empty)
		state.List = list
		state.reset = nil
		if options.LayoutKey != nil {
			resetPending := false
			state.reset = func() {
				if !resetPending {
					resetPending = true
					context.Post(func() { resetPending = false })
				}
			}
			// A reset wins over preserving the old viewport in the same update.
			ui.Watch(options.LayoutKey, func(_, _ uint64) {
				if resetPending {
					return
				}
				if first, _ := list.Visible(); first >= 0 && !empty() {
					list.ScrollTo(min(first, len(options.Items())-1), style.Start)
				}
			})
		}
	}
	viewport := ui.Column().Style(style.Grow(1), style.Width(style.Percent(100)), style.MinHeight(0))
	viewport.Children(func() {
		if options.ListTheme != nil {
			ui.Themed(options.ListTheme).Style(style.Grow(1), style.MinHeight(0), style.Background(style.Transparent)).Children(mount)
		} else {
			mount()
		}
	})
	if options.Empty != nil {
		ui.Show(empty, options.Empty)
	}
	if options.Page == nil {
		return viewport
	}
	list := state.List
	atEnd := func() bool { return !empty() && list.AtEnd() }
	request := func(page VirtualListPage) {
		state.page, state.requested = page.Key, true
		page.OnRequest()
	}
	type demand struct {
		key   PageKey
		phase PagePhase
		atEnd bool
	}
	ui.Watch(func() demand {
		page := options.Page()
		return demand{key: page.Key, phase: page.Phase, atEnd: atEnd()}
	}, func(next, _ demand) {
		page := options.Page()
		if next.atEnd && next.phase == PageReady && page.OnRequest != nil && (!state.requested || state.page != page.Key) {
			request(page)
		}
	})
	ui.Dynamic(func() {
		page := options.Page()
		if page.DrawStatus == nil || empty() || page.Phase == PageIdle || (page.Phase != PageFailed && !atEnd()) {
			return
		}
		var retry func()
		if page.Phase == PageFailed && page.OnRequest != nil {
			retry = func() { request(page) }
		}
		page.DrawStatus(page.Phase, retry)
	})
	return viewport
}
