// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

type FavoritesOptions struct {
	ContentWidth                                 func() float32
	Count                                        func() int
	Label, AddLabel, EmptyTitle, Hint, EmptyHint string
	Status                                       func() string
	DropLabel                                    string
	Disabled, Dragging                           func() bool
	OnAdd                                        func()
	OnDrop                                       func([]string)
	Item                                         func(c *ui.Context, index int, width float32)
}

// Favorites draws a scrollable favorite gallery with an add tile and local file drop feedback.
func (k *Characters) Favorites(c *ui.Context, list *VirtualListState, options FavoritesOptions) {
	content, grid := k.look.Content, k.look.FavoriteGrid
	disabled := func() bool { return options.Disabled != nil && options.Disabled() }
	over := ui.NewSignal(false)
	dragging := func() bool {
		return !disabled() && (over.Get() || options.Dragging != nil && options.Dragging())
	}
	type layout struct {
		cellWidth, gap       float32
		columns, rows, total int
	}
	current := ui.NewMemo(func() layout {
		cellWidth, gap := float32(74), grid.ColumnGap
		if c.Size().Get().Width <= 520 {
			cellWidth, gap = 66, 6
		}
		available := options.ContentWidth() - content.Padding[1] - content.Padding[3]
		cellWidth = min(cellWidth, max(1, available))
		total := 1
		if options.Count != nil {
			total += max(0, options.Count())
		}
		columns := min(total, max(1, int((available+gap)/(cellWidth+gap))))
		return layout{cellWidth, gap, columns, (total + columns - 1) / columns, total}
	})
	zone := ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip))
	if options.OnDrop != nil {
		zone.OnFileDragOver(over.Set).OnFileDrop(func(paths []string) {
			if !disabled() && len(paths) > 0 {
				options.OnDrop(paths)
			}
		})
	}
	zone.Children(func() {
		VirtualList(list, VirtualListOptions{
			Label: options.Label,
			Items: func() []any {
				rowCount := current.Get().rows
				if !dragging() {
					rowCount++
				}
				keys := make([]any, rowCount)
				for index := range keys {
					keys[index] = index
				}
				return keys
			},
			LayoutKey: func() uint64 { return uint64(current.Get().columns) },
			Row: func(row ui.ListRow) {
				ui.Dynamic(func() {
					layout := current.Get()
					index := row.Index()
					if index < 0 || index > layout.rows {
						return
					}
					if index == layout.rows {
						margin := max(0, content.RowGap-layout.gap) + grid.Padding[2]
						k.favoritesMessage(c, options, layout.total-1, margin)
						return
					}
					start := index * layout.columns
					end := min(layout.total, start+layout.columns)
					line := ui.Row().Style(s.Width(s.Fill), s.Gap(layout.gap), s.Justify(s.Center))
					if index == 0 {
						line.Style(s.Margin(grid.Padding[0], 0, 0))
					}
					line.Children(func() {
						for index := start; index < end; index++ {
							if index == 0 {
								k.AddTile(c, options.AddLabel, layout.cellWidth, disabled).OnClick(options.OnAdd)
							} else if options.Item != nil {
								options.Item(c, index-1, layout.cellWidth)
							}
						}
						if unused := layout.columns - (end - start); unused > 0 {
							ui.Box().Style(s.Width(float32(unused)*(layout.cellWidth+layout.gap) - layout.gap)).PassThrough(true)
						}
					})
				})
			},
		})
		list.List.Style(s.Padding(content.Padding[0], content.Padding[1:]...), s.Gap(func() float32 { return current.Get().gap }))
		ui.Show(dragging, func() {
			style := k.look.FavoriteDrop
			box := ui.Box().Style(s.Position(s.Absolute), s.Left(4), s.Right(4), s.Top(4), s.Bottom(4),
				s.Align(s.Center), s.Justify(s.Center)).PassThrough(true)
			widgetpaint.Paint(box, style).Children(func() {
				formText(c, options.DropLabel, style).Style(s.TextAlign(s.Center), s.Wrap(true)).PassThrough(true)
			})
		})
	})
}

func (k *Characters) favoritesMessage(c *ui.Context, options FavoritesOptions, count int, margin float32) {
	status := ""
	if options.Status != nil {
		status = options.Status()
	}
	hint := options.Hint
	if count == 0 && options.EmptyHint != "" {
		hint = options.EmptyHint
	}
	if status == "" && count == 0 && options.EmptyTitle != "" {
		panel, title, description := k.look.FavoriteEmpty, k.look.FavoriteEmptyTitle, k.look.FavoriteEmptyHint
		widgetpaint.Paint(ui.Column().Style(s.Width(s.Fill), s.Margin(margin, 0, 0), s.Align(s.Center), s.Gap(panel.RowGap)), panel).Children(func() {
			widgetpaint.Paint(formText(c, options.EmptyTitle, title).Style(s.TextAlign(s.Center), s.Wrap(true)), title)
			widgetpaint.Paint(formText(c, hint, description).Style(s.MaxWidth(description.Width), s.TextAlign(s.Center), s.Wrap(true)), description)
		})
		return
	}
	if status != "" {
		hint = status
	}
	style := k.look.FavoriteTip
	widgetpaint.Paint(formText(c, hint, style).Style(s.Width(s.Fill), s.Margin(margin+style.MarginTop, 0, 0), s.TextAlign(s.Center), s.Wrap(true)), style)
}

func (k *Characters) favoriteFrame(c *ui.Context, width float32, draw func(ui.Element, float32)) {
	style := k.look.FavoriteFrame
	cell := max(1, width-style.Padding[1]-style.Padding[3]-2*style.BorderWidth)
	height := cell + style.Padding[0] + style.Padding[2] + 2*style.BorderWidth
	lift := s.Of(s.BorderColor(widgetpaint.Color(k.look.FavoriteTile.Border)), s.Y(-2))
	frame := ui.Box().Style(s.Width(width), s.Height(height), s.Hover(lift), s.FocusWithin(lift),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 100 * time.Millisecond}, Colors: true, Pose: true}))
	widgetpaint.Paint(frame, style).Children(func() { draw(frame, cell) })
}
