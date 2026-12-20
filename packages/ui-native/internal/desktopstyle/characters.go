// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) Characters() *patterns.Characters {
	if k.design != nil {
		return patterns.NewCharacters(k.charactersAppearance(), k.interfaceFont, k.desktopOpacity())
	}
	return patterns.NewCharacters(k.charactersAppearance(), "", nil)
}

func (k Styles) charactersAppearance() theme.CharactersAppearance {
	optional := func(key string) *theme.WidgetStyle {
		if _, ok := k.widgets[key]; !ok {
			return nil
		}
		part := k.widget(key)
		return &part
	}
	a := theme.CharactersAppearance{
		TransitionMs: k.tokens.TransitionMs, EmptyLabel: k.widget("settingsLabel"),
		Tabs:               k.widget("emojiTabs"),
		Tab:                k.widget("emojiTab"),
		TabActive:          k.widget("emojiTabActive"),
		Content:            k.widget("emojiContent"),
		Group:              k.widget("emojiGroup"),
		GroupTitle:         k.widget("emojiGroupTitle"),
		Grid:               k.widget("emojiGrid"),
		Tile:               k.widget("emojiTile"),
		TileHover:          optional("emojiTileHover"),
		TilePressed:        optional("emojiTilePressed"),
		AddTile:            k.widget("emojiAddTile"),
		AddTileHover:       k.widget("emojiAddTileHover"),
		FavoriteTile:       k.widget("emojiFavoriteTile"),
		FavoriteRemove:     k.widget("emojiFavoriteRemove"),
		FavoriteFrame:      k.widget("emojiFavoriteFrame"),
		FavoriteGrid:       k.widget("emojiFavoriteGrid"),
		FavoriteTip:        k.widget("emojiFavoriteTip"),
		FavoriteEmpty:      k.widget("emojiFavoriteEmpty"),
		FavoriteEmptyTitle: k.widget("emojiFavoriteEmptyTitle"),
		FavoriteEmptyHint:  k.widget("emojiFavoriteEmptyHint"),
		FavoriteDrop:       k.widget("emojiFavoriteDrop"),
	}
	if k.design != nil {
		k.design.Characters(&a)
	}
	if k.skin != nil {
		k.styleCharacters(&a)
	}
	return a
}
