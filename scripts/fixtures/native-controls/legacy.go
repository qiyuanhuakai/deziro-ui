package main

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/uikit"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets"
)

func main() {
	legacy := uikit.Kit{Mode: "dark"}.WithInterfaceFont("sans-serif")
	kit := presets.Select("macos", legacy.Mode).Kit()
	value := "original value"
	view := ui.NewTester(func(c *ui.Context) {
		kit.Apply(c)
		kit.TextField(c, &value, "Existing field")
	}, 240, 100)
	if err := view.Click("Existing field"); err != nil {
		panic(err)
	}
	view.Key(0, ui.KeyEnd)
	view.Type(" remains editable")
	if value != "original value remains editable" {
		panic("legacy preset and existing field stopped working")
	}
}
