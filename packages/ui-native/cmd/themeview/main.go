// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Command themeview opens a portable .dezirotheme in an independent notebook.
// With no file, it assembles the bundled Iris example via the public package API.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/examples/iris"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
)

const width, height = 494, 438
const note = "Blue flag iris"

func notebook(p themefile.Package, dark bool) (func(), error) {
	mode := ui.NewSignal(dark)
	pinned := ui.NewSignal(true)
	group := ui.NewSignal("wetland")
	saved := ui.NewSignal("Local copy")
	selected := ui.NewSignal(false)
	var views [2]desktop.Styles
	var kits [2]controls.Kit
	for i, key := range []string{"light", "dark"} {
		look, err := desktop.FromSkin(p.Skin, key, theme.Select(key), desktop.Options{}, nil)
		if err != nil {
			return nil, err
		}
		views[i] = look
		kits[i], err = p.Recipe.Kit(key)
		if err != nil {
			return nil, err
		}
	}
	return func() {
		c := ui.Current()
		ui.DynamicOn(mode.Get, func(night bool) {
			i, swap := 0, "Dark"
			if night {
				i, swap = 1, "Light"
			}
			kit, view := kits[i], views[i]
			kit.WindowSurface(c).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(26), s.Gap(16)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
						ui.Text("FIELD NOTES     /     03").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(kit.Theme(c).Accent))
						ui.Text("Waterside garden").Style(s.FontSize(24), s.FontWeight(700))
					})
					kit.Button(c, controls.ButtonOptions{Label: swap}).OnClick(func() { mode.Set(!night) })
				})
				ui.DynamicOn(selected.Get, func(on bool) {
					view.Cards().ItemCard(c, patterns.ContentCardOptions{
						Heading: "Iris versicolor", Summary: note, TextRows: 1, Width: width - 52, FlushHorizontal: true, Selected: on,
						Details:  func() { ui.Text("In bloom along the eastern shore.").Style(s.FontSize(13)) },
						Activate: func() { selected.Set(!on) },
					}).Style(s.Width(s.Fill), s.Height(114))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
					ui.Text("Habitat").Style(s.FontWeight(600))
					view.Inputs().Select(c, group, "Habitat", []patterns.SelectOption{{Value: "wetland", Label: "Wetland"}, {Value: "meadow", Label: "Meadow"}, {Value: "woodland", Label: "Woodland"}}, false).Style(s.Width(s.Fill))
				})
				view.Form().Toggle(c, pinned, "Pin to notebook")
				ui.Box().Style(s.Grow(1))
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.DynamicOn(saved.Get, func(message string) { view.Form().StatusBadge(message, true) })
					ui.Box().Style(s.Grow(1))
					kit.Button(c, controls.ButtonOptions{Label: "Save entry", Primary: true}).OnClick(func() { saved.Set("Saved") })
				})
			})
		})
	}, nil
}

func snapshot(view func(), hover bool) image.Image {
	v := ui.NewTester(view, width, height)
	if hover {
		if r, ok := v.Find(note); ok {
			v.MoveTo(ui.Point{X: r.X + 16, Y: r.Y + 8})
		}
	}
	v.Advance(time.Second)
	return v.Image()
}

func create(out string, write func(io.Writer) error) error {
	f, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err = errors.Join(write(f), f.Close()); err != nil {
		_ = os.Remove(out)
	}
	return err
}

func run() error {
	out := flag.String("write", "", "create an Iris .dezirotheme file and exit")
	still := flag.String("png", "", "render a snapshot to a new PNG")
	dark := flag.Bool("dark", false, "start in dark mode")
	hover := flag.Bool("hover", false, "point at the first note in the snapshot")
	phase := flag.Float64("phase", .5, "animation position between 0 and 1 in snapshots")
	flag.Parse()
	if flag.NArg() > 1 || *out != "" && (flag.NArg() != 0 || *still != "") || !(*phase >= 0 && *phase <= 1) {
		return fmt.Errorf("expected either -write FILE or [flags] [FILE.dezirotheme]")
	}
	var source io.Reader
	if flag.NArg() == 0 {
		raw, err := iris.Pack()
		if err != nil {
			return err
		}
		if *out != "" {
			return create(*out, func(w io.Writer) error { _, err := w.Write(raw); return err })
		}
		source = bytes.NewReader(raw)
	} else {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			return err
		}
		defer f.Close()
		source = f
	}
	opts := paint.Options{}
	if *still != "" {
		opts.Sample = func() (float32, bool) { return float32(*phase), true }
	}
	p, err := themefile.ReadWithOptions(source, nil, opts)
	if err != nil {
		return err
	}
	view, err := notebook(p, *dark)
	if err != nil {
		return err
	}
	if *still != "" {
		return create(*still, func(w io.Writer) error { return png.Encode(w, snapshot(view, *hover)) })
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Field notes", Width: width, Height: height, Content: ui.View(view)})
	})
	return mygo.App.Run()
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
