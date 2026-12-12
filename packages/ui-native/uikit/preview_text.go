package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func PreviewText(c *ui.Context, value string) ui.Element { return controls.TextViewport(c, value) }
