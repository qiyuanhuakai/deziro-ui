// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// PickerSurface shares local styles between the query, virtual results,
// status actions and an optional radial view. It never requests focus.
type PickerSurface struct {
	look    theme.PickerAppearance
	palette theme.Tokens
	recipe  *controls.Kit
}

func NewPickerSurface(look theme.PickerAppearance, palette theme.Tokens, font string, recipe *controls.Kit) PickerSurface {
	look.Action = widgetpaint.WithHost(look.Action, font, nil)
	return PickerSurface{look: look, palette: palette, recipe: recipe}
}

// PickerTint keeps the panel legible even at minimum window opacity.
func PickerTint(background style.Color) style.Color {
	background.A = uint8(0.82*255 + 0.18*float32(background.A) + 0.5)
	return background
}

func (p PickerSurface) Style(c *ui.Context) PickerStyle {
	look := PickerStyle{Radius: p.look.Radius, Selection: style.Hex(p.palette.Selected), Transition: time.Duration(p.palette.TransitionMs) * time.Millisecond}
	if p.recipe != nil {
		palette := p.recipe.Theme(c)
		look.Radius, look.Selection = palette.Radius, palette.Selection
	}
	return look
}

// Panel mounts the host palette or a recipe local to this picker.
func (p PickerSurface) Panel(c *ui.Context, background style.Color, padding, gap float32) ui.Element {
	shade := PickerTint(background)
	if p.recipe == nil {
		return controls.FloatingPanelShade(c, p.look.Frame, func() style.Color { return shade }, padding, gap)
	}
	return p.recipe.Scope(c).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(padding), style.Gap(gap),
		style.Dynamic(func() style.Attr {
			palette := p.recipe.Theme(c)
			fill := shade
			if c.Preferences().HighContrast {
				fill = palette.Background
			}
			return style.Of(style.Background(fill), style.Radius(palette.Radius), style.BorderWidth(1), style.BorderColor(palette.Border))
		}))
}

func (p PickerSurface) Query(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	if p.recipe != nil {
		return p.recipe.SearchField(c, value, controls.SearchFieldOptions{Label: label, Placeholder: label})
	}
	return PickerQuery(value, label, p.Style(c))
}

func (p PickerSurface) Action(c *ui.Context, label string) ui.Element {
	if p.recipe != nil {
		return p.recipe.Button(c, controls.ButtonOptions{Label: label})
	}
	button := controls.CommandButton{Style: p.look.Action, TransitionMs: p.palette.TransitionMs}
	return button.Button(c, controls.CommandOptions{Label: label})
}
