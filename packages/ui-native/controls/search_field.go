package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SearchFieldOptions struct {
	Label       string
	Placeholder string
	Focus       *ui.Signal[bool]
	OnEdit      func(composing bool)
	OnKey       func(ui.TextKey) bool
	OnFocus     func(bool)
	Popup       func(anchor ui.Element)
}

type SearchFieldAppearance struct {
	Frame func(ui.Element)
	Input func(ui.Element)
	Icon  func()
}

var searchGlyph = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="10" cy="10" r="6"/><path d="m15 15 5 5"/></svg>`))

// SearchField binds a single-line search input to caller-owned text and focus.
// The edit callback reports both text changes and IME composition transitions.
// Popup receives the input as its anchor within the current theme scope.
func SearchField(value *ui.Signal[string], options SearchFieldOptions, appearance SearchFieldAppearance) *ui.TextInputElement {
	frame := ui.Box()
	if appearance.Frame != nil {
		appearance.Frame(frame)
	}
	var input *ui.TextInputElement
	frame.Children(func() {
		input = ui.TextInputBase(value).Placeholder(options.Placeholder)
		field := input.Element.Label(options.Label).Style(style.Width(style.Percent(100)), style.Height(style.Percent(100)))
		if appearance.Input != nil {
			appearance.Input(field)
		}
		if options.OnKey != nil {
			input.OnTextKey(options.OnKey)
		}
		if options.OnFocus != nil {
			input.OnFocus(options.OnFocus)
		}
		if options.Focus != nil {
			ui.Watch(options.Focus.Get, func(requested, _ bool) {
				if requested {
					input.Focus()
					options.Focus.Set(false)
				}
			})
		}
		if options.OnEdit != nil {
			type edit struct {
				text      string
				composing bool
			}
			ui.Watch(func() edit { return edit{value.Get(), input.Composing()} },
				func(next, _ edit) { options.OnEdit(next.composing) })
		}
		if appearance.Icon != nil {
			appearance.Icon()
		}
		if options.Popup != nil {
			options.Popup(field)
		}
	})
	return input
}

// SearchField uses the current recipe's field dimensions and interaction paint.
func (k Kit) SearchField(c *ui.Context, value *ui.Signal[string], options SearchFieldOptions) *ui.TextInputElement {
	k = k.inherit(c)
	height, padding := k.controlDimensions()
	iconSize := min(16, height*.55)
	return SearchField(value, options, SearchFieldAppearance{
		Frame: func(box ui.Element) {
			// The returned handle styles the editor. Its icon is positioned against
			// this outer frame, which must also stretch inside centered columns.
			box.Style(style.MinWidth(0), style.Width(style.Fill), style.Height(func() float32 { return k.controlHeight(c, height) }))
		},
		Input: func(input ui.Element) {
			k.paintField(c, input, FieldOptions{}).Style(style.PaddingLeft(padding + iconSize + 6))
		},
		Icon: func() {
			ui.Icon(searchGlyph).PassThrough(true).Style(style.Position(style.Absolute), style.Left(padding),
				style.Top(func() float32 { return (k.controlHeight(c, height) - iconSize) / 2 }), style.Width(iconSize), style.Height(iconSize),
				style.TextColor(func() style.Color { return k.styleTheme(c).TextMuted }))
		},
	})
}
