// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"errors"
	"io/fs"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

func main() {
	for _, id := range []string{"macos", "liquid-glass", "scifi"} {
		data, err := themes.Read(id)
		if err != nil {
			panic(err)
		}
		var meta struct{ ID, Author, License string }
		if err := json.Unmarshal(data, &meta); err != nil {
			panic(err)
		}
		if meta.ID != id || meta.Author != "qiyuanhuakai" || meta.License != "MIT" {
			panic("unexpected original recipe metadata for " + id)
		}
		verifyPackagedRecipe(themes.Read, id)
	}
	for _, id := range []string{"retro", "mica", "acrylic", "unknown"} {
		if _, err := themes.Read(id); !errors.Is(err, fs.ErrNotExist) {
			panic("unexpected recipe in the Native module: " + id)
		}
	}
}
