package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type CharacterTab = patterns.CharacterTab
type CharacterChoice = patterns.CharacterChoice
type CharacterPreview = patterns.CharacterPreview
type CharacterGroup = patterns.CharacterGroup
type EmojiFavoriteOptions = patterns.FavoriteOptions
type EmojiFavoritesOptions = patterns.FavoritesOptions

func (k Kit) Characters() *patterns.Characters {
	optional := func(key string) *theme.WidgetStyle {
		if _, ok := k.widgets[key]; !ok {
			return nil
		}
		part := k.style(key)
		return &part
	}
	return patterns.NewCharacters(theme.CharactersAppearance{
		TransitionMs: k.palette().TransitionMs, EmptyLabel: k.style("settingsLabel"),
		Tabs:               k.style("emojiTabs"),
		Tab:                k.style("emojiTab"),
		TabActive:          k.style("emojiTabActive"),
		Content:            k.style("emojiContent"),
		Group:              k.style("emojiGroup"),
		GroupTitle:         k.style("emojiGroupTitle"),
		Grid:               k.style("emojiGrid"),
		Tile:               k.style("emojiTile"),
		TileHover:          optional("emojiTileHover"),
		TilePressed:        optional("emojiTilePressed"),
		AddTile:            k.style("emojiAddTile"),
		AddTileHover:       k.style("emojiAddTileHover"),
		FavoriteTile:       k.style("emojiFavoriteTile"),
		FavoriteRemove:     k.style("emojiFavoriteRemove"),
		FavoriteFrame:      k.style("emojiFavoriteFrame"),
		FavoriteGrid:       k.style("emojiFavoriteGrid"),
		FavoriteTip:        k.style("emojiFavoriteTip"),
		FavoriteEmpty:      k.style("emojiFavoriteEmpty"),
		FavoriteEmptyTitle: k.style("emojiFavoriteEmptyTitle"),
		FavoriteEmptyHint:  k.style("emojiFavoriteEmptyHint"),
		FavoriteDrop:       k.style("emojiFavoriteDrop"),
	}, "", nil)
}

func (k Kit) EmojiTabs(c *ui.Context, emojiLabel, favoritesLabel string, favorites *ui.Signal[bool], disabled func() bool, selectFavorites func(bool)) {
	selected := ui.NewSignal("emoji")
	ui.Watch(favorites.Get, func(value, _ bool) {
		if value {
			selected.Set("favorites")
		} else {
			selected.Set("emoji")
		}
	})
	k.CharacterTabs(c, []CharacterTab{{"emoji", emojiLabel}, {"favorites", favoritesLabel}}, selected, disabled,
		func(tab string) {
			if selectFavorites != nil {
				selectFavorites(tab == "favorites")
			}
		})
}

func (k Kit) EmojiGrid(c *ui.Context, label string, entries []string, disabled func() bool, selectEmoji func(string)) {
	choices := make([]CharacterChoice, len(entries))
	for i, value := range entries {
		choices[i].Value = value
	}
	ui.Dynamic(func() {
		k.CharacterGrid(c, label, choices, c.Size().Get().Width-16, disabled, selectEmoji)
	})
}

func (k Kit) TileButton(c *ui.Context, label string, width, height float32, disabled bool) ui.Element {
	style := k.style("headerButton")
	style.Padding, style.Shadows = [4]float32{}, nil
	style.Fill, style.Border = [4]uint8{}, [4]uint8{}
	style.BorderWidth, style.BorderWidths, style.Outline = 0, nil, nil
	tile := ui.ButtonBase().Label(label).FocusRing(true).Disabled(disabled).
		Style(s.Width(width), s.Height(height), s.Cursor(actionCursor(disabled)))
	return paint(tile, k.interactive(c, tile, style, false))
}

func (k Kit) CharacterPanel(c *ui.Context, viewportWidth func() float32, draw func(contentWidth func() float32)) {
	k.Characters().CharacterPanel(c, viewportWidth, draw)
}

func (k Kit) CharacterTabs(c *ui.Context, tabs []CharacterTab, active *ui.Signal[string], disabled func() bool, onSelect func(string)) {
	k.Characters().CharacterTabs(c, tabs, active, disabled, onSelect)
}

func (k Kit) CharacterTabStrip(c *ui.Context, label string, tabs []CharacterTab, active *ui.Signal[string], disabled func() bool, onSelect func(string)) controls.TabSelection {
	return k.Characters().CharacterTabStrip(c, label, tabs, active, disabled, onSelect)
}

func (k Kit) CharacterContent(c *ui.Context, width float32, draw func(float32)) {
	k.Characters().CharacterContent(c, width, draw)
}

func (k Kit) CharacterGrid(c *ui.Context, label string, entries []CharacterChoice, width float32, disabled func() bool, onSelect func(string)) {
	k.Characters().CharacterGrid(c, label, entries, width, disabled, onSelect)
}

func (k Kit) TileGrid(c *ui.Context, count, columns int, gap float32, draw func(int, float32)) {
	k.Characters().TileGrid(c, count, columns, gap, draw)
}

func (k Kit) EmojiAddTile(c *ui.Context, label string, width float32, disabled func() bool) ui.Element {
	return k.Characters().AddTile(c, label, width, disabled)
}

func (k Kit) EmojiFavoriteTile(c *ui.Context, options EmojiFavoriteOptions) {
	k.Characters().FavoriteTile(c, options)
}

func (k Kit) CharacterList(c *ui.Context, state *patterns.VirtualListState, width func() float32, groups func() []CharacterGroup, label, empty string, disabled func() bool, onSelect func(string)) {
	k.Characters().CharacterList(c, state, width, groups, label, empty, disabled, onSelect)
}

func (k Kit) EmojiFavorites(c *ui.Context, list *patterns.VirtualListState, options EmojiFavoritesOptions) {
	k.Characters().Favorites(c, list, options)
}
