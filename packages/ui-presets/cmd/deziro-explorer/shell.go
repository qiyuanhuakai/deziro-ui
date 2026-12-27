// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	ink      = s.Hex("#1b2030")
	body     = s.Hex("#3c4355")
	quiet    = s.Hex("#667186")
	line     = s.Hex("#e3e6ec")
	panel    = s.Hex("#ffffff")
	paper    = s.Hex("#f7f8fb")
	hover    = s.Hex("#f2f4f9")
	accent   = s.Hex("#6048d9")
	lavender = s.Hex("#eeeaff")
)

func rule() {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.NoShrink(true), s.Background(line))
}

func caption(text string) ui.Element {
	return ui.Text(strings.ToUpper(text)).Style(s.FontSize(10.5), s.LetterSpacing(1.0), s.FontWeight(s.Bold), s.TextColor(quiet))
}
func chromeAction(id, label string, fn func(), compact bool) ui.Element {
	el := ui.ButtonBase().Label(label).FocusRing(true).OnClick(fn).
		Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Height(32), s.PaddingX(10), s.Gap(7),
			s.Cursor(s.CursorPointer), s.TextColor(body), s.Radius(7), s.Hover(s.Background(hover)), s.Pressed(s.Background(lavender)))
	if compact {
		el.Tooltip(label).Style(s.Width(32), s.Padding(0))
	}
	el.Children(func() {
		icon(id, 16)
		if !compact {
			ui.Text(label).Style(s.FontSize(12.5), s.FontWeight(s.Medium)).PassThrough(true)
		}
	})
	return el
}

func (x *explorer) header(narrow, compact bool) {
	ui.Row().Style(s.Width(s.Fill), s.Height(62), s.NoShrink(true), s.Align(s.Center), s.PaddingX(18), s.Gap(10),
		s.Background(panel), s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
		if compact {
			chromeAction("list", "Components", func() { x.list.Set(true) }, true)
		}
		if !compact {
			ui.Box().Style(s.Width(31), s.Height(31), s.Radius(9), s.Background(accent), s.TextColor(panel), s.Align(s.Center), s.Justify(s.Center)).
				Children(func() { icon("layers", 21) })
		}
		ui.Text("Deziro UI").Style(s.FontSize(17), s.FontWeight(s.Bold), s.LetterSpacing(-.4))
		if !compact {
			ui.Text("/").Style(s.TextColor(s.Hex("#b5bbca")), s.FontSize(16))
			ui.Text("Explorer").Style(s.TextColor(quiet), s.FontSize(15))
		}
		ui.Box().Style(s.Grow(1))
		chromeAction("import", "Open theme", x.importFile, compact).Style(s.BorderWidth(1), s.BorderColor(line))
		if narrow {
			chromeAction("settings", "Inspector", func() { x.drawer.Set(true) }, compact)
		}
	})
	ui.Show(func() bool { return x.issue.Get() != "" }, func() {
		ui.Row().Role(ui.RoleAlert).Style(s.Width(s.Fill), s.Padding(8, 18), s.Gap(8), s.Align(s.Center), s.Background(s.Hex("#fff1ed"))).Children(func() {
			ui.Text(x.issue.Get).Style(s.Grow(1), s.TextColor(s.Hex("#972b1c")), s.MinWidth(0), s.Wrap(true))
			chromeAction("close", "Dismiss", func() { x.issue.Set("") }, true)
		})
	})
}

func (x *explorer) catalog() {
	ui.Column().Role(ui.RoleNavigation).Label("Components").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(panel), s.Gap(6)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(18, 14, 0, 14), s.NoShrink(true)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.PaddingX(10), s.Height(34), s.Gap(7), s.Align(s.Center), s.TextColor(quiet), s.Background(paper),
				s.BorderWidth(1), s.BorderColor(line), s.Radius(8), s.FocusWithin(s.BorderColor(accent))).Children(func() {
				icon("search", 16)
				search := ui.TextInputBase(x.query).Placeholder("Find component")
				search.Element.Label("Find component").Style(s.Grow(1), s.MinWidth(0), s.TextColor(ink), s.FontSize(13))
				search.OnSubmit(func() {
					for i := range examples {
						if examples[i].matches(x.query.Peek()) {
							x.selectExample(&examples[i])
							break
						}
					}
				})
				ui.Show(func() bool { return x.query.Get() != "" }, func() {
					chromeAction("close", "Clear search", func() { x.query.Set("") }, true).Style(s.Width(18), s.Height(18))
				})
			})
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 14, 10), s.Gap(2)).Children(func() {
				ui.DynamicOn(x.query.Get, func(query string) {
					group := ""
					for i := range examples {
						d := &examples[i]
						if !d.matches(query) {
							continue
						}
						if d.group != group {
							group = d.group
							caption(group).Style(s.Margin(16, 10, 7, 10))
						}
						isCurrent := func() bool { return x.current.Get() == d }
						ui.ButtonBase().OnClick(func() { x.selectExample(d) }).Label(d.title).Checked(isCurrent).FocusRing(true).
							Style(s.Width(s.Fill), s.Height(33), s.Align(s.Center), s.Direction(s.Horizontal), s.PaddingX(10), s.Gap(10),
								s.Radius(7), s.Cursor(s.CursorPointer), s.TextColor(body), s.Hover(s.Background(hover)),
								s.Dynamic(func() s.Attr {
									if isCurrent() {
										return s.Of(s.TextColor(accent), s.Background(lavender), s.FontWeight(s.Semibold))
									}
									return s.Attr{}
								})).Children(func() {
							icon(d.id, 16)
							ui.Text(d.title).Style(s.FontSize(13), s.Grow(1), s.SingleLine(true)).PassThrough(true)
							ui.Show(isCurrent, func() {
								ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(accent)).PassThrough(true)
							})
						})
					}
					if group == "" {
						ui.Text("No matches").Style(s.Padding(12), s.TextColor(quiet))
					}
				})
			})
		})
		rule()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(6, 18, 13, 18), s.NoShrink(true)).Children(func() {
			ui.Text(fmt.Sprintf("%d examples", len(examples))).Style(s.FontSize(12), s.TextColor(quiet))
			ui.Box().Style(s.Grow(1))
			ui.Text("Native").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(quiet))
		})
	})
}

func (x *explorer) build() {
	c := ui.Current()
	window := c.Size()
	x.chrome.Scope(func() {
		ui.DynamicOn(func() int {
			w := window.Get().Width
			switch {
			case w < 740:
				return 0
			case w < 1020:
				return 1
			}
			return 2
		}, func(layout int) {
			x.header(layout < 2, layout == 0)
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				if layout > 0 {
					ui.Column().Style(s.Width(216), s.Height(s.Fill), s.NoShrink(true), s.BorderWidth(0, 1, 0, 0), s.BorderColor(line)).Children(x.catalog)
				}
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Background(paper)).Children(x.workbench)
				if layout == 2 {
					ui.Column().Style(s.Width(258), s.Height(s.Fill), s.NoShrink(true), s.BorderWidth(0, 0, 0, 1), s.BorderColor(line), s.Background(panel)).Children(x.inspector)
				}
			})
		})
		x.chrome.Drawer(x.drawer, "Inspector", "Close", 300, x.inspector)
		x.chrome.Drawer(x.list, "Components", "Close", 274, x.catalog)
	}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(panel), s.TextColor(ink), s.FontSize(13))
}
