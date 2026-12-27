// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

type explorer struct {
	current                                 *ui.Signal[*example]
	preset, mode, state, viewport, query    *ui.Signal[string]
	text, scale                             *ui.Signal[float64]
	contrast, opaque, reduced, drawer, list *ui.Signal[bool]
	custom                                  *ui.Signal[*importedSkin]
	issue                                   *ui.Signal[string]
	copied                                  *ui.Signal[string]
	reset                                   *ui.Signal[int]
	chrome                                  dui.Kit
	pick                                    func() (string, error)
}

func newExplorer(p preview) *explorer {
	kit, err := dui.New(dui.Options{Theme: "macos", Mode: dui.Light})
	if err != nil {
		panic(err)
	}
	return &explorer{current: ui.NewSignal(p.demo), preset: ui.NewSignal(p.preset),
		mode: ui.NewSignal(string(p.mode)), state: ui.NewSignal(p.state),
		viewport: ui.NewSignal(fmt.Sprintf("%dx%d", p.width, p.height)),
		query:    ui.NewSignal(""), text: ui.NewSignal(float64(p.text)), scale: ui.NewSignal(float64(p.scale)),
		contrast: ui.NewSignal(p.contrast), opaque: ui.NewSignal(p.opaque), reduced: ui.NewSignal(p.reduced),
		drawer: ui.NewSignal(false), list: ui.NewSignal(false),
		custom: ui.NewSignal(p.custom), issue: ui.NewSignal(""), copied: ui.NewSignal(""), reset: ui.NewSignal(0),
		chrome: kit, pick: pickFile}
}

func (x *explorer) preview() preview {
	p := standard()
	p.demo = x.current.Get()
	p.mode = dui.Mode(x.mode.Get())
	p.preset = x.preset.Get()
	p.state = x.state.Get()
	p.custom = x.custom.Get()
	p.contrast, p.opaque, p.reduced = x.contrast.Get(), x.opaque.Get(), x.reduced.Get()
	p.scale, p.text = int(x.scale.Get()), int(x.text.Get())
	fmt.Sscanf(x.viewport.Get(), "%dx%d", &p.width, &p.height)
	return p
}

func (x *explorer) selectExample(d *example) {
	x.state.Set("live")
	x.current.Set(d)
	if d.id == "color" && x.viewport.Peek() == "460x262" {
		x.viewport.Set("460x360")
	} else if d.id != "color" && x.viewport.Peek() == "460x360" {
		x.viewport.Set("460x262")
	}
	x.copied.Set("")
	x.list.Set(false)
}
func (x *explorer) restore() {
	x.state.Set("live")
	x.contrast.Set(false)
	x.opaque.Set(false)
	x.reduced.Set(false)
	x.scale.Set(100)
	x.text.Set(100)
	x.viewport.Set("460x262")
	x.copied.Set("")
	x.reset.Update(func(n int) int { return n + 1 })
}

func pickFile() (string, error) {
	files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:   "Open a Deziro theme",
		Filters: []mygo.FileFilter{{Name: "Deziro UI", Extensions: []string{"dezirotheme"}}},
	})
	if err != nil || len(files) == 0 {
		return "", err
	}
	return files[0], nil
}

func (x *explorer) importFile() {
	file, err := x.pick()
	if err != nil {
		x.issue.Set(err.Error())
		return
	}
	if file == "" {
		return
	}
	theme, err := openTheme(file)
	if err != nil {
		x.issue.Set(filepath.Base(file) + ": " + err.Error())
		return
	}
	x.custom.Set(theme)
	x.preset.Set("imported")
	x.issue.Set("")
}

func (x *explorer) stateOptions() []dui.Choice {
	items := []dui.Choice{{Value: "live", Label: "Live"}}
	labels := map[string]string{"focus": "Focused", "hover": "Hovered", "pressed": "Pressed",
		"busy": "Busy", "off": "Off", "disabled": "Disabled", "invalid": "Invalid",
		"readonly": "Read only", "selected": "Selected", "open": "Open"}
	for _, id := range strings.Fields(x.current.Get().variants) {
		items = append(items, dui.Choice{Value: id, Label: labels[id]})
	}
	return items
}

func percent(value *ui.Signal[float64]) func() string {
	return func() string { return strconv.Itoa(int(value.Get())) + "%" }
}
