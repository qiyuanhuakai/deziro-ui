// SPDX-License-Identifier: MIT

// Package themes provides the original MIT recipes for scoped Native controls.
package themes

import "embed"

//go:embed macos.json liquid-glass.json scifi.json
var compiled embed.FS

// Read returns the compiled light and dark modes for macos (FlatWhite),
// liquid-glass or scifi. Pass the bytes to controls.ReadCompiledTheme.
func Read(id string) ([]byte, error) {
	return compiled.ReadFile(id + ".json")
}
