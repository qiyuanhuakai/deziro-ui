// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package desktop supplies scoped Native desktop patterns without CSS or a dependency on ui-presets.
package desktop

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/internal/desktopstyle"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
)

type Options = desktopstyle.Options

// Skin holds a checked, reusable pair of light and dark desktop appearances.
type Skin = desktopstyle.Skin

// Appearance exposes independent, typed paint for a skin's controls. Prefer
// FromSkin for views that also need scope, live preferences or interaction.
type Appearance = desktopstyle.Appearance

// Backdrop is a MyGo material returned by Skin.Backdrop.
type Backdrop = desktopstyle.Backdrop

// Geometry is the optional host-supplied geometry for an explicit parent.
type Geometry = desktopstyle.Geometry
type GeometryResolver = desktopstyle.GeometryResolver

// CompileSkin checks variants, layers and both palettes before any UI is mounted.
// A nil resolver allows independent skins only. This function performs no I/O.
func CompileSkin(recipe controls.CompiledTheme, raw []byte, resolve GeometryResolver) (Skin, error) {
	return desktopstyle.CompileSkin(recipe, raw, resolve)
}

// FromSkin creates a window-local scope. The host retains its own actions,
// font preferences, focus and material implementation.
func FromSkin(skin Skin, mode string, base theme.Tokens, host Options, keyboardFocus func() bool) (Styles, error) {
	styles, err := desktopstyle.FromSkin(skin, mode, base, host, keyboardFocus)
	if err != nil {
		return nil, err
	}
	return styles, nil
}

// Styles exposes typed patterns only. The caller owns window state and input.
type Styles interface {
	Form() *patterns.Form
	Inputs() *patterns.Inputs
	Dialogs() *patterns.Dialogs
	Characters() *patterns.Characters
	Toolbar() *patterns.Toolbar
	Cards() *patterns.Cards
	CardCommands(*ui.Context, []patterns.ToolbarAction) *patterns.CardCommands
	TagSuggestions(*ui.Context, ui.Element, *ui.Signal[bool], controls.SearchSuggestionsOptions)
	AttachContextMenu(*ui.Context, ui.Element, *ui.Signal[bool], func() []controls.ContextAction)
}

// FromRecipe applies the scoped recipe to the host's layout defaults.
// Shipped FlatWhite and Liquid Glass recipes carry their original desktop
// treatment. Sci-Fi, Cove and Folio select their Native skins automatically.
// Use FromSkin to supply explicit variants or additional layers.
func FromRecipe(kit controls.Kit, base theme.Tokens, host Options, keyboardFocus func() bool) Styles {
	return desktopstyle.FromRecipe(kit, base, host).WithCardActionTheme(kit, keyboardFocus)
}
