// Package controls supplies basic native widgets for a shared UI theme.
package controls

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Kit struct {
	live              *ui.Memo[*ui.Theme]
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

// Theme returns the host window palette. Scope preserves the full typeface
// stack for a component subtree, including its overlays.
func (k Kit) Theme(c *ui.Context) *ui.Theme {
	return k.inherit(c).resolved().resolveTheme(c, true)
}

// styleTheme is for style attributes only. A raw MyGo Themed may change
// colors without invalidating layout bindings. Keep palette references in
// retained paint so this follows the element and its popup at draw time.
// Explicit kits and the public Theme method still return concrete colors.
func (k Kit) styleTheme(c *ui.Context) *ui.Theme {
	t := k.Theme(c)
	if k.appearance != nil || k.recipes != nil {
		return t
	}
	p := style.Palette
	return &ui.Theme{
		Radius: t.Radius, Background: p.Background,
		Surface: p.Surface, SurfaceHover: p.SurfaceHover, SurfacePressed: p.SurfacePressed,
		Accent: p.Accent, AccentText: p.AccentText, AccentHover: p.AccentHover, AccentPressed: p.AccentPressed,
		Text: p.Text, TextMuted: p.TextMuted, Border: p.Border,
		Focus: p.Focus, Selection: p.Selection, Danger: p.Danger,
	}
}

func (k Kit) resolveTheme(c *ui.Context, window bool) *ui.Theme {
	appearance := k.appearance
	if appearance == nil {
		appearance = c.Theme()
	}
	if k.recipes != nil {
		preferences := c.Preferences()
		if k.recipes.desktopID == "liquid-glass" && k.hasSurfaceOpacity && !k.opaqueOverlays && !preferences.HighContrast {
			// The host applies its opacity once to the window tint, independently
			// of the opaque fallback used by a non-composited window.
			window := *appearance
			window.Background = k.recipes.colors["windowTint"]
			window.Background.A = 255
			appearance = &window
		}
		if preferences.HighContrast {
			appearance = contrastPalette(appearance)
		}
		if preferences.TextScale > 0 && preferences.TextScale != 1 {
			appearance = appearance.WithPreferences(ui.Preferences{TextScale: preferences.TextScale})
		}
	}
	font := k.interfaceFont
	if font == "" && window && k.recipes != nil {
		font = k.recipes.windowFont
	}
	if font == "" || font == appearance.Font {
		return appearance
	}
	fontTheme := *appearance
	fontTheme.Font = font
	return &fontTheme
}

func contrastPalette(theme *ui.Theme) *ui.Theme {
	palette := *theme
	background, text := style.Hex("#ffffff"), style.Hex("#000000")
	if theme.Dark {
		background, text = text, background
	}
	palette.Background, palette.Surface = background, background
	palette.SurfaceHover, palette.SurfacePressed = background, background
	palette.Text, palette.TextMuted, palette.Border, palette.Focus = text, text, text, text
	palette.Accent, palette.AccentHover, palette.AccentPressed, palette.AccentText = text, text, text, background
	palette.Selection = text
	palette.MenuHighlight, palette.MenuHighlightText = text, background
	return &palette
}

// LetterSpacing is the authored tracking for this scope's interface text.
func (k Kit) LetterSpacing() float32 {
	if k.recipes != nil {
		return k.recipes.letterSpacing
	}
	return 0
}

func (k Kit) textStyle(component string) style.Attr {
	spacing := style.LetterSpacing(k.LetterSpacing())
	if k.recipes != nil {
		if typography := k.recipes.components[component]["default"].Typography; typography != nil {
			return style.Of(spacing, style.FontWeight(style.Weight(typography.Weight)), style.LineHeight(typography.LineHeight))
		}
	}
	return spacing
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

// controlHeight preserves authored density at the standard text size.
// Accommodate an enlarged line in-place when accessibility settings change.
func (k Kit) controlHeight(c *ui.Context, base float32) float32 {
	if c.Preferences().TextScale <= 1 {
		return base
	}
	size := k.Theme(c).FontSize
	inset := float32(4)
	if k.compact {
		// Preserve the compact row's tighter vertical rhythm while still
		// reserving a full line of enlarged text and room for its border.
		inset = min(2, size/10)
	}
	return max(base, size*1.4+2*inset)
}

type ButtonOptions struct {
	Label       string
	Primary     bool
	Busy        bool
	Disabled    bool
	Invalid     bool
	selected    bool
	visualLabel func() string
}

func (k Kit) Button(c *ui.Context, options ButtonOptions) ui.Element {
	disabled := options.Disabled || options.Busy
	return k.styleButton(c, ui.ButtonBase().Busy(options.Busy).Invalid(options.Invalid), options, disabled)
}

func (k Kit) styleButton(c *ui.Context, button ui.Element, options ButtonOptions, disabled bool) ui.Element {
	return k.styleButtonPart(c, button, options, disabled, false, nil)
}

func (k Kit) styleButtonPart(c *ui.Context, button ui.Element, options ButtonOptions, disabled, tab bool, active func() bool) ui.Element {
	return k.paintButtonPart(c, button.Disabled(disabled), options, tab, active)
}

// PaintCommand styles an existing command without replacing a live Disabled
// binding, key, focus request or handlers supplied by a composite control.
func (k Kit) PaintCommand(c *ui.Context, button ui.Element, options CommandOptions) ui.Element {
	if options.Disabled {
		button.Disabled(true)
	}
	return k.paintButtonPart(c, button, ButtonOptions{
		Label: options.Label, Primary: options.Primary, selected: options.Selected,
	}, false, nil)
}

func (k Kit) paintButtonPart(c *ui.Context, button ui.Element, options ButtonOptions, tab bool, active func() bool) ui.Element {
	k = k.inherit(c)
	height, padding := k.controlDimensions()
	if tab && k.recipes != nil {
		if k.recipes.tabHeight > 0 {
			height = k.recipes.tabHeight
			if k.compact {
				height *= 5.0 / 6
			}
		}
	}
	componentFor := func(primary bool) string {
		if tab && k.recipes != nil && k.recipes.components["tab"] != nil {
			return "tab"
		}
		if primary {
			return "primaryButton"
		}
		return "button"
	}
	component := componentFor(options.Primary)
	// MyGo normally dims the whole disabled subtree. An explicit disabled
	// paint already makes that distinction and must keep its authored ink.
	if k.recipes != nil && !tab {
		off := k.recipes.components[component]["disabled"]
		if off.Fill != "" || off.Text != "" || off.Gradient != nil {
			button.DimDisabled(false)
		}
	}
	button.Label(options.Label).FocusRing(true).
		Style(style.Height(func() float32 { return k.controlHeight(c, height) }), style.PaddingX(padding), style.Align(style.Center), style.Justify(style.Center),
			style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)),
			style.Dynamic(func() style.Attr {
				k := k.resolved()
				palette := k.styleTheme(c)
				contrast := k.recipes != nil && c.Preferences().HighContrast
				primary := options.Primary || active != nil && active()
				component := componentFor(primary)
				state := controlState{selected: options.selected || component == "tab" && primary, invalid: options.Invalid}
				return style.Of(style.Radius(k.componentRadius(component, palette.Radius)),
					interactivePaint(state, func(state controlState) style.Attr {
						return k.buttonPaint(palette, component, primary, tab, contrast, state)
					}))
			}))
	button.Children(func() {
		label := ui.Text(func() string {
			if options.visualLabel != nil {
				return options.visualLabel()
			}
			return options.Label
		}).Style(k.textStyle(component)).PassThrough(true)
		if tab || k.recipes != nil {
			label.Style(style.Font(func() string { return k.Theme(c).Font }), style.FontSize(func() float32 { return k.Theme(c).FontSize }))
		}
	})
	return button
}

