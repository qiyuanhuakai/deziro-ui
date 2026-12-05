package patterns

import "github.com/egoist/mygo/ui"

// StatusActions shows a named status with optional actions owned by the caller.
func StatusActions(c *ui.Context, label string, positive bool, actions func()) {
	ui.Row(c).AlignItems(ui.Center).Wrap().Justify(ui.End).Gap(8).MinWidth(0).Children(func() {
		StatusBadge(c, label, positive)
		if actions != nil {
			actions()
		}
	})
}

func StatusBadge(c *ui.Context, label string, positive bool) {
	color := c.Theme().TextMuted
	if positive {
		color = ui.Hex("#34c759")
	}
	ui.Row(c).AlignItems(ui.Center).Padding(4, 10).Gap(6).Radius(999).
		Border(1, color.Alpha(.28)).Background(color.Alpha(.14)).Role(ui.RoleStatus).Label(label).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(color).Shrink(0).PassThrough()
		ui.Text(c, label).FontSize(12).FontWeight(600).FixedLineHeight(16.8).TextColor(color).Wrap()
	})
}
