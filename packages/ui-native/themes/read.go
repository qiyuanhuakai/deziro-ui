// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package themes exposes the five original recipes for scoped Native controls.
package themes

import (
	"embed"
	"strings"
)

//go:embed macos.json liquid-glass.json scifi.json cove.json folio.json
var compiled embed.FS

//go:embed skins/*.json
var skins embed.FS

// IDs returns the available recipe IDs in lexical order. The caller owns the slice.
func IDs() []string { return ids(compiled, ".") }

// SkinIDs returns the recipe IDs with a standalone Native descriptor.
func SkinIDs() []string { return ids(skins, "skins") }

func ids(source embed.FS, dir string) []string {
	files, _ := source.ReadDir(dir)
	ids := make([]string, 0, len(files))
	for _, file := range files {
		ids = append(ids, strings.TrimSuffix(file.Name(), ".json"))
	}
	return ids
}

// Read returns the compiled light and dark recipe for controls.ReadCompiledTheme.
// Each recipe retains its declared license.
func Read(id string) ([]byte, error) {
	return compiled.ReadFile(id + ".json")
}

// ReadSkin returns the optional Native descriptor for desktop.CompileSkin.
// Check errors.Is(err, fs.ErrNotExist) for presets without a separate descriptor.
func ReadSkin(id string) ([]byte, error) {
	return skins.ReadFile("skins/" + id + ".json")
}
