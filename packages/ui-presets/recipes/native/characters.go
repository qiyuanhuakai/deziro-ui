// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/charactersappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/formappearance"
)

// Characters returns independent styles for character groups, tabs and favorite tiles.
func Characters(id, mode string) theme.CharactersAppearance {
	a := skinAppearance(id, mode)
	return a.Characters()
}

func authoredCharacters(id, mode string) theme.CharactersAppearance {
	catalog := charactersappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	optional := func(part *theme.WidgetStyle) *theme.WidgetStyle {
		if part == nil {
			return nil
		}
		owned := cloneWidgetStyle(*part)
		return &owned
	}
	return theme.CharactersAppearance{TransitionMs: a.TransitionMs, EmptyLabel: cloneWidgetStyle(formappearance.Catalog()[id][mode].Label),
		Tabs:               cloneWidgetStyle(a.Tabs),
		Tab:                cloneWidgetStyle(a.Tab),
		TabActive:          cloneWidgetStyle(a.TabActive),
		Content:            cloneWidgetStyle(a.Content),
		Group:              cloneWidgetStyle(a.Group),
		GroupTitle:         cloneWidgetStyle(a.GroupTitle),
		Grid:               cloneWidgetStyle(a.Grid),
		Tile:               cloneWidgetStyle(a.Tile),
		TileHover:          optional(a.TileHover),
		TilePressed:        optional(a.TilePressed),
		AddTile:            cloneWidgetStyle(a.AddTile),
		AddTileHover:       cloneWidgetStyle(a.AddTileHover),
		FavoriteTile:       cloneWidgetStyle(a.FavoriteTile),
		FavoriteRemove:     cloneWidgetStyle(a.FavoriteRemove),
		FavoriteFrame:      cloneWidgetStyle(a.FavoriteFrame),
		FavoriteGrid:       cloneWidgetStyle(a.FavoriteGrid),
		FavoriteTip:        cloneWidgetStyle(a.FavoriteTip),
		FavoriteEmpty:      cloneWidgetStyle(a.FavoriteEmpty),
		FavoriteEmptyTitle: cloneWidgetStyle(a.FavoriteEmptyTitle),
		FavoriteEmptyHint:  cloneWidgetStyle(a.FavoriteEmptyHint),
		FavoriteDrop:       cloneWidgetStyle(a.FavoriteDrop),
	}
}
