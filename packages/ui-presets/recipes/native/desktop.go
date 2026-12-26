// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

package native

import (
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/paint"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/themefile"
)

// Skin returns a Native preset with its own window material and controls.
// Every shipped recipe has an independent descriptor for both modes.
func Skin(id string) (desktop.Skin, bool) {
	return lookup(id)
}

func skinAppearance(id, mode string) desktop.Appearance {
	s, ok := Skin(id)
	if !ok {
		s, ok = Skin("mica")
		if !ok {
			panic("invalid embedded default skin")
		}
	}
	if mode != "dark" {
		mode = "light"
	}
	a, err := s.Appearance(mode)
	if err != nil {
		panic(err)
	}
	return a
}

// Geometry is the optional parent resolver for desktop.CompileSkin.
// Unlike preset selection this rejects unknown IDs instead of choosing Mica.
func Geometry(id, mode string) (desktop.Geometry, bool) {
	if _, ok := Skin(id); !ok || (mode != "light" && mode != "dark") {
		return desktop.Geometry{}, false
	}
	a := skinAppearance(id, mode)
	t, tab := a.Toolbar(), a.Characters().Tab
	return desktop.Geometry{
		ToolSize: t.Button.Height, ToolRadius: t.Button.Radius, SearchHeight: t.Query.Field.Height, SearchRadius: t.Query.Field.Radius,
		CardRadius: a.Cards().Frame.Radius, SectionRadius: a.Form().Frame.Radius, TabHeight: tab.Height, TabRadius: tab.Radius,
	}, true
}

// Geometry is also available to standalone consumers for every preset.
// The extended V3 format deliberately retains the original six parents.
func portableGeometry(id, mode string) (desktop.Geometry, bool) {
	switch id {
	case "retro", "mica", "acrylic", "macos", "liquid-glass", "scifi":
		return Geometry(id, mode)
	}
	return desktop.Geometry{}, false
}

// PackageCompiler provides all published control sets and geometry references
// to both the portable writer and the reader.
func PackageCompiler() themefile.Compiler {
	return themefile.Compiler{Geometry: portableGeometry, Controls: resolveControls}
}

// CompileSkin binds both independent designs and the optional published
// control sets. The resolver sees only the requested set and mode.
func CompileSkin(recipe controls.CompiledTheme, raw []byte, opts paint.Options) (desktop.Skin, error) {
	return desktop.CompileSkinWithSets(recipe, raw, portableGeometry, resolveControls, opts)
}

// Desktop exposes all eight built-ins through the same public interface.
func Desktop(id, mode string, host desktop.Options, keyboardFocus func() bool) desktop.Styles {
	skin, found := Skin(id)
	if !found {
		skin, _ = Skin("mica")
	}
	if mode != "dark" {
		mode = "light"
	}
	styles, err := desktop.FromSkin(skin, mode, theme.Select(mode), host, keyboardFocus)
	if err != nil {
		panic(err)
	}
	return styles
}
