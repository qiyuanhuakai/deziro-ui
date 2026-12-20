// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only
package presets

import "github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"

// Portable binds a validated scoped recipe to the host window's material.
func Portable(base, mode string, kit controls.Kit) Preset {
	p := Select(base, mode)
	p.colors.Tokens = kit.DesktopTokens(p.colors.Tokens)
	if p.colors.SurfaceTint != "" {
		p.colors.SurfaceTint = p.colors.Background
	}
	return p
}
