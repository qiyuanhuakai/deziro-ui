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
	verifySections()
	verifyRecipe()
}

func verifySections() {
	kit := controls.NewKit(theme.Select("light"), false)
	selection, memo, changes, open := "outline", "Draft", 0, false
	view := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Gap(8).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Before sections"})
			kit.Tabs(c, controls.TabsOptions{Label: "Project views", Value: selection, OnChange: func(id string) {
				selection = id
				changes++
			}, Tabs: []controls.TabOption{
				{ID: "outline", Label: "Outline", Content: func() {
					kit.Button(c, controls.ButtonOptions{Label: "Outline action"})
				}},
				{ID: "archive", Label: "Archive", Disabled: true},
				{ID: "notes", Label: "项目记录", Content: func() {
					kit.Field(c, &memo, controls.FieldOptions{Label: "Project memo"})
				}},
			}})
			kit.Disclosure(c, "Project details", &open, func() {
				kit.Button(c, controls.ButtonOptions{Label: "Detail action"})
			})
		})
	}, 380, 300)
	if err := view.Click("Before sections"); err != nil {
		panic(err)
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Outline") {
		panic("Tab did not enter at the active tab")
	}
	view.Key(0, ui.KeyRight)
	if !view.Focused("项目记录") || selection != "outline" || changes != 0 {
		panic("arrows did not move focus past the disabled tab without selecting")
	}
	view.Key(0, ui.KeyEnter)
	view.Frame()
	notes, ok := view.AccessByRole(ui.RoleTab, "项目记录")
	if !ok || !notes.Selected || len(notes.Controls) != 1 || notes.Controls[0] != "项目记录" ||
		selection != "notes" || changes != 1 || view.HasText("Outline action") {
		panic("activating a tab did not expose just its associated panel")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Project memo") {
		panic("Tab did not leave the strip into the selected panel")
	}
	selection = "outline"
	view.Frame()
	if !view.Focused("Outline") || view.HasText("Project memo") {
		panic("replacing a focused panel did not restore focus to the active tab")
	}
	if err := view.Click("Project details"); err != nil {
		panic(err)
	}
	details, ok := view.AccessByRole(ui.RoleDisclosure, "Project details")
	if !ok || !details.Expanded || len(details.Controls) != 1 {
		panic("the open disclosure did not identify its content")
	}
	view.Key(0, ui.KeyTab)
	if !view.Focused("Detail action") {
		panic("the expanded content did not take keyboard focus")
	}
	open = false
	view.Frame()
	if !view.Focused("Project details") || view.HasText("Detail action") {
		panic("collapsing focused content did not restore trigger focus")
	}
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
