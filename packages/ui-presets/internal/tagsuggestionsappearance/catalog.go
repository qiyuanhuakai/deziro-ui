// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package tagsuggestionsappearance

import (
	_ "embed"
	"encoding/json"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

//go:embed appearance.json
var compiled []byte

var catalog = decode()

type Suggestions struct {
	TagSuggestions, TagSuggestionHeading, TagSuggestionCount, TagSuggestionRow theme.WidgetStyle
	TagSuggestionOption, TagSuggestionOptionActive, TagSuggestionDot           theme.WidgetStyle
	TagSuggestionStatus, TagSuggestionRetry                                    theme.WidgetStyle
	TransitionMs                                                               int
}

func decode() map[string]map[string]Suggestions {
	var result map[string]map[string]Suggestions
	if err := json.Unmarshal(compiled, &result); err != nil {
		panic(err)
	}
	return result
}

// Catalog returns the shared, read-only tag suggestions catalog.
func Catalog() map[string]map[string]Suggestions { return catalog }
