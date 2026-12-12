package glyphs

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed icons/*.svg
var icons embed.FS

// Lookup returns an independent bundled symbol or nil for an unknown name.
func Lookup(name string) *ui.SVG {
	data, err := icons.ReadFile("icons/" + name + ".svg")
	if err != nil {
		return nil
	}
	return ui.MustParseSVG(data)
}

func Load(name string) *ui.SVG {
	icon := Lookup(name)
	if icon == nil {
		panic("unknown bundled glyph: " + name)
	}
	return icon
}
