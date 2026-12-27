// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func glyph(path string) *ui.SVG {
	v, err := ui.ParseSVG([]byte(`<svg width="24" height="24" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg"><path fill="none" stroke="currentColor" stroke-width="1.75" stroke-linejoin="round" stroke-linecap="round" d="` + path + `"/></svg>`))
	if err != nil {
		panic(err)
	}
	return v
}

var icons = map[string]*ui.SVG{
	"import":   glyph("M3 18v2h18v-2M12 16V3m-5 5 5-5 5 5"),
	"copy":     glyph("M8 8h12v13H8z M16 5V3H4v13h1"),
	"check":    glyph("m4 12 5 5L20 6"),
	"reset":    glyph("M3 4v6h6 M3 10a9 9 0 1 1 2 8"),
	"list":     glyph("M4 6h16M4 12h16M4 18h16"),
	"settings": glyph("M3 7h5m4 0h9M3 17h9m4 0h5M8 4h4v6H8zM12 14h4v6h-4z"),
	"sun":      glyph("M12 8a4 4 0 1 0 .01 8A4 4 0 0 0 12 8M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.5 1.5m11 11 1.5 1.5M5 19l1.5-1.5m11-11L19 5"),
	"moon":     glyph("M20 15A9 9 0 0 1 9 4a8.5 8.5 0 1 0 11 11Z"),
	"search":   glyph("M10 3a7 7 0 1 1-.01 14A7 7 0 0 1 10 3m5 12 6 6"),
	"code":     glyph("m7 6-5 6 5 6M17 6l5 6-5 6M14 3l-4 18"),
	"close":    glyph("M6 6l12 12M18 6 6 18"),
	"knob":     glyph("M12 6a7 7 0 1 1-.01 14A7 7 0 0 1 12 6m0 7 3-3M2 9l-1-1m5-4-1-1m7 0V1m6 3 1-1m3 6 1-1"),
	"button":   glyph("M4 5h16q2 0 2 2v8q0 2-2 2h-2M8 17H4q-2 0-2-2V7q0-2 2-2zM10 11l1 10 3-4 4-1Z"),
	"field":    glyph("M9 6H3v12h6m6 0h6V6h-6M10 3h4m-2 0v18m-2 0h4"),
	"select":   glyph("M3 5h18v14H3zM12 10l3 3 3-3M6 10h2m-2 3h2"),
	"multi":    glyph("M2 8h11v12H2zM6 14l2 2 3-4M6 5h10v12m-7-15h11v12"),
	"number":   glyph("M10 3 6 21M18 3l-4 18M4 9h17M3 15h17"),
	"slider":   glyph("M3 12h5m8 0h5m-9-4a4 4 0 1 1-.01 8A4 4 0 0 1 12 8Z"),
	"toggle":   glyph("M8 6h8a6 6 0 0 1 0 12H8A6 6 0 0 1 8 6m8 3a3 3 0 1 1-.01 6A3 3 0 0 1 16 9"),
	"chip":     glyph("M3 3h9l9 9-9 9-9-9ZM8 7a1 1 0 1 0 .01 2A1 1 0 0 0 8 7"),
	"color":    glyph("M12 3Q4 12 5 16c2 7 12 7 14 0Q20 12 12 3ZM9 15q0 2 2 2"),
	"card":     glyph("M3 5h18v14H3zM7 9h10M7 13h6"),
	"table":    glyph("M3 4h18v16H3zM3 10h18M3 15h18M9 10v10"),
	"tree":     glyph("M3 4h6v5H3zM6 9v10h6m-6-6h6m0-2h8v4h-8zm0 6h8v4h-8z"),
	"split":    glyph("M3 5h18v14H3zM10 5v14"),
	"layers":   glyph("m2 8 10-5 10 5-10 5zM2 12l10 5 10-5M2 16l10 5 10-5"),
}

func icon(name string, size float32) ui.Element {
	v := icons[name]
	if v == nil {
		v = icons["layers"]
	}
	return ui.Icon(v).Style(s.Width(size), s.Height(size), s.NoShrink(true)).PassThrough(true).AccessHidden(true)
}
