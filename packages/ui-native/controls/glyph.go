// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package controls

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/glyphs"
)

// Glyph returns a bundled SVG by its case-sensitive name or nil if absent.
// Hosts can keep the result alongside their other static artwork.
func Glyph(name string) *ui.SVG { return glyphs.Lookup(name) }
