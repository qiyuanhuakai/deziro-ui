package uikit

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Kit) SearchTools() *patterns.SearchTools {
	return patterns.NewSearchTools(theme.SearchToolsAppearance{TransitionMs: k.palette().TransitionMs,
		Filter:             k.style("filter"),
		FilterSelected:     k.style("filterSelected"),
		FilterAction:       k.style("filterAction"),
		SearchInput:        k.style("searchInput"),
		SearchIcon:         k.style("searchIcon"),
		SearchModes:        k.style("searchModes"),
		SearchMode:         k.style("searchMode"),
		SearchModeSelected: k.style("searchModeSelected"),
		SearchModeIcon:     k.style("searchModeIcon"),
		SearchModeLabel:    k.style("searchModeLabel"),
		SearchSpinner:      k.style("searchSpinner"),
		SearchError:        k.style("searchError"),
		SearchCount:        k.style("searchCount"),
		SearchClear:        k.style("searchClear"),
		Match:              k.style("match"),
		History:            k.style("history"),
		HistoryItem:        k.style("historyItem"),
		HistoryIcon:        k.style("historyIcon"),
		HistoryEmpty:       k.style("historyEmpty"),
		Highlight:          k.style("mark"),
	}, "", nil)
}

type SearchMode = patterns.SearchMode
type SearchOptions = patterns.SearchOptions
type FilterOption = patterns.FilterOption

func (k Kit) SearchBar(c *ui.Context, options SearchOptions) {
	k.SearchTools().SearchBar(c, options, func(n int) string { return fmt.Sprintf("找到 %d 条结果", n) })
}
func (k Kit) Filters(c *ui.Context, options []FilterOption, active *ui.Set[string], allLabel, clearLabel string) {
	k.SearchTools().Filters(c, options, active, allLabel, clearLabel)
}
func (k Kit) MatchHighlight(c *ui.Context, text, query string) {
	k.SearchTools().MatchHighlight(c, text, query)
}
func (k Kit) SearchHistory(c *ui.Context, entries []string, emptyLabel string, onSelect func(string)) {
	k.SearchTools().SearchHistory(c, entries, emptyLabel, onSelect)
}
