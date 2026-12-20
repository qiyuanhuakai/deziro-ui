// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"
)

func main() {
	app := mygo.App
	compiled, err := presets.ReadRecipe("macos")
	if err != nil {
		panic(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(compiled))
	if err != nil {
		panic(err)
	}
	light, err := recipe.Kit("light")
	if err != nil {
		panic(err)
	}
	dark, err := recipe.Kit("dark")
	if err != nil {
		panic(err)
	}
	mode := ui.NewSignal(false)
	menuOpen, dialogOpen := ui.NewSignal(false), ui.NewSignal(false)
	query := ui.NewSignal("seed")
	temporary := ui.NewSignal("")
	kit := controls.Kit{}

	app.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "Deziro platform acceptance", Width: 570, Height: 380,
			Content: ui.View(func() {
				c := ui.Current()
				ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(12), style.Padding(18)).Children(func() {
					ui.Themed(func() *ui.Theme {
						if mode.Get() {
							return dark.Theme(c)
						}
						return light.Theme(c)
					}).Style(style.Grow(1), style.Gap(12), style.Padding(12)).Children(func() {
						kit.Field(c, query, controls.FieldOptions{Label: "Filter records"}).Style(style.Width(style.Fill))
						ui.Text(func() string { return "Committed: " + query.Get() })
						kit.Menu(c, menuOpen, "Actions", []controls.MenuChoice{
							{ID: "disabled", Label: "Unavailable action", Disabled: true},
							{ID: "more", Label: "More actions", Children: []controls.MenuChoice{
								{ID: "open", Label: "Open details"},
							}},
						}, func(id string) {
							if id == "open" {
								dialogOpen.Set(true)
							}
						})
						kit.Dialog(c, dialogOpen, "Record details", func() {
							kit.Field(c, temporary, controls.FieldOptions{Label: "Details note"}).Style(style.Width(180))
							kit.Button(c, controls.ButtonOptions{Label: "Close details"}).OnClick(func() { dialogOpen.Set(false) })
						})
					})
					light.Scope(c).Style(style.Width(140)).Children(func() {
						light.Button(c, controls.ButtonOptions{Label: "Sibling scope"})
					})
				})
			}),
		})
		window.Show()
		fmt.Println("Fixture mapped")
		go func() {
			commands := bufio.NewScanner(os.Stdin)
			for commands.Scan() {
				switch commands.Text() {
				case "theme":
					mygo.RunOnMain(func() {
						mode.Set(!mode.Peek())
						fmt.Printf("mode-dark=%t committed=%q\n", mode.Peek(), query.Peek())
					})
				case "value":
					mygo.RunOnMain(func() { fmt.Printf("committed=%q\n", query.Peek()) })
				case "quit":
					mygo.RunOnMain(app.Quit)
					return
				}
			}
		}()
	})
	if err := app.Run(); err != nil {
		panic(err)
	}
}
