// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/modal"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/widgetpaint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

// Dialogs binds dialog surfaces and actions to a single window.
type Dialogs struct {
	recipe *controls.Kit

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
	if k.recipe != nil {
		return k.recipe.PaintCommand(c, ui.ButtonBase(), options)
	}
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

// A complete desktop appearance already includes its panel, typography and
// action states. Only high contrast needs the alternate palette.
func (k *Dialogs) useRecipe(c *ui.Context) bool {
	if k.recipe == nil {
		return false
	}
	return !hasDesktopPaint(k.recipe) || c.Preferences().HighContrast
}

// Keep host sizing and spacing. Let exactly one renderer own material and ink.
func (k *Dialogs) paintPanel(c *ui.Context, panel ui.Element, appearance theme.WidgetStyle) {
	if !k.useRecipe(c) {
		if k.recipe != nil {
			appearance = k.recipe.DesktopOverlay("dialog", appearance, c.Preferences().ReduceTransparency)
		}
		widgetpaint.Paint(panel, appearance)
		return
	}
	k.recipe.PaintDialog(c, panel).Style(style.Padding(appearance.Padding[0], appearance.Padding[1:]...))
}

func (k *Dialogs) title(c *ui.Context, label string, heading theme.WidgetStyle) ui.Element {
	if k.useRecipe(c) {
		return k.recipe.DialogTitle(c, label)
	}
	return formText(c, label, heading)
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
		k.paintPanel(c, panel, appearance)
		ui.Column().Style(style.Gap(12)).Children(func() {
			if options.CloseLabel == "" {
				ui.Row().Style(style.Align(style.Center)).Children(func() {
					k.title(c, options.Title, heading).Style(style.Grow(1))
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
		k.title(c, title, k.look.EditorTitle).Style(style.Grow(1))
		appearance, symbol := k.look.Close, k.look.CloseIcon
		disabled := func() bool { return busy != nil && busy() }
		button := ui.ButtonBase().Label(label).Disabled(disabled).
			Style(style.Width(appearance.Width), style.Height(appearance.Height), style.Align(style.Center), style.Justify(style.Center),
				style.Cursor(style.CursorPointer), style.Disabled(style.Cursor(style.CursorDefault)))
		modal.CloseHint(button, label)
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
	// The primaryButton recipe owns normal, hovered and pressed ink even
	// when the panel has a more detailed Native material.
	if k.recipe != nil {
		appearance.Button = func(button ui.Element, label string, confirm bool) {
			k.recipe.PaintCommand(c, button, controls.CommandOptions{Label: label, Primary: confirm})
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
	actions := controls.DialogActionsOptions{
		CancelLabel: options.CancelLabel, ConfirmLabel: options.ConfirmLabel,
		Busy: options.Busy, FocusCancel: true, OnCancel: func() { open.Set(false) }, OnConfirm: options.Confirm,
	}
	if k.recipe != nil {
		k.DialogView(c, open, options.DialogViewOptions, func() {
			if k.useRecipe(c) {
				ui.Text(options.Message).Style(style.Width(style.Fill), style.Wrap(true))
			} else {
				message := k.look.ConfirmationMessage
				if options.Layout == EditorDialog {
					message = k.look.Prompt
				}
				formText(c, options.Message, message).Style(style.Width(style.Fill), style.Wrap(true))
			}
		}, func() { k.DialogActions(c, options.Layout, actions) })
		return
	}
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
		controls.DialogActions(actions, controls.DialogActionsAppearance{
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

// WithRecipe binds the scoped paint to a copy, retaining the host layout.
// A nil kit keeps the widget catalog in charge of all paint.
func (k *Dialogs) WithRecipe(kit *controls.Kit) *Dialogs {
	if k.recipe == kit {
		return k
	}
	bound := *k
	bound.recipe = kit
	return &bound
}
