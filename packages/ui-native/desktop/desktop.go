// SPDX-License-Identifier: MIT

// Package desktop supplies scoped Native desktop patterns without CSS or built-in presets.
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

// FromRecipe takes the host's layout defaults and applies the scoped recipe.
func FromRecipe(kit controls.Kit, base theme.Tokens, host Options, keyboardFocus func() bool) Styles {
	return desktopstyle.FromRecipe(kit, base, host).WithCardActionTheme(kit, keyboardFocus)
}
