// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/cardappearance"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/searchtoolsappearance"
)

// SearchTools returns independent styles for search modes, filters, matches and history.
func SearchTools(id, mode string) theme.SearchToolsAppearance {
	a := skinAppearance(id, mode)
	return a.SearchTools()
}

func authoredSearchTools(id, mode string) theme.SearchToolsAppearance {
	catalog := searchtoolsappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	a := catalog[id][mode]
	return theme.SearchToolsAppearance{TransitionMs: a.TransitionMs,
		Highlight:          cloneWidgetStyle(cardappearance.Catalog()[id][mode].Highlight),
		Filter:             cloneWidgetStyle(a.Filter),
		FilterSelected:     cloneWidgetStyle(a.FilterSelected),
		FilterAction:       cloneWidgetStyle(a.FilterAction),
		SearchInput:        cloneWidgetStyle(a.SearchInput),
		SearchIcon:         cloneWidgetStyle(a.SearchIcon),
		SearchModes:        cloneWidgetStyle(a.SearchModes),
		SearchMode:         cloneWidgetStyle(a.SearchMode),
		SearchModeSelected: cloneWidgetStyle(a.SearchModeSelected),
		SearchModeIcon:     cloneWidgetStyle(a.SearchModeIcon),
		SearchModeLabel:    cloneWidgetStyle(a.SearchModeLabel),
		SearchSpinner:      cloneWidgetStyle(a.SearchSpinner),
		SearchError:        cloneWidgetStyle(a.SearchError),
		SearchCount:        cloneWidgetStyle(a.SearchCount),
		SearchClear:        cloneWidgetStyle(a.SearchClear),
		Match:              cloneWidgetStyle(a.Match),
		History:            cloneWidgetStyle(a.History),
		HistoryItem:        cloneWidgetStyle(a.HistoryItem),
		HistoryIcon:        cloneWidgetStyle(a.HistoryIcon),
		HistoryEmpty:       cloneWidgetStyle(a.HistoryEmpty),
	}
}
