// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
)

//go:embed theme.json
var harbor []byte

func readingList() (func(), error) {
	compiled, err := controls.ReadCompiledTheme(bytes.NewReader(harbor))
	if err != nil {
		return nil, err
	}
	light, err := compiled.Kit("light")
	if err != nil {
		return nil, err
	}
	dark, err := compiled.Kit("dark")
	if err != nil {
		return nil, err
	}

	// Keep data outside the scope so switching themes preserves edits.
	darkMode := ui.NewSignal(false)
	titles := ui.NewSignalFunc([]string{"A field guide to tides", "Mapping the coast"}, slices.Equal[[]string])
	draft := ui.NewSignal("")
	menu, confirm := ui.NewSignal(false), ui.NewSignal(false)
	duplicate := func() bool { return slices.Contains(titles.Get(), strings.TrimSpace(draft.Get())) }
	blocked := func() bool { return strings.TrimSpace(draft.Get()) == "" || duplicate() }

	return func() {
		c := ui.Current()
		ui.DynamicOn(darkMode.Get, func(night bool) {
			kit, change := light, "Dark mode"
			if night {
				kit, change = dark, "Light mode"
			}
			kit.WindowSurface(c).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text("Reading list").Style(s.FontSize(24), s.FontWeight(700), s.Grow(1))
					kit.Button(c, controls.ButtonOptions{Label: change}).OnClick(func() { darkMode.Set(!night) })
				})
				kit.Card(c).Style(s.Width(s.Fill)).Children(func() {
					patterns.LabeledField(kit, draft, controls.FieldOptions{Label: "Book title"})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
						ui.Text(func() string {
							if duplicate() {
								return "Already on the list"
							}
							return ""
						}).Role(ui.RoleStatus).Style(s.Grow(1), s.TextColor(kit.Theme(c).Danger))
						kit.Button(c, controls.ButtonOptions{Label: "Add book", Primary: true}).Disabled(blocked).OnClick(func() {
							if !blocked() {
								titles.Set(append(slices.Clone(titles.Peek()), strings.TrimSpace(draft.Peek())))
								draft.Set("")
							}
						})
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(func() string { return fmt.Sprintf("Saved (%d)", len(titles.Get())) }).Style(s.Grow(1), s.FontWeight(600))
					ui.Dynamic(func() {
						count := len(titles.Get())
						kit.Menu(c, menu, "List actions", []controls.MenuChoice{
							{ID: "reverse", Label: "Reverse order", Disabled: count < 2},
							{ID: "clear", Label: "Clear list", Disabled: count == 0},
						}, func(id string) {
							switch id {
							case "reverse":
								next := slices.Clone(titles.Peek())
								slices.Reverse(next)
								titles.Set(next)
							case "clear":
								confirm.Set(true)
							}
						})
					})
				})
				ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
						ui.Dynamic(func() {
							books := titles.Get()
							if len(books) == 0 {
								ui.Text("No books yet")
							}
							for i, title := range books {
								ui.Text(fmt.Sprintf("%d. %s", i+1, title)).Style(s.Wrap(true))
							}
						})
					})
				})
				kit.Confirmation(c, confirm, controls.ConfirmationOptions{
					DialogOptions: controls.DialogOptions{Title: "Clear reading list?"},
					Message:       "All saved titles will be removed.", CancelLabel: "Cancel", ConfirmLabel: "Clear books",
					OnConfirm: func() { confirm.Set(false); titles.Set(nil) },
				})
			})
		})
	}, nil
}

func main() {
	view, err := readingList()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Reading list", Width: 510, Height: 520, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
