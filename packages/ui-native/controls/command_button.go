// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type CommandOptions struct {
	Label    string
	Primary  bool
	Selected bool
	Disabled bool
}

// CommandButton draws an action using the local palette and authored geometry.
type CommandButton struct {
	Style        theme.WidgetStyle
	TransitionMs int
}

func (k CommandButton) Button(c *ui.Context, options CommandOptions) ui.Element {
	control := ui.ButtonBase().Label(options.Label).FocusRing(true).Disabled(options.Disabled).
		Style(style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
	return k.Paint(c, control, options)
}

// Paint attaches the same appearance to a host-owned button.
func (k CommandButton) Paint(c *ui.Context, control ui.Element, options CommandOptions) ui.Element {
	widget := k.Style
	control.DimDisabled(false).Style(style.Height(32), style.PaddingX(12),
		style.Dynamic(func() style.Attr {
			palette := c.Theme()
			fill, hovered, pressed, ink := palette.Surface, palette.SurfaceHover, palette.SurfacePressed, palette.Text
			switch {
			case options.Primary:
				fill, hovered, pressed, ink = palette.Accent, palette.AccentHover, palette.AccentPressed, palette.AccentText
			case options.Selected:
				fill, hovered, pressed = palette.Selection, palette.Selection, palette.Selection
			}
			rest := widget
			rest.Fill = [4]uint8{fill.R, fill.G, fill.B, fill.A}
			dimmed := rest
			dimmed.Text = [4]uint8{palette.TextMuted.R, palette.TextMuted.G, palette.TextMuted.B, palette.TextMuted.A}
			strength := float32(0.45)
			if options.Selected {
				strength = 0.25
			}
			tint := func(color style.Color, strength float32) style.Attr {
				border := style.BorderColor(widgetpaint.Color(widget.Border).Mix(palette.Accent, strength))
				if widget.BorderWidth <= 0 {
					border = style.Attr{}
				}
				return style.Of(style.Background(color.Mix(palette.Selection, strength)), border)
			}
			return style.Of(style.Radius(palette.Radius), widgetpaint.Attrs(rest), style.TextColor(ink),
				style.Hover(tint(hovered, strength)), style.Pressed(tint(pressed, 0.8)),
				style.FocusVisible(tint(fill, strength)), style.Disabled(widgetpaint.Attrs(dimmed), style.TextColor(palette.TextMuted)))
		}))
	widgetpaint.Animate(control, widget, k.TransitionMs)
	control.Children(func() {
		ui.Text(options.Label).PassThrough(true).Style(style.Font(widget.Font), style.FontSize(widget.Size),
			style.FontWeight(style.Weight(widget.Weight)), style.LetterSpacing(widget.LetterSpacing))
	})
	return control
}