func (k Kit) buttonPaint(palette *ui.Theme, component string, primary, tab, contrast bool, state controlState) style.Attr {
	fill, text := palette.Surface, palette.Text
	if primary {
		fill, text = palette.Accent, palette.AccentText
	} else if state.selected {
		fill = palette.Selection
	}
	switch {
	case contrast && (primary || state.selected):
		// Muted text is the same color as the high-contrast accent. Keep
		// the pair together even when an action becomes busy or disabled.
		fill, text = palette.Accent, palette.AccentText
	case state.disabled:
		text = palette.TextMuted
	case state.pressed:
		fill = palette.SurfacePressed
		if primary {
			fill = palette.AccentPressed
		}
	case state.hovered:
		fill = palette.SurfaceHover
		if primary {
			fill = palette.AccentHover
		}
	}
	appearance, width := paint{fill: fill, text: text, border: palette.Border}, float32(1)
	if k.recipes != nil {
		width = k.recipes.borderWidth
		if tab {
			width = k.recipes.tabBorderWidth
		}
		if !contrast {
			appearance = k.recipes.paint(component, appearance, state)
		} else {
			width = max(1, width)
		}
		if !contrast && component == "tab" && k.hasSurfaceOpacity && k.recipes.tabSurfaceOpacityReference > 0 && appearance.gradient == nil {
			role := k.recipes.components["tab"]["default"].Fill
			if appearance.fillRole == role {
				reference := k.recipes.tabSurfaceOpacityReference
				appearance.fill.A = uint8(min(255, (int(appearance.fill.A)*k.surfaceOpacity+reference/2)/reference))
			}
		}
	}
	return k.paintInvalid(appearance, width, palette, component, state, contrast)
}

