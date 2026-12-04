// Package controls supplies basic native widgets for a shared UI theme.
package controls

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Kit struct {
	appearance *ui.Theme
	recipes    *recipeBook
}

// NewKit resolves an explicit palette. A zero Kit uses the current context's theme.
func NewKit(tokens theme.Tokens, dark bool) Kit {
	appearance := ui.LightTheme()
	if dark {
		appearance = ui.DarkTheme()
	}
	theme.Apply(appearance, tokens)
	appearance.Focus = appearance.Accent
	return Kit{appearance: appearance}
}

func (k Kit) Theme(c *ui.Context) *ui.Theme {
	if k.appearance == nil {
		return c.Theme()
	}
	return k.appearance
}

// Scope builds a themed column, including any overlays its children open.
// Call Children to draw its contents. The surrounding palette resumes after
// the children finish. The column is transparent unless the caller paints it.
func (k Kit) Scope(c *ui.Context) ui.Element {
	return ui.Themed(c, k.appearance).Background(ui.Transparent)
}

// Capture copies the nearest resolved palette for an overlay drawn later.
func (k Kit) Capture(c *ui.Context) Kit {
	appearance := *k.Theme(c)
	return Kit{appearance: &appearance, recipes: k.recipes}
}

type ButtonOptions struct {
	Label    string
	Primary  bool
	Busy     bool
	Disabled bool
	Invalid  bool
}

func (k Kit) Button(c *ui.Context, options ButtonOptions) ui.Element {
	palette := k.Theme(c)
	disabled := options.Disabled || options.Busy
	button := ui.ButtonBase(c).Label(options.Label).Disabled(disabled).
		Height(34).PaddingX(12).Radius(palette.Radius).FocusRing(true)
	fill, text := palette.Surface, palette.Text
	if options.Primary {
		fill, text = palette.Accent, palette.AccentText
	}
	if disabled {
		text = palette.TextMuted
	} else {
		button.Cursor(ui.CursorPointer)
		if button.Pressed() {
			fill = palette.SurfacePressed
			if options.Primary {
				fill = palette.AccentPressed
			}
		} else if button.Hovered() {
			fill = palette.SurfaceHover
			if options.Primary {
				fill = palette.AccentHover
			}
		}
	}
	border, width := palette.Border, float32(1)
	if k.recipes != nil {
		component := "button"
		if options.Primary {
			component = "primaryButton"
		}
		style := k.recipes.paint(component, paint{fill, text, border}, button.Hovered(), button.Pressed(), options.Invalid, disabled)
		fill, text, border, width = style.fill, style.text, style.border, k.recipes.borderWidth
	}
	button.Background(fill).Border(width, border).Center()
	button.Children(func() { ui.Text(c, options.Label).TextColor(text).PassThrough() })
	return button
}

type FieldOptions struct {
	Label       string
	Placeholder string
	Disabled    bool
	Invalid     bool
}

func (k Kit) Field(c *ui.Context, value *string, options FieldOptions) ui.Element {
	palette := k.Theme(c)
	field := ui.TextInputBase(c, value).Label(options.Label).Placeholder(options.Placeholder).Disabled(options.Disabled).
		Height(34).PaddingX(12).Radius(palette.Radius).FocusRing(true)
	style, width := paint{palette.Surface, palette.Text, palette.Border}, float32(1)
	if k.recipes != nil {
		style = k.recipes.paint("field", style, field.Hovered(), field.Pressed(), options.Invalid, options.Disabled)
		width = k.recipes.borderWidth
	}
	return field.Background(style.fill).Border(width, style.border).TextColor(style.text)
}
