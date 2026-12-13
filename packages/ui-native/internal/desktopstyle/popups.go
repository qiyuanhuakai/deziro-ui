// SPDX-License-Identifier: MIT

package desktopstyle

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/searchsuggestions"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) ContextMenuAppearance() theme.ContextMenuAppearance {
	return theme.ContextMenuAppearance{
		Root: theme.MenuLevelAppearance{
			Panel: k.Widget("contextMenu"), Item: k.Widget("contextMenuItem"), ActiveItem: k.Widget("contextMenuItemActive"),
		},
		Submenu: theme.MenuLevelAppearance{
			Panel: k.Widget("contextSubmenu"), Item: k.Widget("contextSubmenuItem"), ActiveItem: k.Widget("contextSubmenuItemActive"),
		},
		TransitionMs: k.tokens.TransitionMs,
	}
}

func (k Styles) AttachContextMenu(c *ui.Context, target ui.Element, open *ui.Signal[bool], actions func() []controls.ContextAction) {
	controls.AttachStyledContextMenu(c, target, open, controls.ContextMenuOptions{Appearance: k.ContextMenuAppearance}, actions)
}

func (k Styles) TagSuggestions(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options controls.SearchSuggestionsOptions) {
	searchsuggestions.StyledTags(c, anchor, open, searchsuggestions.Options(options), func() theme.TagSuggestionsAppearance {
		return theme.TagSuggestionsAppearance{
			Panel: k.widget("tagSuggestions"), Heading: k.widget("tagSuggestionHeading"), Count: k.widget("tagSuggestionCount"),
			Row: k.widget("tagSuggestionRow"), Option: k.widget("tagSuggestionOption"), ActiveOption: k.widget("tagSuggestionOptionActive"),
			Dot: k.widget("tagSuggestionDot"), Status: k.widget("tagSuggestionStatus"), Retry: k.widget("tagSuggestionRetry"),
			TransitionMs: k.tokens.TransitionMs,
		}
	})
}
