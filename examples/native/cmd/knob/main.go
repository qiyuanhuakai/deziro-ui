// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Run from examples/native with go run ./cmd/knob.
package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/examples/knob"
)

func mixer(input io.Reader) (func(), error) {
	compiled, err := controls.ReadCompiledTheme(input)
	if err != nil {
		return nil, err
	}
	day, err := compiled.Kit("light")
	if err != nil {
		return nil, err
	}
	night, err := compiled.Kit("dark")
	if err != nil {
		return nil, err
	}
	dark := ui.NewSignal(false)
	volume := ui.NewSignal(65.)
	mute := ui.NewSignal(false)
	return func() {
		c := ui.Current()
		ui.DynamicOn(dark.Get, func(d bool) {
			kit := day
			if d {
				kit = night
			}
			kit.Scope(c).Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(kit.Theme(c).Background), s.Padding(24), s.Gap(16)).Children(func() {
				k := dui.Current()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text("Harbor").Style(s.FontSize(21), s.FontWeight(s.Bold), s.Grow(1))
					k.Switch(dark, "Dark mode")
				})
				k.Card().Style(s.Width(s.Fill), s.Padding(18)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
						knob.Volume(volume, "Volume", nil).Disabled(mute)
						ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
							ui.Text("Output level")
							ui.Text(func() string { return fmt.Sprintf("%.0f%%", volume.Get()) }).Style(s.FontSize(24), s.FontWeight(s.Semibold))
						})
						k.Checkbox(mute, "Mute")
					})
				})
				ui.Text("Drag left or right, or use the arrow keys.").Style(s.TextColor(s.Palette.TextMuted), s.Wrap(true))
			})
		})
	}, nil
}

func main() {
	input, err := os.Open("theme.json")
	if err != nil {
		log.Fatal(err)
	}
	view, err := mixer(input)
	input.Close()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Harbor · Mixer", Width: 420, Height: 258, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