// Keep a visible validation cue when an author has only styled normal
// states. An explicit invalid border (or a disabled override) takes priority.
func (k Kit) paintInvalid(p paint, width float32, palette *ui.Theme, component string, state controlState, contrast bool) style.Attr {
	if state.invalid && !state.disabled {
		width = max(width, 1)
		if contrast {
			p.border = palette.Text
		} else if k.recipes == nil || k.recipes.components[component]["invalid"].Border == "" {
			p.border = palette.Danger
		}
	}
	return p.attributes(k.recipes, width)
}

func interactivePaint(base controlState, draw func(controlState) style.Attr) style.Attr {
	hover := base
	hover.hovered = true
	pressed := hover
	pressed.pressed = true
	disabled := base
	disabled.disabled = true
	return style.Of(draw(base), style.Hover(draw(hover)), style.Pressed(draw(pressed)), style.Disabled(draw(disabled)))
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

func (k Kit) Field(c *ui.Context, value *ui.Signal[string], options FieldOptions) ui.Element {
	return k.textField(c, ui.TextInputBase(value), options)
}

// PasswordField uses a masked native editor with the same appearance as Field.
func (k Kit) PasswordField(c *ui.Context, value *ui.Signal[string], options FieldOptions) ui.Element {
	return k.textField(c, ui.TextInputBase(value).Password(true), options)
}

// TextArea uses the field recipe for a multiline editor sized by its caller.
func (k Kit) TextArea(c *ui.Context, value *ui.Signal[string], options FieldOptions) *ui.TextAreaElement {
	input := ui.TextAreaBase(value).Placeholder(options.Placeholder).ReadOnly(options.ReadOnly)
	k.styleField(c, input.Element, options)
	return input
}

func (k Kit) textField(c *ui.Context, input *ui.TextInputElement, options FieldOptions) ui.Element {
	input.Placeholder(options.Placeholder).ReadOnly(options.ReadOnly)
	return k.styleField(c, input.Element, options)
}

func (k Kit) styleField(c *ui.Context, field ui.Element, options FieldOptions) ui.Element {
	k = k.inherit(c)
	field.Label(options.Label).Disabled(options.Disabled).
		Description(options.Description).Error(options.Error).Invalid(options.Invalid || options.Error != "")
	if options.Monospace {
		field.Style(style.Font(k.MonospaceFont()))
	}
	return k.paintField(c, field, options)
}

func (k Kit) paintField(c *ui.Context, field ui.Element, options FieldOptions) ui.Element {
	height, padding := k.controlDimensions()
	return field.DimDisabled(false).FocusRing(true).Style(style.Height(func() float32 { return k.controlHeight(c, height) }), style.PaddingX(padding), k.textStyle("field"),
		style.Dynamic(func() style.Attr {
			k := k.resolved()
			palette := k.styleTheme(c)
			contrast := k.recipes != nil && c.Preferences().HighContrast
			base := controlState{invalid: options.Invalid || options.Error != ""}
			return style.Of(style.Radius(k.componentRadius("field", palette.Radius)),
				interactivePaint(base, func(state controlState) style.Attr {
					appearance, width := paint{fill: palette.Surface, text: palette.Text, border: palette.Border}, float32(1)
					if k.recipes != nil {
						width = k.recipes.borderWidth
						if !contrast {
							appearance = k.recipes.paint("field", appearance, state)
						} else {
							width = max(1, width)
						}
					}
					return k.paintInvalid(appearance, width, palette, "field", state, contrast)
				}))
		}))
}
