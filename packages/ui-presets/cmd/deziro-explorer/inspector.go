// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func fieldName(text string) ui.Element {
	return ui.Text(text).Style(s.TextColor(body), s.FontSize(12.5), s.FontWeight(s.Medium))
}
func (x *explorer) appearance() {
	fieldName("Theme")
	ui.DynamicOn(x.custom.Get, func(custom *importedSkin) {
		items := designs
		if custom != nil {
			items = append(append([]dui.Choice{}, designs...), dui.Choice{Value: "imported", Label: custom.name})
		}
		x.chrome.Select(x.preset, "Theme", items).Style(s.Width(s.Fill))
	})
	ui.Row().Style(s.Width(s.Fill), s.Padding(3), s.Radius(8), s.Background(s.Hex("#eff1f6")), s.Gap(3)).Children(func() {
		for _, item := range []struct{ name, mode, icon string }{{"Light", "light", "sun"}, {"Dark", "dark", "moon"}} {
			active := func() bool { return x.mode.Get() == item.mode }
			chromeAction(item.icon, item.name, func() { x.mode.Set(item.mode) }, false).Checked(active).
				Style(s.Basis(0), s.Grow(1), s.Height(28), s.Radius(6), s.TextColor(quiet), s.Dynamic(func() s.Attr {
					if !active() {
						return s.Attr{}
					}
					return s.Of(s.Background(panel), s.TextColor(ink), s.Shadow(s.BoxShadow{Blur: 3, Y: 1, Color: s.RGBA(25, 33, 53, .12)}))
				}))
		}
	})
	ui.DynamicOn(x.current.Get, func(d *example) {
		if d.variants != "" {
			fieldName("State").Style(s.MarginTop(6))
			x.chrome.Select(x.state, "State", x.stateOptions()).Style(s.Width(s.Fill))
		}
	})
}

func (x *explorer) scaleRow(label string, v *ui.Signal[float64], lo, hi, step float64) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.MarginTop(4)).Children(func() {
		fieldName(label).Style(s.Grow(1))
		ui.Text(percent(v)).Style(s.FontWeight(s.Semibold), s.FontSize(12), s.TextColor(accent))
	})
	x.chrome.Slider(v, controls.SliderOptions{Label: label, Min: lo, Max: hi, Step: step}).Style(s.Width(s.Fill))
}
func (x *explorer) environment() {
	fieldName("Preview size")
	items := []dui.Choice{
		{Value: "320x200", Label: "320 × 200"}, {Value: "460x262", Label: "460 × 262"},
		{Value: "460x360", Label: "460 × 360"},
		{Value: "640x360", Label: "640 × 360"}, {Value: "960x540", Label: "960 × 540"},
	}
	active := x.viewport.Peek()
	known := false
	for _, o := range items {
		known = known || o.Value == active
	}
	if !known {
		items = append(items, dui.Choice{Value: active, Label: fmt.Sprintf("%s dip", active)})
	}
	x.chrome.Select(x.viewport, "Preview size", items).Style(s.Width(s.Fill))
	x.scaleRow("Display scale", x.scale, 75, 250, 25)
	x.scaleRow("Text size", x.text, 75, 200, 5)
}

func (x *explorer) inspector() {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(20), s.Gap(17)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("Inspector").Style(s.Grow(1), s.FontWeight(s.Bold), s.FontSize(15))
				chromeAction("reset", "Reset preview", x.restore, true)
			})
			group := func(label string, fn func()) {
				if label != "" {
					caption(label)
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(fn)
			}
			group("", x.appearance)
			rule()
			group("Viewport", x.environment)
			rule()
			group("Accessibility", func() {
				for _, o := range []struct {
					label string
					value *ui.Signal[bool]
				}{
					{"High contrast", x.contrast}, {"Reduce motion", x.reduced}, {"Opaque surfaces", x.opaque},
				} {
					x.chrome.Switch(o.value, o.label)
				}
			})
			ui.Show(func() bool { return x.preview().needsFrame() }, func() {
				ui.Text("Snapshot mode isolates simulated input and display settings. Reset to interact.").Style(s.FontSize(12), s.TextColor(quiet), s.Wrap(true))
			})
		})
	})
}
