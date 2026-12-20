// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
)

type CharacterGroup struct {
	Label   string
	Choices []CharacterChoice
}

type characterListRow struct {
	title   string
	choices []CharacterChoice
	top     float32
	cell    float32
}

// CharacterList renders visible glyph rows across all groups in one scrollable
// viewport. Reset state when replacing the results of a search.
func (k *Characters) CharacterList(c *ui.Context, state *VirtualListState, width func() float32, groups func() []CharacterGroup, label, empty string, disabled func() bool, onSelect func(string)) {
	content := k.look.Content
	title, group, grid := k.look.GroupTitle, k.look.Group, k.look.Grid
	gap := grid.ColumnGap
	type model struct {
		rows []characterListRow
		keys []any
	}
	list := ui.NewMemo(func() *model {
		available := max(1, width()-content.Padding[1]-content.Padding[3])
		rows := characterRows(groups(), available, gap, content.RowGap)
		keys := make([]any, len(rows))
		for index := range rows {
			keys[index] = index
		}
		return &model{rows: rows, keys: keys}
	})
	VirtualList(state, VirtualListOptions{
		Label:     label,
		Items:     func() []any { return list.Get().keys },
		LayoutKey: func() uint64 { return uint64(math.Float32bits(width())) },
		Empty:     func() { formText(c, empty, k.look.EmptyLabel).Style(s.AlignSelf(s.Center)) },
		Row: func(row ui.ListRow) {
			ui.Dynamic(func() {
				rows := list.Get().rows
				index := row.Index()
				if index < 0 || index >= len(rows) {
					return
				}
				item := rows[index]
				if len(item.choices) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(item.top, 0, group.RowGap)).Children(func() {
						widgetpaint.Paint(formText(c, item.title, title).Style(s.Width(s.Fill)), title)
					})
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(item.top, 0, 0), s.Gap(gap)).Children(func() {
					for _, entry := range item.choices {
						k.Tile(c, entry, item.cell, disabled, onSelect)
					}
				})
			})
		},
	})
	state.List.Style(s.Padding(content.Padding[0], content.Padding[1:]...))
}

func characterRows(groups []CharacterGroup, width, gap, groupGap float32) []characterListRow {
	var rows []characterListRow
	for _, section := range groups {
		if len(section.Choices) == 0 {
			continue
		}
		top := float32(0)
		if len(rows) > 0 {
			top = groupGap
		}
		rows = append(rows, characterListRow{title: section.Label, top: top})
		columns := characterChoiceColumns(width, gap, section.Choices)
		cell := (width - float32(columns-1)*gap) / float32(columns)
		for choices := range slices.Chunk(section.Choices, columns) {
			top := gap
			if len(rows[len(rows)-1].choices) == 0 {
				top = 0
			}
			rows = append(rows, characterListRow{choices: choices, top: top, cell: cell})
		}
	}
	return rows
}
