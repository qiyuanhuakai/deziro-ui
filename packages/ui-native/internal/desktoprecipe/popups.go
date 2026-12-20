// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) popover() widget {
	w := panel(d.tone("#fffffffa", "#3e404afa"), d.tone("#3c3c4133", "#ffffff24"), 10)
	w.Shadows = []theme.Shadow{depth(d.tone("#0c131929", "#00000059"), 0, 8, 20, 0)}
	if d.Glass {
		w.Fill, w.Border = d.tone("#fffffff3", "#262934f3"), d.tone("#39394024", "#ffffff1a")
		w.FillRange = &theme.ColorRange{Clear: d.tone("#ffffffdb", "#262934db"), Full: d.tone("#ffffff", "#262934")}
		amount := float32(.14)
		w.BackdropBlur, w.BackdropBlurOpacity = .8, &amount
		w.Shadows = []theme.Shadow{inset(d.tone("#ffffff4d", "#ffffff0a"), 0, 1, 0, 0), depth(d.tone("#161c3d2e", "#00000066"), 0, 8, 32, 0)}
	}
	return w
}

func (d Design) menu(child bool) theme.MenuLevelAppearance {
	w := d.popover()
	w.Text, w.Font, w.Size, w.Weight = d.ink, d.font, 12, 400
	w.Padding, w.Width, w.Radius, w.BorderWidth = box{4, 0, 4, 0}, 180, 12, 0
	item := d.label(12, 400)
	item.Height, item.Padding = 32, box{8, 12, 8, 12}
	if child {
		w.Width, w.Size = 168, 14
		item.Height, item.Padding = 28, box{6, 12, 6, 12}
	}
	if d.Glass {
		w.Radius, w.BorderWidth = 16, 1
		w.Fill, w.Border = d.tone("#ffffffd4", "#1c1e28de"), d.tone("#3a3a421f", "#ffffff14")
		w.FillRange = &theme.ColorRange{Clear: d.tone("#ffffffc2", "#1c1f28d1"), Full: d.tone("#ffffffde", "#1c1e28e5")}
		w.Shadows = []theme.Shadow{inset(d.tone("#14273b0d", "#0000002e"), 0, -1, 0, 0), inset(d.tone("#ffffff8c", "#ffffff1a"), 0, 1, 0, 0), depth(d.tone("#161c3d2e", "#00000066"), 0, 8, 32, 0)}
	}
	item.Width = w.Width - 2*w.BorderWidth
	active := item
	active.Fill = d.tone("#0884ff1f", "#ffffff14")
	if d.Glass {
		active.Fill = d.tone("#0b85ff2e", "#0c83ff42")
	}
	if !child {
		active.Radius, active.Padding[1] = w.Radius, 16
	}
	return theme.MenuLevelAppearance{Panel: w, Item: item, ActiveItem: active}
}

func (d Design) Menu(transition int) theme.ContextMenuAppearance {
	return theme.ContextMenuAppearance{Root: d.menu(false), Submenu: d.menu(true), TransitionMs: transition}
}

func (d Design) Suggestions(transition int) theme.TagSuggestionsAppearance {
	w := d.popover()
	w.MarginTop, w.Padding = 5, box{6, 6, 6, 6}
	heading, count, status := d.label(11, 400), d.label(10, 400), d.label(12, 400)
	heading.Text = d.tone("#636366", "#b8b8bf")
	if d.Glass && d.Dark {
		heading.Text = rgb("#bac7df")
	}
	count.Text, status.Text = heading.Text, heading.Text
	heading.Padding, status.Padding = box{3, 7, 7, 7}, box{15, 8, 15, 8}
	option := d.label(12, 400)
	option.LineHeight, option.ColumnGap, option.BorderWidth, option.Radius, option.Height, option.Padding = 1.5, 9, 1, 5.4, 34, box{0, 9, 0, 9}
	active := option
	active.Fill, active.Border = d.tone("#dfedff", "#263e5d"), d.tone("#0069d733", "#64aaff33")
	if d.Glass {
		active.Fill, active.Border = d.tone("#dfeeff", "#263e63"), d.tone("#0069d733", "#69afff33")
	}
	retry := d.label(11, 400)
	retry.Text, retry.Radius, retry.Padding = d.tone("#cb3038", "#ff858d"), 5.4, box{5, 7, 5, 7}
	return theme.TagSuggestionsAppearance{Panel: w, Heading: heading, Count: count, Status: status, Retry: retry,
		Row: widget{Opacity: 1, Height: 36, Padding: box{1, 0, 1, 0}}, Option: option, ActiveOption: active,
		Dot: widget{Opacity: 1, Width: 8, Height: 8, Radius: 50, Fill: rgb("#ed7841")}, TransitionMs: transition}
}
