// SPDX-License-Identifier: MIT

package native

import (
	"github.com/egoist/mygo/ui"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/controls"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/desktop"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/patterns"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-native/theme"
	"github.com/qiyuanhuakai/deziro-ui/packages/ui-presets/internal/toolbarappearance"
	"sync"
)

// Geometry is the optional parent resolver for desktop.CompileSkin.
// Unlike preset selection this rejects unknown IDs instead of choosing Mica.
func Geometry(id, mode string) (desktop.Geometry, bool) {
	toolbar, ok := toolbarappearance.Catalog()[id][mode]
	if !ok {
		return desktop.Geometry{}, false
	}
	tab := Characters(id, mode).Tab
	return desktop.Geometry{
		ToolSize: toolbar.Button.Height, ToolRadius: toolbar.Button.Radius,
		SearchHeight: toolbar.Query.Field.Height, SearchRadius: toolbar.Query.Field.Radius,
		CardRadius: Cards(id, mode).Frame.Radius, SectionRadius: Form(id, mode).Frame.Radius,
		TabHeight: tab.Height, TabRadius: tab.Radius,
	}, true
}

type presetDesktop struct {
	id, mode      string
	host          desktop.Options
	keyboardFocus func() bool
	actionStyle   func() *theme.CardActionsAppearance
}

// Desktop exposes the six detailed built-ins through the same public
// interface as desktop.FromRecipe and desktop.FromSkin.
func Desktop(id, mode string, host desktop.Options, keyboardFocus func() bool) desktop.Styles {
	if host.SurfaceOpacity == nil && host.Opacity != nil {
		opacity := *host.Opacity
		host.SurfaceOpacity = func() int { return opacity }
	}
	return presetDesktop{id: id, mode: mode, host: host, keyboardFocus: keyboardFocus,
		actionStyle: sync.OnceValue(func() *theme.CardActionsAppearance { a := CardActions(id, mode); return &a }),
	}
}

func (d presetDesktop) Form() *patterns.Form {
	return patterns.NewForm(Form(d.id, d.mode), d.host.InterfaceFont, d.host.SurfaceOpacity)
}
func (d presetDesktop) Inputs() *patterns.Inputs {
	return patterns.NewInputs(Inputs(d.id, d.mode), d.host.InterfaceFont, d.host.SurfaceOpacity)
}
func (d presetDesktop) Toolbar() *patterns.Toolbar {
	return patterns.NewToolbar(Toolbar(d.id, d.mode), d.host.InterfaceFont, d.host.SurfaceOpacity)
}
func (d presetDesktop) Characters() *patterns.Characters {
	return patterns.NewCharacters(Characters(d.id, d.mode), d.host.InterfaceFont, d.host.SurfaceOpacity)
}
func (d presetDesktop) Dialogs() *patterns.Dialogs {
	return patterns.NewDialogs(Dialog(d.id, d.mode), ScrollDialog(d.id, d.mode), d.host.InterfaceFont, d.host.SurfaceOpacity)
}
func (d presetDesktop) Cards() *patterns.Cards {
	return patterns.NewCards(Cards(d.id, d.mode), patterns.CardHost{InterfaceFont: d.host.InterfaceFont, MonospaceFont: d.host.MonospaceFont, SurfaceOpacity: d.host.SurfaceOpacity})
}
func (d presetDesktop) CardCommands(c *ui.Context, actions []patterns.ToolbarAction) *patterns.CardCommands {
	return patterns.StyledCardCommands(c, actions, d.actionStyle(), d.host.InterfaceFont, d.keyboardFocus)
}
func (d presetDesktop) TagSuggestions(c *ui.Context, input ui.Element, open *ui.Signal[bool], options controls.SearchSuggestionsOptions) {
	controls.StyledTagSuggestions(c, input, open, options, controls.TagSuggestionsStyle{
		Appearance:    func() theme.TagSuggestionsAppearance { return TagSuggestions(d.id, d.mode) },
		InterfaceFont: d.host.InterfaceFont, SurfaceOpacity: d.host.SurfaceOpacity,
	})
}
func (d presetDesktop) AttachContextMenu(c *ui.Context, card ui.Element, open *ui.Signal[bool], actions func() []controls.ContextAction) {
	controls.AttachStyledContextMenu(c, card, open, controls.ContextMenuOptions{
		Appearance:    func() theme.ContextMenuAppearance { return ContextMenu(d.id, d.mode) },
		InterfaceFont: d.host.InterfaceFont, SurfaceOpacity: d.host.SurfaceOpacity,
	}, actions)
}
