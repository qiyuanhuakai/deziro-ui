package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WheelHotZone observes wheel input over its content and lets the native
// scroller continue processing it. A child with a custom input handler
// receives its own wheel events directly.
func WheelHotZone(_ *ui.Context, onWheel func(ui.ScrollEvent), children func()) ui.Element {
	region := ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip))
	if onWheel != nil {
		region.OnScroll(func(event ui.ScrollEvent) bool {
			onWheel(event)
			return false
		})
	}
	return region.Children(children)
}

type PreviewResizeDirection string

const (
	ResizeNorth     PreviewResizeDirection = "North"
	ResizeNorthEast PreviewResizeDirection = "NorthEast"
	ResizeEast      PreviewResizeDirection = "East"
	ResizeSouthEast PreviewResizeDirection = "SouthEast"
	ResizeSouth     PreviewResizeDirection = "South"
	ResizeSouthWest PreviewResizeDirection = "SouthWest"
	ResizeWest      PreviewResizeDirection = "West"
	ResizeNorthWest PreviewResizeDirection = "NorthWest"
)

// PreviewResizeHandles adds invisible pointer regions to the current panel.
// The caller starts its own resize operation when a region is pressed.
func PreviewResizeHandles(_ *ui.Context, label string, onResize func(PreviewResizeDirection)) {
	if onResize == nil {
		return
	}
	add := func(direction PreviewResizeDirection, cursor style.CursorShape, placement ...style.Attr) {
		ui.Box().Style(style.Position(style.Absolute), style.Cursor(cursor)).Style(placement...).
			Tooltip(label).Role(ui.RoleNone).OnPointer(func(event ui.PointerEvent) {
			if event.Kind == ui.PointerPress && event.Button == 0 {
				onResize(direction)
			}
		})
	}
	add(ResizeNorth, style.CursorResizeN, style.Top(0), style.Left(10), style.Right(10), style.Height(6))
	add(ResizeEast, style.CursorResizeE, style.Right(0), style.Top(10), style.Bottom(10), style.Width(6))
	add(ResizeSouth, style.CursorResizeS, style.Bottom(0), style.Left(10), style.Right(10), style.Height(6))
	add(ResizeWest, style.CursorResizeW, style.Left(0), style.Top(10), style.Bottom(10), style.Width(6))
	corner := style.Of(style.Width(10), style.Height(10))
	add(ResizeNorthEast, style.CursorResizeNESW, style.Top(0), style.Right(0), corner)
	add(ResizeSouthEast, style.CursorResizeNWSE, style.Bottom(0), style.Right(0), corner)
	add(ResizeSouthWest, style.CursorResizeNESW, style.Bottom(0), style.Left(0), corner)
	add(ResizeNorthWest, style.CursorResizeNWSE, style.Top(0), style.Left(0), corner)
}
