package uikit

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Kit struct {
	surfaceOpacity       *int
	surfaceOpacityReader func() int
	Mode                 string
	tokens               *theme.Tokens
	widgets              map[string]theme.WidgetStyle
	interfaceFont        string
	monospaceFont        string
	hotkeyPlatform       string
	floatingTheme        string
	backdropPower        float64
	cardActionTheme      *controls.Kit
	cardActionFocus      func() bool
}

// NewKit sets a palette and a catalog of widget styles supplied by the caller.
// The caller may omit individual widgets to use the standard native style.
// The palette and catalog should remain immutable while the Kit is in use.
func NewKit(mode string, tokens theme.Tokens, widgets map[string]theme.WidgetStyle) Kit {
	return Kit{Mode: mode, tokens: &tokens, widgets: widgets}
}

// WithFloatingTheme sets the built-in material used by independent overlays.
func (k Kit) WithFloatingTheme(name string) Kit {
	k.floatingTheme = name
	return k
}

// WithBackdropTintPower controls the tint opacity over a system backdrop.
func (k Kit) WithBackdropTintPower(power float64) Kit {
	k.backdropPower = power
	return k
}

// WithInterfaceFont overrides the UI font without changing the catalog or its monospace styles.
func (k Kit) WithInterfaceFont(font string) Kit {
	k.interfaceFont = strings.TrimSpace(font)
	return k
}

// WithMonospaceFont overrides the font of text that uses the theme's monospace family.
func (k Kit) WithMonospaceFont(font string) Kit {
	k.monospaceFont = strings.TrimSpace(font)
	return k
}

// WithHotkeyPlatform sets the target OS for shortcut labels. The default is the running OS.
func (k Kit) WithHotkeyPlatform(platform string) Kit {
	k.hotkeyPlatform = platform
	return k
}

func (k Kit) palette() theme.Tokens {
	var tokens theme.Tokens
	if k.tokens != nil {
		tokens = *k.tokens
	} else {
		tokens = theme.Select(k.Mode)
	}
	if k.interfaceFont != "" {
		tokens.FontFamilies = []string{k.interfaceFont}
	}
	return tokens
}

func (k Kit) Apply(c *ui.Context) {
	ApplyAppearance(c, k.palette(), k.Mode == "dark")
}

// ApplyAppearance sets the theme used by the window's native components.
func ApplyAppearance(c *ui.Context, palette theme.Tokens, dark bool) {
	appearance := ui.LightTheme()
	if dark {
		appearance = ui.DarkTheme()
	}
	theme.Apply(appearance, palette)
	appearance.Focus = appearance.Accent
	appearance.SurfaceHover = appearance.Selection
	appearance.SurfacePressed = appearance.Selection
	c.SetTheme(appearance)
}

func (k Kit) style(widget string) theme.WidgetStyle {
	style, catalog := k.widgets[widget]
	if !catalog {
		style = DefaultWidgetStyle(widget, k.palette())
	}
	if k.surfaceOpacityReader != nil && (style.FillRange != nil || style.BorderRange != nil) {
		style = style.WithMaterialOpacity(k.surfaceOpacityReader)
	} else if k.surfaceOpacity != nil && *k.surfaceOpacity != 65 {
		style.Fill = materialColor(style.Fill, style.FillRange, *k.surfaceOpacity)
		style.Border = materialColor(style.Border, style.BorderRange, *k.surfaceOpacity)
	}
	if style.UsesMonoFont {
		if k.monospaceFont != "" {
			style.Font = k.monospaceFont
		}
	} else if catalog && k.interfaceFont != "" && style.Font != "monospace" && !strings.HasSuffix(style.Font, ", monospace") {
		style.Font = k.interfaceFont
	}
	return style
}

// WithSurfaceOpacity adapts CSS-derived materials to the current window opacity.
func (k Kit) WithSurfaceOpacity(percent int) Kit {
	percent = min(100, max(0, percent))
	k.surfaceOpacity, k.surfaceOpacityReader = &percent, nil
	return k
}

// WithSurfaceOpacityReader binds CSS-derived material colors to live window opacity.
// Controls retain their state while the reader changes their fill and border paint.
func (k Kit) WithSurfaceOpacityReader(read func() int) Kit {
	k.surfaceOpacity, k.surfaceOpacityReader = nil, read
	return k
}

