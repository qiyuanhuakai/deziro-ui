// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package iris is a self-contained, redistributable Native example.
package iris

import (
	"bytes"
	_ "embed"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
)

//go:embed recipe.json
var recipe []byte

//go:embed native.json
var native []byte

//go:embed assets/iris.svg
var flower []byte

//go:embed assets/grain.png
var texture []byte

// Source returns an editable copy, including the original resources.
func Source() (themefile.Document, []themefile.Input) {
	return themefile.Document{
		Format: "deziro-native-theme", Version: 3, ID: "iris", Name: "Iris", Author: "Deziro UI examples",
		Description: "Iris, a botanical notebook in violet and warm ivory.",
		Source:      "https://github.com/qiyuanhuakai/deziro-ui/tree/main/packages/ui-native/examples/iris",
		Recipe:      bytes.Clone(recipe), Native: bytes.Clone(native),
		Notices: []string{"Iris, including the artwork. LicenseRef-MITNC-1.0 OR GPL-3.0-only."},
	}, []themefile.Input{
		{ID: "iris", Path: "assets/iris.svg", Data: bytes.Clone(flower)},
		{ID: "grain", Path: "assets/grain.png", Data: bytes.Clone(texture)},
	}
}

// Pack has no network, file or graphical dependencies at runtime.
func Pack() ([]byte, error) {
	d, in := Source()
	return themefile.Pack(d, in, nil)
}
