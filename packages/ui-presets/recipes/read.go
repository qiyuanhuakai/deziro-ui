// SPDX-License-Identifier: MIT

// Package recipes exposes the compiled presets for scoped controls.
package recipes

import "embed"

//go:embed *.json
var compiled embed.FS

// Read returns the light and dark recipe for a built-in theme ID.
// Callers own the returned bytes. Each recipe retains its declared license.
func Read(id string) ([]byte, error) {
	return compiled.ReadFile(id + ".json")
}
