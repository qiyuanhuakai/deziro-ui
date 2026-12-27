// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package dui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Property is an editor slot or a read-only value. Editor returns the
// interactive element which is labelled by the property name. It owns no
// persistence. All changes are supplied as host signals or handlers.
type Property struct {
	Group, Label, Description string
	Editor                    func(Kit) ui.Element
	Value                     func() string
}

// PropertyGrid stacks labels above editors in a narrow container without
// remounting the editor. Consecutive properties share the same group title.
func (k Kit) PropertyGrid(label string, rows []Property) ui.Element {
	kit := k.Controls()
	h, pad := kit.Dimensions()
	grid := k.Card().Role(ui.RoleGroup).Label(label).Style(s.MinWidth(0), s.Width(s.Fill), s.Padding(pad), s.Gap(8))
	size := grid.Size()
	compact := func() bool { return size.Get().Width < max(328, 10*h) }
	group := ""
	grid.Children(func() {
		for _, prop := range rows {
			if prop.Group != "" && prop.Group != group {
				k.Separator(false, prop.Group)
			}
			group = prop.Group
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(h), s.MinWidth(0), s.Dynamic(func() s.Attr {
				if compact() {
					return s.Of(s.Direction(s.Vertical), s.Gap(4), s.Align(s.Stretch))
				}
				return s.Of(s.Direction(s.Horizontal), s.Gap(pad), s.Align(s.Center))
			})).Children(func() {
				var caption, help ui.Element
				ui.Column().Style(s.Gap(2), s.MinWidth(0), s.Dynamic(func() s.Attr {
					if compact() {
						return s.Width(s.Fill)
					}
					return s.Width(s.Percent(36))
				})).Children(func() {
					caption = ui.Text(prop.Label).Style(s.Wrap(true))
					if prop.Description != "" {
						help = ui.Text(prop.Description).Style(s.TextColor(s.Palette.TextMuted), s.Wrap(true))
					}
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					var field ui.Element
					if prop.Editor != nil {
						field = prop.Editor(k)
					} else if prop.Value != nil {
						field = ui.Text(prop.Value).Style(s.Wrap(true))
					} else {
						return
					}
					field.LabelledBy(caption)
					if help.Valid() {
						field.DescribedBy(help)
					}
				})
			})
		}
	})
	return grid
}
