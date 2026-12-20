// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"bytes"
	"encoding/json"
	"sync"

	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktoprecipe"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themes"
)

// Use the shipped portable modes as the source of truth. Comparing the typed
// document ignores formatting, field order and metadata (including v0.8.0's
// license field). A custom theme can safely reuse a name or change one role.
// This runs when a recipe is read, never in the layout or paint paths.
var desktopOriginals = sync.OnceValue(func() map[string]func() []byte {
	result := make(map[string]func() []byte)
	for _, id := range themes.IDs() {
		if !desktoprecipe.HasDesign(id) {
			continue
		}
		result[id] = originalModes(id)
	}
	for _, id := range themes.SkinIDs() {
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
		modes, _ := json.Marshal(source.Modes)
		return modes
	})
}

func matchesDesktopRecipe(id string, modes map[string]compiledMode) bool {
	shipped := desktopOriginals()[id]
	if shipped == nil {
		return false
	}
	data, err := json.Marshal(modes)
	return err == nil && bytes.Equal(data, shipped())
}
