// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

// Slider is shared by controls.Kit and the desktop input group.
func (d Design) Slider() (track, thumb, progress widget) {
	track = panel(d.tone("#ffffff9e", "#ffffff24"), d.tone("#3b3b4438", "#ffffff1f"), 999)
	track.Height = 8
	progress = widget{Fill: d.blue, Opacity: 1}
	thumb = panel(d.paper, d.tone("#3d3d4447", "#ffffff80"), 9)
	thumb.Width, thumb.Height = 18, 18
	if d.Glass {
		track.Fill, track.Border = d.tone("#78788024", "#7a7a802e"), d.divider
		thumb.Border = d.tone("#3a3a421f", "#ffffff1a")
		thumb.Shadows = []theme.Shadow{depth(d.tone("#10213a1f", "#0000003d"), 0, 1, 4, 0)}
	} else if d.Dark {
		thumb.Shadows = []theme.Shadow{depth(rgb("#00000080"), 0, 3, 10, 0)}
	} else {
		thumb.Shadows = []theme.Shadow{depth(rgb("#0f141933"), 0, 2, 6, 0)}
	}
	return
}

func (d Design) Inputs(a *theme.InputsAppearance) {
	a.SliderTrack, a.SliderThumb, a.SliderFill = d.Slider()
	field := d.well()
	field.Text, field.Size, field.Weight, field.Font = d.ink, 12, 600, d.font
	field.Width, field.Height = 160, 34
	a.Select = field
	a.Disabled, a.Hover, a.Focus = field.Clone(), field.Clone(), field.Clone()
	a.Hover.Border = rgb("#b3b3b3")
	a.Focus.Border = d.tone("#0a84ff99", "#70bfff99")
	a.Focus.Shadows = []theme.Shadow{depth(rgb("#0a82ff33"), 0, 0, 0, 3)}
	a.Indicator = widget{Opacity: 1, Text: d.tone("#323a45", "#f5f5f7"), Width: 36, Height: 20, Padding: box{0, 8, 0, 8}}
	if d.Glass {
		a.Indicator.Text = d.muted
		a.Focus.Border = d.ink
		a.Focus.Shadows = []theme.Shadow{depth(d.tone("#0c83ff29", "#0a82ff33"), 0, 0, 0, 3)}
	}
	a.Menu = d.popover()
	a.Option = d.label(12, 400)
	a.Option.Height, a.Option.Padding = 32, box{8, 12, 8, 12}
	if d.Glass {
		a.Option.Radius = 6
	}
	a.Menu.MarginTop, a.Menu.Width = 4, 160
	a.MenuList = widget{Padding: box{4, 0, 4, 0}, Opacity: 1}
	a.OptionFocused, a.Selected, a.OptionDisabled = a.Option, a.Option, a.Option
	a.Selected.Fill, a.OptionFocused.Fill = rgb("#0984ff57"), d.tone("#0884ff1f", "#ffffff14")
	if d.Glass {
		a.Selected.Fill, a.OptionFocused.Fill = d.tone("#0b85ff2e", "#0a84ff4d"), d.tone("#0a80ff1a", "#0b85ff2e")
	}
	text := field.Clone()
	text.Width, text.Height, text.Weight, text.Padding = 0, 36, 400, box{6, 10, 6, 10}
	text.Radius, text.Shadows = 4, nil
	if d.Glass {
		text.Fill = d.tone("#ffffffeb", "#2d303afa")
		glass(&text, d.tone("#ffffff", "#2d303a"))
	} else if d.Dark {
		text.Fill, text.Border = rgb("#35363ec7"), rgb("#ffffff24")
	}
	focus := func(w widget) widget {
		next := w.Clone()
		next.Border = d.blue
		next.Shadows = []theme.Shadow{depth(rgb("#0886ff3d"), 0, 0, 0, 2)}
		return next
	}
	a.TextField, a.TextFieldFocus = text, focus(text)
	number := text.Clone()
	if d.Glass {
		number = d.query().Field
		// Preserve the editable stop list in the public numeric-field API,
		// including inputs whose opacity follows the standard 65% curve.
		if r := number.FillRange; r != nil && len(r.Stops) == 0 {
			r.Stops = []theme.ColorStop{{Percent: 0, RGBA: r.Clear}, {Percent: 65, RGBA: number.Fill}, {Percent: 100, RGBA: r.Full}}
		}
		number.Size, number.Weight = 12, 400
	} else {
		number.Shadows = []theme.Shadow{inset(rgb("#0000000f"), 2, 2, 0, 0)}
	}
	number.Height, number.Padding = 26, box{4, 8, 4, 8}
	a.NumberField, a.NumberFieldFocus = number, focus(number)
	if d.Glass {
		a.NumberFieldFocus.Border = rgb("#0b84ff8f")
		a.NumberFieldFocus.Shadows = []theme.Shadow{depth(d.tone("#0c83ff29", "#0a82ff33"), 0, 0, 0, 3)}
	}
}
