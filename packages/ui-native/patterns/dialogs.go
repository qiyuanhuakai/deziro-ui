// SPDX-License-Identifier: MIT

package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Dialogs binds dialog surfaces and actions to a single window.
type Dialogs struct {
	look   theme.DialogAppearance
	scroll theme.ScrollDialogAppearance
}

// NewDialogs binds a host font and live material opacity to independent styles.
func NewDialogs(look theme.DialogAppearance, scroll theme.ScrollDialogAppearance, font string, opacity func() int) *Dialogs {
	if font != "" || opacity != nil {
		for _, part := range []*theme.WidgetStyle{
			&look.Confirmation,
			&look.ConfirmationBackdrop,
			&look.ConfirmationTitle,
			&look.ConfirmationMessage,
			&look.Cancel,
			&look.Primary,
			&look.Editor,
			&look.EditorBackdrop,
			&look.EditorTitle,
			&look.Heading,
			&look.Close,
			&look.CloseIcon,
			&look.Field,
			&look.FieldLabel,
			&look.Input,
			&look.Prompt,
			&look.PromptActions,
			&look.PromptCancel,
			&look.PromptPrimary,
			&scroll.Backdrop,
			&scroll.Panel,
			&scroll.Title,
			&scroll.Field,
			&scroll.Label,
			&scroll.Choices,
			&scroll.Choice,
			&scroll.ChoiceSelected,
			&scroll.ChoiceHover,
			&scroll.ChoiceSelectedHover,
			&scroll.Radio,
			&scroll.RadioChecked,
			&scroll.Input,
			&scroll.InputFocus,
			&scroll.PathRow,
			&scroll.Browse,
			&scroll.BrowseHover,
			&scroll.Actions,
			&scroll.Cancel,
			&scroll.CancelHover,
			&scroll.Submit,
			&scroll.SubmitHover,
			&scroll.SubmitDisabled,
			&scroll.Preview,
			&scroll.PreviewRow,
			&scroll.Check,
			&scroll.CheckSelected,
			&scroll.Mark,
			&scroll.MarkChecked,
			&scroll.MarkHover,
			&scroll.Error,
		} {
			*part = widgetpaint.WithHost(*part, font, opacity)
		}
	}
	return &Dialogs{look: look, scroll: scroll}
}

func (k *Dialogs) command() controls.CommandButton {
	return controls.CommandButton{Style: k.look.Cancel, TransitionMs: k.look.TransitionMs}
}

func (k *Dialogs) Button(c *ui.Context, options controls.CommandOptions) ui.Element {
	return k.command().Button(c, options)
}

type DialogLayout uint8

const (
	EditorDialog DialogLayout = iota
	ConfirmationDialog
	ScrollableDialog
)

type DialogViewOptions struct {
	Title, CloseLabel string
	Busy              func() bool
	Layout            DialogLayout
}

// DialogView preserves preset geometry for editor, confirmation and scrollable
// layouts. The caller supplies the content, open state and application actions.
func (k *Dialogs) DialogView(c *ui.Context, open *ui.Signal[bool], options DialogViewOptions, body, footer func()) {
	controls.DialogView(open, controls.DialogOptions{Title: options.Title, Busy: options.Busy}, func(backdrop, panel ui.Element) {
		if options.Layout == ScrollableDialog {
			k.paintScrollableDialog(c, backdrop, panel, options.Title, body, footer)
			return
		}

		appearance, shade, heading := k.look.Editor, k.look.EditorBackdrop, k.look.EditorTitle
		if options.Layout == ConfirmationDialog {
			appearance, shade, heading = k.look.Confirmation, k.look.ConfirmationBackdrop, k.look.ConfirmationTitle
		}
		backdrop.Style(style.Background(widgetpaint.Color(shade.Fill)))
		panel.Style(style.Width(func() float32 {
			return min(max(0, c.Size().Get().Width-24), appearance.Width)
		}), style.MinHeight(appearance.Height))
		widgetpaint.Paint(panel, appearance)
		ui.Column().Style(style.Gap(12)).Children(func() {
			if options.CloseLabel == "" {
				ui.Row().Style(style.Align(style.Center)).Children(func() {
					formText(c, options.Title, heading).Style(style.Grow(1))
				})
			} else {
				k.dialogHeading(c, open, options.Title, options.CloseLabel, options.Busy)
			}
			body()
			if footer != nil {
				footer()
			}
		})
	})
}

