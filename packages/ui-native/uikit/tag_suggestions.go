package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/searchsuggestions"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type TagSuggestionsOptions struct {
	Label    string
	Status   func() string
	Retry    func() string
	Names    func() []string
	Active   *ui.Signal[string]
	Color    func(string) s.Color
	OnSelect func(string)
	OnRetry  func()
	OnList   func(*ui.ListElement[string, string])
	OnPanel  func(ui.Element)
}

// TagSuggestions draws the searchable tag list anchored to the clipboard search field.
func (k Kit) TagSuggestions(c *ui.Context, anchor ui.Element, open *ui.Signal[bool], options TagSuggestionsOptions) {
	searchsuggestions.StyledTags(c, anchor, open, searchsuggestions.Options(options), func() theme.TagSuggestionsAppearance {
		return theme.TagSuggestionsAppearance{
			Panel: k.style("tagSuggestions"), Heading: k.style("tagSuggestionHeading"), Count: k.style("tagSuggestionCount"),
			Row: k.style("tagSuggestionRow"), Option: k.style("tagSuggestionOption"), ActiveOption: k.style("tagSuggestionOptionActive"),
			Dot: k.style("tagSuggestionDot"), Status: k.style("tagSuggestionStatus"), Retry: k.style("tagSuggestionRetry"),
			TransitionMs: k.palette().TransitionMs,
		}
	})
}
