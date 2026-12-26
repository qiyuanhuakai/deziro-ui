// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktopstyle

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func (k Styles) styleForm(a *theme.FormAppearance) {
	s := k.skin
	delta := s.spacing()
	if k.design == nil {
		a.Heading.Height, a.ExpandedHeading.Height = 44+2*delta, 44+2*delta
		a.Row.Height = 36 + delta
		for _, w := range []*theme.WidgetStyle{&a.Heading, &a.ExpandedHeading} {
			w.Size, w.Weight, w.Uppercase, w.Text = 15, 600, false, k.color("text")
		}
	} else if s.spec.Density == "regular" || s.spec.Density == "relaxed" {
		// Original desktop forms have a compact natural size.
		a.Heading.Height += 2 * (delta + 2)
		a.ExpandedHeading.Height += 2 * (delta + 2)
		a.Row.Height += delta + 2
	}
	if t, ok := s.spec.Typography["section"]; ok {
		for _, w := range []*theme.WidgetStyle{&a.Heading, &a.ExpandedHeading} {
			t.apply(w)
			w.Height = max(w.Height, w.Size*max(1, w.LineHeight)+w.Padding[0]+w.Padding[2])
		}
	}
	group := func(w theme.WidgetStyle, state string) theme.WidgetStyle {
		if k.design == nil {
			w = k.recipe.DesktopPaint("card", w, controls.DesktopState{})
			w.MarginBottom = 6 + delta
		}
		if s.spec.Extends != "" {
			w.Radius = s.geometry.SectionRadius
		}
		if s.spec.Controls.Cards == "ruled" {
			w.Radius, w.MarginBottom, w.Shadows = 0, 0, nil
			edge(&w, k.color("border"), 0, 0, 1, 0)
		}
		return s.decorate(w, "section", state)
	}
	a.Frame, a.ExpandedFrame = group(a.Frame, "default"), group(a.ExpandedFrame, "selected")
	variant := s.spec.Controls.Tabs == "line" || s.spec.Controls.Tabs == "pill"
	if k.design == nil || variant {
		a.Segment, a.SelectedSegment, a.SegmentHover = k.tab(a.Segment, false, false), k.tab(a.Segment, true, false), k.tab(a.Segment, false, true)
	} else {
		a.Segment = s.decorate(a.Segment, "tab", "default")
		a.SegmentHover = s.decorate(a.SegmentHover, "tab", "default")
		a.SelectedSegment = s.decorate(a.SelectedSegment, "tab", "selected")
	}
	if variant {
		a.Segments.Fill, a.Segments.BorderWidth, a.Segments.Shadows = [4]uint8{}, 0, nil
	}
	if k.design == nil {
		a.Command = k.recipe.DesktopButton(a.Command, false)
		a.CommandHover = k.recipe.DesktopButton(a.CommandHover, true)
		a.CommandDisabled = k.recipe.DesktopPaint("button", a.CommandDisabled, controls.DesktopState{Disabled: true})
	}
	if k.design == nil || s.spec.Controls.Toggle != "" && s.spec.Controls.Toggle != "switch" {
		k.styleToggle(a)
	}
}

// Both faces are drawn by the existing CheckboxBase. No new hit target,
// keyboard handler or value owner is introduced by a skin.
func (k Styles) styleToggle(a *theme.FormAppearance) {
	accent, onAccent, muted := k.color("accent"), k.color("onAccent"), k.color("muted")
	track := func(width, height, radius float32, fill [4]uint8) theme.WidgetStyle {
		return theme.WidgetStyle{Width: width, Height: height, Radius: radius, Fill: fill, Opacity: 1}
	}
	label := func(caption string, x, y, size float32, ink [4]uint8) theme.WidgetStyle {
		return theme.WidgetStyle{Caption: caption, Left: x, Top: y, Width: size, Height: size, Text: ink, Size: size * .67, Weight: 700, Opacity: 1, Font: a.Label.Font}
	}
	switch k.skin.spec.Controls.Toggle {
	case "binary":
		a.Switch.Width, a.Switch.Height = 50, 24
		a.Track = track(50, 24, 3, k.color("surface"))
		a.Track.Border, a.Track.BorderWidth = k.color("border"), 1
		a.TrackOn = a.Track
		a.TrackOn.Border, a.TrackOn.Fill = accent, k.color("selected")
		a.Thumb = track(21, 18, 1, muted)
		a.Thumb.Left, a.Thumb.Top = 2, 2
		a.ThumbOn = a.Thumb
		a.ThumbOn.Left, a.ThumbOn.Fill = 25, accent
		a.Left, a.LeftOn = label("0", 3, 2, 18, onAccent), label("0", 3, 2, 18, muted)
		a.Right, a.RightOn = label("1", 27, 2, 18, muted), label("1", 27, 2, 18, onAccent)
	case "check":
		a.Switch.Width, a.Switch.Height = 24, 24
		a.Track = track(24, 24, 4, k.color("surface"))
		a.Track.Border, a.Track.BorderWidth = muted, 1.5
		a.TrackOn = track(24, 24, 4, accent)
		a.Thumb, a.ThumbOn = theme.WidgetStyle{}, theme.WidgetStyle{}
		a.Left, a.Right, a.RightOn = theme.WidgetStyle{}, theme.WidgetStyle{}, theme.WidgetStyle{}
		a.LeftOn = label("✓", 0, 0, 24, onAccent)
	case "split":
		a.Switch.Width, a.Switch.Height = 52, 26
		a.Track = track(52, 26, 13, k.color("selected"))
		a.TrackOn = a.Track
		a.Thumb = track(22, 22, 11, k.color("surface"))
		a.Thumb.Top, a.Thumb.Left = 2, 2
		a.ThumbOn = a.Thumb
		a.ThumbOn.Left, a.ThumbOn.Fill = 28, accent
		a.Left, a.LeftOn = label("−", 2, 2, 22, k.color("text")), label("−", 2, 2, 22, muted)
		a.Right, a.RightOn = label("✓", 28, 2, 22, muted), label("✓", 28, 2, 22, onAccent)
	default:
		a.TrackOn.Fill, a.ThumbOn.Fill = accent, onAccent
	}
}
