// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k *Dialogs) paintScrollableDialog(c *ui.Context, backdrop, panel ui.Element, title string, body, footer func()) {
	appearance := k.scroll.Panel
	backdrop.Style(style.Background(widgetpaint.Color(k.scroll.Backdrop.Fill)))
	k.paintPanel(c, panel, appearance)
	panel.Style(style.Width(func() float32 {
		return min(appearance.Width, max(0, c.Size().Get().Width-40))
	}))
	ui.Column().Style(style.Width(style.Fill), style.MaxHeight(func() float32 {
		border := appearance.BorderWidth
		if k.useRecipe(c) {
			border = k.recipe.SurfaceBorderWidth(c)
		}
		return max(40, c.Size().Get().Height-40-appearance.Padding[0]-appearance.Padding[2]-border*2)
	})).Children(func() {
		titleStyle := k.scroll.Title
		heading := ui.Row().Style(style.AlignSelf(style.Start), style.Shrink(0), style.MarginBottom(titleStyle.MarginBottom))
		if !k.useRecipe(c) {
			widgetpaint.Paint(heading, titleStyle)
		}
		heading.Children(func() { k.title(c, title, titleStyle) })
		ui.ScrollView().Style(style.Width(style.Fill), style.MinHeight(0), style.Shrink(1)).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(body)
		})
		if footer != nil {
			footer()
		}
	})
}

func (k *Dialogs) fieldGroup(c *ui.Context, label string, content func()) {
	field, labelStyle := k.scroll.Field, k.scroll.Label
	ui.Column().Style(style.Width(style.Fill), style.Gap(labelStyle.MarginBottom), style.MarginBottom(field.MarginBottom)).Children(func() {
		k.caption(c, label, k.scroll.Label)
		content()
	})
}

func (k *Dialogs) caption(c *ui.Context, value string, appearance theme.WidgetStyle) ui.Element {
	var caption ui.Element
	widgetpaint.Paint(ui.Row().Style(style.AlignSelf(style.Start), style.MaxWidth(style.Percent(100))), appearance).Children(func() {
		caption = formText(c, value, appearance)
	})
	return caption
}

func (k *Dialogs) Choices(c *ui.Context, label string, selected *ui.Signal[string], options []controls.RadioOption, disabled bool, onChange func()) {
	layout := k.scroll.Choices
	k.fieldGroup(c, label, func() {
		controls.RadioGroup(selected, controls.RadioGroupOptions{Label: label, Options: options, Disabled: disabled, OnChange: onChange},
			controls.RadioGroupAppearance{Choice: func(radio ui.Element, option controls.RadioOption, active func() bool) {
				rest, chosen := k.scroll.Choice, k.scroll.ChoiceSelected
				hover, chosenHover := k.scroll.ChoiceHover, k.scroll.ChoiceSelectedHover
				widgetpaint.Paint(radio, rest).Style(style.Align(style.Center), style.Dynamic(func() style.Attr {
					if active() {
						return style.Of(widgetpaint.Attrs(chosen), style.Gap(chosen.ColumnGap), style.Hover(widgetpaint.Attrs(chosenHover)))
					}
					return style.Of(style.Gap(rest.ColumnGap), style.Hover(widgetpaint.Attrs(hover)))
				}))
				widgetpaint.Animate(radio, rest, k.scroll.TransitionMs)
				radio.Children(func() {
					mark, checked := k.scroll.Radio, k.scroll.RadioChecked
					box := ui.Box().Style(style.Width(mark.Width), style.Height(mark.Height), style.Shrink(0)).
						PassThrough(true)
					widgetpaint.Paint(box, mark).Style(style.Radius(mark.Width/2), style.Dynamic(func() style.Attr {
						if active() {
							return style.Of(widgetpaint.Attrs(checked), style.Radius(checked.Width/2))
						}
						return style.Attr{}
					}))
					widgetpaint.Animate(box, mark, k.scroll.TransitionMs)
					formText(c, option.Label, rest).PassThrough(true).
						Style(style.TextColor(func() style.Color {
							if active() {
								return widgetpaint.Color(chosen.Text)
							}
							return widgetpaint.Color(rest.Text)
						}))
				})
			},
				Group: func(group ui.Element) { group.Style(style.Gap(layout.ColumnGap)) },
			})
	})
}

