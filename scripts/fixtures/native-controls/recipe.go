package main

import (
	"bytes"
	"fmt"
	"image/color"
	"os"

	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
)

func verifyRecipe() {
	data, err := os.ReadFile("switchyard.json")
	if err != nil {
		panic(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	if _, err := recipe.Kit("unknown"); err == nil {
		panic("unknown theme mode was accepted")
	}
	bad := bytes.Replace(data, []byte(`"border":"danger"`), []byte(`"border":"missingColor"`), 1)
	if _, err := controls.ReadCompiledTheme(bytes.NewReader(bad)); err == nil {
		panic("broken recipe reference was accepted")
	}
	kit, err := recipe.Kit("light")
	if err != nil {
		panic(err)
	}
	trackNumber := "12"
	view := ui.NewTester(func(c *ui.Context) {
		kit.Scope(c).Children(func() {
			kit.Button(c, controls.ButtonOptions{Label: "Apply signal", Primary: true})
			kit.Field(c, &trackNumber, controls.FieldOptions{Label: "Track number", Invalid: true})
		})
	}, 260, 140)
	rect, visible := view.Find("Apply signal")
	if !visible {
		panic("the compiled Native button was not visible")
	}
	x, y := int(rect.X+8), int(rect.Y+rect.H/2)
	check := func(expected color.RGBA) {
		if actual := view.Image().RGBAAt(x, y); actual != expected {
			panic(fmt.Sprintf("Native button painted %v, expected %v", actual, expected))
		}
	}
	check(color.RGBA{36, 83, 67, 255})
	view.Move(float32(x), float32(y))
	check(color.RGBA{52, 109, 85, 255})
	view.Press(float32(x), float32(y))
	check(color.RGBA{17, 56, 42, 255})
	view.Release(float32(x), float32(y))
	view.Move(220, 110)
	kit, err = recipe.Kit("dark")
	if err != nil {
		panic(err)
	}
	view.Frame()
	check(color.RGBA{237, 189, 120, 255})
	field, visible := view.Find("Track number")
	if !visible {
		panic("the compiled Native field was not visible")
	}
	actual := view.Image().RGBAAt(int(field.X+12), int(field.Y+1))
	if expected := (color.RGBA{255, 160, 174, 255}); actual != expected {
		panic(fmt.Sprintf("Native field border painted %v, expected %v", actual, expected))
	}
	fmt.Println("Verified generated light, dark, hover, pressed and invalid paint in the Native consumer")
}
