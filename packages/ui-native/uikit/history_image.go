package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type HistoryImageOptions = patterns.CardImageOptions

func (k Kit) HistoryImage(c *ui.Context, o HistoryImageOptions) {
	k.Cards().CardImage(c, o)
}
