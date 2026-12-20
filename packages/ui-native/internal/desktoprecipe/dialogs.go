// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) Dialogs(a *theme.DialogAppearance, s *theme.ScrollDialogAppearance) {
	w := panel(d.tone("#fffffff0", "#1e1e1ecc"), d.tone("#3c3c4133", "#ffffff1a"), 12)
	w.Width, w.Height, w.Padding = 400, 173, box{24, 24, 24, 24}
	w.Shadows = []theme.Shadow{depth(rgb("#0f142333"), 0, 14, 32, 0)}
	if d.Dark {
		w.Shadows = []theme.Shadow{depth(rgb("#00000073"), 0, 10, 40, 0)}
	}
	shade := widget{Opacity: 1, Fill: d.tone("#15151d3d", "#0000008f")}
	heading, message := d.label(18, 800), d.label(14, 400)
	message.Text, message.LineHeight = d.muted, 1.6
	cancel := panel(d.tone("#ffffffc7", "#4a4c55d1"), d.tone("#3b3b4438", "#ffffff2e"), 10)
	cancel.Text, cancel.Font, cancel.Weight, cancel.Size = d.ink, d.font, 600, 14
	cancel.Padding, cancel.Height = box{10, 24, 10, 24}, 41
	if d.Glass {
		amount := float32(.14)
		w.Fill, w.Border, w.Radius = d.tone("#ffffffa3", "#2529349d"), d.tone("#3a3a421f", "#ffffff14"), 16
		w.Height, w.Padding = 147, box{20, 22, 20, 22}
		w.BackdropBlur, w.BackdropBlurOpacity = .8, &amount
		w.FillRange = &theme.ColorRange{Clear: d.tone("#ffffff80", "#2629346b"), Full: d.tone("#ffffffb7", "#252833b8")}
		w.Shadows = []theme.Shadow{inset(d.tone("#1122440f", "#0000003d"), 0, -1, 0, 0), inset(d.tone("#ffffffd9", "#ffffff29"), 0, 1, 0, 0), depth(d.tone("#ffffff66", "#ffffff0f"), 0, 1, 0, 0), inset(d.tone("#ffffff26", "#ffffff0a"), 0, 0, 0, 1), depth(d.tone("#10213a1f", "#00000061"), 0, 16, 48, 0)}
		shade.Fill = d.tone("#0000002e", "#0000006b")
		heading = d.label(17, 700)
		message = d.label(13, 400)
		message.LineHeight = 1.55
		cancel.Fill, cancel.Border = d.tone("#ffffff7a", "#32363f85"), w.Border
		cancel.Height, cancel.Padding = 37, box{8, 18, 8, 18}
		cancel.Shadows = []theme.Shadow{inset(d.tone("#00000008", "#00000014"), 0, -1, 0, 0), inset(d.tone("#ffffff80", "#ffffff0a"), 0, 1, 0, 0)}
	}
	primary := cancel.Clone()
	a.Confirmation, a.ConfirmationBackdrop, a.ConfirmationTitle, a.ConfirmationMessage = w, shade, heading, message
	a.Primary, a.Cancel = primary, cancel
	a.Editor, a.EditorBackdrop, a.EditorTitle = w.Clone(), widget{Opacity: 1, Fill: rgb("#00000073")}, d.label(15, 800)
	a.Editor.Height, a.Editor.Padding = 146, box{16, 16, 16, 16}
	a.Heading = widget{Opacity: 1, ColumnGap: 6, Height: 24}
	a.Close = d.tool(false, false)
	a.Close.Width, a.Close.Height, a.Close.Padding = 24, 24, box{6, 6, 6, 6}
	a.CloseIcon = widget{Opacity: 1, Width: 8, Height: 18, Text: d.ink}
	a.Field, a.FieldLabel = widget{Opacity: 1, RowGap: 7, MarginBottom: 16}, d.label(12, 400)
	a.Input = d.well()
	a.Input.Border = rgb("#0a84ff99")
	a.Input.Shadows = []theme.Shadow{depth(rgb("#0a82ff33"), 0, 0, 0, 3)}
	a.Prompt, a.PromptActions, a.PromptCancel, a.PromptPrimary = message, widget{ColumnGap: 8, Opacity: 1}, cancel.Clone(), primary.Clone()
	a.Prompt.Size, a.Prompt.MarginBottom = 13, 16
	if d.Glass {
		a.Editor, a.EditorBackdrop.Fill, a.EditorTitle = w.Clone(), rgb("#00000033"), heading
		a.Editor.Height, a.Heading.Height = 160, 30
		a.Input = d.query().Field
		a.Input.Border = rgb("#0b84ff8f")
		a.Input.Shadows = []theme.Shadow{depth(d.tone("#0c83ff29", "#0a82ff33"), 0, 0, 0, 3)}
		a.PromptActions.ColumnGap, a.Prompt.MarginBottom = 10, 18
	}
	a.Input.Text, a.Input.Size, a.Input.Weight, a.Input.Font = d.ink, 14, 700, d.font
	a.Input.Height, a.Input.Padding = 37, box{8, 8, 8, 8}
	for _, w := range []*widget{&a.PromptCancel, &a.PromptPrimary} {
		w.Size, w.Height = 12, 34
		if !d.Glass {
			w.Height, w.Padding = 32, box{7, 12, 7, 12}
		}
	}
	d.scrollDialog(s, cancel, primary)
}

