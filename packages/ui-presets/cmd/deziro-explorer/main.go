// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Command deziro-explorer previews native controls and exports deterministic
// software-rendered frames without starting the app or needing a display.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/dui"
)

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, img)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

func run() error {
	p := standard()
	name := flag.String("component", p.demo.id, "example ID, see -list")
	list := flag.Bool("list", false, "list components and their available states")
	code := flag.Bool("code", false, "print the selected example body")
	flag.StringVar(&p.preset, "theme", p.preset, "built-in theme ID")
	file := flag.String("open", "", "read an offline .dezirotheme package")
	dark := flag.Bool("dark", false, "use the dark palette")
	flag.StringVar(&p.state, "state", p.state, "live or a state from -list")
	flag.IntVar(&p.width, "width", p.width, "preview width in DIPs")
	flag.IntVar(&p.height, "height", p.height, "preview height in DIPs")
	flag.IntVar(&p.text, "text", p.text, "text scale in percent")
	flag.IntVar(&p.scale, "scale", p.scale, "device pixels per DIP in percent")
	flag.BoolVar(&p.opaque, "opaque", false, "reduce transparency")
	flag.BoolVar(&p.contrast, "contrast", false, "increase contrast")
	flag.BoolVar(&p.reduced, "reduced-motion", false, "reduce motion")
	render := flag.String("render", "", "save only the preview as a PNG and exit")
	screenshot := flag.String("screenshot", "", "save the entire Explorer as a PNG and exit")
	smoke := flag.Bool("smoke", false, "show a live window until its first visible frame, then quit")
	flag.Parse()
	if *smoke && (*list || *code || *render != "" || *screenshot != "") {
		return fmt.Errorf("-smoke requires a live window")
	}
	if *list {
		for _, d := range examples {
			fmt.Printf("%-12s %-18s live %s\n", d.id, d.title, d.variants)
		}
		return nil
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments, use -help for options")
	}
	p.demo = find(*name)
	heightSet := false
	flag.Visit(func(f *flag.Flag) { heightSet = heightSet || f.Name == "height" })
	if *name == "color" && !heightSet {
		p.height = 360
	}
	if *dark {
		p.mode = dui.Dark
	}
	if *file != "" {
		imported, err := openTheme(*file)
		if err != nil {
			return err
		}
		p.preset, p.custom = "imported", imported
	}
	if _, err := p.kit(); err != nil {
		return err
	}
	if *code {
		fmt.Print(p.demo.code(p.state))
		return nil
	}
	if *render != "" {
		frame, err := p.frame()
		if err != nil {
			return err
		}
		return writePNG(*render, frame)
	}
	x := newExplorer(p)
	const w, h = 1216, 836
	if *screenshot != "" {
		v := ui.NewTester(x.build, w, h)
		defer v.Close()
		v.Advance(time.Second)
		return writePNG(*screenshot, v.Image())
	}
	options := mygo.WindowOptions{Title: "Deziro UI Explorer", Width: w, Height: h, MinWidth: 380, MinHeight: 460, Content: ui.View(x.build)}
	if *smoke {
		return showOnce(options, x.build)
	}
	mygo.App.WhenReady(func() { mygo.NewWindow(options) })
	return mygo.App.Run()
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
