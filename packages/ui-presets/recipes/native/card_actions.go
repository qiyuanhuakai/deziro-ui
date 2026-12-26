// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/cardactionsappearance"
)

// CardActions returns owned toolbar appearance for the two layouts of a
// built-in theme. The default theme and mode are Mica and light.
func CardActions(id, mode string) theme.CardActionsAppearance {
	a := skinAppearance(id, mode)
	return a.CardActions()
}

func authoredCardActions(id, mode string) theme.CardActionsAppearance {
	catalog := cardactionsappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	card := catalog[id][mode]
	button := func(normal, hover, pressed theme.WidgetStyle) theme.CardActionButtonAppearance {
		return theme.CardActionButtonAppearance{
			Normal: cloneWidgetStyle(normal), Hover: cloneWidgetStyle(hover), Pressed: cloneWidgetStyle(pressed),
		}
	}
	return theme.CardActionsAppearance{
		Ordinary: theme.CardActionToolbarAppearance{
			Toolbar: cloneWidgetStyle(card.HistoryActions), Icon: cloneWidgetStyle(card.HistoryActionIcon),
			Action:   button(card.HistoryAction, card.HistoryActionHover, card.HistoryActionPressed),
			Selected: button(card.HistoryActionActive, card.HistoryActionActiveHover, card.HistoryActionActivePressed),
		},
		Compact: theme.CardActionToolbarAppearance{
			Toolbar: cloneWidgetStyle(card.HistoryActionsCompact), Icon: cloneWidgetStyle(card.HistoryActionCompactIcon),
			Action:   button(card.HistoryActionCompact, card.HistoryActionCompactHover, card.HistoryActionCompactPressed),
			Selected: button(card.HistoryActionCompactActive, card.HistoryActionCompactActiveHover, card.HistoryActionCompactActivePressed),
		},
		CompactAnchor: cloneWidgetStyle(card.HistoryActionsCompactAnchor), TransitionMs: card.TransitionMs,
	}
}
