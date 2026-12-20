package main

import (
	"encoding/json"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
)

func galleryThemes(ids []string) []controls.RadioOption {
	var options []controls.RadioOption
	for _, id := range ids {
		data, err := recipes.Read(id)
		if err != nil {
			panic(err)
		}
		var metadata struct{ Name string }
		if err := json.Unmarshal(data, &metadata); err != nil {
			panic(err)
		}
		options = append(options, controls.RadioOption{Value: id, Label: metadata.Name})
	}
	return options
}

func (g *gallery) themeManagerFixture(c *ui.Context) {
	width := float32(330)
	imported := "Studio theme"
	if g.state == "wide" {
		width = 500
	} else if g.state == "narrow" {
		// Exercise the wrapped heading even with compact monospace fallbacks.
		width = 200
		imported = "Studio glass with higher contrast and softer colors"
	}
	if g.themeSelection == nil {
		active := g.theme
		if g.themeChoices == nil {
			g.themeChoices = galleryThemes(recipes.IDs())
		} else {
			// The shared showcase selects FlatWhite in the sample list.
			active = g.themeChoices[0].Value
			for _, option := range g.themeChoices {
				if option.Value == "macos" {
					active = option.Value
				}
			}
		}
		if g.state == "imported" {
			active = "custom:studio"
		}
		g.themeSelection = ui.NewSignal(active)
	}
	selected := g.themeSelection
	ui.Column().Style(s.Width(width)).Children(func() {
		g.form.ChoiceLibrary(c, func() float32 { return width }, patterns.ChoiceLibraryOptions{
			Label: "Visual theme", DefaultLabel: "Built-in themes", CustomLabel: "Imported themes", Active: selected.Get,
			Defaults: g.themeChoices,
			Custom: func() []controls.RadioOption {
				return []controls.RadioOption{{Value: "custom:studio", Label: imported}}
			},
			AddLabel: "Import theme", ShareLabel: "Export theme", RemoveLabel: "Remove theme",
			OnChange: selected.Set,
		})
	})
}

func (g *gallery) backgroundSettingsFixture(c *ui.Context) {
	options := patterns.FileChoiceOptions{Label: "Custom background", ChooseLabel: "Choose background", ClearLabel: "Clear background"}
	if g.state == "saved" {
		options.ChooseLabel = "Change background"
		options.Filename = func() string { return "Workspace wallpaper.png" }
	}
	ui.Column().Style(s.Width(330)).Children(func() {
		g.form.FileChoice(c, options, func() {
			g.form.Row(c, patterns.FormRowOptions{Stacked: true, Last: true}).Style(s.Gap(0)).Children(func() {
				opacity := ui.NewSignal(65.0)
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					g.form.Label(c, "Background opacity").Style(s.Grow(1))
					ui.Text(func() string { return fmt.Sprintf("%.0f%%", opacity.Get()) }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				g.inputs.Slider(opacity, 0, 100, 1, "Background opacity").Style(s.Width(s.Fill))
			})
		})
	})
}