func (k *Dialogs) dialogHeading(c *ui.Context, open *ui.Signal[bool], title, label string, busy func() bool) {
	heading := k.look.Heading
	ui.Row().Style(style.Width(style.Fill), style.MinHeight(heading.Height), style.Align(style.Start), style.Gap(heading.ColumnGap)).Children(func() {
		formText(c, title, k.look.EditorTitle).Style(style.Grow(1))
		appearance, symbol := k.look.Close, k.look.CloseIcon
		disabled := func() bool { return busy != nil && busy() }
		button := ui.ButtonBase().Label(label).Tooltip(label).Disabled(disabled).
			Style(style.Width(appearance.Width), style.Height(appearance.Height), style.Align(style.Center), style.Justify(style.Center),
				style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
		widgetpaint.Paint(button, appearance).Children(func() {
			ui.Icon(controls.Glyph("X")).Style(style.Width(symbol.Width), style.Height(symbol.Height), style.TextColor(widgetpaint.Color(symbol.Text))).PassThrough(true)
		})
		button.OnClick(func() {
			if !disabled() {
				open.Set(false)
			}
		})
	})
}

// DialogActions gives a cancel/confirm pair the selected layout's style.
func (k *Dialogs) DialogActions(c *ui.Context, layout DialogLayout, options controls.DialogActionsOptions) {
	appearance := controls.DialogActionsAppearance{
		Row: func(row ui.Element) { row.Style(style.Gap(6), style.Wrap(true)) },
		Button: func(button ui.Element, label string, _ bool) {
			k.command().Paint(c, button, controls.CommandOptions{Label: label})
		},
	}
	if layout == ScrollableDialog {
		actions := k.scroll.Actions
		appearance = controls.DialogActionsAppearance{
			Row: func(row ui.Element) {
				row.Style(style.Width(style.Fill), style.Shrink(0), style.MarginTop(actions.MarginTop),
					style.Gap(actions.ColumnGap), style.Wrap(true))
			},
			Button: func(button ui.Element, label string, confirm bool) {
				if confirm {
					k.paintAction(c, button, k.scroll.Submit, k.scroll.SubmitHover, k.scroll.SubmitDisabled, label)
				} else {
					k.paintAction(c, button, k.scroll.Cancel, k.scroll.CancelHover, k.scroll.Cancel, label)
				}
			},
		}
	}
	controls.DialogActions(options, appearance)
}

type ConfirmationOptions struct {
	DialogViewOptions
	Message, CancelLabel, ConfirmLabel string
	Confirm                            func()
}

// Confirmation draws a safe, initially focused cancel action. Confirm may
// leave the dialog open while an application completes the requested work.
func (k *Dialogs) Confirmation(c *ui.Context, open *ui.Signal[bool], options ConfirmationOptions) {
	k.DialogView(c, open, options.DialogViewOptions, func() {
		gap := float32(12)
		cancel, primary := k.look.Cancel, k.look.Primary
		if options.Layout == EditorDialog {
			cancel, primary = k.look.PromptCancel, k.look.PromptPrimary
			gap = k.look.PromptActions.ColumnGap
			message := k.look.Prompt
			formText(c, options.Message, message).Style(style.MarginBottom(max(0, message.MarginBottom-12)))
		} else {
			formText(c, options.Message, k.look.ConfirmationMessage)
			ui.Box().Style(style.Height(0))
		}
		controls.DialogActions(controls.DialogActionsOptions{
			CancelLabel: options.CancelLabel, ConfirmLabel: options.ConfirmLabel,
			Busy: options.Busy, FocusCancel: true, OnCancel: func() { open.Set(false) }, OnConfirm: options.Confirm,
		}, controls.DialogActionsAppearance{
			Row: func(row ui.Element) { row.Style(style.Width(style.Fill), style.Gap(gap)) },
			Button: func(button ui.Element, label string, confirm bool) {
				skin := cancel
				if confirm {
					skin = primary
				}
				widgetpaint.Paint(button.Style(style.Height(skin.Height)), widgetpaint.Interactive(c, button, skin, false, k.look.TransitionMs))
				button.Children(func() { formText(c, label, skin) })
			},
		})
	}, nil)
}

// NameField draws an editable or read-only name with its label.
func (k *Dialogs) NameField(c *ui.Context, value *ui.Signal[string], label string, readOnly func() bool) *ui.TextInputElement {
	field, labelStyle, inputStyle := k.look.Field, k.look.FieldLabel, k.look.Input
	var input *ui.TextInputElement
	ui.Column().Style(style.Width(style.Percent(100)), style.Gap(field.RowGap), style.MarginBottom(field.MarginBottom)).Children(func() {
		formText(c, label, labelStyle)
		input = ui.TextInputBase(value)
		if readOnly != nil {
			input.ReadOnly(readOnly)
		}
		input.Label(label).Style(style.Width(style.Percent(100)), style.Height(inputStyle.Height))
		widgetpaint.Paint(input.Element, inputStyle).Style(widgetpaint.FieldPadding(inputStyle), widgetpaint.Text(inputStyle))
	})
	return input
}
