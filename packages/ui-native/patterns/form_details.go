// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k *Form) ListHeading(c *ui.Context, label string, count *int) {
	appearance := k.look.ListHeading
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8))
	widgetpaint.Paint(row, appearance).Children(func() {
		formText(c, label, k.look.ListHeadingLabel).Style(style.Grow(1))
		if count != nil {
			formText(c, strconv.Itoa(*count), k.look.InformationDetail).Style(style.SingleLine(true))
		}
	})
}

func (k *Form) CardGrid(_ *ui.Context, columns int, content func()) {
	ui.Box().Style(style.Width(style.Fill), style.Columns(style.Repeat(max(1, columns), style.Fr(1))),
		style.GapX(20), style.GapY(12), style.Align(style.Start), style.MarginTop(8)).Children(content)
}

type InformationCardOptions struct {
	Title, Detail, Description string
	Metadata                   []string
	Actions                    func()
}

// InformationCard displays metadata with caller-supplied actions.
func (k *Form) InformationCard(c *ui.Context, options InformationCardOptions) {
	card := ui.Column().Style(style.AlignSelf(style.Stretch), style.MinWidth(0), style.Gap(8))
	label := func(text string, skin theme.WidgetStyle) ui.Element {
		if k.recipe != nil {
			return ui.Text(text).Style(widgetpaint.Typography(skin))
		}
		return formText(c, text, skin)
	}
	if k.recipe != nil {
		padding := k.look.InformationCard.Padding
		k.recipe.PaintCard(c, card, nil, false).Style(style.Padding(padding[0], padding[1:]...))
	} else {
		widgetpaint.Paint(card, k.look.InformationCard)
	}
	card.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.GapX(10), style.GapY(4)).Children(func() {
			label(options.Title, k.look.InformationTitle)
			label(options.Detail, k.look.InformationDetail).Style(style.MinWidth(0))
		})
		body := k.look.InformationBody
		label(options.Description, body)
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			for _, line := range options.Metadata {
				label(line, k.look.InformationDetail)
			}
		})
		if options.Actions != nil {
			options.Actions()
		}
	})
}

func (k *Form) InlineConfirmation(c *ui.Context, options controls.InlineConfirmationOptions) {
	controls.InlineConfirmation(c, options, controls.InlineConfirmationAppearance{
		Trigger: func(button ui.Element) {
			k.paintInlineAction(c, button, options.TriggerLabel, k.look.InlineAction)
		},
		Message: func() { formText(c, options.Prompt, k.look.InformationBody) },
		Actions: controls.DialogActionsAppearance{
			Row: func(row ui.Element) {
				row.Style(style.Wrap(true), style.Gap(6), style.Align(style.Center), style.Justify(style.Start))
			},
			Button: func(button ui.Element, label string, confirm bool) {
				if confirm {
					k.PaintRemoveButton(c, button, label, false)
				} else {
					k.paintInlineAction(c, button, label, k.look.InlineCancel)
				}
			},
		},
	})
}

func (k *Form) paintInlineAction(c *ui.Context, button ui.Element, label string, appearance theme.WidgetStyle) {
	button.Style(style.Height(appearance.Height), style.AlignSelf(style.Start), style.Align(style.Center), style.Justify(style.Center))
	widgetpaint.Paint(button, widgetpaint.Interactive(c, button, appearance, false, k.look.TransitionMs))
	button.Children(func() { formText(c, label, appearance) })
}

func (k *Form) SwitchGroup(c *ui.Context, options controls.SwitchGroupOptions) {
	group, optionStyle, labelStyle := k.look.SwitchGroup, k.look.SwitchItem, k.look.SwitchLabel
	switchStyle := k.look.Switch
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(group.Margin[0], group.Margin[1:]...)).Children(func() {
		controls.SwitchGroup(c, options, controls.SwitchGroupAppearance{
			Group: func(row ui.Element) { row.Style(style.GapX(group.ColumnGap), style.GapY(group.RowGap)) },
			Switch: func(control ui.Element, option controls.SwitchOption) {
				control.Style(style.Align(style.Center), style.Gap(optionStyle.ColumnGap)).Children(func() {
					track := ui.Box().PassThrough(true).
						Style(style.Width(switchStyle.Width), style.Height(switchStyle.Height), style.Shrink(0))
					k.SwitchFace(track, option.Checked.Get)
					if option.Disabled {
						track.Style(style.Opacity(k.look.SwitchDisabled.Opacity))
					}
					formText(c, option.Label, labelStyle).PassThrough(true)
				})
			},
		})
	})
}

type TextAreaLayout uint8

const (
	FullWidthTextArea TextAreaLayout = iota
	IndentedTextArea
)

// ResizableTextArea returns the typed input for composition-aware clients.
func (k *Form) ResizableTextArea(c *ui.Context, value *ui.Signal[string], options controls.FieldOptions, layout TextAreaLayout) *ui.TextAreaElement {
	appearance, focused, minimum := k.look.TextArea, k.look.TextAreaFocus, float32(88)
	if layout == IndentedTextArea {
		appearance, focused, minimum = k.look.IndentedArea, k.look.IndentedAreaFocus, 0
	}
	color := widgetpaint.Color(appearance.Text).Alpha(0.55)
	var input *ui.TextAreaElement
	render := func() {
		controls.ResizableTextAreaView(c, value, controls.ResizableTextAreaOptions{
			FieldOptions: options, InitialHeight: appearance.Height, MinHeight: max(minimum, appearance.MinHeight),
		}, controls.ResizableTextAreaAppearance{
			Field: func(field ui.Element) { widgetpaint.Field(field, appearance, focused, nil, k.look.TransitionMs) },
			Input: func(field *ui.TextAreaElement) { input = field }, GripColor: &color,
		})
	}
	if layout == IndentedTextArea {
		padding := k.look.Indent.Padding
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(padding[0], padding[1:]...)).Children(render)
	} else {
		render()
	}
	return input
}
