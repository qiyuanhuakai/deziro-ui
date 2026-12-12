package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type ItemStatusTone = patterns.ItemStatusTone

const (
	ItemStatusNeutral  = patterns.ItemStatusNeutral
	ItemStatusPositive = patterns.ItemStatusPositive
	ItemStatusPending  = patterns.ItemStatusPending
	ItemStatusNegative = patterns.ItemStatusNegative
)

type ItemCardTextDetailsOptions = patterns.ItemCardTextDetailsOptions

func (k Kit) ItemCardStatus(c *ui.Context, label string, tone ItemStatusTone) {
	k.Cards().ItemCardStatus(c, label, tone)
}
func (k Kit) ItemCardTextDetails(c *ui.Context, options ItemCardTextDetailsOptions) {
	k.Cards().ItemCardTextDetails(c, options)
}
