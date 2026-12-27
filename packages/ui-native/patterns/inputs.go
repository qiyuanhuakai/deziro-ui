// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modescope"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/rangecontrol"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Inputs draws text editors, choice fields and range controls with one
// window's typography, material and interactive states.
type Inputs struct {
	recipe *controls.Kit
	look   theme.InputsAppearance
}

func NewInputs(look theme.InputsAppearance, font string, opacity func() int) *Inputs {
	if font != "" || opacity != nil {
		for _, part := range []*theme.WidgetStyle{
			&look.Action,
			&look.TextField,
			&look.TextFieldFocus,
			&look.NumberField,
			&look.NumberFieldFocus,
			&look.Select,
			&look.Indicator,
			&look.Hover,
			&look.Focus,
			&look.Disabled,
			&look.Menu,
			&look.MenuList,
			&look.Option,
			&look.Selected,
			&look.OptionDisabled,
			&look.Query,
			&look.OptionFocused,
			&look.SliderFocus,
			&look.SliderTrack,
			&look.SliderThumb,
			&look.SliderFill,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	return &Inputs{look: look}
}

// Checkbox draws the themed control on MyGo's accessible toggle primitive.
func (k *Inputs) Checkbox(c *ui.Context, checked *ui.Signal[bool], label string) ui.Element {
	current := modescope.Follow(c, k)
	appearance := k.look.Select
	row := ui.CheckboxBase(checked).Label(label).FocusRing(true).
		Style(s.Width(s.Fill), s.MinHeight(32), s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer),
			s.Disabled(s.Cursor(s.CursorDefault)))
	row.Children(func() {
		box := appearance
		box.Padding, box.Outline, box.Shadows = [4]float32{}, nil, nil
		box.BorderWidths = nil
		box.BorderWidth, box.Radius = 1, min(5, appearance.Radius)
		mark := ui.Box().PassThrough(true).Style(s.Width(17), s.Height(17), s.Shrink(0),
			s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
				palette := c.Theme()
				if recipe := current().recipe; recipe != nil {
					palette = recipe.Theme(c)
				}
				fill, border := palette.Surface, palette.Border
				if checked.Get() {
					fill, border = palette.Accent, palette.Accent
				}
				box.Fill, box.Border = [4]uint8{fill.R, fill.G, fill.B, fill.A}, [4]uint8{border.R, border.G, border.B, border.A}
				return s.Of(widgetpaint.Attrs(box), s.Hover(s.BorderColor(palette.Accent)))
			}))
		widgetpaint.Animate(mark, box, k.look.TransitionMs)
		mark.Children(func() {
			ui.Show(checked, func() {
				ui.Text("✓").Style(s.TextColor(s.Palette.AccentText), s.FontSize(12)).PassThrough(true)
			})
		})
		formText(c, label, appearance).Style(s.Grow(1), s.Dynamic(func() s.Attr { return widgetpaint.Text(current().look.Select) })).PassThrough(true)
	})
	return row
}

func (k *Inputs) field(c *ui.Context, field ui.Element, number bool) ui.Element {
	styles := func(in *Inputs) (theme.WidgetStyle, theme.WidgetStyle) {
		if number {
			return in.look.NumberField, in.look.NumberFieldFocus
		}
		return in.look.TextField, in.look.TextFieldFocus
	}
	rest, focus := styles(k)
	current, live := modescope.Lookup(c, k)
	if !live {
		return widgetpaint.Field(field, rest, focus, nil, k.look.TransitionMs)
	}
	widgetpaint.Animate(field, rest, k.look.TransitionMs)
	return widgetpaint.PaintFunc(field, func() theme.WidgetStyle { w, _ := styles(current()); return w }).
		Style(s.Dynamic(func() s.Attr {
			normal, focused := styles(current())
			return s.Of(s.Height(normal.Height), widgetpaint.FieldPadding(normal), widgetpaint.Text(normal),
				s.Focused(widgetpaint.Attrs(focused), s.TextColor(widgetpaint.Color(focused.Text)), widgetpaint.FieldPadding(focused)))
		})).FocusRing(true)
}

func (k *Inputs) TextField(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	field := ui.TextInputBase(value)
	k.field(c, field.Element.Label(label), false)
	return field
}

func (k *Inputs) NumberField(c *ui.Context, value *ui.Signal[string], label string) *ui.TextInputElement {
	field := ui.TextInputBase(value)
	k.field(c, field.Element.Label(label), true).Style(s.TextAlign(s.End))
	return field
}

func (k *Inputs) TextArea(c *ui.Context, value *ui.Signal[string], label string) *ui.TextAreaElement {
	area := ui.TextAreaBase(value)
	k.field(c, area.Element.Label(label), false)
	return area
}

func (k *Inputs) Combo(c *ui.Context, value *ui.Signal[string], label, placeholder string, choices []string, disabled bool) ui.Element {
	return k.ComboWithHeight(c, value, label, placeholder, choices, disabled, k.look.Select.Height)
}

func (k *Inputs) ComboWithHeight(c *ui.Context, value *ui.Signal[string], label, placeholder string, choices []string, disabled bool, height float32) ui.Element {
	items := make([]SelectOption, len(choices))
	for index, choice := range choices {
		items[index] = SelectOption{Value: choice, Label: choice}
	}
	return k.searchSelect(c, SearchSelectOptions{Label: label, Placeholder: placeholder, Value: value, Choices: items, Disabled: disabled},
		height, 215, func(options []SelectOption, query string) []SelectOption {
			query = strings.ToLower(strings.TrimSpace(query))
			var matches []SelectOption
			for _, option := range options {
				if strings.Contains(strings.ToLower(option.Label), query) {
					matches = append(matches, option)
				}
			}
			return matches
		})
}

func (k *Inputs) Slider(value *ui.Signal[float64], minimum, maximum, step float64, label string) ui.Element {
	if current, ok := modescope.Lookup(ui.Current(), k); ok {
		look := ui.NewMemo(func() *rangecontrol.Style {
			inputs := current()
			return &rangecontrol.Style{
				Track: inputs.look.SliderTrack, Thumb: inputs.look.SliderThumb,
				Progress: inputs.look.SliderFill.Fill, FocusRing: inputs.look.SliderFocus.Outline,
				FocusColor: inputs.recipe.Theme(ui.Current()).Accent,
			}
		})
		return rangecontrol.LiveSlider(value, minimum, maximum, step, label, look.Get)
	}
	return rangecontrol.Slider(value, minimum, maximum, step, label, rangecontrol.Style{
		Track: k.look.SliderTrack, Thumb: k.look.SliderThumb,
		Progress: k.look.SliderFill.Fill, FocusRing: k.look.SliderFocus.Outline,
		FocusColor: ui.Untrack(ui.Current().Theme).Accent,
	})
}

// Button shares the palette and motion of its surrounding inputs.
func (k *Inputs) Button(c *ui.Context, options controls.CommandOptions) ui.Element {
	if _, ok := modescope.Lookup(c, k); ok {
		return controls.Current(c).PaintCommand(c, ui.ButtonBase(), options)
	}
	if k.recipe != nil {
		return k.recipe.PaintCommand(c, ui.ButtonBase(), options)
	}
	return controls.CommandButton{Style: k.look.Action, TransitionMs: k.look.TransitionMs}.Button(c, options)
}

// WithRecipe binds the scoped paint to a copy, retaining the host layout.
// A nil kit keeps the widget catalog in charge of all paint.
func (k *Inputs) WithRecipe(kit *controls.Kit) *Inputs {
	if k.recipe == kit {
		return k
	}
	bound := *k
	bound.recipe = kit
	return &bound
}
