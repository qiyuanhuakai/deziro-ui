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
	verifyScopes()
	verifyModalBusy()
	verifyRecipe()
}

func verifyModalBusy() {
	kit := controls.NewKit(theme.Select("light"), false)
	open, busy := false, true
	view := ui.NewTester(func(c *ui.Context) {
		if kit.Button(c, controls.ButtonOptions{Label: "Open properties"}).Clicked() {
			open = true
		}
		kit.DialogWithOptions(c, &open, controls.DialogOptions{Title: "Properties", Busy: busy}, func() {
			ui.Text(c, "Current values")
		})
	}, 300, 220)
	if err := view.Click("Open properties"); err != nil {
		panic(err)
	}
	clickBackdrop := func() {
		view.Press(1, 195)
		view.Release(1, 195)
	}
	view.Key(0, ui.KeyEscape)
	clickBackdrop()
	if _, visible := view.Find("Properties"); !open || !visible {
		panic("a native busy modal dismissed while handling cancel")
	}
	busy = false
	view.Frame()
	clickBackdrop()
	if open || !view.Focused("Open properties") {
		panic("closing on the backdrop did not restore the native trigger focus")
	}
}

func verifyScopes() {
	light := theme.Select("light")
	light.Accent = "#ac2142"
	first := controls.NewKit(light, false)
	sibling := controls.NewKit(light, false)
	dark := theme.Select("dark")
	dark.Accent = "#adcbff"
	nested := controls.NewKit(dark, true)
	var captured controls.Kit
	var inherited controls.Kit
	note := "Draft"
	var dialog, picked, composing bool
	view := ui.NewTester(func(c *ui.Context) {
		host := c.Theme()
		first.Scope(c).Children(func() {
			active := inherited.Theme(c)
			if active == host || active.Accent != first.Theme(c).Accent {
				panic("the first Native scope did not supply its palette")
			}
			composing = inherited.Field(c, &note, controls.FieldOptions{Label: "Project notes"}).Composing()
			nested.Scope(c).Children(func() {
				if !c.Theme().Dark || c.Theme().Accent != ui.Hex("#adcbff") {
					panic("the nested Native scope did not override the surrounding palette")
				}
				if inherited.Button(c, controls.ButtonOptions{Label: "Edit status"}).Clicked() {
					captured = inherited.Capture(c)
					dialog = true
				}
			})
			if c.Theme() != active {
				panic("the nested Native scope changed its surrounding palette")
			}
		})
		sibling.Scope(c).Children(func() {
			if c.Theme().Dark || c.Theme().Accent != ui.Hex("#ac2142") {
				panic("the sibling Native scope changed along with the first")
			}
		})
		if dialog {
			captured.Scope(c).Children(func() {
				ui.DialogBase(c, &dialog, func(_, panel ui.Element) {
					panel.Label("Project status").Width(220)
					if c.Theme().Accent != ui.Hex("#adcbff") {
						panic("the deferred Native dialog lost the opening scope's palette")
					}
					ui.Column(c).Gap(8).Children(func() {
						if inherited.Button(c, controls.ButtonOptions{Label: "Save status"}).Clicked() {
							picked = true
							dialog = false
						}
					})
				})
			})
		}
		if c.Theme() != host {
			panic("the Native scopes changed the host palette")
		}
	}, 360, 280)
	click := func(label string) {
		if err := view.Click(label); err != nil {
			panic(err)
		}
	}
	click("Project notes")
	view.Key(0, ui.KeyEnd)
	view.Type(" title")
	light.Accent = "#077448"
	first = controls.NewKit(light, false)
	view.Frame()
	if !view.Focused("Project notes") || note != "Draft title" {
		panic("changing a Native scope's palette lost the current editor state")
	}
	view.Type("!")
	if note != "Draft title!" {
		panic("editing did not resume at the previous Native caret")
	}
	view.Compose("中文", 2)
	light.Accent = "#1757c2"
	first = controls.NewKit(light, false)
	view.Frame()
	if !composing || note != "Draft title!" {
		panic("changing the Native palette interrupted the active IME composition")
	}
	view.Type("中文")
	if composing || note != "Draft title!中文" {
		panic("the Native IME composition did not commit at the previous caret")
	}
	click("Edit status")
	click("Save status")
	if !picked || dialog {
		panic("the deferred Native dialog could not dispatch a button press")
	}
	click("Edit status")
	view.Key(0, ui.KeyEscape)
	if dialog || !view.Focused("Edit status") {
		panic("dismissing the deferred Native dialog did not return focus")
	}
}
