// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) rail() (normal, selected widget) {
	normal = d.label(14, 600)
	normal.Height, normal.Radius, normal.BorderWidth, normal.Padding = 37, 9, 1, box{8, 12, 8, 12}
	if d.Glass {
		normal.Weight, normal.Radius = 700, 12
		normal.Fill, normal.Border = d.tone("#ffffff73", "#24263080"), d.tone("#40404014", "#ffffff0d")
		glass(&normal, d.tone("#ffffffb1", "#232630c4"))
		normal.Shadows = d.highlights()
		selected = normal.Clone()
		selected.Fill, selected.Text, selected.Border = d.tone("#b6daff89", "#1c406994"), d.blue, rgb("#0b85ff75")
		selected.FillRange = &theme.ColorRange{Clear: rgb("#0c83ff29"), Full: d.tone("#cae5ffbd", "#1e395acd")}
	} else {
		selected = normal
		selected.Fill, selected.Text = d.tone("#0a84ff", "#0b85ff47"), d.tone("#ffffff", "#a9d7ff")
	}
	return
}

func (d Design) Characters(a *theme.CharactersAppearance) {
	a.Tabs = widget{Opacity: 1, ColumnGap: 6}
	a.Tab, a.TabActive = d.tool(false, false), d.tool(true, false)
	for _, w := range []*widget{&a.Tab, &a.TabActive} {
		w.Height, w.Size, w.Weight, w.Padding = 31, 11, 900, box{6, 6, 6, 6}
		w.Uppercase, w.LetterSpacing = true, 1
	}
	a.TabActive.Fill, a.TabActive.Text = d.blue, rgb("#ffffff")
	a.Content = widget{Opacity: 1, Padding: box{4, 4, 4, 4}, RowGap: 12}
	a.Group = widget{Opacity: 1, RowGap: 6}
	a.GroupTitle = d.label(10, 900)
	a.GroupTitle.Uppercase, a.GroupTitle.LetterSpacing = true, 1
	a.GroupTitle.Border, a.GroupTitle.BorderWidths, a.GroupTitle.Padding = a.Tab.Border, &box{0, 0, 2, 0}, box{0, 0, 4, 0}
	a.Grid = widget{Opacity: 1, ColumnGap: 6}
	a.Tile = d.label(18, 400)
	a.Tile.Height, a.Tile.BorderWidth = 32, 1
	hover := a.Tile
	hover.Border = a.Tab.Border
	pressed := hover
	a.TileHover, a.TilePressed = &hover, &pressed
	a.FavoriteFrame = widget{Opacity: 1, Radius: 12, Padding: box{3, 3, 1, 3}}
	a.FavoriteGrid = widget{Opacity: 1, ColumnGap: 8, Padding: box{4, 0, 4, 0}}
	a.FavoriteTile = panel(color{}, a.Tab.Border, 8)
	a.FavoriteRemove = panel(rgb("#000000d9"), rgb("#ffffff1f"), 6)
	a.FavoriteRemove.Padding = box{2, 2, 2, 2}
	a.FavoriteTip = d.label(11, 400)
	a.FavoriteTip.Text, a.FavoriteTip.Opacity = d.muted, .9
	a.FavoriteEmpty = panel(d.tone("#ffffffbd", "#2c2c35b8"), a.Tab.Border, 10)
	a.FavoriteEmpty.RowGap, a.FavoriteEmpty.Padding = 8, box{14, 10, 18, 10}
	if d.Glass {
		a.FavoriteEmpty.Fill = d.tone("#ffffffe0", "#232630f2")
	}
	a.FavoriteEmptyTitle, a.FavoriteEmptyHint = d.label(12, 800), d.label(11, 400)
	a.FavoriteEmptyHint.Width = 142
	a.AddTile = d.label(11, 800)
	a.AddTile.RowGap, a.AddTile.Radius, a.AddTile.BorderWidth, a.AddTile.Border = 8, 8, 2, a.Tab.Border
	a.AddTile.Dashed = true
	if d.Dark {
		a.AddTile.Fill = rgb("#ffffff14")
	}
	addHover := a.AddTile
	addHover.Border = d.blue
	a.AddTileHover = addHover
	a.FavoriteDrop = d.label(12, 700)
	a.FavoriteDrop.Fill, a.FavoriteDrop.Border, a.FavoriteDrop.BorderWidth, a.FavoriteDrop.Radius = d.tone("#ffffff99", "#00000059"), d.blue, 2, 8
}
