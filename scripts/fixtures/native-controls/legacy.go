package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/csscompat"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"
)

func main() {
	preset := presets.Imported("macos", "dark", `.theme-custom { --dc-accent: #83baff; }`)
	verifyMigratedView(preset)
	verifyPackagedRecipes(presets.ReadRecipe)
}

func verifyMigratedView(preset presets.Preset) {
	if preset.Tokens().Accent != "#83baff" {
		panic("saved CSS accent was not imported")
	}
	styles := preset.CSSStyles(csscompat.Options{InterfaceFont: "sans-serif"})
	kit := controls.NewKit(preset.Tokens(), true)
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
		c.SetTheme(theme.Window(preset.Tokens(), true))
		ui.Column().Children(func() {
			styles.Form().ToggleField(c, patterns.FormRowOptions{}, enabled, "Enable timeout", helpLabel, description, nil).
				OnChange(func() { changes = append(changes, enabled.Peek()) })
			styles.Inputs().TextField(c, name, nameLabel)
			controls.BindFieldCommit(c, styles.Inputs().NumberField(c, timeout, timeoutLabel), timeout, func() bool {
				return !enabled.Get()
			}, func(value string) { commits = append(commits, value) }).
				Style(style.Width(112))
			kit.Button(c, controls.ButtonOptions{Label: "Reset project name"}).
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
		panic("opening imported settings help changed the bound toggle")
	}
	click(helpLabel)
	click(nameLabel)
	view.Key(0, ui.KeyEnd)
	view.Type(" renamed")
	if name.Peek() != "Project renamed" {
		panic("imported preset and existing text field stopped working")
	}
	click(timeoutLabel)
	view.Type("60")
	if timeout.Peek() != "60" || len(commits) != 0 {
		panic("imported number field did not retain its uncommitted draft")
	}
	click("Reset project name")
	if len(commits) != 1 || commits[0] != "60" || resetCount != 1 || name.Peek() != "Project" {
		panic("imported number commit or button callback did not run once with the updated state")
	}

	view.ClickAt(ui.Point{X: 315, Y: 18})
	if enabled.Peek() || len(changes) != 1 || changes[0] {
		panic("imported settings toggle did not notify the caller with its new value")
	}
	click(timeoutLabel)
	view.Type("99")
	if timeout.Peek() != "60" || len(commits) != 1 {
		panic("imported number field ignored its reactive read-only state")
	}
}
