package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ResizableTextAreaOptions struct {
	FieldOptions
	InitialHeight, MinHeight float32
}

type ResizableTextAreaAppearance struct {
	Wrapper   func(ui.Element)
	Field     func(ui.Element)
	Input     func(*ui.TextAreaElement)
	GripColor *style.Color
}

func (k Kit) ResizableTextArea(c *ui.Context, value *ui.Signal[string], options ResizableTextAreaOptions) ui.Element {
	k = k.inherit(c)
	return ResizableTextAreaView(c, value, options, ResizableTextAreaAppearance{
		Field: func(field ui.Element) { k.paintField(c, field, options.FieldOptions) },
	})
}

// ResizableTextAreaView handles vertical dragging without changing the field's
// text. The height is local to the mounted field.
func ResizableTextAreaView(_ *ui.Context, value *ui.Signal[string], options ResizableTextAreaOptions, appearance ResizableTextAreaAppearance) ui.Element {
	minimum := options.MinHeight
	if minimum <= 0 {
		minimum = 56
	}
	wrapper := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	if appearance.Wrapper != nil {
		appearance.Wrapper(wrapper)
	}
	height := ui.NewSignal(max(minimum, options.InitialHeight))
	var edit ui.Element
	wrapper.Children(func() {
		input := ui.TextAreaBase(value).Placeholder(options.Placeholder).ReadOnly(options.ReadOnly)
		edit = input.Element.Label(options.Label).
			Disabled(options.Disabled).Description(options.Description).Error(options.Error).
			Invalid(options.Invalid || options.Error != "").Style(style.Width(style.Fill)).FocusRing(true)
		if appearance.Field != nil {
			appearance.Field(edit)
		}
		edit.Style(style.Height(height))
		if appearance.Input != nil {
			appearance.Input(input)
		}
		if options.Disabled {
			return
		}
		var startHeight, startPointer float32
		resizing := false
		ui.Box().Style(style.Position(style.Absolute), style.Bottom(1), style.Right(1),
			style.Width(12), style.Height(12), style.Cursor(style.CursorResizeNS)).
			Role(ui.RoleNone).KeepFocus().OnPointer(func(event ui.PointerEvent) {
			if event.Button != 0 {
				return
			}
			switch event.Kind {
			case ui.PointerPress:
				resizing, startHeight, startPointer = true, height.Peek(), event.Window.Y
			case ui.PointerMove:
				if resizing {
					height.Set(max(minimum, startHeight+event.Window.Y-startPointer))
				}
			case ui.PointerCancel:
				if resizing {
					height.Set(startHeight)
				}
				resizing = false
			case ui.PointerRelease:
				resizing = false
			}
		}).Draw(func(painter *ui.Painter, rect ui.Rect) {
			gripColor := painter.Theme().Text.Alpha(0.55)
			if appearance.GripColor != nil {
				gripColor = *appearance.GripColor
			}
			x, y := rect.X+rect.W-2, rect.Y+rect.H-2
			var grip ui.Path
			grip.MoveTo(x-4, y).LineTo(x, y-4)
			grip.MoveTo(x-8, y).LineTo(x, y-8)
			painter.StrokePath(&grip, 1, gripColor)
		})
	})
	return edit
}
