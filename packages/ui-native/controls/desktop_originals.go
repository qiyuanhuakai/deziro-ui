// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"bytes"
	"encoding/json"
	"maps"
	"sync"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

// Use the shipped portable modes as the source of truth. Comparing the typed
// document ignores formatting, field order and metadata (including v0.8.0's
// license field). A custom theme can safely reuse a name or change one role.
// This runs when a recipe is read, never in the layout or paint paths.
var desktopOriginals = sync.OnceValue(func() map[string]func() []byte {
	result := make(map[string]func() []byte)
	for _, id := range themes.IDs() {
		result[id] = originalModes(id)
	}
	return result
})

func originalModes(id string) func() []byte {
	return sync.OnceValue(func() []byte {
		raw, err := themes.Read(id)
		if err != nil {
			return nil
		}
		var source struct{ Modes map[string]compiledMode }
		if json.Unmarshal(raw, &source) != nil {
			return nil
		}
		modes, _ := visualModes(source.Modes)
		return modes
	})
}

// The pair of compiled modes, without catalog identity, identifies an
// unchanged original. Renaming a portable export must preserve its controls.
// A custom role, state or geometry still opts into the author's own recipe.
func visualModes(modes map[string]compiledMode) ([]byte, error) {
	pair := [2]compiledMode{modes["light"], modes["dark"]}
	pair[0].ID, pair[1].ID = "", ""
	// An optional third-party recipe must not change the built-in desktop
	// control set. Preserve the validated recipes on the source modes.
	for i := range pair {
		if len(pair[i].Recipes) == 0 {
			continue
		}
		pair[i].Recipes = maps.Clone(pair[i].Recipes)
		maps.DeleteFunc(pair[i].Recipes, func(name string, _ map[string]paintRoles) bool { return partName.MatchString(name) })
	}
	return json.Marshal(pair)
}

func matchingDesktopRecipe(modes map[string]compiledMode) string {
	data, err := visualModes(modes)
	if err != nil {
		return ""
	}
	for id, shipped := range desktopOriginals() {
		if bytes.Equal(data, shipped()) {
			return id
		}
	}
	return ""
}
