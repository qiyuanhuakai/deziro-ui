package main

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes/native"
)

func main() {
	verifyPackagedRecipes(recipes.Read)
	for _, id := range []string{"retro", "mica", "acrylic", "macos", "liquid-glass", "scifi"} {
		for _, mode := range []string{"light", "dark"} {
			verifyProjectForm(id, mode)
		}
	}
}

// The host owns navigation, disclosure and model state. No app or legacy kit.
func verifyProjectForm(id, mode string) {
	fail := func(reason string) { panic(id + "/" + mode + ": " + reason) }
	form := patterns.NewForm(native.Form(id, mode), "", nil)
	expanded, enabled, locked := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	active := ui.NewSignal("files")
	const label = "Group by author"
	view := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			form.Rail(c, "Project", active.Get, []patterns.FormSection{{ID: "files", Label: "Files"}, {ID: "reports", Label: "Reports"}}, active.Set)
			form.Section(c, "Display", expanded, nil, func() {
				form.ToggleField(c, patterns.FormRowOptions{Last: true}, enabled, label, "About grouping", "Group reports by author.", locked.Get)
			})
		})
	}, 420, 500)
	click := func(name string) {
		if err := view.Click(name); err != nil {
			fail(err.Error())
		}
		view.Advance(time.Second)
	}
	if view.HasText(label) {
		fail("collapsed content is visible")
	}
	click("Reports")
	if active.Peek() != "reports" || expanded.Peek() {
		fail("navigation changed unrelated state")
	}
	click("Display")
	click("About grouping")
	if enabled.Peek() || !view.HasText("Group reports by author.") {
		fail("help did not expand independently")
	}
	control, ok := view.AccessByRole(ui.RoleCheckBox, label)
	if !ok || control.Disabled || control.Offscreen || control.Checked {
		fail("unavailable toggle")
	}
	view.ClickAt(control.Bounds.Center())
	view.Advance(time.Second)
	if !enabled.Peek() {
		fail("toggle did not activate")
	}
	view.Key(0, ui.KeySpace)
	view.Advance(time.Second)
	if enabled.Peek() {
		fail("toggle did not accept keyboard input")
	}
	locked.Set(true)
	view.Advance(time.Second)
	control, ok = view.AccessByRole(ui.RoleCheckBox, label)
	if !ok || !control.Disabled {
		fail("disabled state is missing")
	}
	view.ClickAt(control.Bounds.Center())
	if enabled.Peek() {
		fail("disabled toggle activated")
	}
	click("Display")
	if expanded.Peek() || view.HasText(label) {
		fail("disclosure did not close")
	}
}