var (
	materialColor     = widgetpaint.MaterialColor
	styleColor        = widgetpaint.Color
	boundWidgetPaint  = widgetpaint.Bound
	widgetPaint       = widgetpaint.Attrs
	liveMaterialStyle = widgetpaint.Live
	widgetStatePaint  = widgetpaint.State
	widgetText        = widgetpaint.Text
)

func materialPaintColor(base [4]uint8, values *theme.ColorRange, read func() int) func() s.Color {
	if values == nil || read == nil {
		return nil
	}
	return func() s.Color {
		percent := min(100, max(0, read()))
		if percent == 65 {
			return styleColor(base)
		}
		return styleColor(materialColor(base, values, percent))
	}
}

func paint(element ui.Element, style theme.WidgetStyle) ui.Element {
	element.Style(boundWidgetPaint(style, nil))
	if style.BackdropBlur > 0 {
		strength := float32(1)
		if style.BackdropBlurOpacity != nil {
			strength = *style.BackdropBlurOpacity
		}
		material := glassMaterial{
			radius: style.BackdropBlur, strength: strength, tint: styleColor(style.Fill), gradient: style.Gradient,
		}
		if tint := materialPaintColor(style.Fill, style.FillRange, style.MaterialOpacity()); tint != nil && material.gradient == nil {
			ui.Effect(func() {
				material.tint = tint()
				element.Material(material)
			})
		} else {
			element.Material(material)
		}
	}
	return element
}

func paintTextField(element ui.Element, style theme.WidgetStyle) ui.Element {
	return paint(element, style).Style(widgetpaint.FieldPadding(style))
}

func styledText(element ui.Element, style theme.WidgetStyle) ui.Element {
	return element.Style(widgetText(style))
}

func text(_ *ui.Context, value string, style theme.WidgetStyle) ui.Element {
	if style.Uppercase {
		value = strings.ToUpper(value)
	}
	return styledText(ui.Text(value), style)
}

func actionCursor(disabled bool) s.CursorShape {
	if disabled {
		return s.CursorDefault
	}
	return s.CursorPointer
}

func (k Kit) button(c *ui.Context, label, widget string) ui.Element {
	return k.paintButton(c, ui.ButtonBase().Label(label).Style(s.Cursor(s.CursorPointer)), label, widget)
}

func (k Kit) paintButton(c *ui.Context, button ui.Element, label, widget string) ui.Element {
	style := k.style(widget)
	paint(button.Style(s.Height(style.Height)), k.interactive(c, button, style, false))
	button.Children(func() { text(c, label, style) })
	return button
}

func (k Kit) interactive(c *ui.Context, control ui.Element, style theme.WidgetStyle, active bool) theme.WidgetStyle {
	control.Style(s.Dynamic(func() s.Attr {
		palette := c.Theme()
		style := liveMaterialStyle(style)
		tint := func(strength float32) s.Attr {
			fill := styleColor(style.Fill)
			if fill.A == 0 {
				fill = palette.Surface
			}
			background := s.Background(fill.Mix(palette.Selection, strength))
			if style.BorderWidth <= 0 {
				return background
			}
			border := styleColor(style.Border).Mix(palette.Accent, strength)
			return s.Of(background, s.BorderColor(border))
		}
		strength := float32(0.45)
		if active {
			strength = 0.25
		}
		return s.Of(s.Hover(tint(strength)), s.Pressed(tint(0.8)), s.FocusVisible(tint(strength)))
	}))
	return k.animatePaint(control, style)
}

func (k Kit) buttonInteraction(button ui.Element, widget string, style theme.WidgetStyle) theme.WidgetStyle {
	if _, ok := k.widgets[widget+"Hover"]; ok {
		button.Style(widgetStatePaint(s.Hover, k.style(widget+"Hover")))
	}
	if _, ok := k.widgets[widget+"Pressed"]; ok {
		button.Style(widgetStatePaint(s.Pressed, k.style(widget+"Pressed")))
	}
	return k.animatePaint(button, style)
}

func (k Kit) paintTranslated(element ui.Element, style theme.WidgetStyle) ui.Element {
	if ms := k.palette().TransitionMs; ms > 0 {
		element.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Pose: true}))
	}
	return paint(element, style).Style(s.X(style.TranslateX), s.Y(style.TranslateY))
}

func (k Kit) animatePaint(control ui.Element, style theme.WidgetStyle) theme.WidgetStyle {
	if ms := k.palette().TransitionMs; ms > 0 {
		control.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: time.Duration(ms) * time.Millisecond}, Colors: true}))
	}
	return style
}
