// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package modescope connects an owning dui scope to its retained controls.
// The key travels with the local MyGo theme, including into overlay roots.
// No window or application state is global.
package modescope

import "github.com/egoist/mygo/ui"

// Palette selects the current recipe-bearing theme before the scope keys
// are attached. Read it from a style binding, never to rebuild the view.
var Palette = ui.NewThemeKey[*ui.Memo[*ui.Theme]]()
