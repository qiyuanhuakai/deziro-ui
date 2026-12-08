package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/uikit"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"
)

func main() {
	legacy := uikit.Kit{Mode: "dark"}.WithInterfaceFont("sans-serif")
	kit := presets.Select("macos", legacy.Mode).Kit()
	verifyMigratedView(kit)
	verifyPackagedRecipes(presets.ReadRecipe)
}

func verifyMigratedView(kit uikit.Kit) {
	const nameLabel = "Project name"
	const timeoutLabel = "Idle timeout"
	const helpLabel = "Setting help: Enable timeout"
	const description = "Stop checking after this period."

	name := ui.NewSignal("Project")
	enabled := ui.NewSignal(true)
	timeout := ui.NewSignal("30")
	var changes []bool
	var commits []string
	resetCount := 0

	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		ui.Column().Children(func() {
			kit.SettingsToggleField(c, enabled, "Enable timeout", helpLabel, description, nil).
				OnChange(func() { changes = append(changes, enabled.Peek()) })
			kit.TextField(c, name, nameLabel)
			kit.SettingsNumberField(c, timeout, timeoutLabel, func() bool {
				return !enabled.Get()
			}, func(value string) { commits = append(commits, value) }).
				Style(style.Width(112))
			kit.Button(c, uikit.ButtonOptions{Label: "Reset project name"}).
				OnClick(func() {
					resetCount++
					name.Set("Project")
				})
		})
	}, 350, 250)

	click := func(label string) {
		if err := view.Click(label); err != nil {
			panic(err)
		}
	}
	click(helpLabel)
	if !view.HasText(description) || !enabled.Peek() || len(changes) != 0 {
		panic("opening legacy settings help changed the bound toggle")
	}
	click(helpLabel)
	click(nameLabel)
	view.Key(0, ui.KeyEnd)
	view.Type(" renamed")
	if name.Peek() != "Project renamed" {
		panic("legacy preset and existing text field stopped working")
	}
	click(timeoutLabel)
	view.Type("60")
	if timeout.Peek() != "60" || len(commits) != 0 {
		panic("legacy number field did not retain its uncommitted draft")
	}
	click("Reset project name")
	if len(commits) != 1 || commits[0] != "60" || resetCount != 1 || name.Peek() != "Project" {
		panic("legacy number commit or button callback did not run once with the updated state")
	}

	view.ClickAt(ui.Point{X: 315, Y: 18})
	if enabled.Peek() || len(changes) != 1 || changes[0] {
		panic("legacy settings toggle did not notify the caller with its new value")
	}
	click(timeoutLabel)
	view.Type("99")
	if timeout.Peek() != "60" || len(commits) != 1 {
		panic("legacy number field ignored its reactive read-only state")
	}
}
