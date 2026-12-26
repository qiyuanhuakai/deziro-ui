// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/tagsuggestionsappearance"
)

// TagSuggestions returns owned popup appearance for a built-in theme and
// mode. The default theme and mode are Mica and light.
func TagSuggestions(id, mode string) theme.TagSuggestionsAppearance {
	a := skinAppearance(id, mode)
	return a.TagSuggestions()
}

func authoredTagSuggestions(id, mode string) theme.TagSuggestionsAppearance {
	catalog := tagsuggestionsappearance.Catalog()
	id, mode = builtinMode(catalog, id, mode)
	popup := catalog[id][mode]
	return theme.TagSuggestionsAppearance{
		Panel: cloneWidgetStyle(popup.TagSuggestions), Heading: cloneWidgetStyle(popup.TagSuggestionHeading),
		Count: cloneWidgetStyle(popup.TagSuggestionCount), Row: cloneWidgetStyle(popup.TagSuggestionRow),
		Option: cloneWidgetStyle(popup.TagSuggestionOption), ActiveOption: cloneWidgetStyle(popup.TagSuggestionOptionActive),
		Dot: cloneWidgetStyle(popup.TagSuggestionDot), Status: cloneWidgetStyle(popup.TagSuggestionStatus),
		Retry: cloneWidgetStyle(popup.TagSuggestionRetry), TransitionMs: popup.TransitionMs,
	}
}
