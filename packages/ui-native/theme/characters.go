// SPDX-License-Identifier: MIT

package theme

// CharactersAppearance describes character groups, tabs and favorite tiles.
type CharactersAppearance struct {
	EmptyLabel         WidgetStyle
	Tabs               WidgetStyle
	Tab                WidgetStyle
	TabActive          WidgetStyle
	Content            WidgetStyle
	Group              WidgetStyle
	GroupTitle         WidgetStyle
	Grid               WidgetStyle
	Tile               WidgetStyle
	TileHover          *WidgetStyle
	TilePressed        *WidgetStyle
	AddTile            WidgetStyle
	AddTileHover       WidgetStyle
	FavoriteTile       WidgetStyle
	FavoriteRemove     WidgetStyle
	FavoriteFrame      WidgetStyle
	FavoriteGrid       WidgetStyle
	FavoriteTip        WidgetStyle
	FavoriteEmpty      WidgetStyle
	FavoriteEmptyTitle WidgetStyle
	FavoriteEmptyHint  WidgetStyle
	FavoriteDrop       WidgetStyle
	TransitionMs       int
}
