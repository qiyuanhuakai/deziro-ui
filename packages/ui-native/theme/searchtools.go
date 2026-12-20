// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package theme

// SearchToolsAppearance describes search modes, filters, matches and history.
type SearchToolsAppearance struct {
	Filter             WidgetStyle
	FilterSelected     WidgetStyle
	FilterAction       WidgetStyle
	SearchInput        WidgetStyle
	SearchIcon         WidgetStyle
	SearchModes        WidgetStyle
	SearchMode         WidgetStyle
	SearchModeSelected WidgetStyle
	SearchModeIcon     WidgetStyle
	SearchModeLabel    WidgetStyle
	SearchSpinner      WidgetStyle
	SearchError        WidgetStyle
	SearchCount        WidgetStyle
	SearchClear        WidgetStyle
	Match              WidgetStyle
	History            WidgetStyle
	HistoryItem        WidgetStyle
	HistoryIcon        WidgetStyle
	HistoryEmpty       WidgetStyle
	Highlight          WidgetStyle
	TransitionMs       int
}
