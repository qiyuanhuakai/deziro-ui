// Package controls supplies basic native widgets for a shared UI theme.
package controls

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Kit struct {
	appearance        *ui.Theme
	interfaceFont     string
	monospaceFont     string
	monospaceOverride string
	recipes           *recipeBook
	opaqueOverlays    bool
	compact           bool
	surfaceOpacity    int
	hasSurfaceOpacity bool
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
	appearance := k.appearance
	if appearance == nil {
		appearance = c.Theme()
	}
	if k.interfaceFont == "" {
		return appearance
	}
	fontTheme := *appearance
	fontTheme.Font = k.interfaceFont
	return &fontTheme
}

// WithInterfaceFont applies a host-selected font to this kit's UI labels.
func (k Kit) WithInterfaceFont(family string) Kit {
	k.interfaceFont = strings.TrimSpace(family)
	return k
}

// WithMonospaceFont applies a host-selected font to this kit's monospace controls.
func (k Kit) WithMonospaceFont(family string) Kit {
	k.monospaceOverride = strings.TrimSpace(family)
	return k
}

// MonospaceFont returns the resolved family stack for code and fixed-width text.
func (k Kit) MonospaceFont() string {
	if k.monospaceOverride != "" {
		return k.monospaceOverride
	}
	if k.monospaceFont != "" {
		return k.monospaceFont
	}
	return "monospace"
}

// WithCompactControls applies the compact size to buttons and fields in this Kit.
func (k Kit) WithCompactControls() Kit {
	k.compact = true
	return k
}

// WithSurfaceOpacity adjusts surfaces whose recipes opt in to host opacity.
func (k Kit) WithSurfaceOpacity(percent int) Kit {
	k.surfaceOpacity = min(100, max(0, percent))
	k.hasSurfaceOpacity = true
	return k
}

func (k Kit) controlDimensions() (height, padding float32) {
	height, padding = 34, 12
	if k.recipes != nil {
		height, padding = k.recipes.controlHeight, k.recipes.controlPadding
	}
	if k.compact {
		height, padding = height*5/6, padding*2/3
	}
	return height, padding
}

// Scope builds a themed column, including any overlays its children open.
// Call Children to draw its contents. The surrounding palette resumes after
// the children finish. The column is transparent unless the caller paints it.
func (k Kit) Scope(c *ui.Context) ui.Element {
	if k.interfaceFont != "" {
		return ui.Themed(c, k.Theme(c)).Background(ui.Transparent)
	}
	return ui.Themed(c, k.appearance).Background(ui.Transparent)
}

// Capture copies the nearest resolved palette for an overlay drawn later.
func (k Kit) Capture(c *ui.Context) Kit {
	appearance := *k.Theme(c)
	k.appearance = &appearance
	return k
}

type ButtonOptions struct {
	Label    string
	Primary  bool
	Busy     bool
	Disabled bool
	Invalid  bool
}

func (k Kit) Button(c *ui.Context, options ButtonOptions) ui.Element {
	disabled := options.Disabled || options.Busy
	return k.styleButton(c, ui.ButtonBase(c), options, disabled)
}

func (k Kit) styleButton(c *ui.Context, button ui.Element, options ButtonOptions, disabled bool) ui.Element {
	return k.styleButtonPart(c, button, options, disabled, false)
}

func (k Kit) styleButtonPart(c *ui.Context, button ui.Element, options ButtonOptions, disabled, tab bool) ui.Element {
	palette := k.Theme(c)
	component := "button"
	if options.Primary {
		component = "primaryButton"
	}
	height, padding := k.controlDimensions()
	if tab && k.recipes != nil {
		if k.recipes.components["tab"] != nil {
			component = "tab"
		}
		if k.recipes.tabHeight > 0 {
			height = k.recipes.tabHeight
			if k.compact {
				height *= 5.0 / 6
			}
		}
	}
	button.Label(options.Label).Disabled(disabled).
		Height(height).PaddingX(padding).Radius(k.componentRadius(component, palette.Radius)).FocusRing(true)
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
	style := paint{fill: fill, text: text, border: border}
	if k.recipes != nil {
		style = k.recipes.paint(component, style, controlState{
			selected: component == "tab" && options.Primary, hovered: button.Hovered(), pressed: button.Pressed(),
			invalid: options.Invalid, disabled: disabled,
		})
		width = k.recipes.borderWidth
		if tab {
			width = k.recipes.tabBorderWidth
		}
		if component == "tab" && k.hasSurfaceOpacity && k.recipes.tabSurfaceOpacityReference > 0 && style.gradient == nil {
			role := k.recipes.components["tab"]["default"].Fill
			if style.fillRole == role {
				reference := k.recipes.tabSurfaceOpacityReference
				style.fill.A = uint8(min(255, (int(style.fill.A)*k.surfaceOpacity+reference/2)/reference))
			}
		}
	}
	style.applyDecoration(button, k.recipes).Border(width, style.border).Center()
	button.Children(func() {
		label := ui.Text(c, options.Label).TextColor(style.text).PassThrough()
		if tab && palette.Font != "" {
			label.Font(palette.Font)
		}
	})
	return button
}

type FieldOptions struct {
	Label       string
	Placeholder string
	Description string
	Error       string
	Disabled    bool
	ReadOnly    bool
	Invalid     bool
	Monospace   bool
}

func (k Kit) Field(c *ui.Context, value *string, options FieldOptions) ui.Element {
	field := ui.TextInputBase(c, value).Label(options.Label).Placeholder(options.Placeholder).Disabled(options.Disabled).
		ReadOnly(options.ReadOnly).Description(options.Description).Error(options.Error).Invalid(options.Invalid || options.Error != "")
	if options.Monospace {
		field.Font(k.MonospaceFont())
	}
	return k.paintField(c, field, options)
}

func (k Kit) paintField(c *ui.Context, field ui.Element, options FieldOptions) ui.Element {
	palette := k.Theme(c)
	height, padding := k.controlDimensions()
	invalid := options.Invalid || options.Error != ""
	field.Height(height).PaddingX(padding).Radius(k.componentRadius("field", palette.Radius)).FocusRing(true)
	style, width := paint{fill: palette.Surface, text: palette.Text, border: palette.Border}, float32(1)
	if k.recipes != nil {
		style = k.recipes.paint("field", style, controlState{
			hovered: field.Hovered(), pressed: field.Pressed(), invalid: invalid, disabled: options.Disabled,
		})
		width = k.recipes.borderWidth
	}
	return style.applyDecoration(field, k.recipes).Border(width, style.border).TextColor(style.text)
}
