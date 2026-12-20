// SPDX-License-Identifier: MIT

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) tool(input theme.WidgetStyle, selected bool, state string) theme.WidgetStyle {
	s := k.skin
	w := k.recipe.DesktopPaint("button", input, controls.DesktopState{
		Selected: selected, Hovered: state == "hover", Pressed: state == "pressed",
	})
	w.Padding = [4]float32{}
	if s.spec.Extends != "" {
		w.Radius = s.geometry.ToolRadius
	}
	switch s.spec.Controls.Toolbar {
	case "circle":
		w.Width = w.Height
		w.Radius = w.Height / 2
		w.BorderWidth = 0
		if selected && state == "default" {
			w.Fill, w.Text, w.Gradient = k.color("accent"), k.color("onAccent"), nil
		}
	case "bare":
		w.Radius, w.Shadows, w.BorderWidth, w.Gradient = 0, nil, 0, nil
		if state == "default" {
			w.Fill, w.Text = [4]uint8{}, k.color("text")
		}
		if selected {
			w.Text = k.color("accent")
			edge(&w, k.color("accent"), 0, 0, 2, 0)
		}
	}
	if selected {
		w = s.decorate(w, "toolbar", "selected")
	} else {
		w = s.decorate(w, "toolbar", "default")
	}
	if state != "default" {
		w = s.apply(w, "toolbar", state)
	}
	return w
}

func (k Styles) styleToolbar(a *theme.ToolbarAppearance) {
	s := k.skin
	delta := s.spacing()
	size := float32(30)
	if s.geometry.ToolSize > 0 {
		size = s.geometry.ToolSize
	}
	size = max(24, size+delta)
	a.Row.Height = size + 4
	a.Frame.RowGap, a.Frame.Padding = 7+delta, [4]float32{9 + delta, 12, 7 + delta, 12}
	a.Title.Size, a.Title.Weight, a.Title.LetterSpacing = 17, 700, 0
	a.Button.Width, a.Button.Height = size, size
	states := func(input theme.WidgetStyle, selected bool) (theme.WidgetStyle, *theme.WidgetStyle, *theme.WidgetStyle) {
		hover, pressed := k.tool(input, selected, "hover"), k.tool(input, selected, "pressed")
		return k.tool(input, selected, "default"), &hover, &pressed
	}
	a.Selected, a.SelectedHover, a.SelectedPressed = states(a.Button, true)
	a.Button, a.Hover, a.Pressed = states(a.Button, false)
	a.NavigationSelected = k.tool(a.NavigationButton, true, "default")
	a.NavigationButton = k.tool(a.NavigationButton, false, "default")
	a.JumpHover, a.Jump = k.tool(a.Jump, false, "hover"), k.tool(a.Jump, false, "default")
	a.Filter, a.SelectedFilter = k.tab(a.Filter, false, false), k.tab(a.Filter, true, false)
	a.Filters.ColumnGap = 6
	for _, q := range []*theme.QueryAppearance{&a.Query, &a.PanelQuery, &a.ContentQuery, &a.RailQuery, &a.PopupQuery} {
		w := k.recipe.DesktopField(q.Field)
		if s.spec.Extends != "" {
			w.Height, w.Radius = s.geometry.SearchHeight, s.geometry.SearchRadius
		}
		w.Height = max(30, w.Height+delta)
		w.Size = float32(k.tokens.FontSize)
		q.Placeholder.Text, q.Icon.Text = k.color("muted"), k.color("muted")
		q.Icon.Width, q.Icon.Height, q.Icon.Left = 15, 15, 11
		w.Padding = [4]float32{0, 12, 0, 34}
		switch s.spec.Controls.Search {
		case "capsule":
			w.Radius = w.Height / 2
			q.Icon.Left, w.Padding[3] = 14, 37
		case "underline":
			w.Fill, w.Radius, w.Shadows = [4]uint8{}, 0, nil
			q.Icon.Left, w.Padding[3] = 3, 26
			edge(&w, k.color("border"), 0, 0, 1, 0)
		}
		q.Field = s.decorate(w, "search", "default")
	}
}

func (k Styles) tab(input theme.WidgetStyle, selected, hover bool) theme.WidgetStyle {
	s := k.skin
	w := k.recipe.DesktopPaint("tab", input, controls.DesktopState{Selected: selected, Hovered: hover})
	w.Weight, w.Uppercase, w.LetterSpacing = 500, false, 0
	w.Size = max(12, float32(k.tokens.FontSize)-1)
	if selected {
		w.Weight = 600
	}
	if s.spec.Extends != "" {
		w.Height, w.Radius = s.geometry.TabHeight, s.geometry.TabRadius
	}
	w.Height = max(26, w.Height+s.spacing())
	w.Padding = [4]float32{0, 9, 0, 9}
	switch s.spec.Controls.Tabs {
	case "line":
		w.Radius, w.Shadows, w.BorderWidth = 0, nil, 0
		if selected {
			edge(&w, k.color("accent"), 0, 0, 2, 0)
		}
	case "pill":
		w.Radius, w.BorderWidth = w.Height/2, 0
	}
	if selected {
		return s.decorate(w, "tab", "selected")
	}
	return s.decorate(w, "tab", "default")
}

func (k Styles) styleCharacters(a *theme.CharactersAppearance) {
	a.Tab, a.TabActive = k.tab(a.Tab, false, false), k.tab(a.Tab, true, false)
	a.GroupTitle.Uppercase, a.GroupTitle.LetterSpacing = false, 0
	a.GroupTitle.Text = k.color("muted")
	a.Tile.Radius = min(a.Tab.Radius, 10)
	hover, pressed := a.Tile, a.Tile
	hover.Fill, pressed.Fill = k.color("selected"), k.color("border")
	a.TileHover, a.TilePressed = &hover, &pressed
}
