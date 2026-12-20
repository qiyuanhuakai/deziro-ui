// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package desktoprecipe

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"

func (d Design) CardActions(transition int) theme.CardActionsAppearance {
	layout := func(compact bool) theme.CardActionToolbarAppearance {
		bar := panel(d.tone("#ffffffa8", "#3e4049b8"), d.tone("#3d3d432e", "#ffffff24"), 10)
		bar.ColumnGap, bar.Padding = 4, box{3, 3, 3, 3}
		icon := widget{Width: 12, Height: 12, Opacity: 1}
		if compact {
			icon.Height, bar.TranslateY = 14, 5
		}
		normal := panel(d.tone("#ffffffd1", "#4a4c56d6"), d.tone("#3c3c4133", "#ffffff29"), 4)
		normal.Text, normal.Font, normal.Size, normal.Weight = d.ink, d.font, 13.33, 400
		normal.Width, normal.Height, normal.Padding = 18, 18, box{2, 2, 2, 2}
		hover, active := normal, normal
		if d.Glass {
			bar.Fill, bar.Border = d.tone("#ffffff59", "#22252f61"), d.divider
			bar.Shadows = []theme.Shadow{inset(d.tone("#ffffff4d", "#ffffff0a"), 0, 1, 0, 0), depth(d.tone("#14273b0d", "#00000029"), 0, 2, 6, 0)}
			normal.Fill, normal.Border, normal.Text = d.tone("#ffffff6b", "#33353e73"), d.tone("#40404014", "#ffffff0d"), d.muted
			hover.Fill, hover.Border, hover.Text = d.tone("#0884ff1f", "#0c83ff29"), d.tone("#0b85ff5c", "#0b83ff61"), d.tone("#0a84ff", "#4d9fff")
			active.Fill, active.Border, active.Text = d.tone("#0a82ff33", "#0886ff3d"), d.tone("#0a84ff7a", "#0a83ff80"), hover.Text
		} else {
			hover.Fill, hover.Border, hover.Text = d.tone("#fffffff2", "#565963e6"), d.tone("#0983ff52", "#70bfff80"), d.tone("#0a84ff", "#7fc2ff")
			active.Fill, active.Border, active.Text = d.tone("#0786ff26", "#0b85ff47"), d.tone("#0a83ff6b", "#6fbeff9e"), d.tone("#0a84ff", "#a9d7ff")
			if d.Dark {
				bar.Shadows = []theme.Shadow{depth(rgb("#00000040"), 0, 3, 10, 0)}
				normal.Shadows = []theme.Shadow{depth(rgb("#0000004d"), 0, 1, 4, 0)}
				hover.Shadows = normal.Clone().Shadows
			} else {
				bar.Shadows = []theme.Shadow{depth(rgb("#1010191f"), 0, 2, 8, 0)}
				normal.Shadows = []theme.Shadow{depth(rgb("#1010191f"), 0, 1, 3, 0)}
				hover.Shadows = []theme.Shadow{depth(rgb("#0c83ff29"), 0, 2, 6, 0)}
				active.Shadows = []theme.Shadow{inset(rgb("#0984ff38"), 0, 0, 0, 1)}
			}
		}
		return theme.CardActionToolbarAppearance{Toolbar: bar, Icon: icon,
			Action:   theme.CardActionButtonAppearance{Normal: normal, Hover: hover, Pressed: hover.Clone()},
			Selected: theme.CardActionButtonAppearance{Normal: active, Hover: active.Clone(), Pressed: active.Clone()}}
	}
	return theme.CardActionsAppearance{Ordinary: layout(false), Compact: layout(true),
		CompactAnchor: widget{Opacity: 1, Top: -8, Right: 8}, TransitionMs: transition}
}
