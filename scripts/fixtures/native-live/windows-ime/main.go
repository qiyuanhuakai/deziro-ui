package main

import (
	"fmt"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func main() {
	narratorReference := os.Getenv("DZC_NARRATOR_REFERENCE") == "1"
	value := ui.NewSignal("")
	dark := ui.NewSignal(false)
	modal := ui.NewSignal(false)
	peer := ui.NewSignal("Peer input is unchanged")
	kit := controls.Kit{}
	log := func(event, payload string) {
		fmt.Printf("%s %s %q\n", time.Now().Format(time.RFC3339Nano), event, payload)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Deziro v0.6.1 Windows IME Acceptance", Width: 530, Height: 300,
			Content: ui.View(func() {
				c := ui.Current()
				ui.Column().Style(style.Padding(18), style.Gap(10)).Children(func() {
					ui.Themed(func() *ui.Theme {
						if dark.Get() {
							return ui.DarkTheme()
						}
						return ui.LightTheme()
					}).Children(func() {
						kit.Field(c, value, controls.FieldOptions{Label: "Composition target", Description: "Windows IME test input"}).AutoFocus()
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
				ui.Watch(dark.Get, func(next, _ bool) { log("scope-dark", fmt.Sprint(next)) })
				ui.Watch(modal.Get, func(next, _ bool) { log("dialog", fmt.Sprint(next)) })
				ui.Shortcut(ui.Ctrl, ui.KeyT, func() { dark.Set(!dark.Get()) })
			})})
	})
	go func() {
		for {
			data, _ := os.ReadFile(os.Getenv("DZC_IME_FIXTURE_CONTROL"))
			if len(data) >= 6 && string(data[:6]) == "toggle" {
				mygo.RunOnMain(func() { dark.Set(true) })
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
