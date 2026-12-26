// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
)

var catalog = func() map[string]func() desktop.Skin {
	loaders := make(map[string]func() desktop.Skin)
	for _, id := range recipes.SkinIDs() {
		loaders[id] = sync.OnceValue(func() desktop.Skin { return load(id) })
	}
	return loaders
}()

// lookup constructs each immutable pair lazily.
func lookup(id string) (desktop.Skin, bool) {
	if get := catalog[id]; get != nil {
		return get(), true
	}
	return desktop.Skin{}, false
}

func load(id string) desktop.Skin {
	data, err := recipes.Read(id)
	if err != nil {
		panic(err)
	}
	recipe, err := controls.ReadCompiledTheme(bytes.NewReader(data))
	if err != nil {
		panic(fmt.Errorf("invalid embedded recipe %s: %w", id, err))
	}
	raw, err := recipes.ReadSkin(id)
	if err != nil {
		panic(err)
	}
	skin, err := desktop.CompileSkinWithSets(recipe, raw, nil, resolveControls, paint.Options{})
	if err != nil {
		panic(fmt.Errorf("invalid embedded skin %s: %w", id, err))
	}
	return skin
}
