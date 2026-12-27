package main

import (
	"fmt"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func main() {
	narratorReference := os.Getenv("DZC_NARRATOR_REFERENCE") == "1"
	direction := os.Getenv("DZC_IME_SYSTEM")
	system := direction == "light-dark" || direction == "dark-light"
	initial := ""
	if system {
		initial = "ab"
	}
	value := ui.NewSignal(initial)
	dark := ui.NewSignal(direction == "dark-light")
	scope, err := dui.New(dui.Options{Mode: dui.System})
	if err != nil {
		panic(err)
	}
	modal := ui.NewSignal(false)
	peer := ui.NewSignal("Peer input is unchanged")
	kit := controls.Kit{}
	log := func(event, payload string) {
		fmt.Printf("%s %s %q\n", time.Now().Format(time.RFC3339Nano), event, payload)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Deziro Windows IME Acceptance", Width: 530, Height: 300,
			Content: ui.View(func() {
				c := ui.Current()
				ui.Column().Style(style.Padding(18), style.Gap(10)).Children(func() {
					palette := func() *ui.Theme {
						if dark.Get() {
							return ui.DarkTheme()
						}
						return ui.LightTheme()
					}
					mount := func(children func()) { ui.Themed(palette).Children(children) }
					if system {
						ui.Watch(palette, func(p, _ *ui.Theme) { c.SetTheme(p) })
						mount = func(children func()) { scope.Scope(children) }
					}
					mount(func() {
						if system {
							local := dui.Current()
							field := local.SearchField(value, "Composition target")
							field.AutoFocus()
							ui.Watch(field.Composing, func(on, _ bool) { log("composing", fmt.Sprint(on)) })
							ui.Watch(local.Mode, func(m, _ dui.Mode) { log("scope-dark", fmt.Sprint(m == dui.Dark)) })
						} else {
							kit.Field(c, value, controls.FieldOptions{Label: "Composition target", Description: "Windows IME test input"}).AutoFocus()
						}
						kit.Button(c, controls.ButtonOptions{Label: "Open confirmation"}).OnClick(func() { modal.Set(true) })
						if narratorReference {
							ui.ButtonBase().Label("Reference action").Style(style.Height(32)).
								OnClick(func() { log("reference", "activated") }).Children(func() { ui.Text("Reference action") })
						}
						kit.Dialog(c, modal, "IME confirmation", func() {
							controls.DialogActions(controls.DialogActionsOptions{CancelLabel: "Cancel", ConfirmLabel: "Confirm", FocusCancel: true,
								OnCancel: func() { modal.Set(false) }, OnConfirm: func() { log("confirmed", "true"); modal.Set(false) }}, controls.DialogActionsAppearance{})
						})
					})
					kit.Field(c, peer, controls.FieldOptions{Label: "Sibling input", ReadOnly: true})
				})
				ui.Watch(value.Get, func(next, _ string) { log("committed", next) })
				if !system {
					ui.Watch(dark.Get, func(next, _ bool) { log("scope-dark", fmt.Sprint(next)) })
				}
				ui.Watch(modal.Get, func(next, _ bool) { log("dialog", fmt.Sprint(next)) })
				ui.Shortcut(ui.Ctrl, ui.KeyT, func() { dark.Set(!dark.Get()) })
			})})
	})
	go func() {
		for {
			data, _ := os.ReadFile(os.Getenv("DZC_IME_FIXTURE_CONTROL"))
			if len(data) >= 6 && string(data[:6]) == "toggle" {
				mygo.RunOnMain(func() { dark.Set(!dark.Peek()) })
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
