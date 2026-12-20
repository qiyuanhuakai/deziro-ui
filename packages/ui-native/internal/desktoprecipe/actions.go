// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) actions(a *theme.FormAppearance) {
	a.Cards = widget{ColumnGap: 8, Opacity: 1}
	a.Card, a.CardHover, a.SelectedCard = d.tool(false, false), d.tool(false, true), d.tool(true, false)
	for _, w := range []*widget{&a.Card, &a.CardHover, &a.SelectedCard} {
		w.Height, w.Size, w.Weight, w.Padding = 36, 12, 700, box{6, 6, 6, 6}
	}

	// Settings actions use the same two-pixel edge as the toolbar.
	a.Commands = widget{Opacity: 1, ColumnGap: 8, RowGap: 8, MarginTop: 10, MarginBottom: 10}
	a.Command, a.CommandHover = d.tool(false, false), d.tool(false, true)
	for _, w := range []*widget{&a.Command, &a.CommandHover} {
		w.Height, w.ColumnGap, w.RowGap, w.Size, w.Weight, w.Padding = 34, 6, 6, 12, 600, box{7, 12, 7, 12}
	}
	a.CommandDisabled = a.Command.Clone()
	a.CommandDisabled.Opacity = .6
	a.FooterButton = d.section()
	a.FooterButton.Text, a.FooterButton.Font = d.ink, d.font
	a.FooterButton.Size, a.FooterButton.Weight, a.FooterButton.Height, a.FooterButton.Padding = 13, 600, 39, box{10, 16, 10, 16}
	hover, pressed := a.FooterButton.Clone(), a.FooterButton.Clone()
	hover.TranslateY, pressed.TranslateY = -1, 1
	a.FooterButtonHover, a.FooterButtonPressed = &hover, &pressed
	a.FooterLink = d.label(11, 600)
	a.FooterLink.Height, a.FooterLink.Text, a.FooterLink.Opacity, a.FooterLink.Padding = 19, d.blue, .7, box{2, 4, 2, 4}
	link, down := a.FooterLink, a.FooterLink
	link.Opacity, down.Opacity, down.TranslateY = 1, 1, 1
	a.FooterLinkHover, a.FooterLinkPressed = &link, &down
	a.Caption = d.label(13, 600)
	a.Caption.Text, a.Caption.LetterSpacing = d.muted, .5
}

func (d Design) shortcuts(a *theme.FormAppearance) {
	a.ShortcutEditor = widget{Opacity: 1, Padding: box{6, 0, 0, 0}, RowGap: 6}
	a.ShortcutHeader = d.label(14, 700)
	a.ShortcutHeader.Height, a.ShortcutHeader.ColumnGap, a.ShortcutHeader.RowGap = 34, 12, 8
	a.ShortcutRemove = d.tool(false, false)
	a.ShortcutRemove.Width, a.ShortcutRemove.Height = 24, 24
	a.ShortcutRow = a.Row.Clone()
	a.ShortcutRow.Height, a.ShortcutRow.RowGap, a.ShortcutRow.Margin = 0, 6, box{0, 0, 0, 18}
	a.ShortcutGroup = widget{Opacity: 1, Height: 26, Radius: 10, ColumnGap: 8, RowGap: 8, Margin: box{2, 0, 0, 0}, Padding: box{2, 2, 2, 2}}
	a.ShortcutError = d.label(12, 400)
	a.ShortcutError.Margin, a.ShortcutError.Text = box{4, 0, 4, 0}, rgb("#dc3545")
	key := panel(d.tone("#ffffffe0", "#4a4c56d6"), d.tone("#3e3e4242", "#ffffff33"), 8)
	key.Height, key.Size, key.Weight, key.Padding = 22, 11, 700, box{0, 7.15, 0, 7.15}
	key.Text, key.Font, key.Uppercase, key.LetterSpacing = d.ink, d.font, true, .22
	recording := key
	if d.Glass {
		key.Fill, key.Border = d.tone("#ffffff85", "#2e303a80"), d.tone("#3a3a421f", "#ffffff14")
		key.Shadows = []theme.Shadow{inset(d.tone("#00000008", "#0000000f"), 0, -1, 0, 0), inset(d.tone("#ffffff99", "#ffffff0a"), 0, 1, 0, 0), depth(d.tone("#1122440f", "#00000029"), 0, 1, 2, 0)}
		recording.Fill, recording.Border = d.tone("#ffffff61", "#2e313959"), d.tone("#3d3d432e", "#ffffff1f")
		recording.Shadows = []theme.Shadow{inset(d.tone("#1a1a4014", "#00000033"), 0, 1, 3, 0)}
	} else {
		key.Shadows = []theme.Shadow{inset(d.tone("#ffffffe6", "#ffffff14"), 0, 1, 0, 0), depth(d.tone("#1010191f", "#00000047"), 0, 1, 2, 0)}
		if d.Dark {
			key.Shadows[1].Values[2] = 4
		}
		recording.Fill, recording.Border = d.tone("#0787ff24", "#0b85ff47"), d.tone("#0b85ff5c", "#70bfff94")
		recording.Shadows = []theme.Shadow{inset(d.tone("#0a82ff33", "#6ebeff33"), 0, 0, 0, 1)}
	}
	a.Keycap, a.RecordingKeycap = key, recording
}

func (d Design) readout(a *theme.FormAppearance) {
	a.Readout = widget{Opacity: 1, Padding: box{6, 0, 0, 0}, RowGap: 6}
	a.ReadoutLabel = d.label(14, 700)
	a.ReadoutLabel.Uppercase = true
	normal := panel(d.tone("#ffffffc7", "#4a4c55d1"), d.tone("#3b3b4438", "#ffffff2e"), 8)
	value := panel(d.tone("#ffffffd1", "#ffffff0d"), d.tone("#3c3c4133", "#ffffff1a"), 10)
	if d.Glass {
		normal = d.query().Field
		value.Fill, value.Border = d.tone("#ffffff47", "#1a1c26c7"), d.divider
		glass(&value, d.tone("#ffffff6e", "#191c26"))
		value.Shadows = []theme.Shadow{inset(d.tone("#1a1a330a", "#0000001f"), 0, 1, 2, 0)}
	}
	normal.Text, normal.Font, normal.ColumnGap, normal.Size, normal.Weight = d.ink, d.font, 6, 11, 600
	normal.Height, normal.Padding = 26, box{4, 10, 4, 10}
	hover := normal.Clone()
	hover.Fill, hover.Border = d.tone("#fffffff2", "#565963e6"), d.tone("#0983ff52", "#70bfff80")
	if d.Glass {
		hover.Fill, hover.Border = d.tone("#ffffff98", "#323640db"), d.tone("#3c3c4133", "#ffffff29")
		hover.FillRange = &theme.ColorRange{Clear: d.tone("#ffffff2f", "#46465533"), Full: d.tone("#ffffffd1", "#32353ff2")}
	}
	a.Action, a.ActionHover = normal, hover
	value.Size, value.Weight, value.Padding, value.Text = 12, 700, box{8, 12, 8, 12}, d.ink
	value.UsesMonoFont, value.Font = true, a.Value.Font
	a.Value, a.ValueHover = value, value.Clone()
}
