package uikit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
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
	k.cssStyles().TagSuggestions(c, anchor, open, controls.SearchSuggestionsOptions(options))
}
