// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Store the unscaled kit on the owner theme. MyGo carries this key across
// native overlay roots, preference changes and window deactivation.
var kitKey = ui.NewThemeKey[Kit]()

// Current returns the nearest Deziro kit while building a view. Outside a
// Deziro scope the zero kit follows the host's MyGo palette.
func Current(c *ui.Context) Kit {
	// This gets the immutable component recipes at mount. Palette and
	// preference reads in bindings still go through Theme and Preferences.
	k, _ := kitKey.Lookup(ui.Untrack(c.Theme))
	return k
}

// inherit resolves once at construction. Style effects can run outside the
// original parent and must keep using the same recipe when that happens.
func (k Kit) inherit(c *ui.Context) Kit {
	if k.appearance != nil || k.recipes != nil {
		return k
	}
	parent := Current(c)
	if k.interfaceFont != "" {
		parent.interfaceFont = k.interfaceFont
	}
	if k.monospaceOverride != "" {
		parent.monospaceOverride = k.monospaceOverride
	}
	if k.hasSurfaceOpacity {
		parent = parent.WithSurfaceOpacity(k.surfaceOpacity)
	}
	parent.compact = parent.compact || k.compact
	parent.opaqueOverlays = parent.opaqueOverlays || k.opaqueOverlays
	return parent
}

// ScopedTheme returns a palette carrying this kit. A host can extend it with
// other ui.ThemeKey values, then use it in ui.Themed. Use a reactive function
// when preferences can change during the lifetime of the view.
func (k Kit) ScopedTheme(c *ui.Context) *ui.Theme {
	k = k.inherit(c)
	return kitKey.With(k.resolveTheme(c, false), k)
}

// Scope builds a transparent column. Children, including overlays, inherit
// the complete recipe, typography, density and material preferences. A zero
// Kit without overrides simply continues the surrounding scope.
func (k Kit) Scope(c *ui.Context) ui.Element {
	if k == (Kit{}) {
		return ui.Themed((*ui.Theme)(nil)).Style(style.Background(style.Transparent))
	}
	k = k.inherit(c)
	return ui.Themed(func() *ui.Theme { return k.ScopedTheme(c) }).Style(style.Background(style.Transparent))
}

// Capture snapshots the nearest kit for deferred use. Store the original
// palette so preference scaling is applied once at the destination.
func (k Kit) Capture(c *ui.Context) Kit {
	k = k.inherit(c)
	base := k.appearance
	if base == nil {
		base = ui.Untrack(c.Theme)
	}
	palette := *base
	k.appearance = &palette
	return k
}

// Dimensions reports the height and horizontal padding, in DIPs, shared by
// buttons and fields. Use Current(c) when implementing custom controls.
func (k Kit) Dimensions() (height, padding float32) { return k.controlDimensions() }
