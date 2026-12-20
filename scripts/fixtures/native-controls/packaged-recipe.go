package main

import (
	"bytes"
	"errors"
	"io/fs"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func verifyPackagedRecipes(read func(string) ([]byte, error)) {
	for _, id := range []string{"retro", "mica", "acrylic", "macos", "liquid-glass", "scifi", "cove", "folio"} {
		verifyPackagedRecipe(read, id)
	}
	if _, err := read("not-a-theme"); !errors.Is(err, fs.ErrNotExist) {
		panic("an unknown theme unexpectedly provided a scoped recipe")
	}
}

func verifyPackagedRecipe(read func(string) ([]byte, error), id string) {
	data, err := read(id)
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
		switch id {
		case "macos", "liquid-glass", "scifi", "cove", "folio":
			if name, appearance := kit.DesktopPreset(); name != id || appearance != mode {
				panic("packaged recipe lost its automatic desktop design " + id + " in " + mode)
			}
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
