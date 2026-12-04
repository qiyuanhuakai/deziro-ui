package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

// HistoryListState keeps the visible position and the last pagination request.
type HistoryListState = patterns.VirtualListState

type HistoryListOptions struct {
	Count        int
	Label        string
	EmptyLabel   string
	LoadingLabel string
	MoreLabel    string
	Loading      bool
	HasMore      bool
	Compact      bool
	NoRowGap     bool
	OnLoadMore   func()
	Row          func(ui.ListRow)
}

// PickerRow renders a compact searchable result with retained list selection.
func (k Kit) PickerRow(c *ui.Context, label, subtitle string, selected bool) ui.Element {
	tokens := k.palette()
	style := k.style("selectOption")
	if selected {
		style = k.style("selectSelected")
	}
	row := ui.Column(c).FillWidth().Height(float32(tokens.RowHeight)).Gap(3)
	style.Padding = [4]float32{6, 12, 6, 12}
	paint(row, k.interactive(c, row, style, selected))
	row.Children(func() {
		text(c, label, style).SingleLine()
		text(c, subtitle, k.style("historySource")).SingleLine()
	})
	return row
}

// HistoryList renders a viewport of variable-height history rows. The caller
// owns row identity, selection and reorder through the underlying ListState.
func (k Kit) HistoryList(c *ui.Context, state *HistoryListState, options HistoryListOptions) ui.Element {
	return k.HistoryListWithPageKey(c, state, options, patterns.PageKey{Position: uint64(options.Count)})
}

// HistoryListWithPageKey distinguishes equal-sized pages from different views.
func (k Kit) HistoryListWithPageKey(c *ui.Context, state *HistoryListState, options HistoryListOptions, key patterns.PageKey) ui.Element {
	appearance := c.Theme()
	listTheme := *appearance
	listTheme.Accent, listTheme.SurfaceHover = ui.Color{}, ui.Color{}
	listTheme.AccentText = appearance.Text
	gap := float32(4)
	if options.Compact {
		gap = 2
	}
	if options.NoRowGap {
		gap = 0
	}
	phase, message := patterns.PageIdle, options.EmptyLabel
	if options.Loading {
		phase, message = patterns.PageLoading, options.LoadingLabel
	} else if options.HasMore {
		phase = patterns.PageReady
	}
	return patterns.VirtualList(c, state, patterns.VirtualListOptions{
		Count: options.Count, Label: options.Label, Gap: gap, ListTheme: &listTheme, Row: options.Row,
		Empty: func() { ui.Text(c, message).Padding(16).TextColor(appearance.TextMuted) },
		Page: patterns.VirtualListPage{Key: key, Phase: phase, OnRequest: options.OnLoadMore,
			DrawStatus: func(phase patterns.PagePhase, _ func()) {
				label := options.MoreLabel
				if phase == patterns.PageLoading {
					label = options.LoadingLabel
				}
				ui.Row(c).FillWidth().Justify(ui.Center).Padding(20).Children(func() {
					ui.Text(c, label).FontSize(12).TextColor(appearance.TextMuted).Opacity(0.6)
				})
			}},
	})
}