func (d Design) scrollDialog(s *theme.ScrollDialogAppearance, cancel, primary widget) {
	panelStyle := panel(d.tone("#fffffff2", "#1e1e1ecc"), d.tone("#ffffffa8", "#ffffff1a"), 14)
	panelStyle.Width, panelStyle.Padding = 500, box{18, 20, 18, 20}
	panelStyle.Shadows = []theme.Shadow{depth(d.tone("#00000033", "#00000073"), 0, 10, 40, 0)}
	s.Backdrop = widget{Opacity: 1, Fill: d.tone("#0000002e", "#0000005c")}
	s.Title = d.label(17, 700)
	s.Title.Radius, s.Title.LineHeight, s.Title.MarginBottom = 4, 1.35, 14
	if d.Glass {
		amount := float32(.14)
		panelStyle.Fill, panelStyle.Border, panelStyle.Radius = d.tone("#ffffff45", "#0f121854"), cancel.Border, 16
		panelStyle.FillRange = &theme.ColorRange{Clear: d.tone("#ffffff3d", "#1111174d"), Full: d.tone("#ffffff49", "#11111758")}
		panelStyle.BackdropBlur, panelStyle.BackdropBlurOpacity = .8, &amount
		panelStyle.Shadows = []theme.Shadow{inset(d.tone("#ffffffa6", "#ffffff29"), 0, 1, 0, 0), depth(d.tone("#141d3b1a", "#0000003d"), 0, 4, 12, 0)}
		s.Backdrop.Fill = color{}
		s.Title.Fill, s.Title.Padding = d.tone("#ffffffc7", "#0f1218c7"), box{0, 4, 0, 4}
		cancel.Fill, cancel.Text = d.tone("#ffffffb8", "#21232ec2"), d.tone("#111217", "#f9faff")
		s.Title.Text = cancel.Text
	}
	s.Panel = panelStyle
	s.Cancel, s.Submit = cancel.Clone(), primary.Clone()
	for _, w := range []*widget{&s.Cancel, &s.Submit} {
		w.Height, w.Size, w.Padding = 34, 12, box{8, 16, 8, 16}
		if !d.Glass {
			w.Radius = 8
		}
	}
	s.Actions = widget{ColumnGap: 8, MarginTop: 4, Opacity: 1}
	s.CancelHover, s.SubmitHover, s.SubmitDisabled = s.Cancel.Clone(), s.Submit.Clone(), s.Submit.Clone()
	s.CancelHover.Fill, s.CancelHover.Border = d.tone("#fffffff2", "#565963e6"), d.tone("#0983ff52", "#70bfff80")
	s.SubmitDisabled.Opacity = .5
	if d.Glass {
		s.CancelHover.Fill, s.CancelHover.Border = d.tone("#ffffffe0", "#303441e6"), d.tone("#3c3c4133", "#ffffff29")
	}
	s.Input = s.Cancel.Clone()
	s.Input.Height, s.Input.Padding, s.Input.Weight = 28, box{6, 8, 6, 8}, 400
	s.InputFocus = s.Input.Clone()
	s.InputFocus.Border = d.blue
	s.Browse, s.BrowseHover = s.Cancel.Clone(), s.CancelHover.Clone()
	s.Label = d.label(12, 600)
}
