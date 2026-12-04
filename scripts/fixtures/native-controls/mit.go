package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

func main() {
	kit := controls.NewKit(theme.Select("light"), false)
	name, saved := "Orchard", ""
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(8).Children(func() {
			patterns.LabeledField(c, kit, &name, controls.FieldOptions{Label: "Project name"})
			if kit.Button(c, controls.ButtonOptions{Label: "Save project", Primary: true}).Clicked() {
				saved = name
			}
		})
	}, 320, 180)
	if err := view.Click("Project name"); err != nil {
		panic(err)
	}
	view.Key(0, ui.KeyEnd)
	view.Type(" map")
	if err := view.Click("Save project"); err != nil {
		panic(err)
	}
	if saved != "Orchard map" {
		panic("independent project form did not submit its edited value")
	}
}
