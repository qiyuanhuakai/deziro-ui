// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) highlights() []theme.Shadow {
	return []theme.Shadow{
		inset(d.tone("#00000008", "#00000026"), 0, -1, 0, 0),
		inset(d.tone("#ffffff80", "#ffffff14"), 0, 1, 0, 0),
	}
}

// A tool is not a primary action: its idle face shares the window tint,
// while selection survives even on a completely clear window.
func (d Design) tool(active, hover bool) widget {
	w := panel(d.tone("#ffffffb3", "#3d4049b8"), d.tone("#3b3b433d", "#ffffff24"), 9)
	w.BorderWidth, w.Text, w.Font = 2, d.ink, d.font
	if d.Glass {
		w.Shadows = d.highlights()
		switch {
		case active:
			w.Fill, w.Text, w.Border = d.tone("#0787ff24", "#0b85ff2e"), d.tone("#0a84ff", "#4d9fff"), d.tone("#0a84ff66", "#0984ff70")
			w.Shadows = append([]theme.Shadow{depth(rgb("#0d80ff14"), 0, 0, 8, 0)}, w.Shadows...)
		case hover:
			w.Fill, w.Border = d.tone("#0000000a", "#ffffff0f"), d.tone("#3d3d432e", "#ffffff24")
		default:
			w.Fill, w.Border = d.tone("#ffffffd9", "#282b36eb"), d.tone("#3a3a421f", "#ffffff14")
			glass(&w, d.tone("#ffffff", "#282b36"))
		}
	} else if active {
		w.Fill, w.Text, w.Border = d.tone("#0a84ff", "#0b85ff47"), d.tone("#ffffff", "#a9d7ff"), d.tone("#086fe6e6", "#6fbeff9e")
		if !d.Dark {
			w.Shadows = []theme.Shadow{depth(rgb("#0c83ff42"), 0, 4, 10, 0)}
		}
	} else if hover {
		w.Fill, w.Border = d.tone("#0d80ff14", "#565963e6"), d.tone("#0886ff3d", "#70bfff80")
	}
	return w
}

func (d Design) query() theme.QueryAppearance {
	w := d.well()
	w.Height, w.Size, w.Weight, w.Font, w.Text = 41, 14, 700, d.font, d.ink
	w.Padding = box{10, 10, 10, 36}
	if !d.Glass {
		w.Shadows = []theme.Shadow{inset(d.tone("#ffffffb8", "#ffffff14"), 0, 1, 0, 0)}
	} else if d.Dark {
		darkGlass(&w, "#2d303a", 88, 32, 37, 45, 47, 50, 53, 59, 65, 68, 74, 100)
	}
	return theme.QueryAppearance{Field: w, Placeholder: widget{Text: rgb("#757575"), Opacity: 1},
		Icon: widget{Width: 14, Height: 14, Text: d.ink, Left: 12, Opacity: 1}}
}

func (d Design) Toolbar(a *theme.ToolbarAppearance) {
	frame := widget{RowGap: 8, Padding: box{16, 0, 16, 0}, BorderWidths: &box{0, 0, 1, 0}, Opacity: 1,
		Fill: d.tone("#ffffff8f", "#2d2e358f"), Border: d.tone("#3c3c4133", "#ffffff1f")}
	if d.Glass {
		frame.Fill, frame.Border = d.tone("#ffffff66", "#1f202a9e"), d.tone("#3a3a421f", "#ffffff14")
		glass(&frame, d.tone("#ffffff9d", "#1e212af3"))
		frame.Shadows = d.highlights()
		amount := float32(.14)
		frame.BackdropBlur, frame.BackdropBlurOpacity = .8, &amount
	}
	a.Frame = frame
	a.Row = widget{Opacity: 1, Height: 32, Padding: box{0, 16, 0, 16}}
	a.Title = d.label(16, 900)
	button := func(active, hover, pressed bool) widget {
		w := d.tool(active, hover)
		w.Width, w.Height, w.Padding, w.Size, w.Weight = 32, 32, box{6, 6, 6, 6}, 13.33, 400
		if active || pressed {
			w.TranslateX, w.TranslateY = 2, 2
		} else if hover {
			w.TranslateY = -1
		}
		return w
	}
	a.Button, a.Selected = button(false, false, false), button(true, false, false)
	hover, pressed := button(false, true, false), button(false, true, true)
	selectedHover, selectedPressed := a.Selected.Clone(), a.Selected.Clone()
	a.Hover, a.Pressed, a.SelectedHover, a.SelectedPressed = &hover, &pressed, &selectedHover, &selectedPressed

	a.RailItem, a.RailSelected = d.rail()
	a.OptionRadius = 5.4
	a.Search = widget{MarginTop: 4, Padding: box{0, 16, 0, 16}, Opacity: 1}
	a.Query = d.query()
	for _, q := range []*theme.QueryAppearance{&a.PanelQuery, &a.ContentQuery, &a.RailQuery, &a.PopupQuery} {
		*q = d.query()
		q.Field.Height, q.Field.Size, q.Field.Weight = 32, 12, 400
		q.Field.Padding = box{6, 10, 6, 32}
		q.Icon.Left = 10
	}
	a.Filters = widget{ColumnGap: 6, Padding: box{8, 0, 4, 0}, Opacity: 1}
	a.Filter, a.SelectedFilter = d.tool(false, false), d.tool(true, false)
	for _, w := range []*widget{&a.Filter, &a.SelectedFilter} {
		w.Padding, w.Height, w.Size, w.Weight = box{4, 8, 4, 8}, 28, 11, 400
	}
	a.Filter.Opacity = .7
	a.Navigation = widget{Opacity: 1, Height: 30, ColumnGap: 2, Padding: box{0, 7, 0, 3}}
	a.NavigationButton, a.NavigationSelected = d.tool(false, false), d.tool(true, false)
	a.NavigationSelected.TranslateX, a.NavigationSelected.TranslateY = 2, 2
	for _, w := range []*widget{&a.NavigationButton, &a.NavigationSelected} {
		w.Width, w.Height = 27, 27
	}
	a.PickerTrigger = d.tool(false, false)
	a.PickerTrigger.Padding, a.PickerTrigger.Size, a.PickerTrigger.Weight = box{3, 6, 3, 6}, 12, 600
	a.Jump, a.JumpHover = d.tool(false, false), d.tool(false, true)
	for _, w := range []*widget{&a.Jump, &a.JumpHover} {
		w.Width, w.Height, w.Radius, w.Padding = 36, 36, 999, box{8, 8, 8, 8}
	}
}
