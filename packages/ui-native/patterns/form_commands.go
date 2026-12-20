// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package patterns

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommandRow shows related commands with a shared label and optional error.
func (k *Form) CommandRow(c *ui.Context, label, message string, items []FormCommand) {
	k.Row(c, FormRowOptions{Detail: true}).Style(s.ColumnSpan(-1)).Children(func() {
		k.DetailLabel(c, label)
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(8), s.MinWidth(0)).Children(func() {
			for _, item := range items {
				button := k.settingsAction(c, item.Label, func() bool { return item.Disabled }, 0, nil, item.Icon)
				if item.Run != nil {
					button.OnClick(item.Run)
				}
			}
		})
	})
	if message != "" {
		ui.Text(message).Style(s.ColumnSpan(-1), s.TextColor(s.Palette.Danger), s.Wrap(true))
	}
}

func (k *Form) DetailLabel(c *ui.Context, label string) {
	k.Label(c, label).Style(s.Width(144), s.MaxWidth(s.Percent(100)), s.Grow(1), s.NoShrink(true), s.Wrap(true))
}
