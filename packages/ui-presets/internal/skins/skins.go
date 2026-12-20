// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package skins loads the self-contained Native presets once. The public
// palette and desktop adapters share a validated, immutable pair of modes.
package skins

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"
)

type Builtin struct {
	Skin   desktop.Skin
	Recipe controls.CompiledTheme
}

var catalog = func() map[string]func() Builtin {
	loaders := make(map[string]func() Builtin)
	for _, id := range recipes.SkinIDs() {
		loaders[id] = sync.OnceValue(func() Builtin { return load(id) })
	}
	return loaders
}()

// Lookup checks for a self-contained skin before using a compatibility catalog.
func Lookup(id string) (Builtin, bool) {
	if get := catalog[id]; get != nil {
		return get(), true
	}
	return Builtin{}, false
}

func load(id string) Builtin {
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
	skin, err := desktop.CompileSkin(recipe, raw, nil)
	if err != nil {
		panic(fmt.Errorf("invalid embedded skin %s: %w", id, err))
	}
	return Builtin{Skin: skin, Recipe: recipe}
}
