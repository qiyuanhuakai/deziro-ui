// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"slices"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func main() {
	if !slices.Equal(themes.IDs(), []string{"cove", "folio", "liquid-glass", "macos", "scifi"}) {
		panic("unexpected standalone recipe set")
	}
	if !slices.Equal(themes.SkinIDs(), []string{"cove", "folio", "scifi"}) {
		panic("unexpected Native descriptors")
	}
	for _, id := range themes.IDs() {
		data, err := themes.Read(id)
		if err != nil {
			panic(err)
		}
		var meta struct{ ID, Author, License string }
		if err := json.Unmarshal(data, &meta); err != nil {
			panic(err)
		}
		if meta.ID != id || meta.Author != "qiyuanhuakai" || meta.License != "LicenseRef-MITNC-1.0 OR GPL-3.0-only" {
			panic("unexpected original recipe metadata for " + id)
		}
		verifyPackagedRecipe(themes.Read, id)
		if slices.Contains(themes.SkinIDs(), id) {
			r, err := controls.ReadCompiledTheme(bytes.NewReader(data))
			if err != nil {
				panic(err)
			}
			raw, err := themes.ReadSkin(id)
			if err != nil {
				panic(err)
			}
			if _, err = desktop.CompileSkin(r, raw, nil); err != nil {
				panic(err)
			}
		}
	}
	for _, id := range []string{"retro", "mica", "acrylic", "unknown"} {
		if _, err := themes.Read(id); !errors.Is(err, fs.ErrNotExist) {
			panic("unexpected recipe in the Native module: " + id)
		}
	}
}
