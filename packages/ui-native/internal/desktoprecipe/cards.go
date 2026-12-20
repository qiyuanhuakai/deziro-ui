// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) cardFaces() (normal, hover, selected widget) {
	normal = panel(d.tone("#ffffffc2", "#383a43a8"), d.tone("#3b3b4438", "#ffffff24"), 12)
	normal.Margin, normal.Padding = box{0, 8, 0, 8}, box{6, 10, 4, 10}
	if d.Glass {
		normal.Fill, normal.Border = d.tone("#ffffff9c", "#1d202ab9"), d.tone("#3b3b451a", "#ffffff0f")
		hover, selected = normal, normal
		// A content card keeps a contrast layer even on a clear window.
		normal.FillRange = &theme.ColorRange{Clear: d.tone("#ffffff80", "#1e212aa8"), Full: d.tone("#ffffffab", "#1e212ac2")}
		if d.Dark {
			// Keep the color of the dark backing and the variable glass face
			// when their premultiplied channels round at different opacities.
			normal.FillRange.Stops = []theme.ColorStop{
				{Percent: 0, RGBA: normal.FillRange.Clear},
				{Percent: 19, RGBA: rgb("#1d2029ad")},
				{Percent: 22, RGBA: rgb("#1d202bad")},
				{Percent: 27, RGBA: rgb("#1d222aaf")},
				{Percent: 28, RGBA: rgb("#1f222aaf")},
				{Percent: 42, RGBA: rgb("#1e2129b3")},
				{Percent: 43, RGBA: rgb("#1e212bb3")},
				{Percent: 65, RGBA: normal.Fill},
				{Percent: 66, RGBA: rgb("#1e212bb9")},
				{Percent: 100, RGBA: normal.FillRange.Full},
			}
		}
		normal.Shadows = append(d.highlights(), depth(d.tone("#1122440f", "#0000002e"), 0, 2, 8, 0))
		hover.Fill = d.tone("#ffffff7a", "#2c313a73")
		hover.Shadows = append(d.highlights(), depth(d.tone("#141d3b1a", "#00000047"), 0, 6, 20, 0))
		selected.Fill, selected.Border = d.tone("#0a80ff1a", "#0787ff24"), d.tone("#0a83ff6b", "#0984ff70")
		selected.Shadows = []theme.Shadow{
			inset(d.tone("#ffffff59", "#ffffff0f"), 0, 1, 0, 0),
			depth(d.tone("#0a80ff1a", "#0884ff1f"), 0, 4, 16, 0),
			inset(d.tone("#0886ff3d", "#0b85ff47"), 0, 0, 0, 1),
		}
	} else {
		hover, selected = normal, normal
		hover.Fill = d.tone("#ffffffe6", "#3e404ac7")
		selected.Fill, selected.Border = d.tone("#0884ff1f", "#0a82ff33"), d.tone("#0984ff57", "#70bfff70")
		if d.Dark {
			normal.Shadows = []theme.Shadow{depth(rgb("#00000033"), 0, 3, 10, 0)}
			hover.Shadows = []theme.Shadow{depth(rgb("#0000003d"), 0, 4, 14, 0)}
			selected.Shadows = []theme.Shadow{depth(rgb("#0000003d"), 0, 3, 12, 0), inset(rgb("#6ebeff33"), 0, 0, 0, 1)}
		} else {
			normal.Shadows = []theme.Shadow{depth(rgb("#1111220f"), 0, 2, 8, 0)}
			hover.Shadows = []theme.Shadow{depth(rgb("#14141d1a"), 0, 4, 12, 0)}
			selected.Shadows = []theme.Shadow{depth(rgb("#0787ff24"), 0, 3, 10, 0), inset(rgb("#0a84ff4d"), 0, 0, 0, 1)}
		}
	}
	return
}

func (d Design) Cards(a *theme.CardAppearance, mono string) {
	normal, hover, selected := d.cardFaces()
	pressed := hover.Clone()
	a.Frame, a.Selected, a.Hover, a.Pressed = normal, selected, &hover, &pressed
	compact := func(w widget) widget {
		result := w.Clone()
		result.Padding = box{2, 4, 2, 10}
		return result
	}
	h, p, s := compact(hover), compact(pressed), compact(selected)
	a.Compact, a.CompactHover, a.CompactPressed, a.CompactSelected = compact(normal), &h, &p, &s
	a.Meta = widget{Height: 28, Opacity: 1, Dashed: true, Border: rgb("#0000000d"), BorderWidths: &box{0, 0, 2, 0}}
	plain := a.Meta.Clone()
	a.PlainMeta = &plain
	a.CompactMeta = widget{Opacity: 1}
	a.Heading = d.label(11, 700)
	a.Heading.Text, a.Heading.Uppercase, a.Heading.LineHeight = d.muted, true, 1.1
	a.Detail = a.Heading
	a.Heading.ColumnGap = 4
	a.Marker = widget{Opacity: 1, Width: 3, Fill: rgb("#007bff")}
	body := d.label(13, 400)
	body.Font, body.UsesMonoFont = mono, true
	body.LineHeight, body.MinHeightEm, body.MaxLines = 1.35, 1.35, 4
	a.Content, a.CompactContent = body, body
	a.CompactContent.LineHeight, a.CompactContent.MaxHeight, a.CompactContent.MaxLines = 1.3, 40, 2
	a.Filename, a.CompactFilename = d.label(13, 400), d.label(13, 400)
	a.Filename.LineHeight, a.Filename.Height = 1.35, 18
	a.CompactFilename.LineHeight, a.CompactFilename.Height = 1.3, 17
	a.Placeholder = d.label(13, 400)
	a.Placeholder.Text, a.Placeholder.ColumnGap, a.Placeholder.LineHeight = d.muted, 6, 1.3
	a.Badges = widget{Opacity: 1, ColumnGap: 4, MarginTop: 2}
	a.CompactBadges = widget{Opacity: .85, ColumnGap: 4, Right: 4, Bottom: 2, MaxWidthPercent: 60}
	badge := panel(rgb("#245ed6"), d.tone("#3b3b433d", "#ffffff2e"), 999)
	badge.Text, badge.Font, badge.Padding, badge.Weight, badge.Size = rgb("#ffffff"), d.font, box{2, 6, 2, 6}, 700, 10
	if d.Glass {
		badge.Border, badge.Padding, badge.Weight, badge.Size = d.tone("#3b3b451a", "#ffffff14"), box{3, 10, 3, 10}, 600, 11
	}
	a.Badge, a.CompactBadge = badge, badge
	a.CompactBadge.LineHeight, a.CompactBadge.MinHeight, a.CompactBadge.Padding = 1, 16, box{0, 4, 0, 4}
	a.Section = widget{Opacity: 1, Border: rgb("#82828233"), BorderWidths: &box{1, 0, 0, 0}, MarginTop: 4, Padding: box{4, 0, 0, 0}}
	a.Trigger = d.label(9, 400)
	a.Trigger.Text, a.Trigger.Radius, a.Trigger.Height, a.Trigger.Padding, a.Trigger.ColumnGap = d.muted, 9, 14, box{1, 4, 1, 4}, 4
	a.Body = d.label(11, 400)
	a.Body.Font, a.Body.UsesMonoFont, a.Body.Text, a.Body.LineHeight = mono, true, d.muted, 1.4
	a.Body.Fill, a.Body.Radius, a.Body.Padding, a.Body.MaxHeight, a.Body.MarginTop = rgb("#8080800d"), 3, box{2, 4, 2, 4}, 80, 2
}
