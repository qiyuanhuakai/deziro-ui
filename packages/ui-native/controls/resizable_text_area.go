package controls

import "github.com/egoist/mygo/ui"

type ResizableTextAreaOptions struct {
	FieldOptions
	InitialHeight, MinHeight float32
}

type ResizableTextAreaAppearance struct {
	Wrapper   func(ui.Element)
	Field     func(ui.Element)
	GripColor *ui.Color
}

func (k Kit) ResizableTextArea(c *ui.Context, value *string, options ResizableTextAreaOptions) ui.Element {
	return ResizableTextAreaView(c, value, options, ResizableTextAreaAppearance{
		Field: func(field ui.Element) { k.paintField(c, field, options.FieldOptions) },
	})
}

// ResizableTextAreaView handles vertical dragging without changing the field's
// text. The height is local to the mounted field.
func ResizableTextAreaView(c *ui.Context, value *string, options ResizableTextAreaOptions, appearance ResizableTextAreaAppearance) ui.Element {
	minimum := options.MinHeight
	if minimum <= 0 {
		minimum = 56
	}
	wrapper := ui.Column(c).FillWidth().MinWidth(0)
	if appearance.Wrapper != nil {
		appearance.Wrapper(wrapper)
	}
	type resizeState struct {
		height, startHeight, startPointer float32
		active                            bool
	}
	resize := ui.Local(wrapper, "text-area-resize", func() resizeState {
		return resizeState{height: max(minimum, options.InitialHeight)}
	})
	height := max(minimum, resize.height)
	var edit ui.Element
	wrapper.Children(func() {
		edit = ui.TextAreaBase(c, value).Label(options.Label).Placeholder(options.Placeholder).ReadOnly(options.ReadOnly).
			Disabled(options.Disabled).Description(options.Description).Error(options.Error).
			Invalid(options.Invalid || options.Error != "").FillWidth().FocusRing(true)
		if appearance.Field != nil {
			appearance.Field(edit)
		}
		edit.Height(height)
		if options.Disabled {
			return
		}
		gripColor := c.Theme().Text.Alpha(0.55)
		if appearance.GripColor != nil {
			gripColor = *appearance.GripColor
		}
		ui.Box(c).Absolute().Bottom(1).Right(1).Size(12, 12).Role(ui.RoleNone).Cursor(ui.CursorResizeNS).
			HandleInput(func(event ui.InputEvent) bool {
				if event.Button != 0 {
					return false
				}
				// Use the field's top edge because the grip follows its bottom edge.
				pointer := height + event.Y
				switch event.Kind {
				case ui.InputPointerDown:
					resize.active, resize.startHeight, resize.startPointer = true, height, pointer
				case ui.InputPointerMove:
					if !resize.active {
						return false
					}
					resize.height = max(minimum, resize.startHeight+pointer-resize.startPointer)
				case ui.InputPointerUp:
					if !resize.active {
						return false
					}
					if event.Canceled {
						resize.height = resize.startHeight
					}
					resize.active = false
				default:
					return false
				}
				return true
			}).Draw(func(painter *ui.Painter, rect ui.Rect) {
			x, y := rect.X+rect.W-2, rect.Y+rect.H-2
			var grip ui.Path
			grip.MoveTo(x-4, y).LineTo(x, y-4)
			grip.MoveTo(x-8, y).LineTo(x, y-8)
			painter.StrokePath(&grip, 1, gripColor)
		})
	})
	return edit
}