// Check draws an explicit opt-in for a host-defined action.
func (k *Dialogs) Check(c *ui.Context, checked *ui.Signal[bool], label string, disabled bool) ui.Element {
	return controls.Checkbox(checked, controls.CheckboxOptions{Label: label, Disabled: func() bool { return disabled }}, func(row ui.Element) {
		rest, selected := k.scroll.Check, k.scroll.CheckSelected
		row.Style(style.Width(style.Fill), style.Align(style.Center),
			style.MinHeight(rest.MinHeight), style.MarginBottom(rest.MarginBottom), style.Gap(rest.ColumnGap),
			widgetpaint.State(style.Checked, selected))
		widgetpaint.Paint(row, rest)
		widgetpaint.Animate(row, rest, k.scroll.TransitionMs)
		row.Children(func() {
			mark, checkedMark := k.scroll.Mark, k.scroll.MarkChecked
			box := ui.Box().Style(style.Width(mark.Width), style.Height(mark.Height), style.Shrink(0),
				style.Align(style.Center), style.Justify(style.Center)).PassThrough(true)
			widgetpaint.Paint(box, mark).Style(style.Dynamic(func() style.Attr {
				if checked.Get() {
					return widgetpaint.Attrs(checkedMark)
				}
				return style.Hover(widgetpaint.Attrs(k.scroll.MarkHover))
			}))
			widgetpaint.Animate(box, mark, k.scroll.TransitionMs)
			box.Children(func() {
				ui.Show(checked, func() {
					ui.Icon(controls.Glyph("Check")).Style(style.Width(12), style.Height(12), style.TextColor(widgetpaint.Color(checkedMark.Text))).
						PassThrough(true)
				})
			})
			formText(c, label, rest).Style(style.Grow(1), style.TextColor(func() style.Color {
				if checked.Get() {
					return widgetpaint.Color(selected.Text)
				}
				return widgetpaint.Color(rest.Text)
			})).PassThrough(true)
		})
	})
}

type DialogFieldOptions struct {
	Label, Placeholder, Error, BrowseLabel string
	Value                                  *ui.Signal[string]
	Password, ReadOnly, Disabled           bool
	OnBrowse, OnChange                     func()
}

func (k *Dialogs) Field(c *ui.Context, options DialogFieldOptions) {
	k.fieldGroup(c, options.Label, func() {
		var input ui.Element
		field := func() ui.Element {
			edit := ui.TextInputBase(options.Value)
			edit.Placeholder(options.Placeholder)
			edit.Password(options.Password)
			edit.ReadOnly(options.ReadOnly || options.Disabled)
			control := edit.Element.Label(options.Label).Disabled(options.Disabled).Invalid(options.Error != "")
			if options.OnChange != nil {
				control.OnChange(options.OnChange)
			}
			return widgetpaint.Field(control, k.scroll.Input, k.scroll.InputFocus, nil, k.scroll.TransitionMs).Style(style.MinWidth(0))
		}
		if options.BrowseLabel == "" {
			input = field().Style(style.Width(style.Fill))
		} else {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(k.scroll.PathRow.ColumnGap)).Children(func() {
				input = field().Style(style.Grow(1)).Tooltip(options.Value)
				button := ui.ButtonBase().Label(options.BrowseLabel).Disabled(options.Disabled).FocusRing(true).
					Style(style.Shrink(0))
				if k.useRecipe(c) {
					k.recipe.PaintCommand(c, button, controls.CommandOptions{Label: options.BrowseLabel})
				} else {
					k.paintAction(c, button, k.scroll.Browse, k.scroll.BrowseHover, k.scroll.Browse, options.BrowseLabel)
				}
				if options.OnBrowse != nil {
					button.OnClick(options.OnBrowse)
				}
			})
		}
		if options.Error != "" {
			input.ErrorMessage(k.caption(c, options.Error, k.scroll.Error))
		}
	})
}

func (k *Dialogs) Error(c *ui.Context, message string) {
	k.caption(c, message, k.scroll.Error)
}

func (k *Dialogs) Preview(c *ui.Context, label string, entries []string) {
	if len(entries) == 0 {
		return
	}
	k.fieldGroup(c, label, func() {
		appearance := k.scroll.Preview
		widgetpaint.Paint(ui.Column().Style(style.Width(style.Fill)), appearance).Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(appearance.Height)).Children(func() {
				ui.Column().Style(style.Width(style.Fill)).Children(func() {
					for i, entry := range entries {
						row := k.scroll.PreviewRow
						if i == len(entries)-1 {
							row.BorderWidth, row.BorderWidths = 0, nil
						}
						widgetpaint.Paint(formText(c, entry, row).Style(style.Width(style.Fill), style.SingleLine(true)).Tooltip(entry), row)
					}
				})
			})
		})
	})
}

func (k *Dialogs) paintAction(c *ui.Context, button ui.Element, rest, hover, disabled theme.WidgetStyle, label string) ui.Element {
	// Browse and cancel reuse the enabled skin. Submit has its own disabled paint.
	if disabled.Opacity == rest.Opacity {
		disabled.Opacity *= .5
	}
	widgetpaint.Paint(button, rest).Style(style.Height(rest.Height), style.Align(style.Center), style.Cursor(style.CursorPointer),
		widgetpaint.State(style.Hover, hover), widgetpaint.State(style.Disabled, disabled, style.Cursor(style.CursorDefault)))
	widgetpaint.Animate(button, rest, k.scroll.TransitionMs)
	button.Children(func() {
		formText(c, label, rest).PassThrough(true)
	})
	return button
}
