// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/searchsuggestions"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) ContextMenuAppearance() theme.ContextMenuAppearance {
	return k.contextMenu(false)
}

func (k Styles) contextMenu(reduceTransparency bool) theme.ContextMenuAppearance {
	if k.design != nil {
		look := k.design.Menu(k.tokens.TransitionMs)
		k.glaze(&look.Root.Panel)
		look.Root.Panel = k.recipe.DesktopOverlay("menu", look.Root.Panel, reduceTransparency)
		k.glaze(&look.Submenu.Panel)
		look.Submenu.Panel = k.recipe.DesktopOverlay("menu", look.Submenu.Panel, reduceTransparency)
		return look
	}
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
	options := controls.ContextMenuOptions{Appearance: k.ContextMenuAppearance}
	if k.design != nil {
		options.InterfaceFont, options.SurfaceOpacity = k.interfaceFont, k.desktopOpacity()
		options.Appearance = func() theme.ContextMenuAppearance {
			return k.contextMenu(c.Preferences().ReduceTransparency)
		}
	}
	controls.AttachStyledContextMenu(c, target, open, options, actions)
}

func (k Styles) TagSuggestions(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options controls.SearchSuggestionsOptions) {
	if k.design != nil {
		controls.StyledTagSuggestions(c, anchor, open, options, controls.TagSuggestionsStyle{
			Appearance: func() theme.TagSuggestionsAppearance {
				return k.suggestions(c.Preferences().ReduceTransparency)
			},
			InterfaceFont: k.interfaceFont, SurfaceOpacity: k.desktopOpacity(),
		})
		return
	}
	searchsuggestions.StyledTags(c, anchor, open, searchsuggestions.Options(options), k.tagSuggestionsAppearance)
}

func (k Styles) tagSuggestionsAppearance() theme.TagSuggestionsAppearance {
	return k.suggestions(false)
}

func (k Styles) suggestions(reduceTransparency bool) theme.TagSuggestionsAppearance {
	if k.design != nil {
		look := k.design.Suggestions(k.tokens.TransitionMs)
		k.glaze(&look.Panel)
		look.Panel = k.recipe.DesktopOverlay("menu", look.Panel, reduceTransparency)
		return look
	}
	return theme.TagSuggestionsAppearance{
		Panel: k.widget("tagSuggestions"), Heading: k.widget("tagSuggestionHeading"), Count: k.widget("tagSuggestionCount"),
		Row: k.widget("tagSuggestionRow"), Option: k.widget("tagSuggestionOption"), ActiveOption: k.widget("tagSuggestionOptionActive"),
		Dot: k.widget("tagSuggestionDot"), Status: k.widget("tagSuggestionStatus"), Retry: k.widget("tagSuggestionRetry"),
		TransitionMs: k.tokens.TransitionMs,
	}
}
