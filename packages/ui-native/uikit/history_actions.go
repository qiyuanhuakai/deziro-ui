package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/csscompat"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// WithCardActionTheme uses the scoped button recipes on history card actions.
// The card and toolbars keep their catalog geometry. An optional keyboardFocus
// exposes the selected compact card's actions while its viewport holds focus.
func (k Kit) WithCardActionTheme(recipe controls.Kit, keyboardFocus func() bool) Kit {
	k.cardActionTheme, k.cardActionRecipe, k.cardActionFocus = &recipe, nil, keyboardFocus
	return k
}

// WithCardActionAppearance uses the scoped authored toolbar inside the
// compatibility card shell.
func (k Kit) WithCardActionAppearance(recipe theme.CardActionsAppearance, keyboardFocus func() bool) Kit {
	k.cardActionTheme, k.cardActionRecipe, k.cardActionFocus = nil, &recipe, keyboardFocus
	return k
}

// HistoryCardActions draws inline or compact card actions using the matching theme styles.
func (k Kit) HistoryCardActions(c *ui.Context, actions []HeaderAction, compact bool) ui.Element {
	return k.ItemCardActions(c, actions, compact)
}

func (k Kit) ItemCardActions(c *ui.Context, actions []HeaderAction, compact bool) ui.Element {
	return k.inlineCardActions(c, legacyCardActions(actions), compact)
}

func legacyCardActions(actions []HeaderAction) []patterns.ToolbarAction {
	items := make([]patterns.ToolbarAction, len(actions))
	for i, a := range actions {
		items[i] = toolbarAction(a)
	}
	return items
}

func (k Kit) inlineCardActions(c *ui.Context, actions []patterns.ToolbarAction, compact bool) ui.Element {
	if k.cardActionRecipe != nil {
		return patterns.StyledCardActions(c, patterns.CardToolbarActions(actions), *k.cardActionRecipe, compact, k.interfaceFont)
	}
	return k.actionStyles().InlineCardActions(c, actions, compact)
}

func (k Kit) actionStyles() csscompat.Styles {
	styles := k.cssStyles()
	if k.cardActionTheme != nil {
		return styles.WithCardActionTheme(*k.cardActionTheme, k.cardActionFocus)
	}
	return styles
}
