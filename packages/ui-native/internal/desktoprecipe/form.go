// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

// Settings segments form a single rail. A TabStrip is a different control:
// it has a border around each tab and a separate selected text color.
func (d Design) segments(a *theme.FormAppearance) {
	track := panel(d.tone("#eef1f5", "#29292e"), d.tone("#d3d6dd", "#4f4f57"), 11)
	button := d.label(12, 600)
	button.Radius, button.Height = 8, 28
	button.Text = d.muted
	button.Padding = box{6, 12, 6, 12}
	hover, selected := button, button
	hover.Text, hover.Fill = d.ink, d.tone("#e7ebf1", "#414148")
	selected.Fill, selected.Text = d.blue, rgb("#ffffff")
	if d.Glass {
		track = panel(d.tone("#78788024", "#7a7a802e"), d.divider, 9)
		track.Shadows = []theme.Shadow{inset(d.tone("#1a1a330a", "#0000001f"), 0, 1, 2, 0)}
		button.Size, button.Weight, button.Height, button.Radius = 11, 500, 27, 7
		selected, hover = button, button
		hover.Text, hover.Fill = d.ink, d.tone("#0000000a", "#ffffff0f")
		selected.Fill, selected.Text = rgb("#0071e3"), rgb("#ffffff")
		selected.Shadows = []theme.Shadow{depth(rgb("#161c3d2e"), 0, 1, 3, 0)}
	} else if d.Dark {
		track.Shadows = []theme.Shadow{inset(rgb("#00000066"), 2, 2, 4, 0)}
		selected.Fill, selected.Text = rgb("#0b85ff47"), rgb("#a9d7ff")
	} else {
		selected.Shadows = []theme.Shadow{depth(rgb("#0c83ff42"), 0, 4, 10, 0)}
	}
	track.Padding, track.ColumnGap = box{2, 2, 2, 2}, 2
	a.Segments, a.Segment, a.SegmentHover, a.SelectedSegment = track, button, hover, selected
}

func (d Design) toggle(a *theme.FormAppearance) {
	a.Switch = widget{Width: 38, Height: 22, Opacity: 1}
	a.Track = widget{Radius: 999, Opacity: 1, Fill: d.tone("#78788157", "#78788175")}
	a.TrackOn = widget{Radius: 999, Opacity: 1, Fill: d.blue}
	thumb := widget{Opacity: 1, Width: 18, Height: 18, Radius: 50, Left: 2, Top: 2, Fill: d.paper}
	if d.Glass {
		a.Track.Fill = d.tone("#78788233", "#7979823d")
		a.TrackOn.Shadows = []theme.Shadow{depth(d.tone("#0a82ff33", "#0886ff3d"), 0, 1, 4, 0)}
		thumb.Shadows = []theme.Shadow{depth(d.tone("#0000000f", "#0000001f"), 0, 0, 1, 0), depth(d.tone("#00000026", "#00000040"), 0, 1, 3, 0)}
	} else {
		a.Track.Shadows = []theme.Shadow{inset(d.tone("#76768329", "#ffffff14"), 0, 0, 0, 1)}
		a.TrackOn.Shadows = []theme.Shadow{inset(d.tone("#0b85ff5c", "#71c0ff61"), 0, 0, 0, 1)}
		if d.Dark {
			thumb.Shadows = []theme.Shadow{depth(rgb("#00000080"), 0, 3, 10, 0)}
		} else {
			thumb.Shadows = []theme.Shadow{depth(rgb("#00000014"), 0, 0, 0, .5), depth(rgb("#0000003d"), 0, 1, 3, 0)}
		}
	}
	a.Thumb, a.ThumbOn = thumb, thumb.Clone()
	a.ThumbOn.Left = 18
}

func (d Design) Form(a *theme.FormAppearance) {
	d.segments(a)
	d.toggle(a)
	a.Frame, a.ExpandedFrame = d.section(), d.section()
	a.ExpandedFrame.Padding = box{12, 12, 12, 12}
	heading := d.label(14, 700)
	heading.LineHeight, heading.Height, heading.Radius = 1.357, 41, 12
	heading.Padding = box{10, 12, 10, 12}
	heading.Fill, heading.Border = d.tone("#ffffffad", "#484a56c7"), d.tone("#39394024", "#ffffff1f")
	heading.BorderWidth = 1
	if d.Glass {
		heading.Border = d.tone("#40404014", "#ffffff0d")
		heading.Fill = d.tone("#ffffff73", "#24263080")
		if d.Dark {
			darkGlass(&heading, "#232630", 50, 65, 69, 72, 73, 74, 75, 77, 80, 85, 88, 100)
		} else {
			glass(&heading, rgb("#ffffffb1"))
		}
		heading.Shadows = d.highlights()
	}
	open := heading.Clone()
	open.Height, open.Radius, open.Padding = 44, 14, box{14, 16, 10, 16}
	open.Fill, open.FillRange = color{}, nil
	open.Border, open.BorderWidth, open.BorderWidths = d.divider, 0, &box{0, 0, 1, 0}
	a.Heading, a.ExpandedHeading = heading, open
	a.Chevron = widget{Opacity: 1, Text: d.ink}
	a.Body = widget{Opacity: 1, Padding: box{8, 14, 12, 14}, Enter: &theme.WidgetEntrance{DurationMs: 180, Y: -2, ScaleY: 1, Ease: &box{.22, 1, .36, 1}}}
	a.Label = d.label(14, 700)
	a.Row = widget{Opacity: 1, Height: 36, Padding: box{6, 0, 6, 0}, Border: rgb("#0000000d"), BorderWidths: &box{0, 0, 2, 0}}
	a.Rail = widget{Width: 160, Opacity: 1}
	a.RailItem, a.SelectedRailItem = d.rail()
	d.actions(a)
	d.shortcuts(a)
	d.readout(a)
	a.Description = d.label(12, 400)
	a.Description.Text, a.Description.LineHeight = d.muted, 1.5
	a.HelpText = a.Description
	a.HelpButton = widget{Opacity: 1, Width: 24, Height: 24, Text: d.muted, Radius: 50, Padding: box{3, 3, 3, 3}}
	a.HelpHover = a.HelpButton
	a.HelpHover.Text, a.HelpHover.Fill = d.ink, d.tone("#ffffffb3", "#3d4049b8")
	if d.Glass {
		a.HelpHover.Fill = d.tone("#ffffffd9", "#282b36eb")
		glass(&a.HelpHover, d.tone("#ffffff", "#282b36"))
	}
}
