package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

type SearchSelectOptions = patterns.SearchSelectOptions

func (k Kit) SearchSelect(c *ui.Context, options SearchSelectOptions) ui.Element {
	return k.Inputs().SearchSelect(c, options)
}
