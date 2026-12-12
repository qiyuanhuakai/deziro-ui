package uikit

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type ItemCardRichText = patterns.ItemCardRichText
type HistoryRichText = ItemCardRichText

func ParseHistoryRichText(markup string) *HistoryRichText { return ParseItemCardRichText(markup) }
func ParseItemCardRichText(markup string) *ItemCardRichText {
	return patterns.ParseItemCardRichText(markup)
}
