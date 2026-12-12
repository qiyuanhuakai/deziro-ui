package uikit

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func WheelHotZone(c *ui.Context, onWheel func(ui.ScrollEvent), children func()) ui.Element {
	return controls.WheelHotZone(c, onWheel, children)
}

type PreviewResizeDirection = controls.ResizeDirection

const (
	ResizeNorth     = controls.ResizeNorth
	ResizeNorthEast = controls.ResizeNorthEast
	ResizeEast      = controls.ResizeEast
	ResizeSouthEast = controls.ResizeSouthEast
	ResizeSouth     = controls.ResizeSouth
	ResizeSouthWest = controls.ResizeSouthWest
	ResizeWest      = controls.ResizeWest
	ResizeNorthWest = controls.ResizeNorthWest
)

func PreviewResizeHandles(c *ui.Context, label string, onResize func(PreviewResizeDirection)) {
	controls.ResizeHandles(c, label, onResize)
}
