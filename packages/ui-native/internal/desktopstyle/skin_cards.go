// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (s *skinMode) spacing() float32 {
	switch s.spec.Density {
	case "compact":
		return -2
	case "relaxed":
		return 2
	}
	return 0
}

func (k Styles) color(role string) [4]uint8 {
	c, _ := k.recipe.PaletteColor(role)
	return c
}

func edge(w *theme.WidgetStyle, c [4]uint8, top, right, bottom, left float32) {
	w.Border, w.BorderWidth, w.BorderWidths = c, 0, &[4]float32{top, right, bottom, left}
}

func (k Styles) styleCards(a *theme.CardAppearance) {
	s := k.skin
	delta := s.spacing()
	if k.design != nil && delta <= 0 {
		delta = 0
	}
	makeState := func(w theme.WidgetStyle, state string, compact bool) theme.WidgetStyle {
		if k.design == nil {
			w = k.recipe.DesktopPaint("card", w, controls.DesktopState{
				Selected: state == "selected", Hovered: state == "hover", Pressed: state == "pressed",
			})
		}
		if s.spec.Extends != "" {
			w.Radius = s.geometry.CardRadius
		}
		w.Height += delta * 2
		if delta != 0 || k.design == nil {
			for i := range w.Padding {
				w.Padding[i] = max(2, w.Padding[i]+delta)
			}
		}
		switch s.spec.Controls.Cards {
		case "floating":
			w.Margin = [4]float32{3, 10, 5, 10}
			if compact {
				w.Margin = [4]float32{2, 8, 3, 8}
			}
			if len(w.Shadows) == 0 {
				shadow := k.color("text")
				shadow[3] = 18
				w.Shadows = []theme.Shadow{{Color: shadow, Values: [4]float32{0, 2, 7, 0}}}
			}
		case "ruled":
			w.Margin = [4]float32{0, 10, 0, 10}
			w.Radius, w.Shadows = 0, nil
			edge(&w, k.color("border"), 0, 0, 1, 0)
			if state == "selected" {
				edge(&w, k.color("accent"), 0, 0, 0, 3)
			}
		}
		w = s.decorate(w, "card", state)
		if w.Chamfer != nil {
			w.Margin = [4]float32{0, 9, 5, 9}
			if compact {
				w.Margin[2] = 3
			}
		}
		return w
	}
	if k.design != nil {
		a.Frame = makeState(a.Frame, "default", false)
		a.Selected = makeState(a.Selected, "selected", false)
		if a.Hover != nil {
			*a.Hover = makeState(*a.Hover, "hover", false)
		}
		if a.Pressed != nil {
			*a.Pressed = makeState(*a.Pressed, "pressed", false)
		}
		a.Compact = makeState(a.Compact, "default", true)
		if a.CompactSelected != nil {
			*a.CompactSelected = makeState(*a.CompactSelected, "selected", true)
		}
		if a.CompactHover != nil {
			*a.CompactHover = makeState(*a.CompactHover, "hover", true)
		}
		if a.CompactPressed != nil {
			*a.CompactPressed = makeState(*a.CompactPressed, "pressed", true)
		}
		if s.spec.Controls.Cards == "ruled" {
			a.Badge.Radius, a.CompactBadge.Radius = 2, 2
		}
		return
	}
	states := func(input theme.WidgetStyle, compact bool) (normal, selected theme.WidgetStyle, hover, pressed *theme.WidgetStyle) {
		h, p := makeState(input, "hover", compact), makeState(input, "pressed", compact)
		return makeState(input, "default", compact), makeState(input, "selected", compact), &h, &p
	}
	a.Frame, a.Selected, a.Hover, a.Pressed = states(a.Frame, false)
	normal, selected, hover, pressed := states(a.Compact, true)
	a.Compact, a.CompactSelected, a.CompactHover, a.CompactPressed = normal, &selected, hover, pressed
	a.Marker.Fill = k.color("accent")
	if s.spec.Controls.Cards == "floating" {
		// Keep the compact pin inside the rounded edge, even in very short rows.
		inset := min(8, a.Compact.Radius/2)
		a.Marker.Margin = [4]float32{inset, 0, inset, inset / 2}
		a.Marker.Radius = a.Marker.Width / 2
	}
	a.Meta.Height, a.Meta.MarginBottom = 26, 4
	if k.monospaceFont == "" {
		a.Content.Font, a.CompactContent.Font = a.Heading.Font, a.Heading.Font
	}
	a.Heading.Uppercase, a.Heading.LetterSpacing = false, 0
	a.Heading.Size, a.Heading.Weight = 12, 600
	a.Heading.Text, a.Detail.Text = k.color("muted"), k.color("muted")
	if a.Frame.Chamfer != nil {
		a.Heading.Text, a.Heading.LetterSpacing = k.color("accent"), .35
		a.Meta.Height, a.Meta.MarginBottom = 22, 5
		a.Badge.Radius, a.CompactBadge.Radius = 2, 2
	}
	a.Content.Text, a.CompactContent.Text = a.Frame.Text, a.Compact.Text
	for _, badge := range []*theme.WidgetStyle{&a.Badge, &a.CompactBadge} {
		badge.Text, badge.Fill = k.color("text"), k.color("selected")
		if s.spec.Controls.Cards == "ruled" {
			badge.Radius = 2
		}
	}
}
