package uikit

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// HistoryListState keeps the visible position and the last pagination request.
type HistoryListState = patterns.VirtualListState

type HistoryListOptions struct {
	Items        func() []any
	Label        string
	EmptyLabel   string
	LoadingLabel string
	MoreLabel    string
	Loading      func() bool
	HasMore      func() bool
	Compact      bool
	NoRowGap     bool
	OnLoadMore   func()
	Row          func(ui.ListRow)
}

// PickerRow renders a compact searchable result with retained list selection.
func (k Kit) PickerRow(label, subtitle string, selected func() bool) ui.Element {
	context := ui.Current()
	tokens := k.palette()
	option, active := k.style("selectOption"), k.style("selectSelected")
	option.Padding = [4]float32{6, 12, 6, 12}
	appearance := func() theme.WidgetStyle {
		if selected() {
			return active
		}
		return option
	}
	interactive := func(strength float32) style.Attr {
		current, palette := appearance(), context.Theme()
		fill := styleColor(current.Fill)
		if fill.A == 0 {
			fill = palette.Surface
		}
		if selected() && strength < .8 {
			strength = .25
		}
		border := styleColor(current.Border)
		if current.BorderWidth > 0 {
			border = border.Mix(palette.Accent, strength)
		}
		return style.Of(style.Background(fill.Mix(palette.Selection, strength)), style.BorderColor(border))
	}
	row := paint(ui.Column().Style(style.Width(style.Percent(100)), style.Height(float32(tokens.RowHeight)), style.Gap(3)), option)
	return row.Style(
		style.Background(func() style.Color { return styleColor(appearance().Fill) }),
		style.BorderColor(func() style.Color { return styleColor(appearance().Border) }),
		style.Dynamic(func() style.Attr {
			hover := interactive(.45)
			return style.Of(style.Hover(hover), style.FocusVisible(hover), style.Pressed(interactive(.8)))
		}),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Animation{Duration: time.Duration(tokens.TransitionMs) * time.Millisecond}}),
	).Children(func() {
		text(context, label, option).Style(style.SingleLine(true), style.TextColor(func() style.Color {
			return styleColor(appearance().Text)
		}))
		text(context, subtitle, k.style("historySource")).Style(style.SingleLine(true))
	})
}

// HistoryList renders a viewport of variable-height history rows. The caller
// owns row identity through Items and controls selection through state.List.
func (k Kit) HistoryList(state *HistoryListState, options HistoryListOptions) ui.Element {
	return k.HistoryListWithPageKey(state, options, func() patterns.PageKey {
		return patterns.PageKey{Position: uint64(len(options.Items()))}
	})
}

// HistoryListWithPageKey distinguishes equal-sized pages from different views.
func (k Kit) HistoryListWithPageKey(state *HistoryListState, options HistoryListOptions, key func() patterns.PageKey) ui.Element {
	appearance := ui.Current().Theme()
	listTheme := *appearance
	listTheme.Accent, listTheme.SurfaceHover = style.Transparent, style.Transparent
	listTheme.AccentText = appearance.Text
	gap := float32(4)
	if options.Compact {
		gap = 2
	}
	if options.NoRowGap {
		gap = 0
	}
	loading := func() bool { return options.Loading != nil && options.Loading() }
	return patterns.VirtualList(state, patterns.VirtualListOptions{
		Items: options.Items, Label: options.Label, Gap: gap, ListTheme: &listTheme, Row: options.Row,
		Empty: func() {
			ui.Text(func() string {
				if loading() {
					return options.LoadingLabel
				}
				return options.EmptyLabel
			}).Style(style.Padding(16), style.TextColor(appearance.TextMuted))
		},
		Page: func() patterns.VirtualListPage {
			phase := patterns.PageIdle
			if loading() {
				phase = patterns.PageLoading
			} else if options.HasMore != nil && options.HasMore() {
				phase = patterns.PageReady
			}
			return patterns.VirtualListPage{Key: key(), Phase: phase, OnRequest: options.OnLoadMore,
				DrawStatus: func(phase patterns.PagePhase, _ func()) {
					label := options.MoreLabel
					if phase == patterns.PageLoading {
						label = options.LoadingLabel
					}
					ui.Row().Style(style.Width(style.Percent(100)), style.Justify(style.Center), style.Padding(20)).Children(func() {
						ui.Text(label).Style(style.FontSize(12), style.TextColor(appearance.TextMuted), style.Opacity(0.6))
					})
				}}
		},
	})
}
