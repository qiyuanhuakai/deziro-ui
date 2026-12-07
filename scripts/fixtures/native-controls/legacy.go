package main

import (
	"bytes"
	"errors"
	"io/fs"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/uikit"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"
)

func main() {
	legacy := uikit.Kit{Mode: "dark"}.WithInterfaceFont("sans-serif")
	kit := presets.Select("macos", legacy.Mode).Kit()
	value := ui.NewSignal("original value")
	view := ui.NewTester(func() {
		c := ui.Current()
		kit.Apply(c)
		kit.TextField(c, value, "Existing field")
	}, 240, 100)
	if err := view.Click("Existing field"); err != nil {
		panic(err)
	}
	view.Key(0, ui.KeyEnd)
	view.Type(" remains editable")
	if value.Peek() != "original value remains editable" {
		panic("legacy preset and existing field stopped working")
	}
	for _, id := range []string{"retro", "mica", "acrylic", "macos", "liquid-glass", "scifi"} {
		verifyPackagedRecipe(id)
	}
	if _, err := presets.ReadRecipe("not-a-theme"); !errors.Is(err, fs.ErrNotExist) {
		panic("an unknown theme unexpectedly provided a scoped recipe")
	}
}

func verifyPackagedRecipe(id string) {
	data, err := presets.ReadRecipe(id)
	if err != nil {
		panic(err)
	}
	theme, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	for _, mode := range []string{"light", "dark"} {
		kit, err := theme.Kit(mode)
		if err != nil {
			panic(err)
		}
		applied := false
		view := ui.NewTester(func() {
			c := ui.Current()
			kit.Scope(c).Children(func() {
				kit.Button(c, controls.ButtonOptions{Label: "Apply packaged theme", Primary: true}).
					OnClick(func() { applied = true })
			})
		}, 240, 100)
		if err := view.Click("Apply packaged theme"); err != nil {
			panic(err)
		}
		if !applied {
			panic("could not use packaged recipe " + id + " in " + mode)
		}
	}
}
