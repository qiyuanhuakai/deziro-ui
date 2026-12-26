// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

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
	if k.design != nil && (s.spec.Controls.Toolbar == "" || s.spec.Controls.Toolbar == "button") {
		apply := func(w theme.WidgetStyle, selected bool, state string) theme.WidgetStyle {
			if s.spec.Extends != "" {
				w.Radius = s.geometry.ToolRadius
				w.Height, w.Width = s.geometry.ToolSize, s.geometry.ToolSize
			}
			if selected {
				w = s.decorate(w, "toolbar", "selected")
				if state != "default" {
					w = s.apply(w, "toolbar", state)
				}
				return w
			}
			return s.decorate(w, "toolbar", state)
		}
		a.Button, a.Selected = apply(a.Button, false, "default"), apply(a.Selected, true, "default")
		for _, pair := range []struct {
			w        *theme.WidgetStyle
			selected bool
			state    string
		}{
			{a.Hover, false, "hover"}, {a.Pressed, false, "pressed"}, {a.SelectedHover, true, "hover"}, {a.SelectedPressed, true, "pressed"},
		} {
			if pair.w != nil {
				*pair.w = apply(*pair.w, pair.selected, pair.state)
			}
		}
		a.NavigationButton, a.NavigationSelected = apply(a.NavigationButton, false, "default"), apply(a.NavigationSelected, true, "default")
		a.Jump, a.JumpHover = apply(a.Jump, false, "default"), apply(a.JumpHover, false, "hover")
		if s.spec.Extends != "" {
			a.Row.Height = a.Button.Height
		}
	} else {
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
	}
	if k.design == nil || s.spec.Controls.Tabs == "pill" || s.spec.Controls.Tabs == "line" {
		a.Filter, a.SelectedFilter = k.tab(a.Filter, false, false), k.tab(a.Filter, true, false)
		a.Filters.ColumnGap = 6
	}
	if s.spec.Controls.Toolbar == "console" {
		a.Console = true
		a.Frame.Fill, a.Frame.Text = k.color("background"), k.color("accent")
		a.Frame.Padding, a.Frame.RowGap = [4]float32{10, 14, 12, 14}, 8
		a.Title.LetterSpacing, a.Title.Weight = .65, 750
		a.Filter.Height, a.SelectedFilter.Height = 26+delta, 26+delta
		a.Filter.Padding, a.SelectedFilter.Padding = [4]float32{0, 8, 0, 8}, [4]float32{0, 8, 0, 8}
	}
	for _, q := range []*theme.QueryAppearance{&a.Query, &a.PanelQuery, &a.ContentQuery, &a.RailQuery, &a.PopupQuery} {
		w := q.Field
		if k.design == nil {
			w = k.recipe.DesktopField(w)
		}
		if s.spec.Extends != "" {
			w.Height, w.Radius = s.geometry.SearchHeight, s.geometry.SearchRadius
		}
		if k.design == nil {
			w.Height = max(30, w.Height+delta)
			w.Size = float32(k.tokens.FontSize)
			q.Placeholder.Text, q.Icon.Text = k.color("muted"), k.color("muted")
			q.Icon.Width, q.Icon.Height, q.Icon.Left = 15, 15, 11
			w.Padding = [4]float32{0, 12, 0, 34}
		}
		switch s.spec.Controls.Search {
		case "capsule":
			w.Radius = w.Height / 2
			q.Icon.Left, w.Padding[3] = 14, 37
		case "underline":
			w.Fill, w.Radius, w.Shadows, w.FillRange = [4]uint8{}, 0, nil, nil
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
	if k.design != nil && k.skin.spec.Controls.Tabs != "line" && k.skin.spec.Controls.Tabs != "pill" {
		if k.skin.spec.Extends != "" {
			a.Tab.Height, a.TabActive.Height = k.skin.geometry.TabHeight, k.skin.geometry.TabHeight
			a.Tab.Radius, a.TabActive.Radius = k.skin.geometry.TabRadius, k.skin.geometry.TabRadius
		}
		a.Tab = k.skin.decorate(a.Tab, "tab", "default")
		a.TabActive = k.skin.decorate(a.TabActive, "tab", "selected")
		return
	}
	a.Tab, a.TabActive = k.tab(a.Tab, false, false), k.tab(a.Tab, true, false)
	a.GroupTitle.Uppercase, a.GroupTitle.LetterSpacing = false, 0
	a.GroupTitle.Text = k.color("muted")
	a.Tile.Radius = min(a.Tab.Radius, 10)
	hover, pressed := a.Tile, a.Tile
	hover.Fill, pressed.Fill = k.color("selected"), k.color("border")
	a.TileHover, a.TilePressed = &hover, &pressed
}
