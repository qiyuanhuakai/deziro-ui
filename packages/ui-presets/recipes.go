// SPDX-License-Identifier: MIT

package presets

import "embed"

//go:embed recipes/*.json
var compiledRecipes embed.FS

// ReadRecipe returns the compiled light and dark recipe for a migrated theme ID.
// Callers own the returned bytes. The theme data retains its declared license.
func ReadRecipe(id string) ([]byte, error) {
	return compiledRecipes.ReadFile("recipes/" + id + ".json")
}
