// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package presets

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/recipes"

// ReadRecipe returns the compiled light and dark recipe for a migrated theme ID.
// Callers own the returned bytes. The theme data retains its declared license.
// Scoped consumers can import recipes.Read directly.
func ReadRecipe(id string) ([]byte, error) {
	return recipes.Read(id)
}
