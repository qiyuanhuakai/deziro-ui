package uikit

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ButtonOptions struct {
	Label    string
	Primary  bool
	Selected bool
	Disabled bool
}

func Button(c *ui.Context, options ButtonOptions) ui.Element {
	return Kit{}.Button(c, options)
}

func (k Kit) Button(c *ui.Context, options ButtonOptions) ui.Element {
	control := ui.ButtonBase().Label(options.Label).FocusRing(true).Disabled(options.Disabled).
		Style(style.Cursor(actionCursor(options.Disabled)))
	return k.paintStandardButton(c, control, options)
}

func (k Kit) paintStandardButton(c *ui.Context, control ui.Element, options ButtonOptions) ui.Element {
	widget := k.style("confirmCancel")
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
			rest.Fill = rgba(fill)
			dimmed := rest
			dimmed.Text = rgba(palette.TextMuted)
			strength := float32(0.45)
			if options.Selected {
				strength = 0.25
			}
			tint := func(color style.Color, strength float32) style.Attr {
				border := style.BorderColor(styleColor(widget.Border).Mix(palette.Accent, strength))
				if widget.BorderWidth <= 0 {
					border = style.Attr{}
				}
				return style.Of(style.Background(color.Mix(palette.Selection, strength)), border)
			}
			return style.Of(style.Radius(palette.Radius), widgetPaint(rest), style.TextColor(ink),
				style.Hover(tint(hovered, strength)), style.Pressed(tint(pressed, 0.8)),
				style.FocusVisible(tint(fill, strength)), style.Disabled(widgetPaint(dimmed), style.TextColor(palette.TextMuted)))
		}))
	k.animatePaint(control, widget)
	control.Children(func() {
		ui.Text(options.Label).PassThrough(true).Style(style.Font(widget.Font), style.FontSize(widget.Size),
			style.FontWeight(style.Weight(widget.Weight)), style.LetterSpacing(widget.LetterSpacing))
	})
	return control
}
